package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"dsh-mygo/internal/ui/contextmenus"
)

// The session header's more-actions menu is composed from the registry, not a
// built-in list: the official client's items are registered through
// `ctx.contextMenus` by separate plugins (session-log-export registers
// 复制会话为 Markdown / 下载 Session 日志 / 反馈, ui-open-in-app registers the
// 在应用中打开 submenu). We register the same contributions here so the shell
// only iterates what plugins published.
func (a *desktop) ensureContextMenus() {
	if a.contextMenus != nil {
		return
	}
	registry := contextmenus.New()
	a.contextMenus = registry
	a.ensureBridge()
	exportAvailable := false
	if a.bridge != nil && a.bridge.Export != nil {
		_, unavailable := a.bridge.Export.(unavailableBridge)
		exportAvailable = !unavailable
	}
	_, _ = registry.Register(contextmenus.Menu{Scope: contextmenus.ScopeSession, Items: []contextmenus.Item{
		{ID: "copy-markdown", Label: officialTextForLocale("复制会话为 Markdown"), IconKey: "copy", Disabled: !exportAvailable,
			Run: func(contextmenus.Session) { a.runSessionMenuAction("copy-markdown") }},
		{ID: "download-log", Label: officialTextForLocale("下载 Session 日志"), IconKey: "download", Disabled: !exportAvailable,
			Run: func(contextmenus.Session) { a.runSessionMenuAction("download-log") }},
	}})
	// The open-in-app submenu is capability data: the bridge lists the detected
	// applications (host route pair or the local detector), and the folder entry
	// stays as the always-available fallback.
	submenu := []contextmenus.Item{{ID: "reveal-folder", Label: officialTextForLocale("在文件夹中显示"),
		Run: func(contextmenus.Session) { a.runSessionMenuAction("reveal-folder") }}}
	// The local open-in-app detector runs registry commands. It must never hold
	// the frame on a child that cannot answer: bound the capability read and keep
	// the always-available folder entry when it times out.
	listCtx, cancelList := context.WithTimeout(a.appContext(), 2*time.Second)
	apps, listErr := a.bridge.OpenIn.List(listCtx)
	cancelList()
	if listErr == nil {
		for _, app := range apps {
			app := app
			icon := a.openAppIcons[app.ID]
			if icon == nil {
				a.loadOpenAppIcon(app.ID)
			}
			submenu = append(submenu, contextmenus.Item{
				ID:    "open:" + app.ID,
				Label: app.Label,
				Icon:  icon,
				Run: func(contextmenus.Session) {
					source := fileActionSource{Path: a.project.Path, DirectoryTarget: true, SessionID: a.sessionID, ProjectPath: a.project.Path}
					a.fileLaunchDirectory(source, app, a.fileHeaderDirectoryApplications(), officialTextForLocale("打开失败，请重试"), true)
				},
			})
		}
	}
	_, _ = registry.Register(contextmenus.Menu{Scope: contextmenus.ScopeSession, Items: []contextmenus.Item{
		{ID: "open-in-app", Label: officialTextForLocale("在应用中打开"), IconKey: "right-up-outline-regular", Submenu: submenu},
		{ID: "feedback", Label: officialTextForLocale("反馈"), IconKey: "paper-plane", SeparatorBefore: true,
			Run: func(contextmenus.Session) { a.runSessionMenuAction("feedback") }},
	}})
}

// officialTextForLocale resolves copy without a render context; the fallback is
// the Chinese source string, matching the dictionaries used elsewhere.
func officialTextForLocale(zh string) string { return zh }

// conversationMoreActions renders the session header's trailing more button and
// the popover built from the registry.
func (a *desktop) conversationMoreActions(c *ui.Context) {
	a.ensureContextMenus()
	button := iconButton(c, "ellipsis-outline-medium", "更多操作")
	if button.Clicked() {
		a.moreMenuOpen = !a.moreMenuOpen
		a.moreSubmenu = ""
	}
	ui.PopoverBase(c, button, &a.moreMenuOpen, func(panel ui.Element) {
		panel.Column().Width(220).Padding(6).Gap(2).Radius(12).
			Background(a.adaptiveSurface(c, "#28282b")).Border(.5, c.Theme().Border).Children(func() {
			items := a.contextMenus.Items(contextmenus.ScopeSession)
			if len(items) == 0 {
				return
			}
			visible := items
			if a.moreSubmenu != "" {
				for _, item := range items {
					if item.ID == a.moreSubmenu {
						visible = item.Submenu
						break
					}
				}
			}
			for _, item := range visible {
				item := item
				if item.SeparatorBefore && a.moreSubmenu == "" {
					ui.Box(c).Height(1).FillWidth().Margin(4, 8).Background(c.Theme().Border)
				}
				row := ui.ButtonBase(c).Row().FillWidth().Height(32).Padding(0, 8).Gap(8).Radius(8).
					AlignItems(ui.Center).Label(item.Label).Cursor(ui.CursorPointer)
				labelColor := c.Theme().Text
				if item.Disabled {
					row.Disabled(true)
					labelColor = c.Theme().TextMuted
				}
				if row.Hovered() && !item.Disabled {
					row.Background(c.Theme().SurfaceHover)
				}
				row.Children(func() {
					if item.Icon != nil {
						ui.Image(c, item.Icon).Size(14, 14).Fit(ui.Contain)
					} else if item.IconKey != "" {
						glyph(c, item.IconKey, 14).TextColor(c.Theme().TextMuted)
					}
					appText(c, item.Label).FontSize(13).FixedLineHeight(20).TextColor(labelColor).Grow(1).MinWidth(0)
					if len(item.Submenu) > 0 {
						glyph(c, "chevron-right-outline-regular", 12).TextColor(c.Theme().TextMuted)
					}
				})
				if row.Clicked() {
					switch {
					case len(item.Submenu) > 0:
						a.moreSubmenu = item.ID
					case item.Run != nil:
						a.moreMenuOpen = false
						item.Run(nil)
					}
				}
			}
		})
	})
}

// loadOpenAppIcon fetches one application icon in the background. A successful
// load invalidates the menu registry so the next frame carries the image.
func (a *desktop) loadOpenAppIcon(id string) {
	if id == "" || a.bridge == nil || a.openAppIcons[id] != nil || a.openAppIconLoading[id] {
		return
	}
	if a.openAppIconLoading == nil {
		a.openAppIconLoading = make(map[string]bool)
	}
	a.openAppIconLoading[id] = true
	bridge := a.bridge.OpenIn
	go func() {
		ctx, cancel := context.WithTimeout(a.appContext(), 5*time.Second)
		defer cancel()
		icon, err := bridge.Icon(ctx, id)
		if a.window == nil {
			return
		}
		a.window.Update(func() {
			delete(a.openAppIconLoading, id)
			if err != nil || icon == nil {
				return
			}
			if a.openAppIcons == nil {
				a.openAppIcons = make(map[string]ui.ImageSource)
			}
			a.openAppIcons[id] = icon
			a.contextMenus = nil
		})
	}()
}

// runSessionMenuAction dispatches one registered action through the bridge
// interfaces. A capability the bridging layer has not connected yet reports
// ErrBridgeNotConnected; the UI never pretends the action ran.
func (a *desktop) runSessionMenuAction(id string) {
	a.ensureBridge()
	ctx := a.ctx
	switch id {
	case "copy-markdown":
		a.copySessionMarkdown()
	case "download-log":
		a.downloadSessionLog(ctx)
	case "feedback":
		// The session-targeted feedback dialog is shared with the /feedback
		// command (conversation feedback owns the one dialog).
		a.openSessionFeedback()
	case "reveal-folder":
		if err := mygo.Shell.OpenPath(a.project.Path); err != nil {
			a.notice = err.Error()
		}
	}
}

// downloadSessionLog follows the official desktop download controller: HEAD for
// the filename, stream the ZIP into a staging file, then hand it to the system
// save dialog. The staging file keeps large archives out of memory; the dialog
// owns the final path.
func (a *desktop) downloadSessionLog(ctx context.Context) {
	a.ensureBridge()
	if a.bridge == nil {
		a.notice = "下载 Session 日志：桥接层尚未接入"
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	sessionID := a.sessionID
	if sessionID == "" {
		a.notice = "下载 Session 日志失败：尚未打开会话"
		return
	}
	if a.window == nil {
		return
	}
	exporter := a.bridge.Export
	a.notice = "正在准备 Session 日志…"
	go func() {
		downloadCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		filename, err := exporter.HeadLog(downloadCtx, sessionID)
		if err != nil {
			a.window.Update(func() {
				if errors.Is(err, ErrBridgeNotConnected) {
					a.notice = "下载 Session 日志：桥接层尚未接入"
					return
				}
				a.notice = "下载 Session 日志失败：" + err.Error()
			})
			return
		}
		a.window.Update(func() { a.notice = "正在下载 Session 日志…" })
		dir := filepath.Join(a.stateDir, "exports")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			a.window.Update(func() { a.notice = "保存 Session 日志失败：" + err.Error() })
			return
		}
		name := filepath.Base(filename)
		if name == "." || name == string(filepath.Separator) || name == "" {
			name = "dsh-session-export.zip"
		}
		staged, err := os.CreateTemp(dir, "session-export-*.zip")
		if err != nil {
			a.window.Update(func() { a.notice = "保存 Session 日志失败：" + err.Error() })
			return
		}
		stagedPath := staged.Name()
		_, downloadErr := exporter.DownloadLogTo(downloadCtx, sessionID, staged)
		closeErr := staged.Close()
		if downloadErr == nil {
			downloadErr = closeErr
		}
		if downloadErr != nil {
			_ = os.Remove(stagedPath)
			a.window.Update(func() { a.notice = "下载 Session 日志失败：" + downloadErr.Error() })
			return
		}
		a.window.Update(func() {
			saved, saveErr := mygo.Dialog.SaveCopy(stagedPath, name)
			_ = os.Remove(stagedPath)
			switch {
			case saveErr != nil:
				a.notice = "保存 Session 日志失败：" + saveErr.Error()
			case saved == "":
				a.notice = "已取消保存 Session 日志"
			default:
				a.notice = "Session 日志已保存：" + saved
			}
		})
	}()
}

// saveExportFile writes one export next to the state directory, keeping the
// suggested name and refusing path separators from the bridge.
func (a *desktop) saveExportFile(filename string, content []byte) (string, error) {
	name := filepath.Base(filename)
	if name == "." || name == string(filepath.Separator) || name == "" {
		name = "dsh-session-export.zip"
	}
	dir := filepath.Join(a.stateDir, "exports")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	target := filepath.Join(dir, name)
	if err := os.WriteFile(target, content, 0o644); err != nil {
		return "", err
	}
	return target, nil
}
