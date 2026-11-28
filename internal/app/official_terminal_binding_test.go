package app

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo/ui"
)

func TestRightbarTerminalBindingsPersistBeforeAllocationAndRestoreSeparately(t *testing.T) {
	dir := t.TempDir()
	a := rightbarPersistenceDesktop(t, dir)
	project := filepath.Join(dir, "project")
	state := rightbarPersistencePanel(project, "session")
	pane := dockkit.FirstDockPaneID(state.dock.Layout())
	first := rightbarPersistenceAdd(t, state, pane, "terminal", "", "sidebar://terminal/first")
	second := rightbarPersistenceAdd(t, state, pane, "terminal", "", "sidebar://terminal/second")
	state.record(string(first)).terminal = terminalPanelState{id: "terminal-one", title: "one", shellPath: "cmd.exe"}
	state.record(string(second)).terminal = terminalPanelState{id: "terminal-two", title: "two", shellPath: "powershell.exe", created: true}
	a.persistRightbarPanel(state)
	if a.storageError != "" {
		t.Fatal(a.storageError)
	}
	b := rightbarPersistenceDesktop(t, dir)
	restored := &rightbarPanelState{project: project, session: "session"}
	if !b.restoreRightbarPanel(restored) {
		t.Fatal("saved terminal layout did not restore")
	}
	for id, want := range map[dockkit.TabID]string{first: "terminal-one", second: "terminal-two"} {
		got := restored.record(string(id)).terminal
		if got.id != want || !got.created || got.phase != rightbarTerminalRecoveryPhase || got.view != nil || got.cancel != nil {
			t.Fatalf("terminal %s lost its old binding or retained runtime handles: %+v", id, got)
		}
	}
}

func TestRightbarDisposalDetachesWithoutExplicitTerminalClose(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	tab := state.tabs[1]
	cancelled := false
	tab.terminal = terminalPanelState{id: "terminal-existing", created: true, cancel: func() { cancelled = true }}
	a.disposeRightbar()
	if !cancelled || tab.terminal.closing || tab.terminal.id != "terminal-existing" {
		t.Fatal("disposing a view changed its binding or requested remote close")
	}
}

func TestRightbarMissingTerminalRequiresExplicitNewAction(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	tab := state.tabs[1]
	applyRightbarTerminalCheckpoint(&tab.terminal, rightbarTerminalCheckpoint{ID: "terminal-gone"})
	markRightbarTerminalMissing(&tab.terminal)
	state.dock.FocusTab(dockkit.TabID(tab.id))
	state.projectDockSelection()
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	if !view.HasText(rightbarTerminalMissingNotice) || !view.HasText("新建终端") || tab.terminal.id != "terminal-gone" {
		t.Fatal("missing terminal lost its old identity or recovery action")
	}
	if err := view.Click("新建终端"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if tab.terminal.id == "terminal-gone" || tab.terminal.phase == rightbarTerminalMissingPhase {
		t.Fatal("explicit New terminal did not discard the missing binding")
	}
}

func TestTerminalInitialSizeHonorsSmallHostEnvironment(t *testing.T) {
	cols, rows := (terminalEnvironment{MaxCols: 40, MaxRows: 10}).size(80, 24)
	if cols != 40 || rows != 10 {
		t.Fatalf("initial size %dx%d exceeds host 40x10", cols, rows)
	}
}

type terminalCloseTransport struct {
	requests chan terminalRecoveryCall
	replies  chan error
}

func (c *terminalCloseTransport) Call(ctx context.Context, namespace, method string, args ...any) (json.RawMessage, error) {
	select {
	case c.requests <- terminalRecoveryCall{namespace: namespace, method: method, args: args}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case err := <-c.replies:
		return nil, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestRightbarRestoredTerminalCloseUsesOwnerAndRetainsFailedBinding(t *testing.T) {
	a := &desktop{sessionID: "selected-other-session"}
	tab := &rightbarTabRecord{id: "saved-tab", kind: "terminal"}
	applyRightbarTerminalCheckpoint(&tab.terminal, rightbarTerminalCheckpoint{ID: "saved-terminal"})
	if tab.terminal.client != nil || tab.terminal.session != "" || tab.terminal.view != nil {
		t.Fatal("restored fixture has already activated its body")
	}
	transport := &terminalCloseTransport{requests: make(chan terminalRecoveryCall, 2), replies: make(chan error, 2)}
	settled := make(chan error, 2)
	closeTab := func() {
		if a.closeTerminalRecord(tab, "owning-session", transport, func(err error) { settled <- err }) {
			t.Fatal("tab became removable before Host close confirmation")
		}
	}
	closeTab()
	request := <-transport.requests
	want := terminalRecoveryCall{namespace: "terminal", method: "close", args: []any{"owning-session", "saved-terminal"}}
	if !reflect.DeepEqual(request, want) {
		t.Fatalf("close request = %#v, want %#v", request, want)
	}
	if a.closeTerminalRecord(tab, "owning-session", transport, nil) {
		t.Fatal("repeated click removed an unconfirmed terminal")
	}
	transport.replies <- errors.New("temporary Host failure")
	if err := <-settled; err == nil {
		t.Fatal("Host failure was hidden")
	}
	if tab.terminal.id != "saved-terminal" || tab.terminal.closeConfirmed || tab.terminal.closed || !strings.Contains(tab.terminal.notice, "temporary Host failure") {
		t.Fatalf("failed close lost its retry identity or error: %+v", tab.terminal)
	}
	closeTab()
	if request := <-transport.requests; !reflect.DeepEqual(request, want) {
		t.Fatalf("retry changed the owning terminal: %#v", request)
	}
	transport.replies <- nil
	if err := <-settled; err != nil {
		t.Fatal(err)
	}
	if !a.closeRightbarTerminalRecord(&rightbarPanelState{session: "owning-session"}, tab) {
		t.Fatal("confirmed close did not allow the original tab removal path")
	}
	select {
	case extra := <-transport.requests:
		t.Fatalf("close was sent twice: %#v", extra)
	default:
	}
}

func TestRightbarTerminalCloseWaitsForAllocationToSettle(t *testing.T) {
	allocationDone := make(chan struct{})
	cancelled := false
	tab := &rightbarTabRecord{terminal: terminalPanelState{id: "allocating-terminal", startDone: allocationDone, cancel: func() { cancelled = true }}}
	transport := &terminalCloseTransport{requests: make(chan terminalRecoveryCall, 1), replies: make(chan error, 1)}
	settled := make(chan error, 1)
	if (&desktop{}).closeTerminalRecord(tab, "owning-session", transport, func(err error) { settled <- err }) || !cancelled {
		t.Fatal("close did not cancel the attachment and await allocation")
	}
	select {
	case request := <-transport.requests:
		t.Fatalf("close raced the pending allocation: %#v", request)
	default:
	}
	close(allocationDone)
	request := <-transport.requests
	if request.method != "close" || !reflect.DeepEqual(request.args, []any{"owning-session", "allocating-terminal"}) {
		t.Fatalf("wrong terminal close after allocation: %#v", request)
	}
	transport.replies <- nil
	if err := <-settled; err != nil {
		t.Fatal(err)
	}
}

func TestRightbarTerminalReplacementDoesNotFollowChangedSelection(t *testing.T) {
	for _, change := range []string{"session", "project"} {
		t.Run(change, func(t *testing.T) {
			a := rightbarFixture(t)
			owner := a.rightbarPanelOwner()
			tab := owner.tabs[1]
			replaced := make(chan struct{})
			tab.terminal = terminalPanelState{id: "old-terminal", session: owner.session, created: true, phase: "exited", persist: func() { close(replaced) }}
			transport := &terminalCloseTransport{requests: make(chan terminalRecoveryCall, 1), replies: make(chan error, 1)}
			a.replaceTerminalRecord(tab, transport)
			request := <-transport.requests
			if !reflect.DeepEqual(request.args, []any{owner.session, "old-terminal"}) {
				t.Fatalf("replace closed a different terminal: %#v", request)
			}
			if change == "session" {
				a.sessionID = "newly-selected-session"
			} else {
				a.project.Path = filepath.Join(a.project.Path, "different-project")
			}
			transport.replies <- nil
			<-replaced
			if tab.terminal.phase != terminalReplacementPhase || tab.terminal.id != "" || tab.terminal.session != "" || tab.terminal.notice != "" || tab.terminal.client != nil {
				t.Fatalf("replacement started in the changed selection: %+v", tab.terminal)
			}
		})
	}
}

func TestRightbarTerminalCloseRejectsMismatchedOwningSession(t *testing.T) {
	tab := &rightbarTabRecord{terminal: terminalPanelState{id: "bound-terminal", session: "binding-session"}}
	transport := &terminalCloseTransport{requests: make(chan terminalRecoveryCall, 1), replies: make(chan error, 1)}
	if (&desktop{}).closeTerminalRecord(tab, "different-owner-session", transport, nil) {
		t.Fatal("mismatched owning Session allowed tab removal")
	}
	if tab.terminal.closed || tab.terminal.closing || tab.terminal.id != "bound-terminal" || !strings.Contains(tab.terminal.notice, "所属会话") {
		t.Fatalf("mismatch changed the live binding or hid the error: %+v", tab.terminal)
	}
	select {
	case request := <-transport.requests:
		t.Fatalf("mismatched owner reached Host close: %#v", request)
	default:
	}
}

func TestRightbarConfirmedTerminalCloseOnlyFinishesOwningPanel(t *testing.T) {
	for _, scope := range []string{"other-session", "same-session-other-project"} {
		t.Run(scope, func(t *testing.T) {
			dir := t.TempDir()
			a := rightbarPersistenceDesktop(t, dir)
			ownerProject, ownerSession := filepath.Join(dir, "owner-project"), "owner-session"
			owner := rightbarPersistencePanel(ownerProject, ownerSession)
			pane := dockkit.FirstDockPaneID(owner.dock.Layout())
			terminalID := rightbarPersistenceAdd(t, owner, pane, "terminal", "", "sidebar://terminal/saved")
			if !a.removeRightbarRecord(owner, owner.tabs[0].id) {
				t.Fatal("could not leave the terminal as the last docked tab")
			}
			owner.record(string(terminalID)).terminal = terminalPanelState{id: "saved-terminal", created: true, closeConfirmed: true}
			owner.dock.SetMode(dockkit.ModeFullscreen)
			owner.dock.SetExpanded(true)
			currentProject, currentSession := ownerProject, "current-session"
			if scope == "same-session-other-project" {
				currentProject, currentSession = filepath.Join(dir, "current-project"), ownerSession
			}
			current := rightbarPersistencePanel(currentProject, currentSession)
			current.dock.SetMode(dockkit.ModeFullscreen)
			current.dock.SetExpanded(true)
			currentLayout := current.dock.Layout()
			currentTabID := current.tabs[0].id
			a.project.Path, a.sessionID = currentProject, currentSession
			a.nativeWorkspace = nativeWorkspaceState{project: currentProject, sessions: map[string]*nativeWorkspaceSession{
				currentSession: {id: currentSession, open: true},
			}}
			if scope == "other-session" {
				a.nativeWorkspace.sessions[ownerSession] = &nativeWorkspaceSession{id: ownerSession, open: true}
			}
			a.persistRightbarPanel(owner)
			a.persistRightbarPanel(current)
			a.finishRightbarTerminalClose(owner, string(terminalID))
			if owner.record(string(terminalID)) != nil || len(owner.dock.Layout().Tabs) != 0 || owner.dock.Expanded() || owner.dock.Layout().Mode != dockkit.ModePush {
				t.Fatal("confirmed close left the owning panel open or retained its terminal")
			}
			if scope == "other-session" && a.nativeWorkspace.sessions[ownerSession].open {
				t.Fatal("the owning Session remained open after its last docked tab closed")
			}
			if !a.nativeWorkspace.sessions[currentSession].open || current.record(currentTabID) == nil || !reflect.DeepEqual(current.dock.Layout(), currentLayout) {
				t.Fatal("the completed close changed the currently selected panel")
			}
			if a.storageError != "" {
				t.Fatal(a.storageError)
			}
			restarted := rightbarPersistenceDesktop(t, dir)
			restoredOwner := &rightbarPanelState{project: ownerProject, session: ownerSession}
			if !restarted.restoreRightbarPanel(restoredOwner) || len(restoredOwner.tabs) != 0 || restoredOwner.dock.Expanded() || restoredOwner.dock.Layout().Mode != dockkit.ModePush {
				t.Fatalf("the owning close was not persisted: %s", restarted.storageError)
			}
			restoredCurrent := &rightbarPanelState{project: currentProject, session: currentSession}
			if !restarted.restoreRightbarPanel(restoredCurrent) || restoredCurrent.record(currentTabID) == nil || !reflect.DeepEqual(restoredCurrent.dock.Layout(), currentLayout) {
				t.Fatal("the current panel changed in persisted storage")
			}
		})
	}
}
