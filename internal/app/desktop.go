package app

import (
	"context"
	"encoding/json"
	"maps"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/features/conversation/attachmentdrop"
	"dsh-mygo/internal/host/dsh"
	"dsh-mygo/internal/ui/contextmenus"
	"dsh-mygo/internal/ui/entrycustom"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

type interactionChoice struct{ ID, Label string }

type interaction struct {
	ID, Label, Text string
	ToolName        string
	Choices         []interactionChoice
	Questions       []questionForm
	Page            int
	Notice          string
	// Timed questions carry a Host countdown: attachWait supplies the first
	// remaining duration, and the Client rejects the wait at zero.
	Timed, Continued, Held, Engaged bool
	Deadline                        time.Time
	Remaining                       time.Duration
	countdown                       *time.Timer
	Minimized, Hidden               bool
	Submitting                      bool
}

type desktop struct {
	ctx                                    context.Context
	window                                 *mygo.Window
	runtimeUI                              func(func()) // synchronous UI-owner dispatcher for headless hosts
	store                                  *workspace.Store
	client                                 *dsh.Client // selected project's connection, if ready
	runtimes                               map[string]*projectRuntime
	runtimeDir, node, stateDir             string
	providerEnv                            bool
	permissionMode                         string
	storageError, notice                   string
	fileActions                            fileActionState
	projects                               []workspace.Project
	project                                workspace.Project
	sessions                               []dsh.Session
	sessionID, sessionTitle                string
	transcript                             transcript
	sessionMeta                            sessionMeta
	sessionMetas                           map[string]*sessionMeta
	expanded                               map[string]bool
	pending                                map[string]*interaction
	running                                map[string]bool
	sending                                map[string]bool
	timeline                               ui.ListState
	selectRevision                         uint64
	opening, connecting, picking, stopping bool
	draft, savedDraft                      string
	composerState                          *composerDraft
	draftTimer                             *time.Timer
	draftRevision                          uint64
	focusInput                             bool
	composerFocused                        bool
	composerComposing                      bool
	stopEscape                             officialStopShortcutState
	paletteOpen                            bool
	query                                  string
	highlight                              int
	commandList                            ui.ListState
	sidebarCollapsed, tasksExpanded        bool
	narrowExpanded                         bool
	sidebarWidthPref                       sidebarWidthState
	sidebarDrag                            sidebarDragState
	sidebarMotion                          sidebarMotionState
	shortcuts                              officialShortcutState
	welcomeDismissed, launchedWithProject  bool
	contextMenus                           *contextmenus.Registry
	bridge                                 *shellBridge
	moreMenuOpen                           bool
	moreSubmenu                            string
	statDialog                             string
	contextMeterOpen                       bool
	hoveredTurnMark                        int
	onboardingStep                         int
	onboardingEnteredStep                  int
	onboardingIconsStarted                 map[string]bool
	onboardingMotion                       bool
	onboardingPurpose                      string
	onboardingProcessMode                  string
	pinnedSessions                         map[string]bool
	pinnedOrder                            []string
	archivedSessions                       map[string]bool
	sessionNames                           map[string]string
	sessionMenu                            string
	renaming                               string
	renameDraft                            string
	renameSessionID                        string
	workspaceSort                          string
	showArchived                           bool
	completedSessions                      map[string]bool
	failedSessions                         map[string]bool
	onboardingPreview                      bool
	modelPicker                            modelPickerState
	titleMenuOpen                          string
	pins                                   *entrycustom.Pins
	welcomePage                            string
	modelLabel                             string
	previewDiff                            *editor.DiffState
	activeTab, panel, runtimeConfigTab     string
	previewTitle, previewText              string
	previewOpen                            bool
	previewScroll                          ui.ScrollState
	images                                 map[string]ui.ImageSource
	imagePending                           map[string]bool
	imageErrors                            map[string]string
	markdownOptions                        *markdown.Options
	workspaceSessions                      map[string][]dsh.Session
	workspaceExpanded                      map[string]bool
	workspaceCollapsed                     map[string]bool
	workspaceSearching                     bool
	workspaceQuery                         string
	nativeWorkspace                        nativeWorkspaceState
	remotion                               remotionState
	nativeWorkspaces                       *nativeWorkspaceServices
	nativeUiSession                        *nativeUiSessionService
	sidebarFiles                           map[string]*sidebarFilesPane
	composerFiles                          map[string][]*composerAttachment
	composerDrag                           *attachmentdrop.Tracker
	hostDisplay                            hostDisplayPreferences
	hostDisplayLoaded                      bool
	hostDisplayError                       string
	nativeTransparencyAtLaunch             bool
	nativeOpacityAtLaunch                  int
	nativeSidebarOnlyAtLaunch              bool
	requestedSession                       string
	sendAfterOpen                          bool
	selectionAfterOpen                     func()
	admin                                  administration
	plugins                                pluginState
	nativePlugins                          nativePluginsState
	schedule                               scheduleState
	settings                               settingsState
	permissionGate                         permissionGateState
	modelEditor                            modelEditorState
	account                                accountState
	platform                               platformWindowState
	rightbar                               rightbarDesktopState
	detachedRightbar                       *rightbarNativeWindow
	team                                   teamState
	analyticsLaunched                      bool
	trajectoryLog                          trajectoryLogState
	trajectoryOlder                        []transcriptMessage
	trajectoryHasMore                      bool
	trajectoryLoading                      bool
	trajectoryError                        string
	trajectorySession                      string
	toolSchemas                            map[string]json.RawMessage
	toolSchemaLoading                      map[string]bool
	toolSchemaError                        map[string]string
	nativeTheme                            *nativeThemeService
	nativeResources                        *nativeResourceService
	nativeLayout                           *nativeLayoutService
	nativeConfigForms                      *nativeConfigFormsService
	nativeShortcutProvider                 *nativeShortcutsService
	nativeMainPanelKey                     string
	restartMu                              sync.Mutex
	hostStarts                             sync.WaitGroup
	restartClients                         []*dsh.Client
	hostsClosing                           bool
	nativeRightbarDispose                  func()
	workspacePickerOpen                    bool
	fileContextOpen                        bool
	fileContextPath                        string
	sessionCatalog                         *nativeSessionCatalog
	workspacePickerPath                    string
	nativeShortcutsMu                      sync.Mutex
	pluginShortcuts                        map[string]nativePluginShortcut
	appUpdate                              appUpdateState
	pendingAppUpdate                       *appUpdateManifest
	openAppIcons                           map[string]ui.ImageSource
	openAppIconLoading                     map[string]bool
	openingEvents                          []dsh.Event
	// shellEstablished records that this window already showed the application
	// shell for a connected workspace. The startup screen belongs to the first
	// connection only: releasing a workspace's connection to switch away must
	// reconnect in place instead of replacing the window with 「正在启动 DSH…」.
	// The official client switches workspaces inside its one window (ui-workspace
	// Rows.tsx ProjectRow onClick={onToggle}; apps/desktop main.ts creates the
	// main window once), so a switch reads as a state change, never a relaunch.
	shellEstablished bool
}

func (a *desktop) closeRuntime() {
	// The application context and UI loop have stopped before this finalizer.
	a.restartMu.Lock()
	a.hostsClosing = true
	a.restartMu.Unlock()
	a.closeNativePlugins()
	a.hostStarts.Wait()
	a.disposeConnectorAccountUI()
	a.remotionClose()
	a.disposeRightbar()
	if a.nativeResources != nil {
		a.nativeResources.Dispose()
	}
	a.disposeBrowserStorage()
	a.closePlatformView()
	a.resetAccountBonuses()
	if a.admin.client != nil {
		_ = a.admin.client.Close()
	}
	if a.account.timer != nil {
		a.account.timer.Stop()
	}
	if a.draftTimer != nil {
		a.draftTimer.Stop()
	}
	for _, p := range a.runtimes {
		if p.client != nil {
			_ = p.client.Close()
		}
	}
}

func (a *desktop) isRunning() bool { return a.running[a.sessionID] }

func (a *desktop) flushDraft() bool {
	a.draftRevision++
	if a.draftTimer != nil {
		a.draftTimer.Stop()
		a.draftTimer = nil
	}
	state := a.composerDraftState()
	snapshot := a.composerDraftSnapshot()
	if a.store != nil && state.owner.path != "" && !composerSnapshotsEqual(state.saved, snapshot) {
		if err := a.store.SetComposerDraft(state.owner.path, state.owner.session, snapshot); err != nil {
			a.notice = "保存草稿失败：" + err.Error()
			return false
		}
	}
	state.saved, a.savedDraft = snapshot, snapshot.Text
	state.bySession[state.owner] = snapshot
	return true
}

func (a *desktop) scheduleDraft() {
	a.draftRevision++
	revision := a.draftRevision
	if a.draftTimer != nil {
		a.draftTimer.Stop()
	}
	a.draftTimer = time.AfterFunc(750*time.Millisecond, func() {
		a.window.Update(func() {
			if revision == a.draftRevision {
				a.flushDraft()
			}
		})
	})
}

func (a *desktop) pickProject() {
	if a.picking || a.store == nil {
		return
	}
	if a.hasWorkspacePickerContributions() {
		a.openWorkspacePicker()
		return
	}
	a.pickProjectOS()
}

// pickProjectOS opens the native directory chooser.
func (a *desktop) pickProjectOS() {
	if a.picking || a.store == nil {
		return
	}
	a.picking = true
	defaultPath := a.workspacePickerPath
	if defaultPath == "" {
		defaultPath = a.project.Path
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: a.window, Title: "选择项目文件夹", Directory: true, DefaultPath: defaultPath,
		})
		a.window.Update(func() {
			a.picking = false
			if err != nil {
				a.notice = err.Error()
			} else if len(paths) > 0 {
				a.selectProject(paths[0])
			}
		})
	}()
}

func (a *desktop) selectProject(path string) {
	if a.store == nil || path == a.project.Path || !a.flushDraft() {
		return
	}
	p, err := a.store.Activate(path)
	if err != nil {
		a.notice = "选择项目文件夹失败：" + err.Error()
		return
	}
	if p.Path == a.project.Path {
		return
	}
	a.projects = a.store.Snapshot().Projects
	a.project = p
	a.schedule = scheduleState{}
	a.selectionAfterOpen = nil
	a.invalidateModelCatalog()
	a.settings.permissionsLoaded, a.settings.presetsLoaded = false, false
	a.sendAfterOpen = false
	a.restoreProjectComposerDraft(p)
	a.notice = ""
	// A switch away from a connected workspace keeps the shell: reconnect
	// reports its own connecting state in place (view.go awaitingStartup).
	if a.client != nil {
		a.shellEstablished = true
	}
	a.sessions = nil
	a.sessionID, a.sessionTitle = "", ""
	a.opening, a.connecting, a.stopping = false, false, false
	a.client = nil
	a.refreshNativeSessionCatalog()
	a.transcript.set(nil)
	a.sessionMeta.reset()
	a.modelLabel = ""
	a.markdownOptions = nil
	a.previewOpen = false
	a.openingEvents = nil
	a.panel = ""
	a.selectRevision++
	a.reconnect()
}

// awaitingStartup reports whether the window must show the startup screen
// instead of the shell. Only the window's first connection uses it: once a
// workspace connected, switching workspaces reconnects in place, and the
// conversation area reports the connection (emptySession's 正在连接 DSH).
func (a *desktop) awaitingStartup() bool {
	return a.client == nil && a.window != nil && a.project.Path != "" && !a.shellEstablished
}

func (a *desktop) withSelectionSession(action func(string, *dsh.Client)) {
	if a.sessionID != "" {
		action(a.sessionID, a.client)
		return
	}
	if a.client == nil {
		a.settings.error = "当前没有打开项目，已停止连接 DSH 运行时。"
		return
	}
	if a.opening {
		a.settings.error = "正在打开项目，请稍候。"
		return
	}
	a.selectionAfterOpen = func() { action(a.sessionID, a.client) }
	a.openSession("")
}

func (a *desktop) newSession() {
	a.openSession("")
}

func (a *desktop) loadProject() {
	a.refreshSessionList()
	if a.nativeWorkspace.sidebar.createIn == a.project.Path {
		a.nativeWorkspace.sidebar.createIn = ""
		a.newSession()
		return
	}
	if a.requestedSession != "" {
		id := a.requestedSession
		a.requestedSession = ""
		a.openSession(id)
		return
	}
	if a.project.SessionID != "" {
		a.openSession(a.project.SessionID)
	}
}

func (a *desktop) refreshSessionList() {
	client, path := a.client, a.project.Path
	if client == nil || path == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
		defer cancel()
		sessions, err := client.List(ctx, path)
		a.window.Update(func() {
			if a.client != client || a.project.Path != path {
				return
			}
			if err != nil {
				a.notice = "刷新会话列表失败：" + err.Error()
			} else {
				a.sessions = sessions
				a.refreshNativeSessionCatalog()
				for _, session := range sessions {
					if session.ID == a.sessionID {
						a.sessionTitle = session.Title
						break
					}
				}
				if a.workspaceSessions == nil {
					a.workspaceSessions = map[string][]dsh.Session{}
				}
				a.workspaceSessions[path] = sessions
			}
		})
	}()
}

func (a *desktop) openSession(id string) {
	a.openSessionWithPreset(id, "", nil, nil)
}

func (a *desktop) openSessionWithPreset(id, agentPreset string, afterOpen func(), onFailure func(string)) {
	client, path := a.client, a.project.Path
	if client == nil || path == "" {
		if onFailure != nil {
			onFailure("当前没有打开项目，请先连接一个项目。")
		}
		return
	}
	if a.opening {
		if onFailure != nil {
			onFailure("正在打开项目，请稍候。")
		}
		return
	}
	if !a.flushDraft() {
		if onFailure != nil {
			onFailure(a.notice)
		}
		return
	}
	parentID := a.team.parents[id]
	var archived map[string]bool
	if id == "" {
		a.loadSessionState()
		archived = maps.Clone(a.archivedSessions)
	}
	a.opening = true
	a.openingEvents = nil
	a.selectRevision++
	revision := a.selectRevision
	a.notice = ""
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 25*time.Second)
		defer cancel()
		var session dsh.Session
		var err error
		if id == "" {
			var reusableID string
			if sessions, listErr := client.List(ctx, path); listErr == nil {
				for _, candidate := range sessions {
					if !candidate.Blank || archived[candidate.ID] || candidate.Origin == "subagent" || filepath.Clean(candidate.CWD) != filepath.Clean(path) {
						continue
					}
					if agentPreset != "" && candidate.AgentPreset != "" && candidate.AgentPreset != agentPreset {
						continue
					}
					reusableID = candidate.ID
					break
				}
			}
			session, err = client.CreateNamedWithPreset(ctx, path, reusableID, agentPreset)
		} else if parentID != "" {
			session, err = client.OpenSubagent(ctx, parentID, id, path)
		} else {
			session, err = client.Open(ctx, path, id)
		}
		a.window.Update(func() {
			if a.client != client || a.selectRevision != revision {
				return
			}
			a.opening = false
			if err != nil {
				a.openingEvents = nil
				a.notice = "打开会话失败：" + err.Error()
				a.sendAfterOpen = false
				a.selectionAfterOpen = nil
				if onFailure != nil {
					onFailure(a.notice)
				}
				return
			}
			if !a.activateComposerSession(session.ID, id == "") {
				a.sendAfterOpen = false
				a.selectionAfterOpen = nil
				if onFailure != nil {
					onFailure(a.notice)
				}
				return
			}
			a.showSession(session)
			if parentID == "" {
				if err := a.store.SetSession(path, session.ID); err != nil {
					a.notice = "保存当前会话失败：" + err.Error()
				} else {
					a.project.SessionID = session.ID
				}
			}
			a.refreshSessionList()
			if next := a.selectionAfterOpen; next != nil {
				a.selectionAfterOpen = nil
				next()
			}
			if afterOpen != nil {
				afterOpen()
			}
			if a.sendAfterOpen {
				a.sendAfterOpen = false
				a.send()
			}
		})
	}()
}

func (a *desktop) send() { a.sendWithGesture(false) }
func (a *desktop) sendWithGesture(accelerated bool) {
	client, id := a.client, a.sessionID
	// Capture the semantic draft before prompt.ts:76-79 trims its outer
	// ECMAScript whitespace. Acceptance must clear that revision, not compare
	// the display projection against the normalized transport string.
	promptSnapshot := a.composerPromptText()
	displaySnapshot := a.draft
	semanticSnapshot := a.composerDraftSnapshot()
	prompt := strings.TrimFunc(promptSnapshot, composerWhitespace)
	if a.composerUploadsPending() {
		a.notice = "附件上传失败，请重试或删除后再发送"
		if a.composerUploading() {
			a.notice = "附件上传中，请稍候"
		}
		return
	}
	receipts := a.readyComposerReceipts()
	if client == nil || (prompt == "" && len(receipts) == 0) || a.opening || a.sending[id] {
		return
	}
	if id == "" {
		a.sendAfterOpen = true
		a.openSession("")
		return
	}
	path := a.project.Path
	mode := a.inputDeliveryMode(accelerated)
	a.trackProductEvent("send_button_click", a.sendAnalyticsAttributes(id, mode))
	a.notice = ""
	a.sending[id] = true
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
		defer cancel()
		err := client.SendWithAttachments(ctx, id, prompt, mode, receipts)
		a.window.Update(func() {
			r := a.runtimes[path]
			if r == nil || r.client != client {
				return
			}
			delete(a.sending, id)
			if err != nil {
				if a.project.Path == path {
					a.notice = "发送消息失败：" + err.Error()
				}
				return
			}
			if a.project.Path == path && a.sessionID == id {
				if a.clearAcceptedComposerDraft(displaySnapshot, promptSnapshot) {
					a.flushDraft()
					a.focusInput = true
				}
			} else {
				a.clearStoredComposerDraft(path, id, semanticSnapshot)
			}
			a.clearComposerAttachments(id)
		})
	}()
}

func (a *desktop) stop() {
	client, id := a.client, a.sessionID
	if client == nil || id == "" || !a.isRunning() || a.stopping {
		return
	}
	a.stopping = true
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
		defer cancel()
		err := client.Cancel(ctx, id)
		a.window.Update(func() {
			a.stopping = false
			if err != nil && a.client == client {
				a.notice = "中断未被确认：" + err.Error()
			}
		})
	}()
}
