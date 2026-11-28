package app

import (
	"time"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

const officialStopSequenceInterval = 500 * time.Millisecond

type officialStopShortcutState struct {
	deadline       time.Time
	session, owner string
	client         *dsh.Client
	selection      uint64
	turn           int
}

// handleStopShortcut runs after focused controls have declined Escape. Only two
// independent presses in the same composer's live turn request cancellation.
func (a *desktop) handleStopShortcut(c *ui.Context) {
	if !a.isRunning() || a.panel != "" || a.activeTab != "" || !a.composerFocused || a.shortcutModal(c) != "" || a.pending[a.sessionID] != nil {
		a.resetStopShortcut()
		return
	}
	turn, found := 0, false
	for candidate := range a.sessionMeta.turnStarts {
		if _, ended := a.sessionMeta.turnEnds[candidate]; !ended && (!found || candidate > turn) {
			turn, found = candidate, true
		}
	}
	if !found {
		a.resetStopShortcut()
		return
	}
	now := c.Now()
	first := a.stopEscape
	a.resetStopShortcut()
	owner := a.shortcutState().owner
	if !first.deadline.IsZero() && !now.After(first.deadline) && first.session == a.sessionID && first.owner == owner && first.client == a.client && first.selection == a.selectRevision && first.turn == turn {
		a.stop()
		return
	}
	a.stopEscape = officialStopShortcutState{
		deadline: now.Add(officialStopSequenceInterval), session: a.sessionID, owner: owner,
		client: a.client, selection: a.selectRevision, turn: turn,
	}
	c.After(officialStopSequenceInterval)
}

func (a *desktop) resetStopShortcut() {
	a.stopEscape = officialStopShortcutState{}
}
