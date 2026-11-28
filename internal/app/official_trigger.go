package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"dsh-mygo/internal/host/dsh"
	"dsh-mygo/internal/plugins/kernel/slots"
	mygoui "dsh-mygo/packages/mygo-ui"

	"github.com/egoist/mygo/ui"
)

// Inline composer menus mirror ui-input-trigger's MenuView and its two built-in
// sources: the `@` reference menu (ui-reference/src/client/index.ts) and the `/`
// command menu (ui-commands/src/client/presentation.ts and service.ts). Sizes
// come from MenuView.module.css:51-136 — the panel is anchored 4px above the
// card, rows are 34px with 6/8 padding and a 12px radius, a section title is
// 11px/16px with a 23px row and 3px between sections, a name is capped at 40%,
// a command alias at 20%, and a description is right aligned at 12px/18px.
// Trigger detection follows ui-input-trigger/src/core/detect.ts and the `@`
// grammar of file-reference/src/grammar.ts.
const (
	composerMenuRowHeight     = float32(34)
	composerMenuSectionHeight = float32(23)
	composerMenuSectionGap    = float32(3)
	composerMenuPadding       = float32(4)
	composerMenuRadius        = float32(16)
	composerMenuMaxHeight     = float32(400)
	composerMenuMaxRows       = 8
	composerMenuMaxResults    = 20
)

// composerMentionExcludedDirectories mirrors
// file-reference-local/src/search.ts:31-47: version-control and dependency
// stores plus build outputs are never offered nor traversed.
var composerMentionExcludedDirectories = map[string]struct{}{
	".git": {}, "node_modules": {}, "dist": {}, "build": {}, "out": {}, "coverage": {},
	"target": {}, ".next": {}, ".nuxt": {}, ".turbo": {}, ".venv": {}, "__pycache__": {},
	".pytest_cache": {}, ".mypy_cache": {}, ".gradle": {},
}

// inputTriggerHit is one live trigger token at the caret, in rune offsets.
// start is the trigger character and end is the caret, as detect.ts returns.
type inputTriggerHit struct {
	trigger    byte
	start, end int
	query      string
}

// triggerSection is one sticky heading of the menu. Candidate rows carry the
// section they belong to; the view draws the heading before the first row of
// each run (MenuView.tsx:144-160), so a typed query that mixes sources can
// still show where each group starts.
type triggerSection uint8

const (
	sectionNone triggerSection = iota
	// `@` reference sections, in the source's own order
	// (ui-reference/src/client/locales.ts:15-33): files and folders, then the
	// current Session's direct children as subagents, then sessions.
	sectionFiles
	sectionSubagents
	sectionSessions
	// `/` command sections in usage order
	// (ui-commands/src/client/presentation.ts:15-22): Add, then Commands, then
	// the app's own shortcut actions, which are not Host slash commands.
	sectionAdd
	sectionCommands
	sectionShortcuts
)

// triggerStatus marks a non-interactive row that states why a source is
// absent; the text is resolved through officialText at render time.
type triggerStatus uint8

const (
	statusNone triggerStatus = iota
	statusHostCommandsFailed
)

// triggerItem is one menu row. A reference row carries path/dir for insertion;
// a command row carries run for execution or claim for an argued Host command;
// a status row is rendered but never highlighted or picked.
type triggerItem struct {
	name        string
	alias       string
	description string
	icon        string
	section     triggerSection
	path        string
	dir         bool
	// mention is ready-made insertion text (a session's plain `@title `).
	mention string
	// sessionID is the Session a reference row cites; the `@` Session source
	// reads it to tell the current Session's direct children from the rest
	// (ui-reference/src/client/index.ts:125-145).
	sessionID string
	// command is the canonical Host command name behind the row.
	command string
	// claim replaces the token with an argued command's `/name ` instead of
	// executing it; the Enter gesture submits the completed line.
	claim string
	// argued marks a Host command that declares an input hint.
	argued bool
	run    func()
	// activate lets official client commands retain their trigger until settlement.
	activate func(map[string]any)
	// disabled status rows state a failure and never run.
	disabled bool
	status   triggerStatus
	detail   string
}

// composerTriggerMenu is the inline menu kept on the composer input element.
// It survives frames like the submit gesture's state does.
type composerTriggerMenu struct {
	open          bool
	sticky        bool // opened by the composer's add control, without a draft token
	stickyFocused bool // the sticky list has taken the composer focus at least once
	trigger       byte
	start, end    int
	query         string
	items         []triggerItem
	highlight     int
	pick          int  // row chosen by the keyboard or pointer, applied next frame
	drill         bool // Tab on a directory keeps its literal descent token
	dismissed     string
	list          ui.ListState
	// submitCommand adjudicates Enter on a leading Host command line. The
	// composer owns the draft, so the desktop binds this each frame.
	submitCommand func() bool
	// pendingClear clears the draft after an acknowledged command execution.
	pendingClear bool
	// commandPending admits one in-flight execution so a repeated Enter cannot
	// run the same line twice while the Host settles it.
	commandPending bool
}

func newComposerTriggerMenu() composerTriggerMenu { return composerTriggerMenu{pick: -1} }

// detectInputTrigger finds the live trigger token at caret. It mirrors
// core/detect.ts:48-75: `@"…"` first (an open quoted path may span
// whitespace), then an unquoted `@` that starts a token at start-of-draft or
// after whitespace, then `/` scanned backwards with the URL carve-outs.
func detectInputTrigger(draft string, caret int) (inputTriggerHit, bool) {
	runes := []rune(draft)
	if caret <= 0 || caret > len(runes) {
		return inputTriggerHit{}, false
	}
	if hit, ok := detectQuotedMention(runes, caret); ok {
		return hit, true
	}
	// Plain @: the token must begin at start-of-draft or after whitespace, as
	// grammar.ts:22's (?:^|\s)(@[^\s]*)$ requires.
	start := caret
	for start > 0 && !unicode.IsSpace(runes[start-1]) {
		start--
	}
	if start < caret && runes[start] == '@' {
		return inputTriggerHit{trigger: '@', start: start, end: caret, query: string(runes[start+1 : caret])}, true
	}
	// Slash: find the nearest boundary-valid slash left of the caret before any
	// whitespace; slashes inside URLs are ordinary token characters.
	for i := caret - 1; i >= 0; i-- {
		if unicode.IsSpace(runes[i]) {
			return inputTriggerHit{}, false
		}
		if runes[i] != '/' {
			continue
		}
		if !slashBoundaryOK(runes, i) {
			continue
		}
		return inputTriggerHit{trigger: '/', start: i, end: caret, query: string(runes[i+1 : caret])}, true
	}
	return inputTriggerHit{}, false
}

// detectQuotedMention matches grammar.ts:18's (?:^|\s)(@"([^"]*))$: an `@"`
// opened at a token boundary with no closing quote before the caret.
func detectQuotedMention(runes []rune, caret int) (inputTriggerHit, bool) {
	found := -1
	for i := 0; i+1 < caret; i++ {
		if runes[i] != '@' || runes[i+1] != '"' {
			continue
		}
		if i > 0 && !unicode.IsSpace(runes[i-1]) {
			continue
		}
		found = i
	}
	if found < 0 {
		return inputTriggerHit{}, false
	}
	for _, r := range runes[found+2 : caret] {
		if r == '"' {
			return inputTriggerHit{}, false
		}
	}
	return inputTriggerHit{trigger: '@', start: found, end: caret, query: string(runes[found+2 : caret])}, true
}

// slashBoundaryOK is detect.ts:20-30's boundaryOk: start, whitespace, or a
// punctuation character opens a command; word characters do not. A second `/`
// and a `:` that follows a non-space (a URL scheme) keep the slash dead.
func slashBoundaryOK(runes []rune, index int) bool {
	if index == 0 {
		return true
	}
	previous := runes[index-1]
	if unicode.IsSpace(previous) {
		return true
	}
	if isTriggerWordRune(previous) {
		return false
	}
	if previous == '/' {
		return false
	}
	if previous == ':' && index >= 2 && !unicode.IsSpace(runes[index-2]) {
		return false
	}
	return true
}

func isTriggerWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_'
}

// triggerTokenKey identifies one token for dismissal, as controller.ts:24-37
// compares trigger, query, and both span bounds.
func triggerTokenKey(trigger byte, query string, start, end int) string {
	return string(trigger) + "\x00" + query + "\x00" + strconv.Itoa(start) + "\x00" + strconv.Itoa(end)
}

func (m *composerTriggerMenu) dismiss() {
	if m.trigger != 0 {
		m.dismissed = triggerTokenKey(m.trigger, m.query, m.start, m.end)
	}
	m.open, m.items, m.pick, m.highlight, m.sticky, m.drill = false, nil, -1, 0, false, false
}

// toggleCommandList opens the command list from the composer's add control and
// closes it from the same control, the way the official input bar's "+" toggles
// its command menu (InputBar.tsx:346-354, 509-518). The list reads the same
// sources as a typed `/` — the Host command catalog and the app's shortcut
// actions — so nothing is duplicated here.
func (a *desktop) toggleCommandList(input ui.Element, menu *composerTriggerMenu) {
	if menu.open && menu.sticky {
		menu.dismiss()
		return
	}
	_, caret := input.TextSelection()
	items := a.composerTriggerItems(inputTriggerHit{trigger: '/'}, tokenAtLeading(a.draft, caret))
	if len(items) == 0 {
		return
	}
	menu.open, menu.sticky, menu.trigger, menu.start, menu.end, menu.query = true, true, '/', caret, caret, ""
	menu.items, menu.highlight = items, 0
	input.Focus()
}

// moveHighlight cycles the shared highlight across the ready rows and scrolls
// the chosen row into view (menu.ts:130-142, MenuView.tsx:74-78). Status rows
// take no highlight.
func (m *composerTriggerMenu) moveHighlight(delta int) {
	if !m.open {
		return
	}
	next, ok := m.nextHighlight(delta)
	if !ok {
		return
	}
	m.highlight = next
	m.list.ScrollIntoView(m.displayRow(next))
}

// nextHighlight steps from the current item to the next selectable one in the
// requested direction, wrapping around.
func (m *composerTriggerMenu) nextHighlight(delta int) (int, bool) {
	if len(m.items) == 0 {
		return 0, false
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	index := m.highlight
	for tried := 0; tried < len(m.items); tried++ {
		index = (index + step + len(m.items)) % len(m.items)
		if !m.items[index].disabled {
			return index, true
		}
	}
	return 0, false
}

// displayRow maps an item index to its row in the rendered list, counting the
// section headings before it.
func (m *composerTriggerMenu) displayRow(item int) int {
	for index, row := range composerMenuDisplayRows(m.items) {
		if !row.header && row.item == item {
			return index
		}
	}
	return 0
}

// pickHighlighted queues the highlighted row, as controller.ts:287-296's Enter
// arbitration does. A status row never picks.
func (m *composerTriggerMenu) pickHighlighted() bool {
	if !m.open || len(m.items) == 0 || m.highlight < 0 || m.highlight >= len(m.items) {
		return false
	}
	if m.items[m.highlight].disabled {
		return false
	}
	m.pick, m.drill = m.highlight, false
	return true
}

// trackComposerTrigger recomputes the live token and its candidates. A token
// the user dismissed with Escape stays closed until its trigger, query, or
// bounds change (controller.ts:150-157).
func (a *desktop) trackComposerTrigger(input ui.Element, menu *composerTriggerMenu) {
	// Enter on a leading Host command line is adjudicated here, before the
	// draft reaches the send path: the official client's matchEnter claims or
	// executes it through commands/execute (service.ts:321-368).
	menu.submitCommand = func() bool { return a.submitHostCommandLine(input, menu) }
	if menu.pendingClear {
		menu.pendingClear = false
		input.ReplaceText(0, len([]rune(a.draft)), "")
		menu.dismiss()
		a.composerDraftChanged()
		return
	}
	// A list opened by the add control has no draft token to track: it stays
	// open until a row is picked, Escape dismisses it, or the composer loses
	// the focus it took (the official menu closes when the pointer leaves).
	if menu.open && menu.sticky {
		if input.Focused() {
			menu.stickyFocused = true
			return
		}
		if menu.stickyFocused {
			menu.dismiss()
		}
		return
	}
	if a.draft == "" || !input.Focused() {
		menu.open, menu.items, menu.pick, menu.highlight = false, nil, -1, 0
		return
	}
	_, caret := input.TextSelection()
	hit, ok := detectInputTrigger(a.draft, caret)
	if !ok {
		menu.open, menu.items, menu.highlight = false, nil, 0
		return
	}
	if menu.dismissed == triggerTokenKey(hit.trigger, hit.query, hit.start, hit.end) {
		menu.open, menu.items = false, nil
		return
	}
	items := a.composerTriggerItems(hit, tokenAtLeading(a.draft, hit.start))
	if len(items) == 0 {
		menu.open, menu.items, menu.highlight = false, nil, 0
		return
	}
	same := menu.open && menu.trigger == hit.trigger && menu.query == hit.query &&
		menu.start == hit.start && menu.end == hit.end
	menu.open = true
	menu.trigger, menu.start, menu.end, menu.query = hit.trigger, hit.start, hit.end, hit.query
	menu.items = items
	if !same || menu.highlight >= len(items) || menu.highlight < 0 || items[menu.highlight].disabled {
		menu.highlight = 0
		for i := range items {
			if !items[i].disabled {
				menu.highlight = i
				break
			}
		}
	}
}

// tokenAtLeading reports whether everything before the trigger token is
// whitespace. The official `/` source lists argued commands only while the
// draft starts with the token (service.ts:250: position === 'leading').
func tokenAtLeading(draft string, start int) bool {
	runes := []rune(draft)
	if start < 0 || start > len(runes) {
		return false
	}
	return strings.TrimSpace(string(runes[:start])) == ""
}

// composerTriggerItems resolves one token through the app's own sources: the
// workspace file list plus Session candidates for `@`, the Host slash-command
// catalog plus native shortcut actions for `/`.
func (a *desktop) composerTriggerItems(hit inputTriggerHit, leading bool) []triggerItem {
	switch hit.trigger {
	case '@':
		project := a.project.Path
		if project == "" {
			project = workingDirectory()
		}
		items := mentionCandidates(project, hit.query, a.mentionIndex())
		for i := range items {
			items[i].section = sectionFiles
		}
		return append(items, a.sessionCandidates(hit.query)...)
	case '/':
		return a.slashMenuItems(hit.query, leading)
	}
	return nil
}

// slashMenuItems composes the official Add and Commands sections from the Host
// catalog (ui-commands/src/client/presentation.ts:66-86) and appends the native
// shortcut actions, which are not Host slash commands. A typed query drops the
// section headings and ranks each source's matches, as the official source
// returns bare search results once the query is non-empty (service.ts:250-251).
func (a *desktop) slashMenuItems(query string, leading bool) []triggerItem {
	commands, loadErr := a.hostCommandSnapshot()
	items := hostSlashCandidates(commands, query, leading, menuLanguage(a), loadErr)
	if query == "" {
		for i := range items {
			if items[i].section == sectionNone && !items[i].disabled {
				items[i].section = sectionCommands
			}
		}
	} else {
		for i := range items {
			items[i].section = sectionNone
		}
	}
	items = a.mergeNativeSlashCommands(items, query)
	shortcuts := slots.ShortcutCommands(a)
	filtered := shortcuts[:0]
	for _, command := range shortcuts {
		if !strings.HasPrefix(command.ID, nativeCommandPrefix) {
			filtered = append(filtered, command)
		}
	}
	native := slashCandidates(filtered, query)
	for i := range native {
		if query == "" {
			native[i].section = sectionShortcuts
		}
	}
	for i := range items {
		// A bare Host command runs on pick; an argued one only claims its token
		// (ui-commands/src/client/service.ts:254-278).
		if items[i].command != "" && !items[i].argued && !items[i].disabled {
			name := items[i].command
			items[i].run = func() { a.runHostCommand(name) }
		}
	}
	items = append(items, native...)
	if len(items) > composerMenuMaxResults {
		items = items[:composerMenuMaxResults]
	}
	return items
}

// applyComposerTriggerPick settles one queued row: an immediate Host command
// replaces its token and runs, an argued one leaves its claim token in the
// draft, and a reference replaces the token with its mention text.
func (a *desktop) applyComposerTriggerPick(input ui.Element, menu *composerTriggerMenu) {
	index, drill := menu.pick, menu.drill
	menu.pick, menu.drill = -1, false
	if index < 0 || index >= len(menu.items) {
		return
	}
	item := menu.items[index]
	if item.disabled {
		return
	}
	start, end := menu.start, menu.end
	menu.dismissed = triggerTokenKey(menu.trigger, menu.query, start, end)
	menu.open, menu.items, menu.highlight, menu.sticky = false, nil, 0, false
	if item.activate != nil {
		item.activate(a.nativeCommandSegment(start, end))
		return
	}
	if item.claim != "" {
		input.ReplaceText(start, end, item.claim)
		a.composerDraftChanged()
		return
	}
	if item.run != nil {
		input.ReplaceText(start, end, "")
		a.composerDraftChanged()
		item.run()
		return
	}
	if item.path != "" && !(item.dir && drill) {
		if ref, ok := item.localReference(a.project.Path); ok {
			input.ReplaceText(start, end, composerReferenceMention(ref)+" ")
			a.composerDraftChanged()
		}
		return
	}
	if item.mention != "" {
		input.ReplaceText(start, end, item.mention)
		a.composerDraftChanged()
		return
	}
	text, ok := item.mentionText()
	if !ok {
		text = ""
	}
	input.ReplaceText(start, end, text)
	a.composerDraftChanged()
}

// localReference fixes a settled path to the directory used by the menu; its
// identity survives later workspace/cwd changes (ui-reference/index.ts:160-169).
func (item triggerItem) localReference(project string) (composerReference, bool) {
	if item.path == "" || hasMentionControlRune(item.path) {
		return composerReference{}, false
	}
	path := filepath.FromSlash(item.path)
	if !filepath.IsAbs(path) {
		if project == "" {
			project = workingDirectory()
		}
		path = filepath.Join(project, path)
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return composerReference{}, false
	}
	return composerLocalFileReference(path, item.dir), true
}

// mentionText spells a literal completion. A drilled directory keeps a
// trailing slash (open quote included) so the next frame lists it, as
// grammar.ts:35-45's formatFileMention does.
func (item triggerItem) mentionText() (string, bool) {
	if item.path == "" {
		return "", false
	}
	path := item.path
	if item.dir {
		path += "/"
	}
	if hasMentionControlRune(path) {
		return "", false
	}
	if strings.ContainsAny(path, " \t") {
		if item.dir {
			return "@\"" + path, true
		}
		return "@\"" + path + "\" ", true
	}
	if item.dir {
		return "@" + path, true
	}
	return "@" + path + " ", true
}

func hasMentionControlRune(text string) bool {
	for _, r := range text {
		if r == '"' || r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return true
		}
	}
	return false
}

// mentionCandidates lists workspace entries for an `@` query. A query with a
// slash lists that directory live, as
// file-reference-local/src/search.ts:114-130 does; a bare query ranks the
// background workspace index when it is ready and otherwise falls back to the
// workspace root. Entries reuse the app's confined workspace reader and mirror
// the official hidden-entry and excluded-directory rules.
func mentionCandidates(project, rawQuery string, indexed []mentionEntry) []triggerItem {
	if project == "" {
		return nil
	}
	query := strings.ReplaceAll(rawQuery, "\\", "/")
	directory, fragment := "", query
	if i := strings.LastIndexByte(query, '/'); i >= 0 {
		directory, fragment = query[:i+1], query[i+1:]
	}
	if directory == "" && indexed != nil {
		entries := make([]mentionEntry, 0, len(indexed))
		for _, entry := range indexed {
			if !mentionVisibleForQuery(entry.path, fragment) {
				continue
			}
			entries = append(entries, entry)
		}
		return mentionItems(rankMentionEntries(entries, fragment))
	}
	if directory != "" {
		for _, segment := range strings.Split(strings.TrimRight(directory, "/"), "/") {
			if segment == "" || segment == "." {
				continue
			}
			if segment == ".." || hasMentionControlRune(segment) {
				return nil
			}
			if _, excluded := composerMentionExcludedDirectories[segment]; excluded {
				return nil
			}
		}
	}
	readDirectory := "."
	if directory != "" {
		if trimmed := strings.TrimRight(directory, "/"); trimmed != "" {
			readDirectory = trimmed
		}
	}
	contents := readNativeWorkspace(project, readDirectory, "")
	if contents.err != nil {
		return nil
	}
	entries := make([]mentionEntry, 0, len(contents.entries))
	for _, entry := range contents.entries {
		if strings.HasPrefix(entry.name, ".") && !strings.HasPrefix(fragment, ".") {
			continue
		}
		if hasMentionControlRune(entry.name) {
			continue
		}
		if entry.dir {
			if _, excluded := composerMentionExcludedDirectories[entry.name]; excluded {
				continue
			}
		}
		entries = append(entries, mentionEntry{path: directory + entry.name, name: entry.name, dir: entry.dir})
	}
	return mentionItems(rankMentionEntries(entries, fragment))
}

func mentionItems(ranked []mentionEntry) []triggerItem {
	items := make([]triggerItem, 0, len(ranked))
	for _, entry := range ranked {
		name := entry.name
		icon := "file"
		if entry.dir {
			name += "/"
			icon = "folder"
		}
		description := ""
		if i := strings.LastIndexByte(entry.path, '/'); i > 0 {
			description = entry.path[:i]
		}
		items = append(items, triggerItem{
			name: name, description: description, icon: icon, path: entry.path, dir: entry.dir,
		})
	}
	return items
}

// mentionVisibleForQuery is search.ts:307-310: hidden path segments stay out of
// a global query unless the user typed a dot.
func mentionVisibleForQuery(path, query string) bool {
	if strings.HasPrefix(query, ".") || strings.Contains(query, "/.") {
		return true
	}
	for _, segment := range strings.Split(path, "/") {
		if strings.HasPrefix(segment, ".") {
			return false
		}
	}
	return true
}

// mentionIndexMaxEntries bounds one workspace index; below the official 50k
// because this native index is built by one traversal rather than a service.
const mentionIndexMaxEntries = 20000

// mentionIndexRefresh is how long a settled index answers before a background
// rebuild starts; the stale entries keep answering meanwhile, as
// search.ts:132-170 serves a stale generation.
const mentionIndexRefresh = 30 * time.Second

type mentionIndexCache struct {
	sync.Mutex
	project  string
	entries  []mentionEntry
	ready    bool
	building bool
	built    time.Time
}

var workspaceMentionIndex mentionIndexCache

// mentionIndex returns the workspace index when one is ready and starts a
// background build otherwise. The build never blocks the composer frame.
func (a *desktop) mentionIndex() []mentionEntry {
	project := a.project.Path
	if project == "" {
		return nil
	}
	cache := &workspaceMentionIndex
	cache.Lock()
	if cache.project != project {
		cache.project, cache.entries, cache.ready, cache.building = project, nil, false, false
	}
	entries, ready := cache.entries, cache.ready
	stale := ready && time.Since(cache.built) > mentionIndexRefresh
	if !cache.building && (!ready || stale) {
		cache.building = true
		a.buildMentionIndex(project)
	}
	cache.Unlock()
	if !ready {
		return nil
	}
	return entries
}

func (a *desktop) buildMentionIndex(project string) {
	win := a.window
	go func() {
		entries := scanMentionWorkspace(project)
		cache := &workspaceMentionIndex
		cache.Lock()
		if cache.project == project {
			cache.entries, cache.ready, cache.building = entries, true, false
			cache.built = time.Now()
		}
		cache.Unlock()
		if win != nil {
			win.Update(func() {})
		}
	}()
}

// scanMentionWorkspace is file-reference-local/src/search.ts:201-232: a
// breadth-first read of the workspace that skips excluded directory basenames,
// indexes both files and directories, and stops at the entry cap.
func scanMentionWorkspace(project string) []mentionEntry {
	root, err := os.OpenRoot(project)
	if err != nil {
		return nil
	}
	defer root.Close()
	type pendingDirectory struct{ relative, osPath string }
	directories := []pendingDirectory{{relative: "", osPath: "."}}
	entries := make([]mentionEntry, 0, 1024)
	for cursor := 0; cursor < len(directories) && len(entries) < mentionIndexMaxEntries; cursor++ {
		directory := directories[cursor]
		folder, err := root.Open(directory.osPath)
		if err != nil {
			continue
		}
		list, err := folder.ReadDir(-1)
		folder.Close()
		if err != nil {
			continue
		}
		for _, entry := range list {
			if len(entries) >= mentionIndexMaxEntries {
				break
			}
			name := entry.Name()
			if !entry.IsDir() && !entry.Type().IsRegular() {
				continue
			}
			if hasMentionControlRune(name) {
				continue
			}
			if entry.IsDir() {
				if _, excluded := composerMentionExcludedDirectories[name]; excluded {
					continue
				}
			}
			path := name
			if directory.relative != "" {
				path = directory.relative + "/" + name
			}
			entries = append(entries, mentionEntry{path: path, name: name, dir: entry.IsDir()})
			if entry.IsDir() {
				directories = append(directories, pendingDirectory{
					relative: path,
					osPath:   filepath.Join(directory.osPath, name),
				})
			}
		}
	}
	return entries
}

type mentionEntry struct {
	path, name string
	dir        bool
}

type scoredMention struct {
	entry mentionEntry
	score int
}

// rankMentionEntries is search.ts:312-354: score by name exact/prefix/substring,
// then path substring, then a subsequence; directories win ties, shorter paths
// before longer ones for a non-empty query, then the path text.
func rankMentionEntries(entries []mentionEntry, query string) []mentionEntry {
	scored := make([]scoredMention, 0, len(entries))
	for _, entry := range entries {
		score, ok := mentionScore(entry, query)
		if !ok {
			continue
		}
		scored = append(scored, scoredMention{entry: entry, score: score})
	}
	sort.SliceStable(scored, func(i, j int) bool {
		left, right := scored[i], scored[j]
		if left.score != right.score {
			return left.score > right.score
		}
		if left.entry.dir != right.entry.dir {
			return left.entry.dir
		}
		if query != "" && len(left.entry.path) != len(right.entry.path) {
			return len(left.entry.path) < len(right.entry.path)
		}
		return left.entry.path < right.entry.path
	})
	if len(scored) > composerMenuMaxResults {
		scored = scored[:composerMenuMaxResults]
	}
	out := make([]mentionEntry, 0, len(scored))
	for _, item := range scored {
		out = append(out, item.entry)
	}
	return out
}

func mentionScore(entry mentionEntry, query string) (int, bool) {
	if query == "" {
		return 0, true
	}
	path := strings.ToLower(entry.path)
	name := strings.ToLower(entry.name)
	needle := strings.ToLower(query)
	bonus := 0
	if entry.dir {
		bonus = 25
	}
	switch {
	case name == needle:
		return 1000 + bonus, true
	case strings.HasPrefix(name, needle):
		return 900 + bonus, true
	case strings.Contains(name, needle):
		return 700 + bonus, true
	case strings.Contains(path, needle):
		return 500 + bonus, true
	}
	if score, ok := mentionSubsequenceScore(path, needle); ok {
		return 300 + score + bonus, true
	}
	return 0, false
}

func mentionSubsequenceScore(target, query string) (int, bool) {
	runes := []rune(target)
	cursor, gap := 0, 0
	for _, want := range query {
		found := -1
		for i := cursor; i < len(runes); i++ {
			if runes[i] == want {
				found = i
				break
			}
		}
		if found < 0 {
			return 0, false
		}
		gap += found - cursor
		cursor = found + 1
	}
	return max(0, 100-gap), true
}

// Client search rule (packages/client/AGENTS.md#search-and-filter, implemented
// by util/text-search/src/index.ts:282-300): names, titles, and labels match as
// substrings or word-start fuzzy subsequences; paths and opaque ids only as
// substrings; case and width are ignored; every whitespace-separated term must
// match some key. Prefix beats substring beats fuzzy beats a path/id substring,
// and equal scores keep the list's own order. (The official filter also folds
// diacritics; this native one folds case and width only.)
type triggerSearchKeys struct {
	// fuzzy comments on util/text-search's SearchKeys.
	fuzzy     []string
	substring []string
}

const (
	searchPrefixScore    = 4_000_000
	searchSubstringScore = 3_000_000
	searchFuzzyScore     = 2_000_000
	searchTextScore      = 1_000_000
)

// foldSearchRune maps one rune to its case- and width-insensitive form. It is
// one-to-one, so a folded string keeps the original rune indexes for word-start
// tests.
func foldSearchRune(r rune) rune {
	switch {
	case r >= 0xFF01 && r <= 0xFF5E: // fullwidth ASCII variants
		return unicode.ToLower(r - 0xFEE0)
	case r == 0x3000: // ideographic space
		return ' '
	}
	switch r {
	case 'ø', 'Ø':
		return 'o'
	case 'ł', 'Ł':
		return 'l'
	case 'đ', 'Đ', 'ð', 'Ð':
		return 'd'
	case 'ı':
		return 'i'
	case 'ħ', 'Ħ':
		return 'h'
	case 'ŧ', 'Ŧ':
		return 't'
	}
	return unicode.ToLower(r)
}

func foldSearchText(text string) string {
	runes := []rune(text)
	for i, r := range runes {
		runes[i] = foldSearchRune(r)
	}
	return string(runes)
}

func isSearchWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

func isUnspacedRune(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// searchWordStarts returns the rune indexes that begin a word: the first rune,
// a rune after a non-word rune, a camel-case hump, or one of the unspaced
// scripts' characters (text-search/src/index.ts:52-79).
func searchWordStarts(runes []rune) []int {
	starts := make([]int, 0, len(runes))
	for i, r := range runes {
		if i == 0 {
			starts = append(starts, i)
			continue
		}
		previous := runes[i-1]
		if !isSearchWordRune(previous) || isUnspacedRune(r) || unicode.IsUpper(r) && unicode.IsLower(previous) {
			starts = append(starts, i)
		}
	}
	return starts
}

// searchSubsequenceScore matches every term rune in order from a word start;
// the score grows as the gaps shrink (the fuzzysort ordering the official
// search keeps inside its fuzzy tier).
func searchSubsequenceScore(text string, term []rune) (int, bool) {
	if len(term) == 0 {
		return 0, false
	}
	runes := []rune(text)
	folded := make([]rune, len(runes))
	for i, r := range runes {
		folded[i] = foldSearchRune(r)
	}
	best := -1
	for _, start := range searchWordStarts(runes) {
		if start >= len(folded) || folded[start] != term[0] {
			continue
		}
		cursor, gap, matched := start+1, 0, true
		for _, want := range term[1:] {
			found := -1
			for i := cursor; i < len(folded); i++ {
				if folded[i] == want {
					found = i
					break
				}
			}
			if found < 0 {
				matched = false
				break
			}
			gap += found - cursor
			cursor = found + 1
		}
		if matched && (best < 0 || gap < best) {
			best = gap
		}
	}
	if best < 0 {
		return 0, false
	}
	return max(1, 1000-best), true
}

// searchTermScore scores one query term against one row's keys, best tier wins.
func searchTermScore(keys triggerSearchKeys, term string) (int, bool) {
	folded := []rune(foldSearchText(term))
	if len(folded) == 0 {
		return 0, true
	}
	needle := string(folded)
	best, found := 0, false
	take := func(score int) {
		if !found || score > best {
			best, found = score, true
		}
	}
	for _, text := range keys.fuzzy {
		foldedText := foldSearchText(text)
		switch index := strings.Index(foldedText, needle); {
		case index == 0:
			take(searchPrefixScore)
		case index > 0:
			take(searchSubstringScore)
		default:
			if score, ok := searchSubsequenceScore(text, folded); ok {
				take(searchFuzzyScore + score)
			}
		}
	}
	for _, text := range keys.substring {
		if strings.Contains(foldSearchText(text), needle) {
			take(searchTextScore)
		}
	}
	return best, found
}

// searchScore is the total score across every term; all of them must match.
func searchScore(keys triggerSearchKeys, query string) (int, bool) {
	terms := strings.Fields(query)
	if len(terms) == 0 {
		return 0, true
	}
	total := 0
	for _, term := range terms {
		score, ok := searchTermScore(keys, term)
		if !ok {
			return 0, false
		}
		total += score
	}
	return total, true
}

// hostCommandFace is the client-owned face of one built-in Host command
// (ui-commands/src/client/presentation.ts:24-48 and locale/zh.json). `model`
// is ordered in the Commands section but owns no face: it keeps the Host
// description and shows no glyph.
type hostCommandFace struct {
	label, description     string
	labelEn, descriptionEn string
	icon                   string
}

var hostCommandFaces = map[string]hostCommandFace{
	"file":       {"文件", "", "File", "", "paperclip-outline-regular"},
	"goal":       {"目标", "设置或查看长期任务目标", "Goal", "Set or view the goal for a long-running task", "goal-outline-regular"},
	"plan":       {"计划", "进入或退出计划模式", "Plan", "Enter or leave plan mode", "plan-outline-regular"},
	"feedback":   {"反馈", "发送关于当前会话的反馈", "Feedback", "Record feedback about this session", "paper-plane-outline-regular"},
	"compact":    {"压缩", "压缩以上对话内容", "Compact", "Compact older conversation history", "compact-outline-regular"},
	"permission": {"权限", "切换权限预设（沙箱模式与审批策略）", "Permission", "Switch the permission preset (sandbox mode + approval policy)", "permission-full-access-regular"},
	"export":     {"下载日志", "将当前会话内容导出为 ZIP", "Export", "Download this Session log as a ZIP archive", "download-outline-regular"},
}

// hostMenuAddOrder and hostMenuCommandsOrder are presentation.ts:18-22's
// SECTION_ROWS: usage order inside each section. Catalog rows outside both
// lists close the Commands section in catalog order.
var (
	hostMenuAddOrder      = []string{"file", "goal", "plan", "feedback"}
	hostMenuCommandsOrder = []string{"compact", "permission", "model", "export"}
)

// Host command identities and localized claim tokens, exactly
// packages/interaction/commands/src/builtin.ts:4-20.
var (
	builtinCommandDefinitionIDs = map[string]string{
		"goal":       "@deepseek-ai/dsh-command-goal",
		"plan":       "@deepseek-ai/dsh-plan-mode",
		"feedback":   "@deepseek-ai/dsh-command-feedback",
		"compact":    "@deepseek-ai/dsh-command-compact",
		"permission": "@deepseek-ai/dsh-permission-presets",
		"export":     "@deepseek-ai/dsh-session-log-export",
	}
	builtinCommandTokens = map[string]string{
		"goal": "目标", "plan": "计划", "feedback": "反馈",
		"compact": "压缩", "permission": "权限", "export": "导出",
	}
	// builtinArgued names the built-ins that declare an `input` hint, so a
	// typed or picked token claims arguments instead of executing bare.
	builtinArgued = map[string]bool{
		"goal": true, "plan": true, "feedback": true, "permission": true,
	}
)

// builtinCommandCapability identifies a first-party definition after scoped
// shadowing, as builtin.ts:27-30 does.
func builtinCommandCapability(descriptor dsh.CommandDescriptor) string {
	for capability, definitionID := range builtinCommandDefinitionIDs {
		if descriptor.DefinitionID == definitionID {
			return capability
		}
	}
	return ""
}

// hostCommandClaimToken is resolution.ts:12-15's menu-pick spelling: the
// localized token for a known first-party definition, the registered name
// otherwise.
func hostCommandClaimToken(descriptor dsh.CommandDescriptor, english bool) string {
	capability := builtinCommandCapability(descriptor)
	if capability == "" || english {
		return descriptor.Name
	}
	if token := builtinCommandTokens[capability]; token != "" {
		return token
	}
	return descriptor.Name
}

// hostCommandCatalogOrder puts the catalog in presentation.ts section order and
// appends every unlisted row in catalog order (the catalog itself is name
// sorted, commands.ts:314-320).
func hostCommandCatalogOrder(commands []dsh.CommandDescriptor) []dsh.CommandDescriptor {
	byName := make(map[string]dsh.CommandDescriptor, len(commands))
	for _, command := range commands {
		if command.Name != "" {
			byName[command.Name] = command
		}
	}
	ordered := make([]dsh.CommandDescriptor, 0, len(commands))
	taken := make(map[string]struct{}, len(commands))
	appendName := func(name string) {
		command, ok := byName[name]
		if !ok {
			return
		}
		if _, done := taken[name]; done {
			return
		}
		taken[name] = struct{}{}
		ordered = append(ordered, command)
	}
	for _, name := range hostMenuAddOrder {
		appendName(name)
	}
	for _, name := range hostMenuCommandsOrder {
		appendName(name)
	}
	for _, command := range commands {
		appendName(command.Name)
	}
	return ordered
}

// hostCommandSection is the section a catalog row belongs to: the Add block's
// names, else Commands (presentation.ts:74-86).
func hostCommandSection(name string) triggerSection {
	for _, add := range hostMenuAddOrder {
		if add == name {
			return sectionAdd
		}
	}
	return sectionCommands
}

// hostSlashCandidates composes the `/` source's Host rows. An empty query lists
// the Add and Commands sections in usage order; a typed query ranks every
// visible row by name and localized label through the client search rule and
// drops the headings, as ui-commands does (service.ts:226-252). A failed
// catalog read becomes an explicit status row rather than an empty menu.
func hostSlashCandidates(commands []dsh.CommandDescriptor, query string, leading bool, english bool, loadErr string) []triggerItem {
	items := make([]triggerItem, 0, len(commands)+1)
	for _, descriptor := range hostCommandCatalogOrder(commands) {
		if !leading && descriptor.Input != nil {
			continue
		}
		face, hasFace := hostCommandFaces[descriptor.Name]
		label, description, icon := descriptor.Name, descriptor.Description, ""
		if hasFace {
			label, description, icon = face.label, face.description, face.icon
			if english {
				label, description = face.labelEn, face.descriptionEn
			}
		}
		item := triggerItem{
			name: label, description: description, icon: icon,
			section: hostCommandSection(descriptor.Name),
			command: descriptor.Name,
			argued:  descriptor.Input != nil,
		}
		if label != descriptor.Name {
			item.alias = descriptor.Name
		}
		if item.argued {
			item.claim = "/" + hostCommandClaimToken(descriptor, english) + " "
		}
		items = append(items, item)
	}
	if query != "" {
		ranked := make([]triggerItem, 0, len(items))
		scores := make([]int, 0, len(items))
		for _, item := range items {
			score, ok := searchScore(triggerSearchKeys{fuzzy: []string{item.command, item.name}}, query)
			if !ok {
				continue
			}
			ranked = append(ranked, item)
			scores = append(scores, score)
		}
		stableSortByScore(ranked, scores)
		items = ranked
		for i := range items {
			items[i].section = sectionNone
		}
	}
	if loadErr != "" {
		title, detail := "Host 命令读取失败", loadErr
		if english {
			title = "Host commands unavailable"
		}
		items = append([]triggerItem{{
			name: title, description: detail, disabled: true, status: statusHostCommandsFailed,
			detail: loadErr, section: sectionCommands,
		}}, items...)
	}
	if len(items) > composerMenuMaxResults {
		items = items[:composerMenuMaxResults]
	}
	return items
}

// stableSortByScore orders rows by descending score, keeping the list's own
// order on ties (text-search/src/index.ts:298).
func stableSortByScore(items []triggerItem, scores []int) {
	indexes := make([]int, len(items))
	for i := range indexes {
		indexes[i] = i
	}
	sort.SliceStable(indexes, func(a, b int) bool { return scores[indexes[a]] > scores[indexes[b]] })
	ordered := make([]triggerItem, len(items))
	for target, source := range indexes {
		ordered[target] = items[source]
	}
	copy(items, ordered)
}

// sessionCandidates lists the live `@` Session source for the current project,
// split into the official Subagents and Sessions sections.
func (a *desktop) sessionCandidates(query string) []triggerItem {
	rows := sessionCandidateItems(a.sessions, a.sessionID, a.project.Path, query, time.Now(), menuLanguage(a))
	return groupSubagentCandidates(rows, a.subagentChildren())
}

// groupSubagentCandidates lifts the rows that cite a direct child of the
// Session on screen into the Subagents section and keeps every other row in
// Sessions, as the official source does by mapping its candidate rows to
// `child ? t('section.subagents') : t('section.sessions')` and returning child
// rows before the rest (ui-reference/src/client/index.ts:125-145). Both
// partitions keep the source's own rank, and the source's limit already
// applied before the split, so this pass never grows the list
// (session-reference/src/index.ts:226-237 caps first, then returns by rank).
//
// A child row the session list left untitled is labelled by its parent
// catalog entry, which is the official `displayTitle ?? label` fallback
// (ui-reference/src/client/index.ts:130-132). With no children known, the rows
// keep the plain Sessions section: the menu then draws no Subagents heading
// (MenuView.tsx:158-160).
func groupSubagentCandidates(rows []triggerItem, children map[string]string) []triggerItem {
	if len(children) == 0 {
		return rows
	}
	childRows := make([]triggerItem, 0, len(children))
	otherRows := make([]triggerItem, 0, len(rows))
	for _, row := range rows {
		label, child := children[row.sessionID]
		if !child {
			otherRows = append(otherRows, row)
			continue
		}
		row.section = sectionSubagents
		if label != "" && row.name == row.sessionID {
			row.name = label
			row.mention = "@" + label + " "
		}
		childRows = append(childRows, row)
	}
	if len(childRows) == 0 {
		return rows
	}
	return append(childRows, otherRows...)
}

// sessionCandidateItems lists the `@` Session source: every listed Session but
// the current one, labelled by its title (or its opaque id when untitled), dated
// by its last update, and matched by the client search rule over title and
// display title fuzzily and id/working directory as substrings
// (ui-reference/src/client/index.ts:100-145; session-reference/src/index.ts:
// 95-104,195-246). Rows start in the Sessions section; groupSubagentCandidates
// moves the current Session's direct children out of it. The inserted text is
// plain `@title `; the official canonical `@[title](dsh-session:…)` mention and
// its chip need the rich-text reference layer this composer does not have.
func sessionCandidateItems(sessions []dsh.Session, currentID, projectPath, query string, now time.Time, english bool) []triggerItem {
	type scored struct {
		item  triggerItem
		score int
	}
	ranked := make([]scored, 0, len(sessions))
	for _, session := range sessions {
		if session.ID == "" || session.ID == currentID {
			continue
		}
		title := strings.Join(strings.Fields(session.Title), " ")
		label := title
		fuzzy := []string{}
		if title != "" {
			fuzzy = append(fuzzy, title)
		}
		if label == "" {
			label = session.ID
		}
		score, ok := searchScore(triggerSearchKeys{
			fuzzy:     fuzzy,
			substring: []string{session.ID, session.CWD},
		}, query)
		if !ok {
			continue
		}
		description := sessionAgeText(session.UpdatedAt, now, english)
		if session.CWD != "" && projectPath != "" && filepath.Clean(session.CWD) != filepath.Clean(projectPath) {
			location := session.CWD
			if description != "" {
				location += " · " + description
			}
			description = location
		}
		ranked = append(ranked, scored{
			item: triggerItem{
				name: label, description: description, icon: "queue-outline-regular",
				section: sectionSessions, mention: "@" + label + " ", sessionID: session.ID,
			},
			score: score,
		})
	}
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })
	if len(ranked) > composerMenuMaxResults {
		ranked = ranked[:composerMenuMaxResults]
	}
	items := make([]triggerItem, 0, len(ranked))
	for _, entry := range ranked {
		items = append(items, entry.item)
	}
	return items
}

// sessionAgeText is ui-primitives/src/relative-time.ts:25-36 with the
// ui-reference time.* words (ui-reference/src/client/locales.ts:28-32,61-63).
func sessionAgeText(updatedAt int64, now time.Time, english bool) string {
	if updatedAt <= 0 {
		return ""
	}
	const (
		minute = int64(60_000)
		hour   = int64(3_600_000)
		day    = int64(86_400_000)
	)
	diff := now.UnixMilli() - updatedAt
	if diff < 0 {
		diff = 0
	}
	type bucket struct {
		unit  string
		count int64
	}
	var value bucket
	switch {
	case diff < minute:
		value = bucket{"now", 0}
	case diff < hour:
		value = bucket{"minutes", diff / minute}
	case diff < day:
		value = bucket{"hours", diff / hour}
	case diff < 30*day:
		value = bucket{"days", diff / day}
	case diff < 365*day:
		value = bucket{"months", diff / (30 * day)}
	default:
		value = bucket{"years", diff / (365 * day)}
	}
	words := map[string][2]string{
		"now":     {"刚刚", "now"},
		"minutes": {"{n}分钟", "{n}min"},
		"hours":   {"{n}小时", "{n}h"},
		"days":    {"{n}天", "{n}d"},
		"months":  {"{n}个月", "{n}mo"},
		"years":   {"{n}年", "{n}y"},
	}
	word := words[value.unit][0]
	if english {
		word = words[value.unit][1]
	}
	if value.unit == "now" {
		return word
	}
	return strings.ReplaceAll(word, "{n}", strconv.FormatInt(value.count, 10))
}

// menuLanguage reports the active language used to build menu rows. The
// composer's render locale comes from the same setting (view.go: `Root().Lang`).
func menuLanguage(a *desktop) bool {
	return officialLanguageID(a.settings.locale) == "en"
}

// hostCommandRefresh bounds how long a ready catalog answers before a
// background reload; the official directory is invalidated by `commands/change`
// instead, which this native host does not forward to the conversation.
const hostCommandRefresh = 15 * time.Second

// hostCommandCache is the per-session `commands/list` snapshot. It never runs
// for a session without a live client: an empty menu (with a status row after a
// failed read) is better than stale commands the Host can no longer execute.
type hostCommandCache struct {
	sync.Mutex
	sessionID string
	source    *dsh.Client
	commands  []dsh.CommandDescriptor
	loaded    bool
	loading   bool
	err       string
	fetchedAt time.Time
}

var hostCommandsCache hostCommandCache

// hostCommandSnapshot returns the session's Host command catalog, starting a
// background read when none is warm or the snapshot is stale. A read failure is
// returned as text and the status row names it; an in-flight first read returns
// neither rows nor an error.
func (a *desktop) hostCommandSnapshot() ([]dsh.CommandDescriptor, string) {
	sessionID, client := a.sessionID, a.client
	cache := &hostCommandsCache
	cache.Lock()
	if cache.sessionID != sessionID || cache.source != client {
		cache.sessionID, cache.source = sessionID, client
		cache.commands, cache.loaded, cache.loading, cache.err, cache.fetchedAt = nil, false, false, "", time.Time{}
	}
	if sessionID == "" {
		cache.Unlock()
		return nil, ""
	}
	if client == nil {
		// No live connection can refresh the catalog; the last snapshot (if
		// any) stays readable and a pick reports the missing connection.
		commands, errText := cache.commands, cache.err
		cache.Unlock()
		return commands, errText
	}
	stale := cache.loaded && time.Since(cache.fetchedAt) > hostCommandRefresh
	retry := cache.err == "" || time.Since(cache.fetchedAt) > hostCommandRefresh
	if !cache.loading && (stale || (!cache.loaded && retry)) {
		cache.loading = true
		a.fetchHostCommands(sessionID, client, menuLanguage(a))
	}
	commands, errText := cache.commands, cache.err
	cache.Unlock()
	if !cache.loaded {
		return nil, errText
	}
	return commands, errText
}

// fetchHostCommands reads `commands/list` off the UI thread. A winning read
// publishes all at once, as the official directory's epoch guard does
// (ui-commands/src/client/directory.ts:107-125).
func (a *desktop) fetchHostCommands(sessionID string, client *dsh.Client, english bool) {
	win := a.window
	go func() {
		ctx, cancel := context.WithTimeout(a.appContext(), 20*time.Second)
		defer cancel()
		commands, err := client.ListCommands(ctx, sessionID)
		message := ""
		if err != nil {
			message = hostCommandFailure(err, "list", english)
		}
		cache := &hostCommandsCache
		cache.Lock()
		if cache.sessionID == sessionID && cache.source == client {
			cache.loading, cache.fetchedAt = false, time.Now()
			if err != nil {
				cache.commands, cache.loaded, cache.err = nil, false, message
			} else {
				cache.commands, cache.loaded, cache.err = commands, true, ""
			}
		}
		cache.Unlock()
		if win != nil {
			win.Update(func() {})
		}
	}()
}

// hostCommandFailure names a read/execute failure explicitly; a native adapter
// that does not allow the operation must say so instead of rendering nothing.
func hostCommandFailure(err error, operation string, english bool) string {
	var requestError *dsh.RequestError
	if errors.As(err, &requestError) && requestError.Code == "native/method-not-allowed" {
		if english {
			return "The native host adapter does not expose commands/" + operation
		}
		return "原生 Host 适配器未开放 commands/" + operation
	}
	if english {
		return "commands/" + operation + " failed: " + err.Error()
	}
	return "commands/" + operation + " 调用失败：" + err.Error()
}

// resolveHostCommandToken resolves a typed token to a catalog descriptor: an
// exact name first, then the official localized claim token of a first-party
// command (commands/src/builtin.ts:32-49). Definition ids let the localized
// spelling resolve without a warm catalog.
func resolveHostCommandToken(commands []dsh.CommandDescriptor, token string) (dsh.CommandDescriptor, bool) {
	for _, command := range commands {
		if command.Name == token {
			return command, true
		}
	}
	capability := ""
	for name, localized := range builtinCommandTokens {
		if token == localized || token == name {
			capability = name
			break
		}
	}
	if capability == "" {
		return dsh.CommandDescriptor{}, false
	}
	definitionID := builtinCommandDefinitionIDs[capability]
	for _, command := range commands {
		if command.DefinitionID == definitionID {
			return command, true
		}
	}
	return dsh.CommandDescriptor{Name: capability, Input: hostCommandInput(capability)}, true
}

// hostCommandInput is the known argued shape for a first-party command whose
// catalog row is not warm yet.
func hostCommandInput(capability string) *dsh.CommandInput {
	if builtinArgued[capability] {
		return &dsh.CommandInput{Hint: ""}
	}
	return nil
}

// hostCommandLine parses a draft as a complete slash-command line: a leading
// `/token` plus optional arguments. Official enter adjudication resolves the
// token through the localized claim spellings, executes argued commands
// tolerantly, and leaves a line with arguments on a bare command to the normal
// send path (ui-commands/src/client/service.ts:321-368).
func hostCommandLine(draft string, commands []dsh.CommandDescriptor) (line, name string, ok bool) {
	trimmed := strings.TrimSpace(draft)
	if !strings.HasPrefix(trimmed, "/") {
		return "", "", false
	}
	rest := trimmed[1:]
	token, args := rest, ""
	if boundary := strings.IndexAny(rest, " \t\n"); boundary >= 0 {
		token, args = rest[:boundary], rest[boundary:]
	}
	if token == "" {
		return "", "", false
	}
	descriptor, found := resolveHostCommandToken(commands, token)
	if !found {
		return "", "", false
	}
	if descriptor.Input == nil && args != "" {
		return "", "", false
	}
	return "/" + descriptor.Name + args, descriptor.Name, true
}

// runHostCommand executes one bare Host command picked from the menu.
func (a *desktop) runHostCommand(name string) {
	a.executeHostCommandLine("/"+name, name, nil)
}

// submitHostCommandLine is the composer's Enter adjudication for a Host
// command line. It reports whether it consumed the gesture; a line that is not
// a Host command stays with the normal send path.
func (a *desktop) submitHostCommandLine(input ui.Element, menu *composerTriggerMenu) bool {
	if !strings.HasPrefix(strings.TrimSpace(a.draft), "/") {
		return false
	}
	// A failed catalog read still lets the first-party claim spellings resolve;
	// anything else stays a normal draft rather than a guessed command.
	if a.submitNativeCommandLine() {
		return true
	}
	commands, _ := a.hostCommandSnapshot()
	line, name, ok := hostCommandLine(a.draft, commands)
	if !ok {
		return false
	}
	a.executeHostCommandLine(line, name, menu)
	return true
}

// hostCommandClient is the two-operation Host command face the composer uses;
// *dsh.Client implements it, and the narrow interface keeps the call path
// testable without a live runtime.
type hostCommandClient interface {
	ListCommands(ctx context.Context, sessionID string) ([]dsh.CommandDescriptor, error)
	ExecuteCommand(ctx context.Context, sessionID, line string) (*dsh.CommandExecution, error)
}

// runHostCommandRequest sends one complete command line to the Host.
func runHostCommandRequest(ctx context.Context, client hostCommandClient, sessionID, line string) (*dsh.CommandExecution, error) {
	if client == nil {
		return nil, errors.New("dsh: no Host command client")
	}
	return client.ExecuteCommand(ctx, sessionID, line)
}

// executeHostCommandLine runs one line through `commands/execute` and reports
// the admitted outcome. A successful submission clears the draft (through the
// menu's next-frame flag, because the input element belongs to the UI frame);
// an admission or handler failure keeps the draft for correction and states the
// reason in the notice banner.
func (a *desktop) executeHostCommandLine(line, name string, menu *composerTriggerMenu) {
	sessionID, client := a.sessionID, a.client
	english := menuLanguage(a)
	if sessionID == "" || client == nil {
		if english {
			a.notice = "DSH is not connected; cannot run " + line
		} else {
			a.notice = "未连接 DSH，无法执行 " + line
		}
		return
	}
	a.notice = ""
	if menu != nil {
		if menu.commandPending {
			return
		}
		menu.commandPending = true
	}
	win := a.window
	go func() {
		ctx, cancel := context.WithTimeout(a.appContext(), 30*time.Second)
		defer cancel()
		execution, err := runHostCommandRequest(ctx, client, sessionID, line)
		notice, clear := hostCommandOutcome(execution, err, name, english)
		if win == nil {
			if menu != nil {
				menu.commandPending = false
			}
			return
		}
		win.Update(func() {
			if menu != nil {
				menu.commandPending = false
			}
			if a.sessionID != sessionID {
				return
			}
			a.notice = notice
			if clear && menu != nil && strings.TrimSpace(a.draft) == strings.TrimSpace(line) {
				menu.pendingClear = true
			}
		})
	}()
}

// hostCommandOutcome maps one commands/execute settlement to the composer
// notice and whether the submitted draft may be cleared. Official admission:
// an unresolved line reports an error outcome, an admitted command reports
// success even when its handler failed (the failure is a durable flow node);
// this shell has no flow-node renderer, so the handler's text is surfaced and
// the draft is kept for retry.
func hostCommandOutcome(execution *dsh.CommandExecution, err error, name string, english bool) (notice string, clear bool) {
	if err != nil {
		return hostCommandFailure(err, "execute", english), false
	}
	if execution == nil {
		if english {
			return "Unknown command: /" + name, false
		}
		return "未知命令：/" + name, false
	}
	if execution.Result.Kind == "error" {
		if execution.Result.Text != "" {
			return execution.Result.Text, false
		}
		if english {
			return "/" + name + " failed", false
		}
		return "/" + name + " 执行失败", false
	}
	if execution.Result.Text != "" {
		return execution.Result.Text, true
	}
	if english {
		return "Ran /" + name, true
	}
	return "已执行 /" + name, true
}

// slashCandidates filters the native shortcut commands the same way the
// Plugins page's command palette does (MatchCommands), so `/` and that palette
// share one command catalog.
func slashCandidates(commands []slots.Command, query string) []triggerItem {
	matched := mygoui.MatchCommands(commands, query)
	if len(matched) > composerMenuMaxResults {
		matched = matched[:composerMenuMaxResults]
	}
	items := make([]triggerItem, 0, len(matched))
	for _, command := range matched {
		items = append(items, triggerItem{name: command.Label, description: command.Shortcut, run: command.Run})
	}
	return items
}

// composerMenuSectionTitle is one section's heading copy. The official `@`
// source publishes per-row sections from its own dictionary
// (ui-reference/src/client/locales.ts:18-20) and `/` uses the command
// dictionary (ui-commands/src/client/locales.ts:12-13). Both are 11px/16px rows
// in MenuView.module.css:74-87.
func composerMenuSectionTitle(c *ui.Context, section triggerSection) string {
	english := officialLanguageID(c.Locale()) == "en"
	switch section {
	case sectionFiles:
		if english {
			return "Files"
		}
		return "文件"
	case sectionSubagents:
		if english {
			return "Subagents"
		}
		return "子智能体"
	case sectionSessions:
		if english {
			return "Sessions"
		}
		return "对话"
	case sectionAdd:
		if english {
			return "Add"
		}
		return "添加"
	case sectionCommands:
		if english {
			return "Commands"
		}
		return "指令"
	case sectionShortcuts:
		// Native shortcut actions are this app's own commands, not Host slash
		// commands, so they get their own honest heading after the official two.
		if english {
			return "Shortcuts"
		}
		return "快捷命令"
	}
	return ""
}

// composerMenuDisplayRow is one built List row: a section heading or one
// candidate.
type composerMenuDisplayRow struct {
	header bool
	// first marks the menu's first heading; later headings carry the official
	// 3px top margin (MenuView.module.css:84-86).
	first   bool
	section triggerSection
	item    int
}

// composerMenuDisplayRows expands candidates into heading rows, drawing a
// heading wherever a row's section changes (MenuView.tsx:158-160). Heading-less
// rows (a typed query) render no heading.
func composerMenuDisplayRows(items []triggerItem) []composerMenuDisplayRow {
	rows := make([]composerMenuDisplayRow, 0, len(items)+4)
	previous, headings := sectionNone, 0
	for index, item := range items {
		if item.section != sectionNone && item.section != previous {
			rows = append(rows, composerMenuDisplayRow{
				header: true, first: headings == 0, section: item.section,
			})
			headings++
		}
		previous = item.section
		rows = append(rows, composerMenuDisplayRow{item: index})
	}
	return rows
}

// composerMenuVisibleMetrics reports the item rows' height and the headings'
// height for the first maxItems candidates. The panel keeps the official
// eight-row budget; headings sit on top of it.
func composerMenuVisibleMetrics(items []triggerItem, maxItems int) (listHeight, headingsHeight float32) {
	previous, headings := sectionNone, 0
	for index, item := range items {
		if index >= maxItems {
			break
		}
		if item.section != sectionNone && item.section != previous {
			height := composerMenuSectionHeight
			if headings > 0 {
				height += composerMenuSectionGap
			}
			headingsHeight += height
			headings++
		}
		previous = item.section
		listHeight += composerMenuRowHeight
	}
	return listHeight, headingsHeight
}

// composerMenuBackground lifts the menu off the composer card: the official
// --dsw-specific-menu is a slightly raised surface over the input fill. Mixing
// the theme's text into its surface keeps that step in light and dark themes
// instead of hard-coding one palette.
func composerMenuBackground(c *ui.Context) ui.Color {
	return c.Theme().Surface.Mix(c.Theme().Text, 0.04)
}

// composerTriggerMenuView draws the menu card above the composer card, as
// MenuView.module.css:1-29 positions its overlay anchor: bottom 100% + 4px,
// z-index 100, 16px radius, 4px padding, and the prominent elevation. It is an
// Overlay panel attached to the input so the pointer reaches it outside the
// card's box and it flips inside the window (AttachTo).
func (a *desktop) composerTriggerMenuView(c *ui.Context, input, card ui.Element, menu *composerTriggerMenu) {
	if !menu.open || len(menu.items) == 0 {
		return
	}
	cardBounds := card.Bounds()
	width := cardBounds.W
	if width <= 0 {
		width = a.conversationWidth(c) + 32
	}
	rows := composerMenuDisplayRows(menu.items)
	listHeight, headingsHeight := composerMenuVisibleMetrics(menu.items, composerMenuMaxRows)
	// MenuView.tsx:27-35 caps the list at 400px and clamps it to the room above
	// the composer, keeping the conversation header's 84px clear.
	available := cardBounds.Y - 4 - 84
	if cardBounds.Y <= 0 {
		if _, viewportHeight := c.Size(); viewportHeight > 0 {
			available = viewportHeight - 260
		}
	}
	available -= headingsHeight + 2*composerMenuPadding
	if available < composerMenuRowHeight {
		available = composerMenuRowHeight
	}
	listHeight = min(listHeight, min(composerMenuMaxHeight-headingsHeight-2*composerMenuPadding, available))
	panelHeight := listHeight + headingsHeight + 2*composerMenuPadding
	ui.Overlay(c, func() {
		panel := ui.Column(c).Width(width).Height(panelHeight).Padding(composerMenuPadding).
			Radius(composerMenuRadius).Background(composerMenuBackground(c)).
			Border(0.5, c.Theme().Border).
			Shadow(0, 12, 32, 0, ui.RGBA(0, 0, 0, .35)).Clip().
			AttachTo(input, ui.AnchorTopLeft, ui.AnchorBottomLeft).Margin(0, 0, 12, 0)
		panel.Children(func() {
			ui.List(c, &menu.list, len(rows), func(i int) {
				display := rows[i]
				if display.header {
					height := composerMenuSectionHeight
					top := float32(5)
					if !display.first {
						height += composerMenuSectionGap
						top += composerMenuSectionGap
					}
					ui.Row(c).Height(height).FillWidth().Shrink(0).
						Padding(top, 8, 2, 8).AlignItems(ui.Center).Children(func() {
						appText(c, composerMenuSectionTitle(c, display.section)).FontSize(11).FontWeight(500).
							FixedLineHeight(16).TextColor(labelCaption).SingleLine()
					})
					return
				}
				item := menu.items[display.item]
				if item.disabled {
					// A status row says why a source is absent; it never runs,
					// never takes the highlight, and reads as supporting text.
					ui.Row(c).FillWidth().Height(composerMenuRowHeight).Padding(6, 8).Gap(6).
						AlignItems(ui.Center).Label(item.name).Children(func() {
						if item.icon != "" {
							glyph(c, item.icon, 14).TextColor(labelCaption)
						}
						appText(c, item.name).FontSize(13).FixedLineHeight(20).SingleLine().
							MaxWidthPercent(40).Shrink(0).TextColor(c.Theme().Text)
						if item.description != "" {
							appText(c, item.description).FontSize(12).FixedLineHeight(18).SingleLine().
								Grow(1).MinWidth(0).TextAlign(ui.End).TextColor(labelCaption)
						}
					})
					return
				}
				// KeepFocus is the combobox pattern: pressing an option must not
				// move the keyboard focus out of the textarea (KeepFocus doc;
				// MenuView.tsx:160-177's mousedown does the same on the web).
				row := ui.ButtonBase(c).Row().Justify(ui.Start).FillWidth().Height(composerMenuRowHeight).Padding(6, 8).
					Gap(6).Radius(12).AlignItems(ui.Center).KeepFocus().
					Cursor(ui.CursorPointer).Label(item.name)
				hovered := row.Hovered()
				if hovered && menu.highlight != display.item {
					menu.highlight = display.item
				}
				if display.item == menu.highlight {
					row.Background(c.Theme().SurfaceHover)
				}
				row.Children(func() {
					if item.icon != "" {
						glyph(c, item.icon, 14).TextColor(labelCaption)
					}
					appText(c, item.name).FontSize(13).FixedLineHeight(20).SingleLine().
						MaxWidthPercent(40).Shrink(0).TextColor(c.Theme().Text)
					// A localized title keeps the command name beside it, 12/18
					// tertiary and capped at 20% (MenuView.module.css:111-122).
					if item.alias != "" {
						appText(c, item.alias).FontSize(12).FixedLineHeight(18).SingleLine().
							MaxWidthPercent(20).Shrink(0).TextColor(labelCaption)
					}
					if item.description != "" {
						appText(c, item.description).FontSize(12).FixedLineHeight(18).SingleLine().
							Grow(1).MinWidth(0).TextAlign(ui.End).TextColor(labelCaption)
					}
				})
				if row.Clicked() {
					menu.highlight, menu.pick, menu.drill = display.item, display.item, false
					c.Invalidate()
				}
			}).Height(listHeight + headingsHeight).FillWidth()
		})
	})
}
