package app

import (
	"context"
	"encoding/json"
	"net/url"
	"time"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// platformWindowState owns the embedded document and its authentication cleanup.
// It is only accessed on the application's UI loop.
type platformWindowState struct {
	revision    uint64
	invalidated uint64
	page        string
	loading     bool
	error       string
	locale      string
	cancel      context.CancelFunc
	document    *dsh.PreparedPlatformDocument
	client      *dsh.Client
	view        *mygo.WebView
	session     *mygo.Session
	cleanup     <-chan struct{}
}

func (a *desktop) leaveSettingsForPlatform() {
	if a.panel != "settings" {
		return
	}
	a.settings.dialogOpen = false
	a.settings.dialogActive = false
	a.settings.openedPanel = ""
	a.panel = ""
}

func (a *desktop) openPlatformPage(page string) {
	if page != "usage" && page != "top-up" {
		return
	}
	a.closePlatformView()
	a.account.menuOpen = false
	if a.window == nil || a.ctx == nil || a.admin.client == nil {
		a.account.error = "平台服务尚未连接，请稍后重试。"
		return
	}
	// Platform pages replace the account destination. The Settings modal has a
	// higher overlay layer than the workbench, so leaving it open would cover
	// the native WebView and intercept its controls.
	a.leaveSettingsForPlatform()
	client := a.admin.client
	if a.platform.client != client {
		a.platform.invalidated = 0
	}
	a.platform.client = client
	a.platform.page, a.platform.loading = page, true
	revision := a.platform.revision
	metadata := a.accountMetadata()
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	a.platform.cancel = cancel
	cleanup := a.platform.cleanup
	go func() {
		defer cancel()
		document, err := client.PreparePlatform(ctx, page, metadata)
		if err == nil && cleanup != nil {
			select {
			case <-cleanup:
			case <-ctx.Done():
				err = ctx.Err()
			}
		}
		var session *mygo.Session
		if err == nil {
			session = newPlatformSession(document.Origin, document.UserID)
			flags := mygo.SiteDataCookies | mygo.SiteDataIndexedDB | mygo.SiteDataCaches | mygo.SiteDataServiceWorkers
			if session.IsEphemeral() {
				flags = mygo.SiteDataAll
			}
			err = session.ClearData(flags)
		}
		a.window.Update(func() {
			if a.platform.revision != revision || a.platform.client != client || document.Generation != 0 && document.Generation <= a.platform.invalidated {
				if document.Generation != 0 {
					releasePlatformDocument(client, document.Generation)
				}
				return
			}
			if err != nil {
				a.platform.loading = false
				a.platform.error = "平台页面无法打开，请关闭后重试。"
				if document.Generation != 0 {
					releasePlatformDocument(client, document.Generation)
				}
				return
			}
			a.platform.document = &document
			a.platform.locale = document.Locale
			view, createErr := a.window.NewWebView(mygo.WebViewOptions{
				URL:  "about:blank",
				Page: mygo.PageOptions{Untrusted: true, Session: session, PreloadScript: platformPreload(document.Origin, document.Token, document.Locale)},
			})
			// The native view has its own preload. Retain no second copy of the token.
			a.platform.document.Token = ""
			if createErr != nil {
				a.platformFailed(client, document.Generation)
				return
			}
			a.platform.view = view
			a.platform.session = session
			p := view.Page()
			if headerErr := mygo.SetRequestHeadersForOrigin(p, document.Origin, document.Headers); headerErr != nil {
				a.platformFailed(client, document.Generation)
				return
			}
			a.platform.document.Headers = nil
			p.OnWillNavigate(func(event *mygo.NavigateEvent) {
				if !platformSameOrigin(event.URL, document.Origin) {
					event.PreventDefault()
				}
			})
			p.SetWindowOpenHandler(func(request mygo.WindowOpenRequest) *mygo.WindowOptions {
				target, parseErr := url.Parse(request.URL)
				if parseErr != nil || target.User != nil || target.Scheme != "https" {
					return nil
				}
				if platformSameOrigin(request.URL, document.Origin) {
					p.LoadURL(request.URL)
				} else {
					a.openAccountURL(request.URL)
				}
				return nil
			})
			p.OnDidNavigate(func(target string) {
				if !platformSameOrigin(target, document.Origin) && target != "about:blank" {
					a.platformFailed(client, document.Generation)
				}
			})
			p.OnDidFinishLoad(func() {
				if a.platform.document != nil && a.platform.document.Generation == document.Generation && platformSameOrigin(p.URL(), document.Origin) {
					a.platform.loading = false
				}
			})
			p.OnDidFailLoad(func(_ *mygo.LoadError) { a.platformFailed(client, document.Generation) })
			p.OnRenderProcessGone(func(_ string) { a.platformFailed(client, document.Generation) })
			p.LoadURL(document.URL)
		})
	}()
}

func releasePlatformDocument(client *dsh.Client, generation uint64) {
	if client == nil || generation == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.ReleasePlatform(ctx, generation)
	}()
}

func (a *desktop) platformFailed(client *dsh.Client, generation uint64) {
	if a.platform.client != client || a.platform.document == nil || a.platform.document.Generation != generation {
		return
	}
	a.destroyPlatformDocument()
	a.platform.loading = false
	a.platform.error = "平台页面无法打开，请关闭后重试。"
}

func (a *desktop) destroyPlatformDocument() {
	document, view, client := a.platform.document, a.platform.view, a.platform.client
	a.platform.document, a.platform.view = nil, nil
	if view != nil {
		if document != nil {
			_ = mygo.SetRequestHeadersForOrigin(view.Page(), document.Origin, nil)
		}
		session := a.platform.session
		a.platform.session = nil
		view.Destroy()
		previous := a.platform.cleanup
		done := make(chan struct{})
		a.platform.cleanup = done
		go func() {
			defer close(done)
			if previous != nil {
				<-previous
			}
			flags := mygo.SiteDataCookies | mygo.SiteDataIndexedDB | mygo.SiteDataCaches | mygo.SiteDataServiceWorkers
			if session.IsEphemeral() {
				return
			} // The last view releases its ephemeral store.
			if err := session.ClearData(flags); err != nil {
				a.window.Update(func() {
					if a.platform.view == nil {
						a.platform.error = "平台认证数据清理失败，请重启应用后重试。"
					}
				})
			}
		}()
	}
	if document != nil {
		releasePlatformDocument(client, document.Generation)
	}
}

func (a *desktop) closePlatformView() {
	a.platform.revision++
	if a.platform.cancel != nil {
		a.platform.cancel()
		a.platform.cancel = nil
	}
	a.destroyPlatformDocument()
	a.platform.page, a.platform.error, a.platform.loading = "", "", false
}

func (a *desktop) acceptPlatformEvent(client *dsh.Client, event dsh.Event) {
	if client != a.platform.client || event.Type != "platform-invalidated" {
		return
	}
	var frame struct {
		Generation uint64 `json:"generation"`
	}
	if json.Unmarshal(event.Raw, &frame) != nil {
		return
	}
	if frame.Generation > a.platform.invalidated {
		a.platform.invalidated = frame.Generation
	}
	if a.platform.document != nil && a.platform.document.Generation <= frame.Generation {
		a.closePlatformView()
	}
}

func (a *desktop) platformPageView(c *ui.Context) {
	if a.platform.page == "" {
		return
	}
	if a.platform.view != nil {
		locale := "en_US"
		if officialLanguageID(c.Locale()) != "en" {
			locale = "zh_CN"
		}
		if locale != a.platform.locale {
			a.platform.locale = locale
			encoded, _ := json.Marshal(locale)
			view := a.platform.view
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_, _ = view.Page().EvalContext(ctx, "window.dispatchEvent(new CustomEvent('dsh-platform-locale',{detail:"+string(encoded)+"}));")
			}()
		}
	}
	if c.Shortcut(0, ui.KeyEscape) {
		a.closePlatformView()
		return
	}
	text := func(value string) string { return officialTextFrom(c, "dsh-client-ui-account", value) }
	title := text("用量")
	if a.platform.page == "top-up" {
		title = text("充值")
	}
	ui.Column(c.Key("platform-page")).Absolute().Top(40).Left(0).Right(0).Bottom(0).Background(c.Theme().Background).Children(func() {
		ui.Row(c).FillWidth().Padding(8, 16).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).Bold()
			ui.Row(c).Grow(1)
			if ui.Button(c.Key("platform-page-close"), text("关闭")).Label(text("关闭平台页面")).Clicked() {
				a.closePlatformView()
			}
		})
		ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border)
		if a.platform.error != "" {
			ui.Column(c).Grow(1).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(12).Children(func() {
				ui.Text(c, text(a.platform.error))
				if ui.Button(c, text("重试")).Clicked() {
					a.openPlatformPage(a.platform.page)
				}
			})
			return
		}
		if a.platform.view != nil {
			ui.WebView(c, a.platform.view).Grow(1).FillWidth()
		} else {
			ui.Column(c).Grow(1).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Children(func() { ui.Text(c, text("正在加载平台页面…")) })
		}
	})
}
