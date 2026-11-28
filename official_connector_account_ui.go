package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// connectorAccountUIState lives with the desktop client, beyond the Plugins page.
// Host account entries remain authoritative; only locally started operations are
// followed (ui-connector-account/src/client/state.ts:28-142).
type connectorAccountUIState struct {
	activation string
	followed   map[string]*connectorFollowedOperation
	notice     *connectorAccountNotice
	sequence   uint64
	generation uint64
	disposed   bool
	openURL    func(string) error
}

type connectorFollowedOperation struct {
	id     string
	opened map[string]bool
}

type connectorAccountNotice struct {
	sequence uint64
	failed   bool
	text     connectorText
	shownAt  time.Time
}

func (a *desktop) requestConnectorAccountActivation(packageName string) {
	a.plugins.ConnectorUI.activation = packageName
}

func (a *desktop) dismissConnectorAccountActivation() {
	a.plugins.ConnectorUI.activation = ""
}

// connectorAccountBadge is the plugins.detail.badge seat. The caller supplies an
// enabled bundle (including a row's owning bundle); individual items have no seat.
func (a *desktop) connectorAccountBadge(c *ui.Context, packageName string, enabled bool) {
	entry, ok := a.connectorAccountFor(packageName)
	if !enabled || !ok || entry.Display.Badge == nil {
		return
	}
	ink := c.Theme().TextMuted
	alpha := float32(0)
	switch entry.Display.Phase {
	case "connected":
		ink, alpha = c.Theme().Success, .10
	case "connecting":
		ink, alpha = c.Theme().Accent, .10
	case "unavailable":
		ink, alpha = c.Theme().Warning, .12
	}
	tag := appText(c, entry.Display.Badge.resolve(c)).Key("connector-account.badge").
		FontSize(11).FontWeight(500).FixedLineHeight(17).Padding(1, 8).
		Radius(999).TextColor(ink).SingleLine().Shrink(0)
	if alpha == 0 {
		tag.Border(.5, feedbackBorderL4(c.Theme().Dark))
	} else {
		tag.Background(ink.Alpha(alpha))
	}
}

// connectorAccountActivation is the plugins.bundle.activation seat. The request
// waits for an enabled, idle bundle and for the Host's account registration.
func (a *desktop) connectorAccountActivation(c *ui.Context) {
	p := &a.plugins
	name := p.ConnectorUI.activation
	if name == "" || p.Install.Open || p.Busy[name] {
		return
	}
	bundle := p.bundle(name)
	if bundle == nil || !bundle.Enabled {
		return
	}
	entry, ok := a.connectorAccountFor(name)
	if !ok {
		return
	}
	switch entry.Display.Phase {
	case "connected", "unavailable":
		a.dismissConnectorAccountActivation()
		return
	case "disconnected":
	default: // Checking and connecting may still finish disconnected.
		return
	}
	copy := entry.Copy.Activation
	open := true
	width, _ := c.Size()
	pageDialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .43))
		panel.Column().Width(min(float32(480), max(float32(0), width-48))).
			Padding(24).Gap(16).Radius(16).Background(railBackground).Label(copy.Title.resolve(c))
		panel.Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
				appText(c, copy.Title.resolve(c)).FontSize(18).FontWeight(500).Grow(1).MinWidth(0)
				if iconButton(c, "close-outline-regular", connectorSharedText(c, "close")).Clicked() {
					a.dismissConnectorAccountActivation()
				}
			})
			appText(c, copy.Body.resolve(c)).FontSize(14).FixedLineHeight(22).FillWidth()
			ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, connectorSharedText(c, "later")).Border(0, c.Theme().Border).Clicked() {
					a.dismissConnectorAccountActivation()
				}
				if ui.Button(c, copy.Connect.resolve(c)).Background(c.Theme().Accent).TextColor(c.Theme().AccentText).
					Disabled(!p.ConnectorLinked).Clicked() && p.ConnectorLinked {
					a.dismissConnectorAccountActivation()
					p.Detail, p.RowQuery = name, ""
					if entry.Display.Connect != nil {
						a.runConnectorAccountCommand(entry, *entry.Display.Connect)
					}
				}
			})
		})
	})
	if !open {
		a.dismissConnectorAccountActivation()
	}
}

func connectorSharedText(c *ui.Context, key string) string {
	copy := map[string]connectorText{
		"close":  {Zh: "关闭", En: "Close"},
		"later":  {Zh: "稍后", En: "Later"},
		"failed": {Zh: "操作未完成，请重试", En: "The action did not finish. Try again."},
	}
	return copy[key].resolve(c)
}

func (a *desktop) followConnectorAccountOperation(key, id string) {
	s := &a.plugins.ConnectorUI
	if s.disposed {
		return
	}
	entry, ok := a.plugins.ConnectorAccounts[key]
	if !ok {
		return
	}
	if s.followed == nil {
		s.followed = make(map[string]*connectorFollowedOperation)
	}
	s.followed[key] = &connectorFollowedOperation{id: id, opened: make(map[string]bool)}
	// A watch frame may have arrived before the start reply.
	a.trackConnectorAccountOperation(entry)
}

func (a *desktop) syncConnectorAccountOperations(entries []connectorAccountEntry) {
	s := &a.plugins.ConnectorUI
	for key := range s.followed {
		if _, exists := a.plugins.ConnectorAccounts[key]; !exists {
			delete(s.followed, key)
		}
	}
	if confirm := a.plugins.ConnectorConfirm; confirm != nil {
		if _, exists := a.plugins.ConnectorAccounts[confirm.key]; !exists {
			a.plugins.ConnectorConfirm = nil
		}
	}
	for _, entry := range entries {
		a.trackConnectorAccountOperation(entry)
	}
}

func (a *desktop) trackConnectorAccountOperation(entry connectorAccountEntry) {
	s := &a.plugins.ConnectorUI
	followed := s.followed[entry.Key]
	if s.disposed || followed == nil {
		return
	}
	if operation := entry.Operation; operation != nil && operation.ID == followed.id {
		if target := operation.AuthorizationURL; target != "" && !followed.opened[target] {
			followed.opened[target] = true
			if err := a.openConnectorAuthorizationPage(target); err != nil {
				a.failConnectorAccountAction()
			}
		}
	}
	if result := entry.Result; result != nil && result.ID == followed.id {
		delete(s.followed, entry.Key)
		if result.Notice != nil {
			a.notifyConnectorAccount(false, *result.Notice)
		}
	}
}

func (a *desktop) openConnectorAuthorizationPage(target string) error {
	if err := validateConnectorAuthorizationURL(target); err != nil {
		return err
	}
	if open := a.plugins.ConnectorUI.openURL; open != nil {
		return open(target)
	}
	return openConnectorAccountURL(target)
}

func (a *desktop) failConnectorAccountAction() {
	a.notifyConnectorAccount(true, connectorText{})
}

func (a *desktop) notifyConnectorAccount(failed bool, text connectorText) {
	s := &a.plugins.ConnectorUI
	if s.disposed {
		return
	}
	s.sequence++
	s.notice = &connectorAccountNotice{sequence: s.sequence, failed: failed, text: text}
	a.plugins.ConnectorNotice = ""
	if failed {
		a.plugins.ConnectorNotice = "failed"
	}
}

// connectorAccountOverlays is the shell.overlay seat, mounted after the native
// plugin overlays. Notices keep their own identity and a 3s hold + 1s fade even
// when the Plugins page has unmounted (Toast.tsx and Toast.module.css).
func (a *desktop) connectorAccountOverlays(c *ui.Context) {
	s := &a.plugins.ConnectorUI
	if a.panel != "plugins" {
		// Activation and confirmation belong to the mounted Plugins page.
		s.activation = ""
		a.plugins.ConnectorConfirm = nil
	}
	notice := s.notice
	if s.disposed || notice == nil {
		return
	}
	if notice.shownAt.IsZero() {
		notice.shownAt = c.Now()
	}
	elapsed := c.Now().Sub(notice.shownAt)
	if elapsed >= 4*time.Second {
		s.notice = nil
		a.plugins.ConnectorNotice = ""
		return
	}
	c.After(4*time.Second - elapsed)
	opacity := float32(1)
	if elapsed >= 3*time.Second {
		opacity = 1 - float32(elapsed-3*time.Second)/float32(time.Second)
		c.AnimationFrame()
	} else {
		c.After(3*time.Second - elapsed)
	}
	text, icon, ink := notice.text.resolve(c), "check-circle-outline-regular", c.Theme().Success
	if notice.failed {
		text, icon, ink = connectorSharedText(c, "failed"), "warning-outline-regular", ui.Hex("#dd8629")
	}
	if elapsed == 0 {
		c.Announce(text)
	}
	background := ui.Hex("#353638")
	if c.Theme().Dark {
		background = ui.Hex("#43454a")
	}
	width, _ := c.Size()
	ui.Overlay(c, func() {
		ui.Column(c).Key("connector-account.notice").Absolute().
			Top(40).Left(24).Right(24).AlignItems(ui.Center).PassThrough().Children(func() {
			ui.Row(c).Key(notice.sequence).MaxWidth(min(float32(640), max(float32(0), width-48))).
				Padding(12, 16).Gap(10).Radius(16).AlignItems(ui.Center).Background(background).
				Opacity(opacity).PassThrough().Children(func() {
				glyph(c, icon, 20).TextColor(ink).Shrink(0).PassThrough()
				appText(c, text).FontSize(14).FixedLineHeight(22).TextColor(ui.Hex("#ffffff")).MinWidth(0).PassThrough()
			})
		})
	})
}

// disposeConnectorAccountUI retires the client lifetime without cancelling
// Host-owned operations. A new valid watch frame reopens the local lifetime.
func (a *desktop) disposeConnectorAccountUI() {
	s := &a.plugins.ConnectorUI
	s.generation++
	s.disposed = true
	s.activation, s.followed, s.notice = "", nil, nil
	a.plugins.ConnectorAccounts = nil
	a.plugins.ConnectorBusy = nil
	a.plugins.ConnectorConfirm = nil
	a.plugins.ConnectorLinked = false
	a.plugins.ConnectorNotice = ""
}
