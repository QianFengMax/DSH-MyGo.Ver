package main

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Connector account surfaces on the Plugins page (ui-connector-account): the
// Host registry serves `connectorAccounts.watch|start|cancel`
// (ui-connector-account/src/index.ts:31-160); the browser renders each bundle's
// section from the registrant's copy plus this package's shared copy
// (locales.ts:8-26), following ConnectorAccount.module.css:1-56.

// connectorText is one registrant-localized string (types.ts LocalizedText).
type connectorText struct {
	En string `json:"en"`
	Zh string `json:"zh"`
}

func (t *connectorText) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		t.En, t.Zh = text, text
		return nil
	}
	var localized map[string]string
	if err := json.Unmarshal(raw, &localized); err != nil {
		return err
	}
	t.En, t.Zh = localized["en"], localized["zh"]
	return nil
}

func (t connectorText) resolve(c *ui.Context) string {
	if officialLanguageID(c.Locale()) == "en" {
		if t.En != "" {
			return t.En
		}
		return t.Zh
	}
	if t.Zh != "" {
		return t.Zh
	}
	return t.En
}

// connectorCommand is what a button asks the Host to do (types.ts).
type connectorCommand struct {
	Kind      string `json:"kind"` // "start" | "cancel" | "open"
	Operation string `json:"operation"`
}

type connectorConfirmation struct {
	Title connectorText `json:"title"`
	Body  connectorText `json:"body"`
	Label connectorText `json:"label"`
}

type connectorButton struct {
	Label   connectorText          `json:"label"`
	Variant string                 `json:"variant"` // "outline" | "ghost" | "primary"
	Command connectorCommand       `json:"command"`
	Confirm *connectorConfirmation `json:"confirm"`
}

type connectorNote struct {
	Text   connectorText    `json:"text"`
	Button *connectorButton `json:"button"`
}

type connectorFailure struct {
	Text    connectorText `json:"text"`
	Details []string      `json:"details"`
}

type connectorOperation struct {
	ID               string `json:"id"`
	AuthorizationURL string `json:"authorizationUrl"`
}

type connectorDisplay struct {
	Badge   *connectorText    `json:"badge"`
	Connect *connectorCommand `json:"connect"`
	Phase   string            `json:"phase"` // checking|connecting|connected|disconnected|unavailable
	Status  connectorText     `json:"status"`
	Detail  *connectorText    `json:"detail"`
	Buttons []connectorButton `json:"buttons"`
	Notes   []connectorNote   `json:"notes"`
	Failure *connectorFailure `json:"failure"`
}

type connectorActivationCopy struct {
	Title   connectorText `json:"title"`
	Body    connectorText `json:"body"`
	Connect connectorText `json:"connect"`
}

type connectorCopy struct {
	Title      connectorText           `json:"title"`
	Hint       connectorText           `json:"hint"`
	Activation connectorActivationCopy `json:"activation"`
}

type connectorOperationResult struct {
	ID     string         `json:"id"`
	Notice *connectorText `json:"notice"`
}

type connectorAccountEntry struct {
	Key         string                    `json:"key"`
	PackageName string                    `json:"packageName"`
	Copy        connectorCopy             `json:"copy"`
	Display     connectorDisplay          `json:"display"`
	Operation   *connectorOperation       `json:"operation"`
	Result      *connectorOperationResult `json:"result"`
}

type connectorAccountsView struct {
	Accounts []connectorAccountEntry `json:"accounts"`
}

// connectorConfirmationRequest is the button waiting on the confirmation modal
// (components.tsx:115,150-165).
type connectorConfirmationRequest struct {
	key    string
	button connectorButton
}

// applyConnectorAccounts records one `connectorAccounts.watch` frame.
func (a *desktop) applyConnectorAccounts(raw json.RawMessage) {
	var view connectorAccountsView
	if err := json.Unmarshal(raw, &view); err != nil || view.Accounts == nil {
		a.plugins.ConnectorLinked = false
		return
	}
	accounts := make(map[string]connectorAccountEntry, len(view.Accounts))
	for _, entry := range view.Accounts {
		if !validConnectorAccountEntry(entry) {
			a.plugins.ConnectorLinked = false
			return
		}
		if _, exists := accounts[entry.Key]; exists {
			a.plugins.ConnectorLinked = false
			return
		}
		accounts[entry.Key] = entry
	}
	p := &a.plugins
	p.ConnectorAccounts = accounts
	p.ConnectorLinked = true
	p.ConnectorUI.disposed = false
	a.syncConnectorAccountOperations(view.Accounts)
}

func validConnectorAccountEntry(entry connectorAccountEntry) bool {
	if entry.Key == "" {
		return false
	}
	switch entry.Display.Phase {
	case "checking", "connecting", "connected", "disconnected", "unavailable":
	default:
		return false
	}
	if entry.Operation != nil && entry.Operation.ID == "" {
		return false
	}
	if entry.Result != nil && entry.Result.ID == "" {
		return false
	}
	if entry.Display.Connect != nil && (entry.Display.Connect.Kind != "start" || !validConnectorCommand(*entry.Display.Connect)) {
		return false
	}
	for _, button := range entry.Display.Buttons {
		if !validConnectorCommand(button.Command) {
			return false
		}
	}
	for _, note := range entry.Display.Notes {
		if note.Button != nil && !validConnectorCommand(note.Button.Command) {
			return false
		}
	}
	return true
}

func validConnectorCommand(command connectorCommand) bool {
	switch command.Kind {
	case "start":
		return command.Operation != ""
	case "cancel", "open":
		return command.Operation == ""
	default:
		return false
	}
}

// connectorAccountFor resolves one bundle's registered account, if any.
func (a *desktop) connectorAccountFor(packageName string) (connectorAccountEntry, bool) {
	if packageName == "" {
		return connectorAccountEntry{}, false
	}
	for _, entry := range a.plugins.ConnectorAccounts {
		if entry.PackageName == packageName {
			return entry, true
		}
	}
	return connectorAccountEntry{}, false
}

// connectorPhaseColor maps the account phase to the shared StateDot tones
// (components.tsx:20-22).
func connectorPhaseColor(c *ui.Context, phase string) ui.Color {
	switch phase {
	case "connected":
		return c.Theme().Success
	case "unavailable":
		return c.Theme().Warning
	case "checking", "connecting":
		return c.Theme().Accent
	default:
		return c.Theme().Border
	}
}

// connectorAccountSection is the bundle page's account section
// (components.tsx:110-165, ConnectorAccount.module.css:1-56): a 14/20 medium
// title, a status row with the 10px state dot, the status label, right-aligned
// action buttons, then detail, notes, failure and the hint.
func (a *desktop) connectorAccountSection(c *ui.Context, packageName string) {
	entry, ok := a.connectorAccountFor(packageName)
	if !ok {
		return
	}
	p := &a.plugins
	disabled := (p.ConnectorBusy != nil && p.ConnectorBusy[entry.Key]) || !p.ConnectorLinked
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		appText(c, entry.Copy.Title.resolve(c)).FontSize(14).FontWeight(500).FixedLineHeight(20).Margin(0, 0, 4, 0)
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).MinHeight(28).Children(func() {
			ui.Box(c).Size(10, 10).Shrink(0).Radius(5).Background(connectorPhaseColor(c, entry.Display.Phase))
			appText(c, entry.Display.Status.resolve(c)).FontSize(13).FixedLineHeight(20).
				TextColor(c.Theme().Text).Grow(1).MinWidth(0)
			ui.Row(c).Wrap().Gap(8).Children(func() {
				for _, button := range entry.Display.Buttons {
					a.connectorAccountButton(c, entry, button, disabled)
				}
			})
		})
		if entry.Display.Detail != nil {
			appText(c, entry.Display.Detail.resolve(c)).FontSize(13).FixedLineHeight(20).TextColor(labelSecondary)
		}
		for _, note := range entry.Display.Notes {
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
				appText(c, note.Text.resolve(c)).FontSize(13).FixedLineHeight(20).TextColor(labelSecondary).Grow(1).MinWidth(0)
				if note.Button != nil {
					a.connectorAccountButton(c, entry, *note.Button, disabled)
				}
			})
		}
		if failure := entry.Display.Failure; failure != nil {
			text := failure.Text.resolve(c)
			if len(failure.Details) > 0 {
				details := ""
				for i, detail := range failure.Details {
					if i > 0 {
						details += " · "
					}
					details += detail
				}
				text += " " + officialTemplate(c, "排障信息：{details}", "details", details)
			}
			appText(c, text).FontSize(13).FixedLineHeight(20).TextColor(c.Theme().Danger)
		}
		appText(c, entry.Copy.Hint.resolve(c)).FontSize(13).FixedLineHeight(20).TextColor(labelCaption)
	})
	a.connectorAccountConfirm(c, entry)
}

// connectorAccountButton draws one action button (components.tsx:118-122): the
// default variant is outline, and a confirmation button opens the modal first.
func (a *desktop) connectorAccountButton(c *ui.Context, entry connectorAccountEntry, button connectorButton, disabled bool) {
	label := button.Label.resolve(c)
	control := ui.Button(c, label).Height(28)
	if disabled {
		control.Disabled(true)
	}
	switch button.Variant {
	case "primary":
		control.Background(c.Theme().Accent).TextColor(c.Theme().AccentText)
	case "ghost":
		control.Border(0, c.Theme().Border)
	default:
		control.Border(.5, c.Theme().Border)
	}
	if control.Clicked() && !disabled {
		if button.Confirm != nil {
			a.plugins.ConnectorConfirm = &connectorConfirmationRequest{key: entry.Key, button: button}
			return
		}
		a.runConnectorAccountCommand(entry, button.Command)
	}
}

// runConnectorAccountCommand sends one account action to the Host registry
// (ui-connector-account/src/index.ts:138-152). The stream carries the result; a
// refused call reports the shared retryable notice.
func (a *desktop) runConnectorAccountCommand(entry connectorAccountEntry, command connectorCommand) {
	p := &a.plugins
	if !p.ConnectorLinked || !validConnectorAccountEntry(entry) || p.ConnectorBusy != nil && p.ConnectorBusy[entry.Key] {
		return
	}
	if !validConnectorCommand(command) {
		return
	}
	if p.ConnectorBusy == nil {
		p.ConnectorBusy = map[string]bool{}
	}
	p.ConnectorBusy[entry.Key] = true
	generation := p.ConnectorUI.generation
	done := func(raw json.RawMessage, err error) {
		if p.ConnectorUI.disposed || p.ConnectorUI.generation != generation {
			return
		}
		p.ConnectorBusy[entry.Key] = false
		if err != nil {
			a.failConnectorAccountAction()
			return
		}
		if command.Kind == "start" {
			var operation string
			if json.Unmarshal(raw, &operation) != nil || operation == "" {
				a.failConnectorAccountAction()
			} else {
				a.followConnectorAccountOperation(entry.Key, operation)
			}
			return
		}
		if strings.TrimSpace(string(raw)) != "null" {
			a.failConnectorAccountAction()
		}
	}
	switch command.Kind {
	case "start":
		a.pluginCall("connectorAccounts", "start", []any{entry.Key, command.Operation}, done)
	case "cancel":
		if entry.Operation == nil {
			p.ConnectorBusy[entry.Key] = false
			return
		}
		a.pluginCall("connectorAccounts", "cancel", []any{entry.Key, entry.Operation.ID}, done)
	case "open":
		p.ConnectorBusy[entry.Key] = false
		if entry.Operation == nil || a.openConnectorAuthorizationPage(entry.Operation.AuthorizationURL) != nil {
			a.failConnectorAccountAction()
		}
	default:
		p.ConnectorBusy[entry.Key] = false
	}
}

func validateConnectorAuthorizationURL(target string) error {
	parsed, err := url.Parse(target)
	if err != nil || parsed.Hostname() == "" {
		return errors.New("connector account authorization URL must be HTTPS or loopback HTTP")
	}
	loopback := parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1" || parsed.Hostname() == "::1"
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && loopback) {
		return errors.New("connector account authorization URL must be HTTPS or loopback HTTP")
	}
	return nil
}

func openConnectorAccountURL(target string) error {
	if err := validateConnectorAuthorizationURL(target); err != nil {
		return err
	}
	return openExternalURL(target)
}

// connectorAccountConfirm draws the action's confirmation modal
// (components.tsx:82-102, 150-165).
func (a *desktop) connectorAccountConfirm(c *ui.Context, entry connectorAccountEntry) {
	p := &a.plugins
	request := p.ConnectorConfirm
	if request == nil || request.key != entry.Key || request.button.Confirm == nil {
		return
	}
	open := true
	pageDialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .43))
		confirm := request.button.Confirm
		panel.Column().Width(480).Padding(24).Gap(16).Radius(16).Background(railBackground).Label(confirm.Title.resolve(c))
		panel.Children(func() {
			appText(c, confirm.Title.resolve(c)).FontSize(18).FontWeight(500)
			appText(c, confirm.Body.resolve(c)).FontSize(14).FillWidth()
			ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, officialText(c, "取消")).Clicked() {
					p.ConnectorConfirm = nil
				}
				if ui.Button(c, confirm.Label.resolve(c)).TextColor(c.Theme().Accent).Clicked() {
					p.ConnectorConfirm = nil
					a.runConnectorAccountCommand(entry, request.button.Command)
				}
			})
		})
	})
	if !open {
		p.ConnectorConfirm = nil
	}
}
