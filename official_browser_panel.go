package main

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Each occurrence owns an untrusted native WebView, its address draft and
// navigation provider, matching BrowserController/BrowserFrame's lifetime.
type browserPage interface {
	LoadURL(string) error
	GoBack()
	GoForward()
	Reload()
	CanGoBack() bool
	CanGoForward() bool
	URL() string
}

// browserPanelState is one browser tab occurrence's live navigation. The
// restore fields are the official per-tab checkpoint (BrowserPersistence.ts:13-45,
// BrowserController.ts:155-157): the last observed address and title, kept for
// the layout persistence that may restore this tab later. Restoring never
// starts a page by itself (BrowserBody.tsx:118-125: the saved address is offered
// behind an explicit action).
type browserPanelState struct {
	address string
	target  string
	title   string
	notice  browserNotice
	loading bool
	closed  bool
	// restoreURL and restoreTitle are the saved checkpoint. A layout restore
	// writes them before the first frame; the body offers the official
	// 上次打开 card instead of loading the address.
	restoreURL     string
	restoreTitle   string
	view           *mygo.WebView
	page           browserPage
	session        *mygo.Session
	owner          *rightbarPanelState
	currentHost    *desktop
	storageReady   bool
	storageWaiting bool
	storageTarget  string
	off            []func()
	// persist writes this tab's checkpoint into the layout snapshot when the
	// address or title moves; the owning panel is captured at construction.
	persist func()
}

// setHost changes only the native carrier. The occurrence keeps the Session
// owner it first acquired, including while the main window selects another one.
// Body builds and successful native moves call this on the UI thread.
func (s *browserPanelState) setHost(host *desktop) {
	if s.closed || host == nil {
		return
	}
	s.currentHost = host
	if s.owner == nil {
		s.owner = host.rightbarPanel()
	}
	if s.persist == nil {
		root, owner := host.rightbarWindowRoot(), s.owner
		s.persist = func() { root.persistRightbarPanel(owner) }
	}
}

// popupOwner resolves the original panel against the current carrier. Popups
// become docked tabs, so their pages belong to the main native window even
// when the originating page is floating. The facade fixes the original owner
// without changing the main window's selected project or Session.
func (s *browserPanelState) popupOwner() (*desktop, *rightbarPanelState) {
	if s.closed || s.currentHost == nil || s.owner == nil {
		return nil, nil
	}
	root, owner := s.currentHost.rightbarWindowRoot(), s.owner
	if root.project.Path == owner.project && root.sessionID == owner.session {
		return root, owner
	}
	w := &rightbarNativeWindow{app: root, owner: owner}
	host := root.newRightbarWindowHost(w)
	host.window = root.window
	return host, owner
}

func (s *browserPanelState) openPopup(raw string) *rightbarTabRecord {
	host, owner := s.popupOwner()
	if host == nil || owner == nil {
		return nil
	}
	if _, failure := browserPanelAddress(raw); failure != "" {
		s.failAddress(failure)
		return nil
	}
	tab := host.openRightbarRecord("browser", "", false)
	if tab != nil {
		tab.browser.navigate(host, raw)
	}
	return tab
}

// browserAddressFailure is why an address was refused before navigation, the
// official BrowserAddressFailure (url.ts:9-13). The copy is looked up at render
// time so a language change carries the notice with it.
type browserAddressFailure string

const (
	browserFailureEmpty       browserAddressFailure = "empty"
	browserFailureInvalid     browserAddressFailure = "invalid"
	browserFailureProtocol    browserAddressFailure = "protocol"
	browserFailureCredentials browserAddressFailure = "credentials"
)

// browserNotice is what the tab's notice line says: an address refusal or a
// load failure in the official copy (locales.ts error.* and load.failed*).
// message carries a carrier-level problem the official surface never reaches.
type browserNotice struct {
	address         browserAddressFailure
	load            bool
	loadCode        int
	loadDescription string
	message         string
}

// line resolves the notice for the current locale, or "" for no notice.
func (n browserNotice) line(c *ui.Context) string {
	switch {
	case n.message != "":
		return n.message
	case n.address != "":
		switch n.address {
		case browserFailureEmpty:
			return officialText(c, "请输入地址。")
		case browserFailureCredentials:
			return officialText(c, "地址不能包含用户名或密码。")
		case browserFailureProtocol:
			return officialText(c, "只支持 HTTP 和 HTTPS 地址；本地文件请使用文档预览。")
		default:
			return officialText(c, "这个地址无效或过长。")
		}
	case n.load:
		if n.loadDescription != "" {
			detail := strings.ReplaceAll(officialText(c, "页面加载失败 ({code}): {description}"), "{code}", strconv.Itoa(n.loadCode))
			return strings.ReplaceAll(detail, "{description}", n.loadDescription)
		}
		return officialText(c, "页面加载失败；请刷新重试或在系统浏览器中打开。")
	}
	return ""
}

func (s *browserPanelState) failAddress(reason browserAddressFailure) {
	s.notice = browserNotice{address: reason}
}

func (s *browserPanelState) failLoad(code int, description string) {
	s.notice = browserNotice{load: true, loadCode: code, loadDescription: description}
}

func (s *browserPanelState) clearNotice() { s.notice = browserNotice{} }

func (s *browserPanelState) checkpointChanged() {
	if s.persist != nil && !s.closed {
		s.persist()
	}
}

func (s *browserPanelState) dispose() {
	s.closed = true
	for _, off := range s.off {
		off()
	}
	s.off = nil
	if s.view != nil {
		s.view.Destroy()
	}
	s.view, s.page, s.session, s.persist = nil, nil, nil, nil
	s.currentHost = nil
}

// browserPanelBody is the tab body: the toolbar, the notice line, then the page,
// the saved-address card, or the start copy.
func browserPanelBody(a *desktop, c *ui.Context) {
	tab := a.rightbarCurrentTab()
	if tab == nil {
		return
	}
	state := &tab.browser
	state.setHost(a)
	// A restored checkpoint names the chip and fills the address bar, as
	// BrowserBody's draft and BrowserTitle read the saved target before a page
	// is requested (BrowserBody.tsx:58-60, BrowserTitle.tsx:15-16). The strip
	// draws before the body, so this also repairs its first-frame fallback.
	if state.page == nil && state.restoreURL != "" {
		if state.title == "" {
			state.title = state.restoreTitle
			if state.title == "" {
				state.title = browserHostName(state.restoreURL)
			}
		}
		if state.address == "" {
			state.address = state.restoreURL
		}
	}
	ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
		browserPanelToolbar(a, c, state)
		if line := state.notice.line(c); line != "" {
			appText(c, line).FillWidth().Shrink(0).Padding(6, 12).FontSize(11).FixedLineHeight(16).
				TextColor(c.Theme().Danger).Background(c.Theme().Danger.Alpha(.08)).Wrap()
		}
		switch {
		case state.view != nil && !state.view.IsDestroyed():
			ui.WebView(c, state.view).FillWidth().Grow(1).MinHeight(0)
		case state.restoreURL != "":
			browserPanelRestore(a, c, state)
		default:
			ui.Column(c).Grow(1).MinHeight(0).FillWidth().Center().Padding(24).Gap(10).Children(func() {
				glyph(c, "globe-outline-regular", 24).TextColor(c.Theme().TextMuted)
				appText(c, officialText(c, "输入 HTTP(S) 地址开始浏览")).FontSize(13).FixedLineHeight(20).TextColor(c.Theme().TextMuted)
			})
		}
	})
}

// browserPanelRestore is the official restore card: the saved title, its URL,
// and the action that loads it (BrowserBody.tsx:118-125, restore.previous and
// restore.action). No page is started until the user asks.
func browserPanelRestore(a *desktop, c *ui.Context, state *browserPanelState) {
	ui.Column(c).Grow(1).MinHeight(0).FillWidth().Center().Padding(24).Gap(10).Children(func() {
		appText(c, officialText(c, "上次打开")).FontSize(12).FixedLineHeight(16).TextColor(c.Theme().TextMuted)
		title := state.restoreTitle
		if title == "" {
			title = state.restoreURL
		}
		appText(c, title).FontSize(13).FixedLineHeight(20).TextColor(c.Theme().Text).Wrap().MaxWidth(360).TextAlign(ui.Center)
		appText(c, state.restoreURL).FontSize(12).FixedLineHeight(17).TextColor(c.Theme().TextMuted).
			Wrap().MaxWidth(360).TextAlign(ui.Center)
		button := ui.Button(c, officialText(c, "恢复页面")).Height(28).Padding(0, 12).
			Background(c.Theme().Accent).TextColor(c.Theme().AccentText)
		if button.Clicked() {
			state.navigate(a, state.restoreURL)
			c.Invalidate()
		}
	})
}

func browserPanelToolbar(a *desktop, c *ui.Context, state *browserPanelState) {
	externalURL := state.target
	if externalURL == "" {
		externalURL = state.restoreURL
	}
	reloadable := state.target != "" || state.restoreURL != ""
	ui.Row(c).Height(38).FillWidth().Shrink(0).Padding(5, 6).Gap(4).AlignItems(ui.Center).
		BorderWidth(0, 0, .5, 0).BorderColor(c.Theme().Border).Children(func() {
		tools := []struct {
			icon, label string
			enabled     bool
			run         func()
		}{
			{"chevron-left-outline-regular", "后退", state.page != nil && state.page.CanGoBack(), func() { state.page.GoBack() }},
			{"chevron-right-outline-regular", "前进", state.page != nil && state.page.CanGoForward(), func() { state.page.GoForward() }},
			{"refresh-outline-regular", "刷新", reloadable, func() {
				if state.page != nil {
					state.loading, state.notice = true, browserNotice{}
					state.page.Reload()
					return
				}
				state.navigate(a, state.restoreURL)
			}},
		}
		for _, tool := range tools {
			button := ui.ButtonBase(c.Key(tool.label)).Size(28, 28).Center().Radius(sessionPanelRowRadius).
				Label(officialText(c, tool.label)).Tooltip(officialText(c, tool.label)).Disabled(!tool.enabled).TextColor(c.Theme().TextMuted)
			if button.Hovered() && tool.enabled {
				button = button.Background(c.Theme().SurfaceHover).TextColor(c.Theme().Text)
			}
			button.Children(func() { glyph(c, tool.icon, 16) })
			if button.Clicked() {
				tool.run()
				c.Invalidate()
			}
		}
		input := ui.TextInput(c, &state.address).Label(officialText(c, "输入 HTTP(S) 地址")).
			Placeholder(officialText(c, "输入 HTTP(S) 地址")).Grow(1).MinWidth(0).Height(28)
		goButton := ui.ButtonBase(c).Size(28, 28).Center().Radius(sessionPanelRowRadius).
			Label(officialText(c, "前往")).Tooltip(officialText(c, "前往")).TextColor(c.Theme().TextMuted)
		// The official go control is the link glyph (BrowserBody.tsx:97).
		goButton.Children(func() { glyph(c, "link-outline-regular", 16) })
		if input.Submitted() || goButton.Clicked() {
			state.navigate(a, state.address)
			c.Invalidate()
		}
		external := ui.ButtonBase(c).Size(28, 28).Center().Radius(sessionPanelRowRadius).
			Label(officialText(c, "在系统浏览器中打开")).Tooltip(officialText(c, "在系统浏览器中打开")).
			Disabled(externalURL == "").TextColor(c.Theme().TextMuted)
		external.Children(func() { glyph(c, "right-up-outline-regular", 14) })
		if external.Clicked() {
			if err := openExternalURL(externalURL); err != nil {
				state.notice = browserNotice{message: err.Error()}
			} else {
				state.clearNotice()
			}
			c.Invalidate()
		}
	})
}

func (s *browserPanelState) navigate(a *desktop, raw string) {
	s.setHost(a)
	if s.closed || s.currentHost == nil {
		return
	}
	a = s.currentHost
	target, problem := browserPanelAddress(raw)
	if problem != "" {
		s.failAddress(problem)
		return
	}
	if s.page == nil && !s.storageReady && a.window != nil {
		// Reacquire on explicit retry so a failed keeper can be replaced.
		// The fixed owner determines the partition even if main selection moved.
		scopeHost, _ := s.popupOwner()
		s.session = scopeHost.browserSession()
		s.storageTarget = target
		s.target, s.address, s.loading = target, target, true
		s.clearNotice()
		s.observeAddress(target)
		s.checkpointChanged()
		if s.storageWaiting {
			return
		}
		s.storageWaiting = true
		off := a.whenBrowserSessionReady(s.session, func(err error) {
			if s.closed {
				return
			}
			s.storageWaiting = false
			if err != nil {
				s.loading = false
				s.failLoad(0, "")
			} else {
				s.storageReady = true
				s.navigate(s.currentHost, s.storageTarget)
			}
			if host := s.currentHost; host != nil {
				host.invalidateRightbarNativeWindows()
			}
		})
		s.off = append(s.off, off)
		return
	}
	created := s.page == nil
	if created {
		if a.window == nil {
			// The native carrier is missing (unit tests and previews only).
			s.notice = browserNotice{message: "浏览器尚未连接，请重试。"}
			return
		}
		if s.session == nil {
			s.session = a.browserSession()
		}
		view, err := a.window.NewWebView(mygo.WebViewOptions{URL: target, Page: mygo.PageOptions{Untrusted: true, Session: s.session}})
		if err != nil {
			s.failLoad(0, "")
			return
		}
		s.view, s.page = view, view.Page()
		page := view.Page()
		changed := func() {
			if !s.closed && s.currentHost != nil {
				s.currentHost.updateRightbarUI(func() {})
			}
		}
		addOff := func(off func()) { s.off = append(s.off, off) }
		addOff(page.OnWillNavigate(func(event *mygo.NavigateEvent) {
			if _, failure := browserPanelAddress(event.URL); failure != "" {
				event.PreventDefault()
				// Keep the current page and its address; the refusal is shown
				// above it (BrowserBody.tsx:115 shows addressFailure).
				s.failAddress(failure)
				changed()
			}
		}))
		addOff(page.OnDidNavigate(func(target string) {
			if s.closed || target == "about:blank" {
				return
			}
			normalized, failure := browserPanelAddress(target)
			if failure != "" {
				s.failAddress(failure)
				changed()
				return
			}
			s.target, s.address = normalized, normalized
			s.clearNotice()
			s.observeAddress(normalized)
			s.checkpointChanged()
			changed()
		}))
		addOff(page.OnPageTitleUpdated(func(event *mygo.TitleEvent) {
			// The app window keeps its own title; the observed page title belongs
			// to the tab chip (BrowserTitle.tsx:13-16, ElectronWebViewImpl.ts:219-223).
			event.PreventDefault()
			if s.adoptTitle(event.Title) {
				s.checkpointChanged()
				changed()
			}
		}))
		addOff(page.OnDidFinishLoad(func() {
			if !s.closed {
				s.loading = false
				changed()
			}
		}))
		addOff(page.OnDidFailLoad(func(err *mygo.LoadError) {
			if s.closed {
				return
			}
			// A newer navigation cancels the previous one; that is not a failure
			// (ElectronWebViewImpl.ts:178-182 ignores ERR_ABORTED).
			if err.Code == -3 || err.Code == -999 {
				return
			}
			s.loading = false
			s.failLoad(err.Code, err.Description)
			changed()
		}))
		addOff(page.OnRenderProcessGone(func(reason string) {
			if !s.closed {
				// The official surface reports a lost guest as a generic load
				// failure (ElectronWebViewImpl.ts:184-186, 240-245).
				s.loading = false
				s.failLoad(0, "")
				changed()
			}
		}))
		page.SetWindowOpenHandler(func(request mygo.WindowOpenRequest) *mygo.WindowOptions {
			// An approved popup becomes its own Sidebar tab, never a native
			// window (README.zh.md:110; BrowserController.ts:54-59).
			s.openPopup(request.URL)
			changed()
			return nil
		})
	}
	s.target, s.address, s.loading = target, target, true
	s.clearNotice()
	s.observeAddress(target)
	s.checkpointChanged()
	// NewWebView starts its initial URL; load again only for an existing page.
	if created {
		return
	}
	if err := s.page.LoadURL(target); err != nil {
		s.loading = false
		s.failLoad(0, "")
	}
}

// observeAddress records the official address checkpoint for a committed
// target: the title provisionally names the host until the page reports one.
func (s *browserPanelState) observeAddress(target string) {
	s.restoreURL = target
	s.title = browserHostName(target)
	if s.restoreTitle == "" {
		s.restoreTitle = s.title
	}
}

// adoptTitle takes the observed document title for the chip and the checkpoint
// (BrowserTitle.tsx:15-16). It reports whether anything changed.
func (s *browserPanelState) adoptTitle(title string) bool {
	title = strings.TrimSpace(title)
	if title == "" || s.closed || s.title == title {
		return false
	}
	s.title = title
	if s.restoreURL != "" {
		s.restoreTitle = title
	}
	return true
}

// browserSession returns the in-memory partition its workspace's Browser tabs
// share (README.zh.md:110). A hidden native keeper owned by the main window
// retains it even when the workspace has no visible Browser tabs. The app's
// DefaultSession is never used; workspace-less chat Sessions stay isolated.
func (a *desktop) browserSession() *mygo.Session {
	key := strings.TrimSpace(a.project.Path)
	if key == "" {
		key = "session:" + a.sessionID
	} else {
		key = "workspace:" + filepath.Clean(key)
	}
	return browserSessions.session(a.rightbarWindowRoot(), key)
}

// browserHostName is the provisional title: the target's host, as BrowserTitle
// falls back to the navigation target's title (url.ts:53).
func browserHostName(target string) string {
	if u, err := url.Parse(target); err == nil {
		return u.Hostname()
	}
	return ""
}

// browserSchemePrefix and browserPortOnly implement the official scheme test
// (url.ts:36): a scheme-like prefix is not a scheme when what follows the
// colon is a port only.
var (
	browserSchemePrefix = regexp.MustCompile("^[A-Za-z][A-Za-z\\d+.-]*:")
	browserPortOnly     = regexp.MustCompile("^\\d+([/?#]|$)")
)

// browserPanelAddress implements url.ts:44-58: HTTP(S) only, no credentials,
// 16 KiB bound, a bare host completes to HTTPS, and a numeric :port stays part
// of the host. The official application-origin refusal has no equivalent here
// because this build's own pages are not served from an HTTP origin.
func browserPanelAddress(raw string) (string, browserAddressFailure) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", browserFailureEmpty
	}
	if len(value) > 16*1024 {
		return "", browserFailureInvalid
	}
	explicit := false
	if prefix := browserSchemePrefix.FindStringIndex(value); prefix != nil {
		explicit = !browserPortOnly.MatchString(value[prefix[1]:])
	}
	if !explicit {
		value = "https://" + value
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return "", browserFailureInvalid
	}
	if parsed.User != nil {
		return "", browserFailureCredentials
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return "", browserFailureProtocol
	}
	if parsed.Hostname() == "" || strings.ContainsAny(parsed.Host, " \t\r\n") {
		return "", browserFailureInvalid
	}
	// WHATWG URL lowercases the scheme and host (url.ts:47-53 returns
	// url.href); the path keeps its case.
	parsed.Scheme = scheme
	parsed.Host = strings.ToLower(parsed.Host)
	return parsed.String(), ""
}

// browserPanelURL keeps the earlier address entry point for callers that only
// need the Chinese refusal text.
func browserPanelURL(raw string) (string, string) {
	target, failure := browserPanelAddress(raw)
	if failure == "" {
		return target, ""
	}
	switch failure {
	case browserFailureEmpty:
		return "", "请输入地址。"
	case browserFailureCredentials:
		return "", "地址不能包含用户名或密码。"
	case browserFailureProtocol:
		return "", "只支持 HTTP 和 HTTPS 地址；本地文件请使用文档预览。"
	}
	return "", "这个地址无效或过长。"
}

func init() {
	registerRightbarTab(rightbarTabDefinition{Kind: "browser", ID: "@deepseek-ai/dsh-client-ui-sidebar-browser", Title: "浏览器", Order: 30,
		Priority: "builtin", Multiple: true, GuideTitle: "浏览器", GuideDescription: "浏览网页", Body: browserPanelBody})
}
