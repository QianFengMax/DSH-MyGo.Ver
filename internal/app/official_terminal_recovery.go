package app

import (
	"context"
	"errors"
	"strings"

	"dsh-mygo/internal/host/dsh"
)

var errRightbarTerminalMissing = errors.New("saved terminal no longer exists")

const (
	rightbarTerminalRecoveryPhase = "restoring"
	rightbarTerminalMissingPhase  = "missing"
	rightbarTerminalMissingNotice = "此终端已不存在。请新建终端。"
)

// rightbarTerminalCheckpoint stores only a Host identity and display metadata.
type rightbarTerminalCheckpoint struct {
	ID        string `json:"id"`
	Title     string `json:"title,omitempty"`
	ShellPath string `json:"shellPath,omitempty"`
}

func checkpointRightbarTerminal(state *terminalPanelState) (rightbarTerminalCheckpoint, bool) {
	if state == nil || strings.TrimSpace(state.id) == "" {
		return rightbarTerminalCheckpoint{}, false
	}
	return rightbarTerminalCheckpoint{ID: state.id, Title: state.title, ShellPath: state.shellPath}, true
}

func applyRightbarTerminalCheckpoint(state *terminalPanelState, checkpoint rightbarTerminalCheckpoint) bool {
	if state == nil || strings.TrimSpace(checkpoint.ID) == "" {
		return false
	}
	state.id, state.title, state.shellPath = checkpoint.ID, checkpoint.Title, checkpoint.ShellPath
	state.created, state.starting, state.closed = true, false, false
	state.phase, state.notice, state.cwd = rightbarTerminalRecoveryPhase, "", ""
	state.exitCode, state.writable = nil, false
	return true
}

func findRightbarTerminalForRecovery(ctx context.Context, client terminalCaller, sessionID, terminalID string) (dsh.TerminalInfo, error) {
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(terminalID) == "" {
		return dsh.TerminalInfo{}, errRightbarTerminalMissing
	}
	var terminals []dsh.TerminalInfo
	if err := terminalCall(ctx, client, "list", &terminals, sessionID); err != nil {
		return dsh.TerminalInfo{}, err
	}
	for _, terminal := range terminals {
		if terminal.ID == terminalID {
			return terminal, nil
		}
	}
	return dsh.TerminalInfo{}, errRightbarTerminalMissing
}

func applyRightbarTerminalInfo(state *terminalPanelState, info dsh.TerminalInfo) bool {
	if state == nil || state.id == "" || info.ID != state.id {
		return false
	}
	state.created, state.starting = true, false
	if info.Title != "" {
		state.title = info.Title
	}
	if info.Shell.Path != "" {
		state.shellPath = info.Shell.Path
	}
	state.cwd, state.phase, state.exitCode = info.CWD, info.State, info.ExitCode
	state.notice, state.writable = info.Error, false
	return true
}

func markRightbarTerminalMissing(state *terminalPanelState) {
	if state == nil {
		return
	}
	state.created, state.starting = true, false
	state.phase, state.notice = rightbarTerminalMissingPhase, rightbarTerminalMissingNotice
	state.exitCode, state.writable = nil, false
}
