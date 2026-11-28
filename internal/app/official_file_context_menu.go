package app

import (
	"dsh-mygo/internal/plugins/nativeplugin"
	"dsh-mygo/internal/ui/contextmenus"
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"time"
)

// nativeFileContextMenu renders the plugin contextMenu domain for one delivered
// file. The native menu cannot embed arbitrary components, so a file card opens
// a small popover panel for the keyed contextMenu.content contributions; the
// ordinary native file menu remains on other surfaces.
func (a *desktop) nativeFileContextMenu(c *ui.Context, anchor ui.Element, path string) {
	rows := make([]nativeplugin.SlotContribution, 0)
	for _, contribution := range nativeplugin.Contributions("contextMenu") {
		if contribution.Name == "contextMenu.content" || contribution.Name == "contextMenu.icon" {
			rows = append(rows, contribution)
		}
	}
	if len(rows) == 0 {
		return
	}
	open := a.fileContextOpen && a.fileContextPath == path
	ui.PopoverBase(c, anchor, &open, func(panel ui.Element) {
		panel.Column().Width(260).Padding(8).Gap(6).Radius(12).
			Background(c.Theme().Surface).Border(.5, c.Theme().Border).Children(func() {
			for _, contribution := range rows {
				contribution.Render(c, map[string]any{
					"kind": "file",
					"value": map[string]any{
						"path": path, "sessionId": a.sessionID,
					},
				})
			}
			if ui.Button(c, officialText(c, "关闭")).Clicked() {
				open = false
			}
		})
	})
	if !open {
		a.fileContextOpen = false
		a.fileContextPath = ""
	}
}

// nativeFileMenuOccurrence owns each plugin preparation until dismissal or unmount.
type nativeFileMenuOccurrence struct {
	resolutions []*contextmenus.Resolution
	deadline    time.Time
}

func (s *nativeFileMenuOccurrence) Close() error {
	for _, value := range s.resolutions {
		value.Dispose()
	}
	s.resolutions = nil
	return nil
}
func fileActionBusinessTarget(source fileActionSource) contextmenus.Target {
	kind := "file"
	value := map[string]any{"sessionId": source.SessionID, "path": source.Path}
	if source.DirectoryTarget {
		kind = "directory"
	} else if source.ImageTarget {
		kind = "image"
		value["url"] = "file://" + filepath.ToSlash(source.Path)
		value["name"] = fileActionName(source.Path)
		if source.MediaType != "" {
			value["mediaType"] = source.MediaType
		}
	}
	return contextmenus.Target{Kind: kind, Value: value}
}
func (a *desktop) beginNativeFileMenu(source fileActionSource) *nativeFileMenuOccurrence {
	value := &nativeFileMenuOccurrence{}
	if source.SessionID == "" {
		source.SessionID = a.sessionID
	}
	if path, ok := a.fileActionPath(source); ok {
		source.Path = path
	}
	target := fileActionBusinessTarget(source)
	for _, runtime := range a.nativePlugins.Runtimes {
		value.resolutions = append(value.resolutions, runtime.ResolveContextMenu(target))
	}
	return value
}
func (a *desktop) renderNativeFileMenu(c *ui.Context, m *ui.Menu, state *nativeFileMenuOccurrence) bool {
	pending := false
	for _, value := range state.resolutions {
		select {
		case <-value.Ready():
		default:
			pending = true
		}
	}
	if pending && c.Now().Before(state.deadline) && m.Defer() {
		c.After(state.deadline.Sub(c.Now()))
		return true
	}
	var render func([]contextmenus.Item, *contextmenus.Resolution)
	render = func(items []contextmenus.Item, value *contextmenus.Resolution) {
		for _, item := range items {
			if item.SeparatorBefore {
				m.Separator()
			}
			if item.Submenu != nil {
				m.Submenu(item.Label, func(child *ui.Menu) { outer := m; m = child; render(item.Submenu, value); m = outer }).ID("plugin:" + item.ID).Disabled(item.Disabled)
				continue
			}
			entry := m.Item(item.Label).ID("plugin:" + item.ID).Disabled(item.Disabled)
			if item.Danger {
				entry.Danger()
			}
			if entry.Chosen() && !item.Disabled {
				if err := value.Select(item.ID); err != nil {
					a.notice = err.Error()
				}
				_ = state.Close()
				c.Invalidate()
			}
		}
	}
	for _, value := range state.resolutions {
		render(value.Items(), value)
	}
	return false
}
