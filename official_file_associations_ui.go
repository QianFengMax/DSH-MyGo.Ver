package main

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// fileActionApplication is the file adapter's shared query and gesture state.
// Failed refreshes keep the last successful context-menu answer separately.
type fileActionApplication struct {
	apps, cached           []fileAssociationApplication
	ready, pending, failed bool
	cachedReady, busy      bool
	refreshRevision        uint64
	refreshCancel          context.CancelFunc
}

type fileAssociationAnswer struct {
	apps     []fileAssociationApplication
	revision uint64
}

// Extensions share an association answer; names without one remain path-scoped.
func fileAssociationClass(path string) string {
	name := fileActionName(path)
	if dot := strings.LastIndex(name, "."); dot > 0 && dot < len(name)-1 {
		return "ext:" + name[dot:]
	}
	return "path:" + path
}

// Successful answers follow query start order, including across files of one type.
func (a *desktop) rememberFileApplicationAnswer(path string, apps []fileAssociationApplication, revision uint64) []fileAssociationApplication {
	if a.fileActions.associationAnswers == nil {
		a.fileActions.associationAnswers = make(map[string]fileAssociationAnswer)
	}
	key := fileAssociationClass(path)
	answer, exists := a.fileActions.associationAnswers[key]
	if !exists || answer.revision < revision {
		answer = fileAssociationAnswer{apps: apps, revision: revision}
		a.fileActions.associationAnswers[key] = answer
	}
	return answer.apps
}

type fileAssociationApplication struct {
	officialFileApplication
	image    ui.ImageSource
	menuIcon *mygo.MenuIcon
}

func fileAssociationViews(apps []officialFileApplication) []fileAssociationApplication {
	views := make([]fileAssociationApplication, 0, len(apps))
	for _, app := range apps {
		view := fileAssociationApplication{officialFileApplication: app}
		if app.Icon != nil {
			_, encoded, _ := strings.Cut(*app.Icon, ",")
			if data, err := base64.StdEncoding.DecodeString(encoded); err == nil {
				view.image, _ = ui.DecodeImage(data)
				if strings.HasPrefix(*app.Icon, "data:image/svg+xml;") {
					if svg, err := ui.ParseSVG(data); err == nil {
						view.menuIcon, _ = mygo.NewMenuIconSVG(svg, false)
					}
				} else {
					view.menuIcon, _ = mygo.NewMenuIcon(data, false)
				}
			}
		}
		views = append(views, view)
	}
	return views
}

func (state *fileActionApplication) preferred() *fileAssociationApplication {
	for index := range state.apps {
		if state.apps[index].Default {
			return &state.apps[index]
		}
	}
	if len(state.apps) > 0 {
		return &state.apps[0]
	}
	return nil
}

func (state *fileActionApplication) cachedDefault() *fileAssociationApplication {
	for index := range state.cached {
		if state.cached[index].Default {
			return &state.cached[index]
		}
	}
	return nil
}

func (a *desktop) fileMenuApplicationState(path string) *fileActionApplication {
	if a.fileActions.applications == nil {
		a.fileActions.applications = map[string]*fileActionApplication{}
	}
	state := a.fileActions.applications[path]
	if state == nil {
		state = &fileActionApplication{}
		a.fileActions.applications[path] = state
	}
	if answer, ok := a.fileActions.associationAnswers[fileAssociationClass(path)]; ok {
		state.cached, state.cachedReady = answer.apps, true
	}
	return state
}

func (a *desktop) fileMenuApplications(path string) *fileActionApplication {
	state := a.fileMenuApplicationState(path)
	if !state.ready && !state.pending {
		a.refreshFileApplications(path, state)
	}
	return state
}

func (a *desktop) refreshFileApplications(path string, state *fileActionApplication) {
	if a.window == nil {
		return
	}
	if state.refreshCancel != nil {
		state.refreshCancel()
	}
	state.refreshRevision++
	revision := state.refreshRevision
	a.fileActions.associationRevision++
	answerRevision := a.fileActions.associationRevision
	state.pending = true
	parent, cancel := context.WithCancel(a.appContext())
	state.refreshCancel = cancel
	root, node, win := a.runtimeDir, a.node, a.window
	go func() {
		defer cancel()
		apps, err := runOfficialFileAssociation(parent, root, node, officialFileAssociationRequest{Operation: "list-file-apps", Path: path})
		var views []fileAssociationApplication
		if err == nil {
			views = fileAssociationViews(apps)
		}
		win.Update(func() {
			if state.refreshRevision != revision {
				return
			}
			state.pending, state.refreshCancel = false, nil
			if errors.Is(err, context.Canceled) {
				return
			}
			state.ready, state.failed = true, err != nil
			state.apps = views
			if err == nil {
				state.cached, state.cachedReady = a.rememberFileApplicationAnswer(path, views, answerRevision), true
			}
		})
	}()
}

func (a *desktop) fileRunAssociationAction(c *ui.Context, source fileActionSource, action, application string) {
	path, available := a.fileActionPath(source)
	failure := fileMenuText(c, "打开失败，请重试")
	if action == "reveal" {
		failure = fileMenuText(c, "无法显示文件位置，请重试")
	}
	if !available || a.window == nil {
		a.notice = failure
		return
	}
	state := a.fileMenuApplications(path)
	if state.busy {
		return
	}
	operation := action
	if action == "open" && application != "" {
		operation = "open-with"
	}
	state.busy = true
	root, node, win, parent := a.runtimeDir, a.node, a.window, a.appContext()
	go func() {
		_, err := runOfficialFileAssociation(parent, root, node, officialFileAssociationRequest{Operation: operation, Path: path, Application: application})
		win.Update(func() {
			state.busy = false
			if err != nil {
				a.notice = failure
			}
		})
	}()
}

// fileHeaderFileOpenAction follows OpenTargetButton: OS default, then first
// handler explicitly; file reveal is promoted only when no handler is present.
func (a *desktop) fileHeaderFileOpenAction(c *ui.Context, source fileActionSource, available bool) {
	var state *fileActionApplication
	if available {
		state = a.fileMenuApplications(source.Path)
	} else {
		state = &fileActionApplication{ready: true}
	}
	preferred := state.preferred()
	loading, disabled := !state.ready, !available || !state.ready || state.busy
	label := fileMenuText(c, "显示文件位置")
	if preferred != nil {
		label = strings.ReplaceAll(fileMenuText(c, "用 {app} 打开"), "{app}", preferred.Name)
	}
	ui.Row(c).Height(24).Shrink(0).Radius(6).Clip().Border(.5, c.Theme().Border).Children(func() {
		primary := ui.ButtonBase(c).Size(24, 24).Center().Label(label).Tooltip(label).Disabled(disabled)
		if primary.Hovered() && !disabled {
			primary.Background(c.Theme().SurfaceHover)
		}
		primary.Children(func() {
			switch {
			case loading && preferred == nil:
				ui.Box(c).Size(13, 13).Radius(3).Background(c.Theme().SurfaceHover)
			case preferred != nil && preferred.image != nil:
				ui.Image(c, preferred.image).Size(13, 13).Fit(ui.Contain)
			case preferred != nil:
				glyph(c, "right-up-outline-regular", 13).TextColor(c.Theme().Text)
			default:
				glyph(c, "folder-open-regular", 13).TextColor(c.Theme().Text)
			}
		})
		if primary.Clicked() {
			if preferred == nil {
				a.fileRunAssociationAction(c, source, "reveal", "")
			} else if preferred.Default {
				a.fileRunAssociationAction(c, source, "open", "")
			} else {
				a.fileRunAssociationAction(c, source, "open", preferred.ID)
			}
			c.Invalidate()
		}
		if !loading && !state.failed && len(state.apps) == 0 {
			return
		}
		more := ui.ButtonBase(c).Size(24, 24).Center().Label(fileMenuText(c, "更多打开方式")).
			Tooltip(fileMenuText(c, "更多打开方式")).Disabled(disabled).
			BorderWidth(0, 0, 0, .5).BorderColor(c.Theme().Border)
		if more.Hovered() && !disabled {
			more.Background(c.Theme().SurfaceHover)
		}
		more.Children(func() { glyph(c, "chevron-down-outline-regular", 10).TextColor(c.Theme().TextMuted) })
		open := ui.Local(more, "file-applications-open", func() bool { return false })
		wasOpen := *open
		more.PopoverMenuButton(func(m *ui.Menu) {
			for _, app := range state.apps {
				name := app.Name
				if preferred != nil && app.ID == preferred.ID {
					name = strings.ReplaceAll(fileMenuText(c, "{app}（默认）"), "{app}", name)
				}
				if m.Item(name).ID("app:" + app.ID).Icon(app.menuIcon).Disabled(state.busy).Chosen() {
					a.fileRunAssociationAction(c, source, "open", app.ID)
				}
			}
			if state.failed {
				m.Item(fileMenuText(c, "无法获取应用列表")).ID("unavailable").Disabled(true)
			}
			m.Separator()
			revealLabel := fileMenuText(c, "显示文件位置")
			if preferred == nil {
				revealLabel = strings.ReplaceAll(fileMenuText(c, "{app}（默认）"), "{app}", revealLabel)
			}
			if m.Item(revealLabel).ID("reveal").Disabled(state.busy).Chosen() {
				a.fileRunAssociationAction(c, source, "reveal", "")
			}
		}, ui.PopoverMenuButtonOptions{Open: open, At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
		// Official retry is re-opening the menu: refresh while the current answer
		// stays usable, and render a failed answer separately from an empty one.
		if *open && !wasOpen {
			a.refreshFileApplications(source.Path, state)
		}
	})
}
