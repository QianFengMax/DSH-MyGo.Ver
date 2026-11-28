package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The platform page double lets this test exercise real dock/session navigation
// without creating a WebView or starting a second graphical application.
type remotionNavigationPage struct{ address string }

func (p *remotionNavigationPage) LoadURL(value string) error { p.address = value; return nil }
func (*remotionNavigationPage) GoBack()                      {}
func (*remotionNavigationPage) GoForward()                   {}
func (*remotionNavigationPage) Reload()                      {}
func (*remotionNavigationPage) CanGoBack() bool              { return false }
func (*remotionNavigationPage) CanGoForward() bool           { return false }
func (p *remotionNavigationPage) URL() string                { return p.address }

func TestRemotionStudioRevealsExistingBrowserAndOpensPane(t *testing.T) {
	a := nativeViewFixture()
	a.stateDir = t.TempDir()
	a.project.Path = t.TempDir()
	a.sessionID = "remotion-preview-session"
	const target = "http://127.0.0.1:4321/"
	tab := a.openRightbarRecord("browser", target, false)
	if tab == nil {
		t.Fatal("cannot create session browser tab")
	}
	page := &remotionNavigationPage{}
	tab.browser.page = page
	a.panel = "remotion"
	called := false
	ui.NewTester(func(c *ui.Context) {
		if !called {
			called = true
			a.remotionOpenStudio(c, target)
		}
		ui.Box(c).Fill()
	}, 1280, 800)
	if a.panel != "" || !a.rightbarPaneOpen() {
		t.Fatalf("Studio browser is hidden: panel=%q pane=%v error=%s", a.panel, a.rightbarPaneOpen(), a.remotion.Error)
	}
	if a.rightbarCurrentTab() != tab || page.address != target {
		t.Fatalf("Studio did not reveal and navigate existing tab: target=%q", page.address)
	}
}
