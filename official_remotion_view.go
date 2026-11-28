package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

func remotionButton(c *ui.Context, label string, disabled bool) ui.Element {
	return ui.Button(c, label).Height(34).Padding(0, 12).Radius(12).Disabled(disabled)
}

func (a *desktop) remotionView(c *ui.Context) {
	s := &a.remotion
	if !s.Initialized && !s.Closed {
		a.remotionRefresh()
	}
	if s.Section == "" {
		s.Section = "project"
	}
	ui.Column(c).Fill().MinWidth(0).Children(func() {
		ui.Row(c).FillWidth().MinHeight(68).Padding(16, 24).Gap(8).AlignItems(ui.Center).Children(func() {
			appText(c, "Remotion").FontSize(20).FontWeight(500).Grow(1).MinWidth(0)
			if remotionButton(c, remotionText(c, "刷新", "Refresh"), s.Loading || s.Busy).Clicked() {
				a.remotionRefresh()
			}
			if remotionButton(c, remotionText(c, "新建视频", "New video"), s.Busy || s.Loading || s.Error != "" && len(s.Catalog.Templates) == 0).Clicked() {
				a.remotionSelect("new")
			}
		})
		if s.Error != "" {
			ui.Column(c).FillWidth().Padding(8, 24).Gap(8).Background(c.Theme().Danger.Alpha(.07)).Children(func() {
				appText(c, s.Error).FontSize(13).TextColor(c.Theme().Danger).Wrap().FillWidth().Selectable()
				if s.Selected != nil && !s.Archived && remotionButton(c, remotionText(c, "重新读取已保存版本", "Reload saved revision"), s.Busy).Clicked() {
					a.remotionSelect("reload")
				}
				if len(s.Catalog.Templates) == 0 && remotionButton(c, remotionText(c, "打开插件管理", "Open plugin manager"), false).Clicked() {
					a.panel = "plugins"
				}
			})
		}
		if s.Notice != "" {
			appText(c, s.Notice).Padding(8, 24).FontSize(13).TextColor(c.Theme().TextMuted).Wrap().FillWidth().Selectable()
		}
		if s.PendingSelection != "" {
			a.remotionDiscardBar(c)
		}
		if s.ConfirmAction != "" {
			a.remotionConfirmBar(c)
		}
		width, _ := c.Size()
		width = max(0, width-a.sidebarWidth(c)-a.rightbarColumnWidth(c))
		ui.Row(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
			if width >= 800 || s.Selected == nil && !s.Creating && s.Section == "project" {
				library := ui.Column(c).FillHeight().MinHeight(0).Padding(0, 16, 16).Gap(12)
				if width >= 800 {
					library.Width(260).Shrink(0)
				} else {
					library.Grow(1)
				}
				library.Children(func() { a.remotionLibrary(c) })
			}
			if width >= 800 || s.Selected != nil || s.Creating || s.Section != "project" {
				ui.Column(c).Grow(1).MinWidth(0).FillHeight().MinHeight(0).Children(func() {
					if width < 800 && remotionButton(c, remotionText(c, "返回工程库", "Back to projects"), s.Busy).Margin(4, 20).Clicked() {
						a.remotionSelect("library")
					}
					a.remotionSections(c)
					ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).TrackScroll(&s.Scroll).Children(func() {
						ui.Column(c).FillWidth().MaxWidth(880).Padding(20, 24, 40).Gap(16).Children(func() {
							switch s.Section {
							case "assets":
								a.remotionAssets(c)
							case "exports":
								a.remotionExports(c)
							case "jobs":
								a.remotionJobs(c)
							case "environment":
								a.remotionEnvironmentView(c)
							default:
								a.remotionEditor(c)
							}
						})
					})
				})
			}
		})
	})
}

func (a *desktop) remotionLibrary(c *ui.Context) {
	s := &a.remotion
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		for _, option := range []struct {
			archived bool
			zh, en   string
		}{{false, "工程库", "Projects"}, {true, "已归档", "Archived"}} {
			label := remotionText(c, option.zh, option.en)
			button := ui.ButtonBase(c.Key(label)).Height(34).Padding(0, 12).Radius(12).Center().Label(label).Disabled(s.Busy)
			if s.Archived == option.archived {
				button.Background(c.Theme().SurfaceHover)
			}
			button.Children(func() { appText(c, label).FontSize(14) })
			if button.Clicked() && s.Archived != option.archived {
				if s.Dirty {
					s.Error = remotionText(c, "请先保存更改，或重新选择工程并放弃更改。", "Save your changes or discard them before switching libraries.")
					continue
				}
				s.Archived, s.Selected, s.Creating = option.archived, nil, false
			}
		}
	})
	ui.TextInput(c, &s.Query).Label(remotionText(c, "搜索工程", "Search projects")).Placeholder(remotionText(c, "搜索工程标题", "Search project titles")).FillWidth().Height(36).FontSize(14)
	if s.Loading && len(s.Catalog.Projects) == 0 {
		small(c, remotionText(c, "正在读取工程…", "Loading projects…"))
	}
	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			rows := s.Catalog.Projects
			if s.Archived {
				rows = s.Catalog.ArchivedProjects
			}
			count := 0
			for _, project := range rows {
				if !strings.Contains(strings.ToLower(project.Title), strings.ToLower(strings.TrimSpace(s.Query))) {
					continue
				}
				count++
				row := ui.ButtonBase(c.Key(project.ID)).Column().FillWidth().MinHeight(64).Padding(12).Radius(12).Gap(4).Label(project.Title).Disabled(s.Busy)
				if s.Selected != nil && s.Selected.ID == project.ID {
					row.Background(c.Theme().SurfaceHover)
				}
				row.Children(func() {
					appText(c, project.Title).FontSize(14).FontWeight(500).FillWidth().Wrap()
					small(c, fmt.Sprintf("%ds · %s · r%d", project.Duration, project.Format, project.Revision)).FillWidth()
				})
				if row.Clicked() {
					a.remotionSelect(project.ID)
				}
			}
			if count == 0 && !s.Loading {
				appText(c, remotionText(c, "暂无匹配工程", "No matching projects")).FontSize(14).TextColor(c.Theme().TextMuted).Padding(20, 8).FillWidth().Wrap()
			}
		})
	})
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		if remotionButton(c, remotionText(c, "环境", "Environment"), false).Clicked() {
			s.Section = "environment"
		}
		if remotionButton(c, remotionText(c, "任务", "Jobs"), false).Clicked() {
			s.Section = "jobs"
		}
	})
}

func (a *desktop) remotionSections(c *ui.Context) {
	s := &a.remotion
	ui.Row(c).FillWidth().Padding(4, 20).Gap(4).Children(func() {
		for _, section := range []struct{ id, zh, en string }{{"project", "工程", "Project"}, {"assets", "素材", "Assets"}, {"exports", "导出", "Exports"}, {"jobs", "任务", "Jobs"}, {"environment", "环境", "Environment"}} {
			label := remotionText(c, section.zh, section.en)
			button := ui.ButtonBase(c.Key(section.id)).Height(36).Padding(0, 10).Radius(12).Center().Label(label)
			if s.Section == section.id {
				button.Background(c.Theme().SurfaceHover)
			}
			button.Children(func() { appText(c, label).FontSize(14) })
			if button.Clicked() {
				s.Section = section.id
			}
		}
	})
}

func (a *desktop) remotionEditor(c *ui.Context) {
	s := &a.remotion
	if s.Selected == nil && !s.Creating {
		appText(c, remotionText(c, "在 DSH 里把 React 工程做成视频", "Make a React project into a video")).FontSize(20).FontWeight(500).Wrap().FillWidth()
		appText(c, remotionText(c, "从工程库选择工程，或新建视频。保存后可上传素材、启动 Studio，并导出 MP4 或可编辑工程。", "Choose a project or create a video. Save it, upload assets, open Studio, then export MP4 or editable sources.")).FontSize(14).TextColor(c.Theme().TextMuted).Wrap().FillWidth()
		return
	}
	editable := !s.Busy && !s.Archived
	heading := remotionText(c, "新建视频", "New video")
	if s.Selected != nil {
		heading = s.Selected.Title
	}
	appText(c, heading).FontSize(20).FontWeight(500).Wrap().FillWidth()
	if s.Archived {
		small(c, remotionText(c, "归档工程只读。恢复后可编辑和导出。", "Archived projects are read-only. Restore this project to edit or export it.")).FillWidth().Wrap()
	}
	a.remotionSelectField(c, remotionText(c, "模板", "Template"), &s.Form.Template, []remotionChoice{{"title", remotionText(c, "标题卡", "Title card")}, {"product", remotionText(c, "产品介绍", "Product card")}, {"slideshow", remotionText(c, "图文轮播", "Slideshow")}}, editable)
	appText(c, remotionText(c, "标题 · 最多 72 字符", "Title · up to 72 characters")).FontSize(14)
	if ui.TextInput(c, &s.Form.Title).Label(remotionText(c, "视频标题", "Video title")).FillWidth().Height(38).Disabled(!editable).Changed() {
		s.Dirty = true
	}
	appText(c, remotionText(c, "正文 · 最多 360 字符", "Body · up to 360 characters")).FontSize(14)
	if ui.TextAreaBase(c, &s.Form.Body).Label(remotionText(c, "视频正文", "Video body")).FillWidth().MinHeight(120).MaxHeight(200).Padding(12).Radius(12).Border(.5, c.Theme().Border).Background(c.Theme().Background).FontSize(14).Disabled(!editable).Changed() {
		s.Dirty = true
	}
	a.remotionSelectField(c, remotionText(c, "画幅", "Format"), &s.Form.Format, []remotionChoice{{"landscape", remotionText(c, "横屏 16:9", "Landscape 16:9")}, {"portrait", remotionText(c, "竖屏 9:16", "Portrait 9:16")}, {"square", remotionText(c, "方形 1:1", "Square 1:1")}}, editable)
	ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
		appText(c, remotionText(c, "时长（秒，3–30）", "Duration (seconds, 3–30)")).FontSize(14).Grow(1).MinWidth(0).Wrap()
		if ui.TextInput(c, &s.Form.Duration).Label(remotionText(c, "视频时长", "Video duration")).Width(88).Height(36).Disabled(!editable).Changed() {
			s.Dirty = true
		}
	})
	if s.Dirty {
		small(c, remotionText(c, "有未保存更改；预览和导出使用已保存的修订。", "Unsaved changes; preview and render use the saved revision.")).FillWidth().Wrap()
	}
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		if remotionButton(c, remotionText(c, "保存工程", "Save project"), !editable || !s.Dirty && !s.Creating).Clicked() {
			a.remotionSave()
		}
		if s.Selected != nil {
			action, label := "archive", remotionText(c, "归档工程", "Archive project")
			if s.Archived {
				action, label = "restore", remotionText(c, "恢复工程", "Restore project")
			}
			if remotionButton(c, label, s.Busy || s.Dirty || s.running()).Clicked() {
				s.ConfirmAction, s.ConfirmID = action, s.Selected.ID
			}
		}
	})
	if s.Selected != nil && !s.Archived {
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			disabled := s.Busy || s.Dirty || !s.Catalog.Environment.Ready || s.running()
			if remotionButton(c, remotionText(c, "启动 Studio", "Start Studio"), disabled).Clicked() {
				a.remotionStart("preview")
			}
			if remotionButton(c, remotionText(c, "导出 MP4", "Render MP4"), disabled).Clicked() {
				a.remotionStart("render")
			}
		})
		if !s.Catalog.Environment.Ready {
			small(c, remotionText(c, "请先到“环境”准备官方渲染环境。", "Prepare the rendering environment in Environment first.")).FillWidth().Wrap()
		}
	}
}

type remotionChoice struct{ id, label string }

func (a *desktop) remotionSelectField(c *ui.Context, label string, value *string, choices []remotionChoice, enabled bool) {
	ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
		appText(c, label).FontSize(14).Grow(1)
		selected := *value
		for _, option := range choices {
			if option.id == *value {
				selected = option.label
			}
		}
		button := remotionButton(c, selected, !enabled).MinWidth(140).Label(label)
		button.Menu(func(menu *ui.Menu) {
			for _, option := range choices {
				if menu.Item(option.label).ID(option.id).Radio(option.id == *value).Disabled(!enabled).Chosen() {
					*value = option.id
					a.remotion.Dirty = true
				}
			}
		})
	})
}

func (a *desktop) remotionAssets(c *ui.Context) {
	s := &a.remotion
	if s.Selected == nil {
		small(c, remotionText(c, "请先保存并选择工程。", "Save and select a project first."))
		return
	}
	appText(c, remotionText(c, "素材", "Assets")).FontSize(20).FontWeight(500)
	small(c, remotionText(c, "最多 12 个素材，每个不超过 20 MB。支持 PNG、JPG、MP3、WAV、MP4；图片顺序决定轮播顺序。", "Up to 12 assets, 20 MB each. PNG, JPG, MP3, WAV and MP4. Image order controls slideshow order.")).FillWidth().Wrap()
	if remotionButton(c, remotionText(c, "上传素材", "Upload asset"), s.Busy || s.Dirty || s.Archived || len(s.Selected.Assets) >= 12).Clicked() {
		a.remotionPickAsset()
	}
	for _, asset := range s.Selected.Assets {
		ui.Column(c.Key(asset.ID)).FillWidth().Padding(12, 0).Gap(8).Children(func() {
			appText(c, asset.Name).FontSize(14).FontWeight(500).Wrap().FillWidth()
			small(c, asset.Kind+" · "+remotionBytes(asset.Bytes))
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				disabled := s.Busy || s.Dirty || s.Archived
				if asset.Kind == "image" {
					if remotionButton(c, remotionText(c, "前移", "Move earlier"), disabled).Label(remotionText(c, "前移素材 ", "Move earlier ") + asset.Name).Clicked() {
						a.remotionMoveImage(asset.ID, -1)
					}
					if remotionButton(c, remotionText(c, "后移", "Move later"), disabled).Label(remotionText(c, "后移素材 ", "Move later ") + asset.Name).Clicked() {
						a.remotionMoveImage(asset.ID, 1)
					}
				}
				if remotionButton(c, remotionText(c, "移除", "Remove"), disabled).Label(remotionText(c, "移除素材 ", "Remove asset ") + asset.Name).Clicked() {
					s.ConfirmAction, s.ConfirmID = "removeAsset", asset.ID
				}
			})
		})
	}
}

func (a *desktop) remotionJobs(c *ui.Context) {
	s := &a.remotion
	appText(c, remotionText(c, "任务", "Jobs")).FontSize(20).FontWeight(500)
	if len(s.Catalog.Jobs) == 0 {
		small(c, remotionText(c, "当前没有任务。任务记录保留到宿主重启，已保存工程和成品会保留。", "No jobs in this host. Job history lasts until restart; saved projects and renders remain.")).FillWidth().Wrap()
	}
	for i := len(s.Catalog.Jobs) - 1; i >= 0; i-- {
		job := s.Catalog.Jobs[i]
		ui.Column(c.Key(job.ID)).FillWidth().Padding(12, 0).Gap(8).Children(func() {
			appText(c, job.Kind+" · "+job.State).FontSize(14).FontWeight(500)
			appText(c, job.Stage).FontSize(14).Wrap().FillWidth()
			if job.ProjectID != "" {
				small(c, job.ProjectID+" · r"+strconv.Itoa(job.Revision)).FillWidth().Wrap()
			}
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if job.Kind == "preview" && job.State == "running" && remotionStudioURL(job.URL) {
					if remotionButton(c, remotionText(c, "打开 Studio", "Open Studio"), false).Clicked() {
						a.remotionOpenStudio(c, job.URL)
					}
				}
				if job.State == "running" && remotionButton(c, remotionText(c, "停止任务", "Stop job"), s.Busy).Clicked() {
					a.remotionCancel(job.ID)
				}
			})
			for _, line := range job.Lines {
				appText(c, line).FontSize(12).TextColor(c.Theme().TextMuted).Wrap().FillWidth().Selectable()
			}
		})
	}
}

func (a *desktop) remotionEnvironmentView(c *ui.Context) {
	s := &a.remotion
	env := s.Catalog.Environment
	appText(c, remotionText(c, "渲染环境", "Rendering environment")).FontSize(20).FontWeight(500)
	status := remotionText(c, "尚未准备", "Not ready")
	if env.Ready {
		status = remotionText(c, "已准备", "Ready")
	}
	appText(c, status+" · Remotion "+env.Version+" · Node "+env.Node).FontSize(14).Wrap().FillWidth()
	if env.Hint != "" {
		appText(c, env.Hint).FontSize(14).TextColor(c.Theme().TextMuted).Wrap().FillWidth()
	}
	appText(c, remotionText(c, "首次准备会下载官方 CLI 和渲染浏览器。此操作可能需要网络和较长时间，可在“任务”查看进度和取消。", "Preparation downloads the official CLI and rendering browser. It may need network access and take time. Monitor or cancel it in Jobs.")).FontSize(14).TextColor(c.Theme().TextMuted).Wrap().FillWidth()
	if remotionButton(c, remotionText(c, "准备官方渲染环境", "Prepare rendering environment"), s.Busy || s.running() || s.Loading || len(s.Catalog.Templates) == 0).Clicked() {
		a.remotionStart("prepare")
	}
}

func (a *desktop) remotionExports(c *ui.Context) {
	s := &a.remotion
	if s.Selected == nil {
		small(c, remotionText(c, "请选择已保存工程。", "Select a saved project."))
		return
	}
	appText(c, remotionText(c, "导出记录", "Exports")).FontSize(20).FontWeight(500)
	if remotionButton(c, remotionText(c, "下载可编辑工程 ZIP", "Download editable project ZIP"), s.Busy || s.Archived || s.Dirty).Clicked() {
		a.remotionPickDownload("source", "")
	}
	if len(s.Selected.Renders) == 0 {
		small(c, remotionText(c, "尚未导出 MP4。准备环境并保存工程后，在“工程”启动导出。", "No MP4 export yet. Prepare the environment, save the project and render it in Project.")).Wrap().FillWidth()
	}
	for _, render := range s.Selected.Renders {
		ui.Column(c.Key(render.ID)).FillWidth().Padding(12, 0).Gap(8).Children(func() {
			appText(c, fmt.Sprintf("r%d · %s", render.Revision, remotionBytes(render.Bytes))).FontSize(14).FontWeight(500)
			small(c, render.Created).FillWidth().Wrap()
			if render.Revision != s.Selected.Revision {
				small(c, remotionText(c, "这是较早修订的成品，修改后需重新导出。", "This render uses an earlier revision. Render again to include edits.")).Wrap().FillWidth()
			}
			if remotionButton(c, remotionText(c, "下载 MP4", "Download MP4"), s.Busy || s.Archived).Clicked() {
				a.remotionPickDownload("mp4", render.ID)
			}
		})
	}
}

func (a *desktop) remotionDiscardBar(c *ui.Context) {
	s := &a.remotion
	ui.Column(c).FillWidth().Padding(10, 24).Gap(8).Background(c.Theme().Warning.Alpha(.07)).Children(func() {
		appText(c, remotionText(c, "放弃当前未保存更改？", "Discard unsaved changes?")).FontSize(14).Wrap().FillWidth()
		ui.Row(c).Gap(8).Children(func() {
			if remotionButton(c, remotionText(c, "放弃更改并继续", "Discard and continue"), s.Busy).Clicked() {
				next := s.PendingSelection
				s.Dirty = false
				a.remotionSelect(next)
			}
			if remotionButton(c, remotionText(c, "继续编辑", "Keep editing"), false).Clicked() {
				s.PendingSelection = ""
			}
		})
	})
}

func (a *desktop) remotionConfirmBar(c *ui.Context) {
	s := &a.remotion
	message := remotionText(c, "确认归档工程？源码、素材和成品会完整保留。", "Archive this project? Sources, assets and renders will be retained.")
	if s.ConfirmAction == "restore" {
		message = remotionText(c, "确认恢复此工程？", "Restore this project?")
	}
	if s.ConfirmAction == "removeAsset" {
		message = remotionText(c, "确认移除此素材？后续导出将使用更新后的素材列表。", "Remove this asset? Future renders will use the updated asset list.")
	}
	ui.Column(c).FillWidth().Padding(10, 24).Gap(8).Background(c.Theme().Warning.Alpha(.07)).Children(func() {
		appText(c, message).FontSize(14).Wrap().FillWidth()
		ui.Row(c).Gap(8).Children(func() {
			if remotionButton(c, remotionText(c, "确认操作", "Confirm"), s.Busy).Clicked() {
				a.remotionConfirm()
			}
			if remotionButton(c, remotionText(c, "取消操作", "Cancel"), s.Busy).Clicked() {
				s.ConfirmAction, s.ConfirmID = "", ""
			}
		})
	})
}

func remotionBytes(value int64) string {
	if value >= 1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(value)/(1024*1024))
	}
	return fmt.Sprintf("%.1f KB", float64(value)/1024)
}
