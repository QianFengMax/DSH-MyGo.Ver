package main

import (
	"context"
	"fmt"
	"time"
)

// A saved terminal can be closed before its body has acquired a connection.
// Keep the tab and its identity until the owning Host confirms termination.
func (a *desktop) closeRightbarTerminalRecord(owner *rightbarPanelState, tab *rightbarTabRecord) bool {
	return a.closeTerminalRecord(tab, owner.session, nil, func(err error) {
		if err == nil {
			a.finishRightbarTerminalClose(owner, tab.id)
		}
	})
}

const terminalReplacementPhase = "replacement-pending"

func (a *desktop) replaceTerminalRecord(tab *rightbarTabRecord, client terminalCaller) {
	owner := a.rightbarPanelOwner()
	state := &tab.terminal
	replace := func() {
		if owner.record(tab.id) != tab {
			return
		}
		revision, persist := state.revision, state.persist
		*state = terminalPanelState{revision: revision, persist: persist, phase: terminalReplacementPhase}
		if a.project.Path == owner.project && a.sessionID == owner.session {
			a.startTerminalRecord(tab)
		}
		if persist != nil {
			persist()
		}
	}
	if a.closeTerminalRecord(tab, owner.session, client, func(err error) {
		if err == nil {
			replace()
		}
	}) {
		replace()
	}
}

// The caller supplies the owning Session; the selected conversation is unrelated.
// client is the Host transport, falling back to the live binding or desktop.
// settled runs on the UI thread after the close result has been applied.
func (a *desktop) closeTerminalRecord(tab *rightbarTabRecord, session string, client terminalCaller, settled func(error)) bool {
	state := &tab.terminal
	if state.id == "" || state.phase == rightbarTerminalMissingPhase || state.closeConfirmed {
		return true
	}
	if state.closing {
		return false
	}
	if state.session != "" {
		if session != "" && session != state.session {
			state.notice = "终端关闭失败：所属会话与连接不一致"
			return false
		}
		session = state.session
	}
	if state.client != nil {
		client = state.client
	} else if client == nil && a.client != nil {
		client = a.client
	}
	if client == nil || session == "" {
		state.notice = "终端关闭失败：终端服务尚未连接"
		return false
	}
	id, startDone, win := state.id, state.startDone, a.window
	a.detachTerminalRecord(tab)
	state.closing, state.phase, state.notice = true, "closing", ""
	revision := state.revision
	go func() {
		// Creation may allocate after cancellation; close only once it settles.
		if startDone != nil {
			<-startDone
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := terminalCall(ctx, client, "close", nil, session, id)
		apply := func() {
			if state.revision != revision {
				return
			}
			state.closing, state.starting = false, false
			if err != nil {
				state.closed = false
				state.phase, state.notice = "disconnected", fmt.Sprint("终端关闭失败：", err)
			} else {
				state.closeConfirmed = true
			}
			if settled != nil {
				settled(err)
			}
		}
		if win != nil {
			a.updateRightbarUI(apply)
		} else {
			apply()
		}
	}()
	return false
}
