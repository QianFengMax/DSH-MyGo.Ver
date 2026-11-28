package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// toolCardJSON encodes a fixture the way the bridge records it.
func toolCardJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode fixture: %v", err)
	}
	return encoded
}

// toolCardTextContent is one recorded text content block.
func toolCardTextContent(t *testing.T, text string) json.RawMessage {
	t.Helper()
	return toolCardJSON(t, []map[string]any{{"type": "text", "text": text}})
}

// readCardFixture is a settled `read` call whose window is 10 lines of a
// 180-line file, the shape read.ts:174-193 records.
func readCardFixture(t *testing.T) *toolRecord {
	t.Helper()
	lines := make([]map[string]any, 0, 10)
	for number := 41; number <= 50; number++ {
		lines = append(lines, map[string]any{"number": number, "text": fmt.Sprintf("line %d", number)})
	}
	meta := toolCardJSON(t, map[string]any{
		"path": `C:\proj\src\a.ts`, "offset": 41, "lines": lines, "totalLines": 180, "lang": "ts",
	})
	return &toolRecord{
		CallID: "c1", Name: "read", Status: "done",
		Args:   json.RawMessage(`{"file_path":"src/a.ts"}`),
		Meta:   meta,
		Result: toolCardTextContent(t, "<path>C:\\proj\\src\\a.ts</path>\n<type>file</type>\n<content>\n41: line 41\n</content>"),
	}
}

// grepCardFixture is a settled `grep` call with matches grouped by file
// (grep.ts:323-324, presentation.ts:130-141).
func grepCardFixture(t *testing.T) *toolRecord {
	t.Helper()
	meta := toolCardJSON(t, map[string]any{
		"shape": "matches", "truncated": true, "total": 9,
		"files": []map[string]any{
			{"path": "a.ts", "matches": []map[string]any{
				{"lineNumber": 12, "line": "const a = 1"},
				{"lineNumber": 40, "line": "return a"},
			}},
			{"path": "b.ts", "matches": []map[string]any{
				{"lineNumber": 7, "line": "const b = 2"},
			}},
		},
	})
	return &toolRecord{
		CallID: "c2", Name: "grep", Status: "done",
		Args:   json.RawMessage(`{"pattern":"const"}`),
		Meta:   meta,
		Result: toolCardTextContent(t, `Full grep results stored at C:\tmp\grep.txt`),
	}
}

// globCardFixture is a settled `glob` call with a flat path list
// (glob.ts:351, presentation.ts:157-162).
func globCardFixture(t *testing.T, count int) *toolRecord {
	t.Helper()
	paths := make([]string, 0, count)
	for i := 1; i <= count; i++ {
		paths = append(paths, fmt.Sprintf("p%d", i))
	}
	meta := toolCardJSON(t, map[string]any{
		"shape": "paths", "paths": paths, "truncated": false, "total": len(paths),
	})
	return &toolRecord{
		CallID: "c3", Name: "glob", Status: "done",
		Args:   json.RawMessage(`{"pattern":"**/*.ts"}`),
		Meta:   meta,
		Result: toolCardTextContent(t, "paths"),
	}
}

// webSearchCardFixture is a settled `web_search` call with an answer, a capped
// source list and the provider's snippet/date fields (search.ts:184-190).
func webSearchCardFixture(t *testing.T) *toolRecord {
	t.Helper()
	meta := toolCardJSON(t, map[string]any{
		"truncated": true,
		"sources": []map[string]any{
			{"url": "https://example.com/a", "title": "Example result", "snippet": "A snippet here", "publishedAt": "2026-07-01"},
			{"url": "https://other.example.org/b"},
		},
		"answer": "A short answer",
	})
	return &toolRecord{
		CallID: "c4", Name: "web_search", Status: "done",
		Args:   json.RawMessage(`{"queries":["q"]}`),
		Meta:   meta,
		Result: toolCardTextContent(t, "sources"),
	}
}

// cardView renders one expanded tool row on its own.
func cardView(t *testing.T, a *desktop, tool *toolRecord, attachments []attachmentRecord) *ui.Tester {
	t.Helper()
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		a.toolDetailsView(c, tool, attachments, false)
	}, 900, 700)
	view.Frame()
	return view
}

// toolCardPixelsMatch reports whether a painted pixel carries the wanted color
// with no antialiasing fringe.
func toolCardPixelsMatch(pixel color.RGBA, want ui.Color) bool {
	distance := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	return distance(pixel.R, want.R) <= 2 && distance(pixel.G, want.G) <= 2 &&
		distance(pixel.B, want.B) <= 2 && pixel.A == 255
}

// TestTerminalToolCardRunStateDot draws the shell card and checks the run-state
// dot's semantic color: success on a settled call, danger on a failure and the
// tertiary grey while running (official_stream_tools.go's terminalToolBody).
func TestTerminalToolCardRunStateDot(t *testing.T) {
	cases := []struct {
		name   string
		status string
		want   ui.Color
	}{
		{"done", "done", workbenchTheme.Success},
		{"error", "error", workbenchTheme.Danger},
		{"running", "running", labelCaption},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tool := &toolRecord{
				CallID: "c-dot", Name: "pwsh", Status: tc.status,
				Args: json.RawMessage(`{"command":"echo hi"}`), Detail: "hi",
			}
			view := cardView(t, &desktop{}, tool, nil)
			if _, ok := view.Find("echo hi"); !ok {
				t.Fatalf("terminal banner has no command: %v", view.Texts())
			}
			// The dot sits in the banner's 10px leading gutter: card margin 4,
			// banner padding 14, dot 10 wide, centered in the 22px line.
			image := view.Image()
			found := false
			for y := 16; y < 32 && !found; y++ {
				for x := 16; x < 32; x++ {
					if toolCardPixelsMatch(image.RGBAAt(x, y), tc.want) {
						found = true
						break
					}
				}
			}
			if !found {
				t.Fatalf("%s run-state dot is not painted %v", tc.status, tc.want)
			}
		})
	}
}

// TestReadToolCardMatchesOfficialReadBlock draws the read card and checks
// ReadBlock.tsx:128-150: the code toolbar's language, path label and
// "showing N of M lines" note; the gutter-numbered head/tail window; its fold
// control; the 24x24 copy action; and the raw-window clipboard text.
func TestReadToolCardMatchesOfficialReadBlock(t *testing.T) {
	a := &desktop{}
	a.project.Path = `C:\proj`
	tool := readCardFixture(t)
	view := cardView(t, a, tool, nil)

	for _, want := range []string{"ts", "src\\a.ts", "显示 10 / 180 行", "line 41", "line 44", "line 47", "line 50"} {
		if !view.HasText(want) {
			t.Fatalf("read card is missing %q: %v", want, view.Texts())
		}
	}
	// maxLines is CHAT_READ_MAX_LINES=8: head ceil(8/2)=4, tail 4, two hidden.
	for _, hidden := range []string{"line 45", "line 46"} {
		if view.HasText(hidden) {
			t.Fatalf("capped read card already shows %q: %v", hidden, view.Texts())
		}
	}
	fold, ok := view.Find("… 其余 2 行")
	if !ok {
		t.Fatalf("read card has no fold control: %v", view.Texts())
	}
	if fold.H != 19 {
		t.Fatalf("read fold row height = %v; want the 1lh 19px", fold.H)
	}
	line, ok := view.Find("line 41")
	if !ok || line.H != 19 {
		t.Fatalf("read line box = %+v; want a 19px row", line)
	}
	if line.X != fold.X {
		t.Fatalf("fold text x = %v; want the content x %v", fold.X, line.X)
	}
	copyButton, ok := view.Find("复制")
	if !ok || copyButton.W != 24 || copyButton.H != 24 {
		t.Fatalf("read copy action = %+v; want the official 24x24", copyButton)
	}

	if err := view.Click("… 其余 2 行"); err != nil {
		t.Fatalf("expand the read window: %v", err)
	}
	view.Frame()
	for _, want := range []string{"line 45", "line 46", "收起"} {
		if !view.HasText(want) {
			t.Fatalf("expanded read card is missing %q: %v", want, view.Texts())
		}
	}
	if _, stillCollapsed := view.Find("… 其余 2 行"); stillCollapsed {
		t.Fatalf("expanded read card still shows the expand label: %v", view.Texts())
	}

	view.SetClipboard("")
	if err := view.Click("复制"); err != nil {
		t.Fatalf("copy the read window: %v", err)
	}
	view.Frame()
	want := "line 41\nline 42\nline 43\nline 44\nline 45\nline 46\nline 47\nline 48\nline 49\nline 50"
	if got := view.Clipboard(); got != want {
		t.Fatalf("read clipboard = %q; want the raw window %q", got, want)
	}
	if !view.HasText("复制成功") {
		t.Fatalf("read copy action does not show the copied label: %v", view.Texts())
	}
}

// A long source line changes layout without changing its contents, line numbering,
// fold state or clipboard. Wrapping belongs to each card, not the whole transcript.
func TestReadCardWrapLongLines(t *testing.T) {
	for _, locale := range []string{"zh", "en"} {
		t.Run(locale, func(t *testing.T) {
			a := &desktop{}
			long := "    " + strings.Repeat("long_identifier_", 24) + "末尾"
			lines := []readCardLine{{Number: 41, Text: long}}
			for number := 42; number <= 50; number++ {
				lines = append(lines, readCardLine{Number: number, Text: fmt.Sprintf("line %d", number)})
			}
			view := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(workbenchTheme)
				ui.Column(c).FillWidth().Children(func() {
					a.readCardBody(c, readCardModel{Path: "long.txt", Lines: lines, TotalLines: 180})
				})
			}, 360, 1100)
			view.SetLocale(locale)
			view.Frame()
			wrap, unwrap, expand, collapse, copyLabel := "自动换行", "取消换行", "… 其余 2 行", "收起", "复制"
			if locale == "en" {
				wrap, unwrap, expand, collapse, copyLabel = "Wrap lines", "Turn off line wrap", "… 2 more lines", "Collapse", "Copy"
			}
			initial, ok := view.Find(long)
			if !ok || initial.H != toolCardCodeLine(a.chatFonts().codeSize) {
				t.Fatalf("source should initially occupy one row: %+v", initial)
			}
			if err := view.Click(wrap); err != nil {
				t.Fatalf("enable wrapping: %v", err)
			}
			view.Frame()
			wrapped, ok := view.Find(long)
			if !ok || wrapped.H <= initial.H || wrapped.X+wrapped.W > 360+0.5 {
				t.Fatalf("wrapped source must fit the card and use multiple rows: %+v (was %+v)", wrapped, initial)
			}
			gutter, _ := view.Find("41")
			next, _ := view.Find("line 42")
			if gutter.Y != wrapped.Y || next.Y < wrapped.Y+wrapped.H {
				t.Fatalf("gutter must stay on the first visual row and next source line below it: %+v %+v %+v", gutter, wrapped, next)
			}
			if err := view.Click(expand); err != nil {
				t.Fatal(err)
			}
			if !view.HasText("line 45") || !view.HasText(collapse) {
				t.Fatal("wrapping broke the fold control")
			}
			view.SetClipboard("")
			if err := view.Click(copyLabel); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			var raw []string
			for _, entry := range lines {
				raw = append(raw, entry.Text)
			}
			if got := view.Clipboard(); got != strings.Join(raw, "\n") {
				t.Fatalf("copy changed the original line contents: %q", got)
			}
			if err := view.Click(wrap); err != nil {
				t.Fatalf("disable wrapping (stable control name, tooltip %s): %v", unwrap, err)
			}
			view.Frame()
			restored, _ := view.Find(long)
			if restored.H != initial.H || !view.HasText("line 45") {
				t.Fatalf("unwrapping must restore source columns and keep fold state: %+v", restored)
			}
		})
	}
}

// TestSearchToolCardMatchesOfficialSearchBlock draws the grouped grep card and
// checks SearchBlock.tsx:243-281: the count summary, the file groups with their
// counts, the line-numbered matches, the copy control and the 13px header line.
func TestSearchToolCardMatchesOfficialSearchBlock(t *testing.T) {
	a := &desktop{}
	view := cardView(t, a, grepCardFixture(t), nil)
	for _, want := range []string{
		"显示 3 / 共 9 处匹配 · 2 个文件", "a.ts", "2", "12: const a = 1", "40: return a", "b.ts", "1", "7: const b = 2",
		`Full grep results stored at C:\tmp\grep.txt`,
	} {
		if !view.HasText(want) {
			t.Fatalf("search card is missing %q: %v", want, view.Texts())
		}
	}
	header, ok := view.Find("显示 3 / 共 9 处匹配 · 2 个文件")
	if !ok || header.H != 20 {
		t.Fatalf("search summary box = %+v; want the 13px/20px header line", header)
	}
	fileHeader, ok := view.Find("a.ts")
	if !ok || fileHeader.H != 22 {
		t.Fatalf("search file header box = %+v; want the 22px row", fileHeader)
	}
	copyButton, ok := view.Find("复制")
	if !ok || copyButton.H != 20 {
		t.Fatalf("search copy control = %+v; want the 13px/20px text control", copyButton)
	}

	view.SetClipboard("")
	if err := view.Click("复制"); err != nil {
		t.Fatalf("copy the search result: %v", err)
	}
	view.Frame()
	want := "a.ts\n12: const a = 1\n40: return a\n\nb.ts\n7: const b = 2"
	if got := view.Clipboard(); got != want {
		t.Fatalf("search clipboard = %q; want the whole structured result %q", got, want)
	}

	// A file header is the collapse control for its group (SearchBlock.tsx:230-241).
	if err := view.Click("a.ts"); err != nil {
		t.Fatalf("collapse the a.ts group: %v", err)
	}
	view.Frame()
	if view.HasText("12: const a = 1") {
		t.Fatalf("collapsed group still shows its matches: %v", view.Texts())
	}
	if !view.HasText("7: const b = 2") {
		t.Fatalf("collapsing one group dropped another's matches: %v", view.Texts())
	}
}

// TestSearchToolCardCapsAndRestoresTailFileHeader checks SearchBlock.tsx:200-218:
// a 22-row two-file result caps at 8 rows and restores the second file's header
// above its tail matches, keeping the hidden count exact.
func TestSearchToolCardCapsAndRestoresTailFileHeader(t *testing.T) {
	a := &desktop{}
	meta := toolCardJSON(t, map[string]any{
		"shape": "matches", "truncated": false, "total": 20,
		"files": []map[string]any{
			{"path": "a.ts", "matches": func() []map[string]any {
				matches := make([]map[string]any, 0, 10)
				for i := 1; i <= 10; i++ {
					matches = append(matches, map[string]any{"lineNumber": i, "line": fmt.Sprintf("hit %d", i)})
				}
				return matches
			}()},
			{"path": "b.ts", "matches": func() []map[string]any {
				matches := make([]map[string]any, 0, 10)
				for i := 11; i <= 20; i++ {
					matches = append(matches, map[string]any{"lineNumber": i, "line": fmt.Sprintf("hit %d", i)})
				}
				return matches
			}()},
		},
	})
	tool := &toolRecord{
		CallID: "c5", Name: "grep", Status: "done",
		Args: json.RawMessage(`{"pattern":"hit"}`), Meta: meta,
		Result: toolCardTextContent(t, "matches"),
	}
	view := cardView(t, a, tool, nil)
	for _, want := range []string{"a.ts", "b.ts", "1: hit 1", "2: hit 2", "3: hit 3", "18: hit 18", "19: hit 19", "20: hit 20", "… 其余 14 行"} {
		if !view.HasText(want) {
			t.Fatalf("capped search card is missing %q: %v", want, view.Texts())
		}
	}
	for _, hidden := range []string{"4: hit 4", "11: hit 11"} {
		if view.HasText(hidden) {
			t.Fatalf("capped search card already shows %q: %v", hidden, view.Texts())
		}
	}
	if err := view.Click("… 其余 14 行"); err != nil {
		t.Fatalf("expand the search result: %v", err)
	}
	view.Frame()
	if !view.HasText("4: hit 4") || !view.HasText("11: hit 11") || !view.HasText("收起") {
		t.Fatalf("expanded search card is incomplete: %v", view.Texts())
	}
}

// TestSearchToolCardPathsShape checks SearchBlock.tsx:98-116, :253-254: a glob
// result renders the flat path list with its path-count summary, and an empty
// result renders the placeholder with no copy control.
func TestSearchToolCardPathsShape(t *testing.T) {
	a := &desktop{}
	view := cardView(t, a, globCardFixture(t, 10), nil)
	for _, want := range []string{"10 个路径", "p1", "p4", "p7", "p10", "… 其余 2 行"} {
		if !view.HasText(want) {
			t.Fatalf("path list is missing %q: %v", want, view.Texts())
		}
	}
	for _, hidden := range []string{"p5", "p6"} {
		if view.HasText(hidden) {
			t.Fatalf("capped path list already shows %q: %v", hidden, view.Texts())
		}
	}
	if err := view.Click("… 其余 2 行"); err != nil {
		t.Fatalf("expand the path list: %v", err)
	}
	view.Frame()
	if !view.HasText("p5") || !view.HasText("p6") || !view.HasText("收起") {
		t.Fatalf("expanded path list is incomplete: %v", view.Texts())
	}

	empty := globCardFixture(t, 0)
	emptyView := cardView(t, a, empty, nil)
	if !emptyView.HasText("无结果") {
		t.Fatalf("empty search result has no placeholder: %v", emptyView.Texts())
	}
	if emptyView.HasText("复制") {
		t.Fatalf("empty search result offers a copy control: %v", emptyView.Texts())
	}
	if !emptyView.HasText("0 个路径") {
		t.Fatalf("empty search summary is missing: %v", emptyView.Texts())
	}
}

// TestWebToolCardMatchesOfficialWebBlock draws both web shapes and checks
// WebBlock.tsx:150-196: the answer over numbered citations, the snippet and
// published line, the truncated note, the http(s) link's target, and the fetch
// card's status row.
func TestWebToolCardMatchesOfficialWebBlock(t *testing.T) {
	a := &desktop{}
	opened := externalOpenSpy(t, nil)
	view := cardView(t, a, webSearchCardFixture(t), nil)
	for _, want := range []string{
		"A short answer", "1.", "Example result", "A snippet here", "2026-07-01",
		"2.", "other.example.org", "来源列表已截断",
	} {
		if !view.HasText(want) {
			t.Fatalf("web search card is missing %q: %v", want, view.Texts())
		}
	}
	sourceLink, ok := view.Find("Example result")
	if !ok || sourceLink.H != 20 {
		t.Fatalf("source link box = %+v; want the 14px/20px link", sourceLink)
	}
	if err := view.Click("Example result"); err != nil {
		t.Fatalf("open the source link: %v", err)
	}
	if got := *opened; len(got) != 1 || got[0] != "https://example.com/a" {
		t.Fatalf("source link opened %v; want the source URL", got)
	}

	fetchMeta := toolCardJSON(t, map[string]any{"url": "https://example.com/page", "statusCode": 200, "truncated": true})
	fetch := &toolRecord{
		CallID: "c6", Name: "web_fetch", Status: "done",
		Args:   json.RawMessage(`{"url":"https://example.com/page"}`),
		Meta:   fetchMeta,
		Result: toolCardTextContent(t, "page content"),
	}
	fetchView := cardView(t, a, fetch, nil)
	for _, want := range []string{"https://example.com/page", "HTTP 200", "内容已截断"} {
		if !fetchView.HasText(want) {
			t.Fatalf("web fetch card is missing %q: %v", want, fetchView.Texts())
		}
	}
	status, ok := fetchView.Find("HTTP 200")
	if !ok || status.H != 20 {
		t.Fatalf("fetch status box = %+v; want the 13px/20px status line", status)
	}
	if err := fetchView.Click("https://example.com/page"); err != nil {
		t.Fatalf("open the fetched URL: %v", err)
	}
	if got := *opened; len(got) != 2 || got[0] != "https://example.com/a" || got[1] != "https://example.com/page" {
		t.Fatalf("web card URLs opened %v; want both exact destinations", got)
	}

	emptyMeta := toolCardJSON(t, map[string]any{"truncated": false, "sources": []map[string]any{}})
	empty := &toolRecord{
		CallID: "c7", Name: "web_search", Status: "done",
		Args: json.RawMessage(`{"queries":["q"]}`), Meta: emptyMeta,
		Result: toolCardTextContent(t, "no sources"),
	}
	if emptyView := cardView(t, a, empty, nil); !emptyView.HasText("未找到结果") {
		t.Fatalf("empty web search has no placeholder: %v", emptyView.Texts())
	}
}

// TestReadImageCardShowsPathAndSize draws the read_image image card
// (image-card-model.ts:195-224, ToolRow.tsx:361-391): the returned image, the
// recorded path and its file size copy.
func TestReadImageCardShowsPathAndSize(t *testing.T) {
	a := &desktop{}
	content := []map[string]any{
		{"type": "text", "text": "<path>C:\\proj\\shot.png</path>\n<type>image</type>\n<content>\nimage/png image, 640x480 px, 2048 bytes\n</content>"},
		{"type": "image", "attachment": map[string]any{
			"attachmentId": "a1", "mediaType": "image/png", "bytes": 2048, "width": 640, "height": 480, "name": "shot.png",
		}},
	}
	meta := toolCardJSON(t, map[string]any{"path": `C:\proj\shot.png`})
	tool := &toolRecord{
		CallID: "c8", Name: "read_image", Status: "done",
		Args: json.RawMessage(`{"file_path":"shot.png"}`), Meta: meta,
		Result: toolCardJSON(t, content),
	}
	attachments := []attachmentRecord{{
		ID: "a1", Name: "shot.png", MediaType: "image/png", Path: `C:\proj\missing.png`, Width: 640, Height: 480, Bytes: 2048,
	}}
	view := cardView(t, a, tool, attachments)
	for _, want := range []string{`C:\proj\shot.png`, "640x480px，2048 字节"} {
		if !view.HasText(want) {
			t.Fatalf("image card is missing %q: %v", want, view.Texts())
		}
	}
}

// TestToolCardsFallBackToGenericOnMalformedData checks the decline points the
// official models enforce: an errored or malformed call keeps the recorded
// arguments/output form rather than drawing a card from partial data.
func TestToolCardsFallBackToGenericOnMalformedData(t *testing.T) {
	a := &desktop{}
	errorRead := readCardFixture(t)
	errorRead.Status = "error"
	errorRead.Detail = "permission denied"
	view := cardView(t, a, errorRead, nil)
	if !view.HasText("参数") || !view.HasText("输出") {
		t.Fatalf("errored read did not fall back to the generic body: %v", view.Texts())
	}
	if view.HasText("line 41") {
		t.Fatalf("errored read drew a read card: %v", view.Texts())
	}

	badInclude := grepCardFixture(t)
	badInclude.Args = json.RawMessage(`{"pattern":"x","include":"*.ts,*.jsx"}`)
	includeView := cardView(t, a, badInclude, nil)
	if !includeView.HasText("参数") {
		t.Fatalf("invalid include did not fall back to the generic body: %v", includeView.Texts())
	}

	badSearch := webSearchCardFixture(t)
	badMeta := toolCardJSON(t, map[string]any{"truncated": false, "sources": []map[string]any{{"title": "no url"}}})
	badSearch.Meta = badMeta
	searchView := cardView(t, a, badSearch, nil)
	if !searchView.HasText("参数") {
		t.Fatalf("source without a URL did not fall back to the generic body: %v", searchView.Texts())
	}

	image := &toolRecord{
		CallID: "c9", Name: "read_image", Status: "done",
		Args:   json.RawMessage(`{"file_path":"shot.png"}`),
		Meta:   toolCardJSON(t, map[string]any{"path": `C:\proj\shot.png`}),
		Result: toolCardJSON(t, []map[string]any{{"type": "text", "text": "plain"}}),
	}
	imageView := cardView(t, a, image, []attachmentRecord{{ID: "a1", MediaType: "image/png", Width: 1, Height: 1, Bytes: 1}})
	if !imageView.HasText("参数") {
		t.Fatalf("read_image without its image envelope did not fall back: %v", imageView.Texts())
	}
}

// TestToolCardsEnglishCopy renders the three cards in English and checks the
// official English dictionary reaches every visible string
// (ui-conversation/src/client/locales.ts:774-789, locale/src/locales/en.ts:8-33).
func TestToolCardsEnglishCopy(t *testing.T) {
	a := &desktop{}
	read := readCardFixture(t)
	read.Meta = toolCardJSON(t, map[string]any{
		"path": `C:\proj\a.ts`, "offset": 1, "totalLines": 9,
		"lines": []map[string]any{{"number": 1, "text": "hello"}},
	})
	readView := cardView(t, a, read, nil)
	readView.SetLocale("en")
	readView.Frame()
	for _, want := range []string{"Code block", "Showing 1 of 9 lines", "Copy", "hello"} {
		if !readView.HasText(want) {
			t.Fatalf("English read card is missing %q: %v", want, readView.Texts())
		}
	}

	glob := globCardFixture(t, 10)
	glob.Meta = toolCardJSON(t, map[string]any{"shape": "paths", "paths": []string{"p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9", "p10"}, "truncated": true, "total": 50})
	globView := cardView(t, a, glob, nil)
	globView.SetLocale("en")
	globView.Frame()
	for _, want := range []string{"Showing 10 of 50 paths", "Copy", "… 2 more lines"} {
		if !globView.HasText(want) {
			t.Fatalf("English search card is missing %q: %v", want, globView.Texts())
		}
	}
	if err := globView.Click("… 2 more lines"); err != nil {
		t.Fatalf("expand the English path list: %v", err)
	}
	globView.Frame()
	if !globView.HasText("Collapse") {
		t.Fatalf("English search card has no collapse copy: %v", globView.Texts())
	}

	webView := cardView(t, a, webSearchCardFixture(t), nil)
	webView.SetLocale("en")
	webView.Frame()
	for _, want := range []string{"A short answer", "Example result", "Source list truncated"} {
		if !webView.HasText(want) {
			t.Fatalf("English web card is missing %q: %v", want, webView.Texts())
		}
	}

	fetchMeta := toolCardJSON(t, map[string]any{"url": "https://example.com/page", "statusCode": 404, "truncated": true})
	fetch := &toolRecord{
		CallID: "c10", Name: "web_fetch", Status: "done",
		Args: json.RawMessage(`{"url":"https://example.com/page"}`), Meta: fetchMeta,
		Result: toolCardTextContent(t, "missing"),
	}
	fetchView := cardView(t, a, fetch, nil)
	fetchView.SetLocale("en")
	fetchView.Frame()
	for _, want := range []string{"HTTP 404", "Content truncated", "https://example.com/page"} {
		if !fetchView.HasText(want) {
			t.Fatalf("English fetch card is missing %q: %v", want, fetchView.Texts())
		}
	}
}
