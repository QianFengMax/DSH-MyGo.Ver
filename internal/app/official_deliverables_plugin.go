package app

import (
	"context"
	"errors"
	"os"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

type nativeDeliverableActionState struct {
	Pending                                bool
	Phase                                  string
	Outcome                                map[string]any
	ActionURL                              string
	Absolute, Project, Session, Root, Node string
}

func (a *desktop) nativeDeliverableActionState(path string) *nativeDeliverableActionState {
	if a.nativePlugins.DeliverableActions == nil {
		a.nativePlugins.DeliverableActions = map[string]*nativeDeliverableActionState{}
	}
	key := a.project.Path + "\x00" + a.sessionID + "\x00" + path
	state := a.nativePlugins.DeliverableActions[key]
	if state == nil {
		state = &nativeDeliverableActionState{}
		a.nativePlugins.DeliverableActions[key] = state
	}
	return state
}
func nativeDeliverableOutcome(kind string) map[string]any { return map[string]any{"kind": kind} }

// The owner captures the selected file, Session and SDK installation before the
// asynchronous native command runs. Both file surfaces share status and retry.
func (a *desktop) nativeDeliverableOwnerProps(path string) map[string]any {
	source := fileActionSource{Path: path}
	absolute, available := a.fileActionPath(source)
	if absolute == "" {
		absolute = a.fileActionAbsolute(source)
	}
	state := a.nativeDeliverableActionState(absolute)
	root, node := a.runtimeDir, a.node
	actionURL := a.nativeDeliverableActionURL(state, absolute)
	return map[string]any{
		"actionUrl": actionURL, "available": available, "pending": state.Pending,
		"onAction": nativeplugin.AsyncOwnerAction(func(args []any) nativeplugin.OwnerActionTask {
			action, application := "open", ""
			if len(args) > 0 {
				action, _ = args[0].(string)
			}
			if len(args) > 1 {
				application, _ = args[1].(string)
			}
			skipped := func() nativeplugin.OwnerActionTask {
				return nativeplugin.OwnerActionTask{Work: func(context.Context) (any, error) { return nativeDeliverableOutcome("skipped"), nil }}
			}
			if !available || state.Pending {
				return skipped()
			}
			if action != "open" && action != "reveal" {
				return skipped()
			}
			state.Pending = true
			if a.window != nil {
				a.window.Invalidate()
			}
			state.Phase = "opening"
			if action == "reveal" {
				state.Phase = "revealing"
			}
			operation := action
			if action == "open" && application != "" {
				operation = "open-with"
			}
			return nativeplugin.OwnerActionTask{
				Work: func(ctx context.Context) (any, error) {
					if ctx.Err() != nil {
						return nativeDeliverableOutcome("skipped"), nil
					}
					info, err := os.Stat(absolute)
					if err == nil && info.IsDir() {
						err = os.ErrNotExist
					}
					if err == nil {
						_, err = runOfficialFileAssociation(ctx, root, node, officialFileAssociationRequest{Operation: operation, Path: absolute, Application: application})
					}
					if ctx.Err() != nil {
						return nativeDeliverableOutcome("skipped"), nil
					}
					if err != nil {
						failure := "openError"
						if action == "reveal" {
							failure = "revealError"
						}
						return map[string]any{"kind": "failed", "failure": failure}, nil
					}
					if action == "reveal" {
						return nativeDeliverableOutcome("revealed"), nil
					}
					return nativeDeliverableOutcome("opened"), nil
				},
				Complete: func(value any, err error) {
					state.Pending = false
					state.Phase = ""
					state.Outcome, _ = value.(map[string]any)
					if errors.Is(err, context.Canceled) {
						state.Outcome = nativeDeliverableOutcome("skipped")
					} else if err != nil {
						state.Phase = "openError"
					} else if state.Outcome != nil && state.Outcome["kind"] == "failed" {
						state.Phase, _ = state.Outcome["failure"].(string)
					}
					if a.window != nil {
						a.window.Invalidate()
					}
				},
			}
		}),
	}
}
func (a *desktop) nativePluginFileActions(c *ui.Context, path string) {
	a.nativePluginFileActionsSlot(c, "deliverables.file.actions", path)
}
func (a *desktop) nativePluginReviewFileActions(c *ui.Context, path string) {
	a.nativePluginFileActionsSlot(c, "deliverables.review.file.actions", path)
}
func (a *desktop) nativePluginFileActionsSlot(c *ui.Context, name, path string) {
	rows := []nativeplugin.SlotContribution{}
	for _, contribution := range nativeplugin.Contributions("deliverables") {
		if contribution.Name == name {
			rows = append(rows, contribution)
		}
	}
	if len(rows) == 0 {
		return
	}
	props := a.nativeDeliverableOwnerProps(path)
	ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
		for _, contribution := range rows {
			contribution.RenderAt(c, props, name+":"+path)
		}
	})
	state := a.nativeDeliverableActionState(a.fileActionAbsolute(fileActionSource{Path: path}))
	if state.Phase == "openError" {
		appText(c, fileMenuText(c, "打开失败，请重试")).FontSize(12).TextColor(c.Theme().TextMuted)
	}
	if state.Phase == "revealError" {
		appText(c, fileMenuText(c, "无法显示文件位置，请重试")).FontSize(12).TextColor(c.Theme().TextMuted)
	}
}
