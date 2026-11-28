# 缺口审计（2026-11-24 复核版）

这份表按**代码实测**重写：上一版的「缺失/部分」有相当一部分已被后续工作补掉（托盘、后台任务、交付卡、反馈、计划、子智能体、右栏面板、会话面板、文件拖拽…），旧文档没有回写。
规则：每条都要有 `文件:行` 证据；没有证据的写「待核」。

## 0. 名词

| 词 | 指什么 | 源码位置 |
|---|---|---|
| **DSH 本体** | Host 运行时 + `packages/client/*` 那套界面 + `apps/web`。界面本身属于这里 | `.research/upstream/dsh-full/packages` |
| **官方桌面端** | Electron 外壳 `@deepseek-ai/dsh-desktop`：把本体界面装进窗口，另加 `renderer/` 的欢迎页/登录加载页/更新弹窗与窗口材质 | `.research/upstream/dsh-full/apps/desktop` |
| **Tauri / 第三方** | 本机第三方客户端：`E:\DSH-Tauri` 0.33.0、`DSH Desktop 0.11.1`（DataElement）。不作参照 | 本机安装目录 |

规则：下文表头写「本体」就指第一行；只有明确写「桌面端」时才指 Electron 外壳。不把 Tauri 叫官方。

## 1. 已完成（做过且通过测试/GUI）

| 本体能力 | 我们的证据 | 本体源码 |
|---|---|---|
| 关窗隐藏 + 托盘 | `official_tray.go:85`（`mygo.NewTray`）、`official_window.go:415,424`（`window.Hide`） | `apps/desktop/README.zh.md:76,78`、`main.ts` tray |
| 后台任务分栏 | `official_jobs_panel.go`（整页；进行中/已结束/流式输出） | `ui-jobs/src/client/JobsSection.tsx` |
| 改动文件 / 交付文件卡 | `official_stream_turn.go:325`（`changedFilesCard`）、`official_deliverables.go:774` | `ui-deliverables/src/client/{ChangedFiles,Deliverables}.tsx` |
| Like/Dislike + 反馈弹窗 | `official_feedback.go:18,602`（`messageFeedbackActions`、`feedbackOverlay`） | `ui-message-feedback/src/client/*` |
| 计划模式 chip + 占位符 | `official_plan.go:31`、`official_conversation.go:336`；占位符 `描述你的任务以生成计划` = `ui-conversation/src/client/locales.ts:7` | `ui-plan/src/client/*` |
| 子智能体导航/面包屑 | `official_subagent_nav.go`（`OpenSubagent` 路由） | `ui-subagent/src/client/*` |
| 右栏浏览器/终端/文档预览面板 | `official_browser_panel.go`、`official_terminal_panel.go`、`official_document_preview.go` | `ui-sidebar-{browser,terminal,documentpreview}` |
| 会话面板底座 | `official_session_panel.go` | `ui-session-panel/src/client/*` |
| 账号菜单快捷键座 | `accountSettingsShortcut`（`Ctrl+Alt+,`，`official_account.go:527-553`） | `ui-settings-account/src/client/AccountMenu.tsx:70-71` |
| 引导页 40px 标题条 | `official_onboarding.go:264`（`titleStripOn(c, palette.background)`） | `apps/desktop/src/welcome-window.ts:36` |
| 登录失败可重试 | `official_account.go:592` | `ui-settings-account/README.zh.md:2` |
| `@` 会话候选 | `official_input_test.go:821`（`TestTriggerSessionCandidatesFilterAndMention`）+ trigger 实现 | `ui-reference/src/client/index.ts:100-145` |
| `/` Host 命令 | `hostSlashCandidates`（`official_input_test.go:659` 起覆盖） | `ui-commands/src/client/presentation.ts:1-86` |
| 思考行吸顶 + 流式渐隐 | `richview.go` `reasoningView`（`.Sticky().Top(0)`、48px `LinearGradient`） | `ReasoningRow.module.css:15-22,59-66` |
| 过程头「已完成，用时 X」 | `processTitle`（`official_stream_turn.go:166-184`） | `TurnProcessNodeView.tsx:22-33` |
| 操作行悬停显示 + 时钟随行 | `richview.go` `userNodeView`/回合尾 `reveal` | `MessageIconActions.tsx:46-90` |
| 预设「新任务默认」 | `official_settings_presets.go:108` | `ui-agent-preset` |
| 统计胶囊 + 两个官方弹层 | `official_footer.go`、`official_stat_dialog.go` | `StatsPills.tsx`、`stat-dialog.module.css` |
| ContextMeter | `official_context_meter.go` | `ContextMeter.tsx/.module.css` |
| 轮次导航条 | `official_turn_navigator.go`（10px 节拍、6px 内缩、活动刻度、`MaskLinearGradient` 淡出、hover 预览） | `TurnNavigator.tsx/.module.css` |
| 输入栏结构/尺寸/顺序 | `official_conversation.go:306-336`（4/8/8、gap 12、`+ → 计划 → 权限`） | `InputBar.module.css:271-330` |
| 文件页（树/预览/重读/按会话隔离） | `official_files_page.go`、`internal/sidebarfiles/*` | `ui-sidebar-files/*`、`face.ts` |

| 设置四个专页 | `official_settings_terminal.go`、`official_settings_agent_loop.go`、`official_settings_subagent.go`、`official_settings_web_search.go`（含官方指南链接） | `ui-settings-{shell,agent-loop,subagent,web-search}` |
| 权限菜单四套图标 | `official_settings.go:1576-1650` + `official_settings_menu.go:108-171`：28px、`max-width:220`、120ms chevron 旋转 | `PermissionSelect.tsx:30-40,185-192` + `.module.css:1-19,78-101` |
| 模型菜单行尾勾 | `official_model_picker.go:260-277`：条目 34px/padding 5 7/radius 12，选中不画底、行尾 14px 勾 | `ModelSelect.module.css:251-267,284-288,331-341` |
| 模型设置首启 setup 卡 | `official_settings_models.go:236-345,1390-1460` + `settingsState.modelSetupDismissed` | `ModelsSection.tsx:172-185,365-368,436-457` + `store.ts:341-347` |
| 打开当前工作区走桥接 | `official_conversation.go` `openWorkspacePath`：`os.Stat` → `bridge.OpenIn.Open` → `Shell.OpenPath` 兜底 | `ui-open-in-app` workspace 控件 |
| 终端/diff 工具卡 | `official_stream_tools.go` `terminalToolBody`/`diffToolBody`/`genericToolBody` | `TerminalBlock.tsx`、`DiffBlock.tsx` |

| 右栏标签注册表 | `official_rightbar.go:378,460,524`：四类型注册（文件10/终端20/浏览器30/文档40）、chip 三态、条末控制、浏览器工具条、终端/文档错误行 | `ui-sidebar-right/src/client/index.ts:233-264`、`ui-dockkit/.../dockkit.module.css:239-250,357-391` |
| 会话面板「环境」分栏 | `official_session_panel.go:132,287,357,387,463`：28×28 开关、top12/right8/280 浮层、环境/工作目录分栏 | `SessionPanel.tsx`、`SessionPanel.module.css:12-236`、`ProjectRow.tsx:21-51` |
| action-cards 卡片 | `official_action_cards.go`（围栏/准入/折叠/框架/后备）、创建卡 `official_creation_cards.go`、插件推荐卡 `official_plugin_recommendations.go` | `ui-action-cards/src/client/{Card.tsx,registry.ts,mount.ts}`、`Card.module.css:1-7` |
| skill 工具行 | `official_skill_row.go` + `installSkillToolRow` 覆盖 tool-call 键 | `SkillRow.tsx:29-174`、`SkillRow.module.css:1-215` |
| 读取/搜索/网页工具卡 | `official_read_block.go`（行号 gutter、8 行头尾折叠、`显示 X / Y 行`、复制）、`official_search_block.go`（matches/paths、文件分组折叠、尾部文件头恢复、截断脚注）、`official_web_block.go`（answer+编号来源/摘要/日期/截断/`HTTP {code}`/空态）；分派 `official_stream_tools.go:36-52`；测试 `official_tool_cards_test.go` | `ReadBlock.tsx:69-150`、`SearchBlock.tsx:177-281`、`WebBlock.tsx:144-196`、渲染位 `ToolRow.tsx:359-409` |
| 插件 `shell.overlay` 渲染位 | `nativePluginOverlayRuntimes`/`nativePluginOverlays`（`native_plugins_integration.go`）+ `view.go` 末尾 `ui.Overlay` 链；测试 `official_native_overlay_test.go`。`ctx.hostCall` 默认返回 Promise（`engine.go:604-617`），阻塞模式只是 `SyncHostCalls` 的降级开关，`internal/nativeplugin/hostcall_test.go` 有覆盖 | `ui-slots` 的 `shell.overlay` 席位、`[np:113-114]` |
## 2. 本轮补齐（2026-11-25，代码 + 定向测试；GUI 见 §4）

| # | 项 | 差距 | 本体源码 |
|---|---|---|---|
| P1 | 附件/拖放 | 已补齐：`official_composer_attachments.go` 局部滚动状态按 desktop/session 隔离，真实布局宽度与 1px 边缘容差控制 24px 左右箭头；翻页距离 `max(可用宽度-64,200)`；新附件跳到末端、旧草稿从起点；滚轮横移不带动对话。测试 `official_input_test.go` 78 项；原生脚本 `scripts/test-attachment-rail-desktop.mjs` | `ui-attachment/src/client/AttachmentRail.tsx:39-54,136-168` |
| P5 | 读取/搜索/网页工具卡残差 | 已补齐：`official_stream_read_highlight.go` 真正分词高亮（跨行注释、未知语言纯文本回退）；`presentation.go`/`official_stream_ptc.go` 解码 `tool/ptc-dispatch-start|tool/ptc-dispatch` 与 `parentCallId`，嵌套 read 走 generic；`official_stream_image_gallery.go` 复用 `attachmentView` 画廊（原始尺寸/适应/关闭）。bridge 增加两个 PTC 事件与 `event.data.content` 附件 sidecar（`internal/dsh/presentation.mjs`）。测试 `official_stream_cards_test.go` 14 项 | `ReadBlock.tsx:69-150`、`ImageGallery.tsx` |

| P7 | action-cards 决定通道 | 已接通：`internal/dsh/native_actions.mjs` 复刻 Host 服务，`administration.mjs` 增 `actionCards/view|act`、`pluginRecommendations/describe`；`official_action_cards.go` 的 act 走真实 Host，`presentation.go` 折叠 `action-cards/decision` 到卡片行；`official_stream_workflow_decision_test.go` + `TestHostActionCardRoutesOnInstalledSDK`（真实 SDK：空 view、未知卡 refused、describe refused） | `Card.tsx:130-157`、`mount.ts:24-56`、`registry.ts:67-108` |
| P8 | workflow-run 数据源 | 已接通：bridge 转发四类 `tool-workflow/*` 事件，`official_workflow_run_stream.go` 按 `workflowui.Apply/Project` 折叠成 `workflow-run` 行并接 `ChatNodeWorkflowRun`，渲染用既有 `workflowRunPanel`；测试 `TestTranscriptFoldsWorkflowRunRecords` | `WorkflowRunPanel.tsx:206-489`、`workflow-definition.ts:154-197` |
| P9 | 文件动作挂载 | 当前注册表按 `session`/`workspace` scope 扁平取项，`Run` 只接收 `Session`；缺可捕获 path/url/media 的 `file`/`image` target、贡献动态 resolve、右键与键盘 trigger props；先挂文件树行可使已有 `fileActionItems`/`runFileAction` 可达，之后再接交付卡与图片 | `internal/contextmenus/contextmenus.go:17-56`、`internal/sidebarfiles/render.go:271-348`、`official_file_actions.go:118-210`；官方 `ui-context-menu/types.ts:27-45,85-102`、`ui-sidebar-files/FileNavigator.tsx:175,252-264`、`ui-file-actions/context-menus.tsx:48-107` |
| P10 | 右栏标签细节 | 已补齐：`official_rightbar.go`/`_state.go` 独立 tab occurrence 与 add/select/每 chip close，最后一项折叠，按 desktop/项目/会话隔离；`_guide.go` GuideBody 入口；`official_browser_panel.go` 每 tab 独立 WebView（Untrusted、真实 back/forward/reload/关闭/popup→tab）；`official_document_preview.go` 每资源独立内容/换行/滚动。37 项定向测试。**终端**：`internal/dsh/native_profile.mjs` 挂载官方 `@deepseek-ai/dsh-api-terminal-controller`（复用 base 的 subprocess/sandboxPolicy/workingDirectory），`official_terminal_connection.go` 消费官方 `terminal/attach` 双向流（snapshot/output/state/ack，输入序列与 resize 走同一 uplink），`administration.mjs` 先开 `terminal/retain` 窗口 hold（防止 2 小时无人值守回收），`official_terminal_panel.go` 用 MyGo 原生终端渲染；create/shells/list/close 走真实 unary Remote。真 SDK 测试 `TestInstalledSDKTerminalAttach` 覆盖真实 shell 输入、resize、断开重连、关闭；GUI 脚本 `scripts/test-terminal-desktop.mjs` 覆盖指南→原生终端→键盘输入→关闭→重开，证据 `.research/terminal-evidence/{03-terminal-output,04-terminal-reopen}.png`。 | `ui-dockkit/.../TabPanel.tsx:292-459`、`ui-sidebar-right/README.zh.md:52,123-131`、`packages/api/terminal-controller/src/index.ts:93-122` |
| P11 | skill 行 inspect | 已补齐：`official_skill_row_inspect.go` 注入真实 inspect 回调，点击「查看」打开现有 `previewView`，展示本次调用 id/参数/结果/meta，关闭后保留展开；测试 `TestSkillInspect*` 与原生脚本检查。 | `SkillRow.tsx:76-86,164-169` |
| P12 | 创建卡未开始/已安装分支 | 已补齐：`official_creation_cards.go` 按官方 `create/dismiss/cancel/undo/restore` 渲染，读取真实 `actionCards/view` 的 `transcript.CardPhase`/decision 与 UUID message id；create payload `{slot,customLocation?}`；未拿到 recorded decision 不显示 installed。测试 `official_action_cards_host_test.go` | `ui-creation-recommendations/src/client/Card.tsx:69-160` |
| P13 | 插件推荐卡目录文案 | 已补齐：`official_plugin_recommendations.go`/`_directory.go` 直接走 `pluginRecommendations/describe(session, UUID)`，按 available/refused/error 渲染真实标题与说明；`listBundles` 仅用于详情跳转；目录刷新不覆盖 durable 结局。测试 `official_plugin_recommendations_directory_test.go`（含 4 种 refused、重试、刷新） | `ui-plugin-recommendations/src/client/Card.tsx:70-160` |
| 凭据遮挡 secret-mask | `official_secret_mask.go`：`credential-formats.ts:67-100` 的 25 个前缀格式（RUN/BOUNDED/SK/GOOGLE 校验）、保留前 8 字符逐字 `*`（`credential-masks.ts:10,30-37`）、KEY_BLOCK 保留 BEGIN/END；用户气泡按 `secretTextFor` 遮挡、操作行眼睛按钮切换（`SecretText.tsx:48-65`）；测试 `official_secret_mask_test.go` | `ui-secret-mask/src/client/{credential-formats,credential-masks,SecretText}.ts*` |
| P14 | secret-mask 残差 | 已补齐：`official_secret_mask_view.go` 逐值内联遮挡，等宽字体、眼睛紧贴每段值尾、独立局部 `ui.Local`；值变化/消息/会话切换/卸载后重新遮挡；复制与模型输入保留原文。测试 `TestSecretMask`（独立揭示、复制原文、重遮挡、键盘、CRLF 私钥） | `SecretText.tsx:28-38`、`credential-masks.ts:31-34` |
| 连接器账号区块 connector-account | `official_connector_account.go`：Host 视图解码（`connectorAccounts.watch` 帧）、bundle 页区块（14/20 标题、10px 相位点、13/20 状态、右对齐按钮、detail/notes/failure+`排障信息：{details}` 模板、hint）、start/cancel 走 `connectorAccounts/start|cancel`、确认弹窗；接在 `pluginBundleDetail`；测试 `official_connector_account_test.go` | `ui-connector-account/src/{index.ts:31-160,client/components.tsx:82-165}`、`ConnectorAccount.module.css:1-56` |
| P16 | 平台页导航被设置模态遮挡 | 已修复：打开用量/充值页前关闭设置模态（`official_platform.go:31-54`），回归 `TestPlatformNavigationDismissesSettingsShell` / `TestPlatformNavigationFromOutsideSettingsKeepsCurrentPanel`；GUI 流程同步要求设置面板关闭后才出现页面。 | `ui-workspace` 的 destination 切换语义 |
| P15 | connector-account 残差 | 已补齐：`official_connector_account_ui.go` 标题旁 badge（enabled/busy/install 门控）、bundle 激活引导（启用/安装前 request、停用 dismiss）、全局 `shell.overlay` 提示（toast 跟随跨页、dispose/离开页面清理）；无 connector 包时注册表为空。测试 `official_connector_account_ui_test.go` 18 项，截图 `.research/connector-ui-evidence` | `client/index.ts:60-67`、`components.tsx:167-223` |
**判定（2026-11-26 更新）**：正式入口真实浏览器完整流程 16 项、真实 ConPTY Go/Node 与原生终端命令执行已通过，见 §5。前台归属及拖动输入隔离已补齐；本轮验收只覆盖列出的右栏行为，不能据此宣布整个应用 1:1。

## 3. 仍然缺失（2026-11-26 复核）

本表原列的「右栏终端」已按官方 `terminal/attach` 双向流接通并有真实 SDK/GUI 验收（§2 P10），此处不再列为缺失。

当前仍未完成、且不在本表旧范围内的事项，见 [status-2026-11-26.md](status-2026-11-26.md)：8 语言壳层文案、排队消息 Dock、完整轨迹视图、插件服务面/域渲染、DevTools、产品埋点、应用自更新/安装器/macOS 打包。
## 4. 四项待核（2026-11-25 已核）

- 设置行节奏：`official_settings_general.go`、`_appearance.go`、`_updates.go` 的分隔线改 0.5px，CurrentVersion 去掉错误分隔线；`official_settings_rhythm_test.go` 断言真实 y 坐标，`official_settings_selects_test.go` 半像素基线同步。
- 浅色悬停卡：`official_hover_card.go` 浅色仍为 `#2c2c2e`，两主题代码一致；residual 脚本 `assertCardSurface` 取卡片实际像素。
- 起始页浅色：`official_welcome_palette.go` 按 `welcome.css` light/dark 解析文本与按钮色，页面 tint 与 `titleStripOn` 用同一颜色（light `#ffffff`、dark `#18191c`，透明窗口按官方 40%/50% 叠加）；`TestOnboardingStartPageTitleStripTakesThePageTint` 两主题通过。
- 插件页工具条：`official_plugins_home_test.go` 覆盖「添加插件」与「选择添加插件方式→安装第三方插件」两次真实操作均打开展开表单。

## 5. 运行验收与剩余边界

- **浏览器运行验收**：正式入口完整流程 16 项通过，含导航、同文档 DOM 连续状态、显式恢复、Cookie 生命周期及原生键盘操作；前台抓屏检查通过，12 次拖动输入隔离和 12 次鼠标位置恢复均通过。证据：`.research/sidebar-maintained-final-20261126/result.json`、同目录 `pointer-isolation.json`；原尺寸 `(145,285,430,527)` 的折叠/重启复核见 `.research/sidebar-isolated-input-20261126/result.json`。
- **验收可靠性**：日志确认系统鼠标可与虚拟拖动交错，触发尺寸钳制后造成异常几何；修复集中在验收输入隔离和前台抓屏。原单次浮动偏差缺少完整输入来源日志，因果未定，保留历史记录。当前用例通过，不宣称修改了产品坐标算法；证据与边界统一在 `.research/sidebar-layout-evidence/remaining-runtime-checks.json`。
- **终端运行验收**：真实安装 SDK 的 Go attach/resize/同 ID 重连/close 通过；真实 Node PTY 4 项通过、0 失败、0 跳过；原生 GUI 以命令产生的证明文件及截图验证执行，并完成关闭后新建。证据：`.research/terminal-full-20261126/result.json`。已核对安装的 SDK：`dsh-api-terminal-controller/lib/types/index.d.ts` 有 `openForAgent(agent, request, signal)`，`README.md:65` 写明 detach 只释放输入不杀进程、显式 close 才等待清理；面板的 `detachTerminalRecord`（只取消 attach）与 `closeTerminalRecord`（发 Host close）与之一致。原「SDK 无 openForAgent / 生命周期未区分」的说法作废。

- **退出挂起（2026-11-26 已修复）**：终端自行退出后 `Client.Close()` 必然超时。原因有两层：桥接的 `close` 要等 `platform.close()`/`admin.close()` 返回才启动 SDK 自带的 5 秒强制退出；而 SDK 只设 `exitCode`，存在残留句柄时进程不结束。修复：teardown 各段 2 秒上限、关闭后 6 秒硬退出兜底，`Close()` 的回复预算 4 秒与进程退出预算 15 秒分离。真实 SDK 覆盖 `TestInstalledSDKTerminal(Exit|Lifecycle|CancelAttach|Attach)`、`TestInstalledSDKTerminalNativeEmulator` 全过；时间线证据 `.research/close-trace/bridge-close-trace.txt`（诊断代码已移除）。
- **一次并行负载抖动**：完整套件曾出现 `TestEnginesReplayApply/node` 10 秒超时，隔离复跑 0.3–0.4 秒通过，判为并行负载抖动而非回归。

- **受控充值/用量平台页（2026-11-26 已实现并验收）**：官方桌面用带 token 与同源头注入的内嵌页（`apps/desktop/src/host-process.ts:90-99`）；我们通过 MyGo 的 `SetRequestHeadersForOrigin` 按精确同源注入托管头，preload 只向主文档暴露 `window.dsh`，`Untrusted: true` 约束 Go 调用。GUI 流程「账号菜单 → 设置 → 账号与余额 → 查询用量 → 关闭 → 重开 → 充值」通过：真实文档完成 token API、子资源、跨源重定向不泄漏、iframe 隔离、Cookie/IndexedDB/缓存清理与关闭后请求中断。证据：`.research/admin-e2e-ngi7oA/`（`Go官方页面-平台-用量.png`、`-用量-关闭重开.png`、`-充值.png`、`platform-http-evidence.json`）。

## 6. 分工（并行，按块）

| 块 | 任务 | 文件所有权 |
|---|---|---|
| `sidebar-right` | M1 右栏 tab 注册表 + M2 环境分栏 | `official_rightbar.go`、`official_native_workspace.go`、`official_browser_panel.go`、`official_terminal_panel.go`、`official_session_panel.go`、`official_document_preview.go`、`desktop.go`（唯一可改者） |
| `settings` | M3 四个专页 + P2 权限图标 + P3 模型行尾勾 + P7 首启单供应商 | `official_settings*.go`、`packages/mygo-ui/*` |
| `conversation`（本块） | P5 终端/读取/搜索/网页工具卡 + P1 附件栏 + P4 打开工作区兜底 | `richview.go`、`official_conversation.go`、`official_stream_tools.go` |

所有 agent 必须：先 `ops\claim.cmd` 认领；只改自己文件；写 `.go` 用编辑器/`[IO.File]::WriteAllText(UTF8Encoding($false))`（禁止 `Set-Content`）；结束前 `ops\check-green.cmd` 输出 `GREEN build` 并跑自己块的定向 `go test`；GUI 验收归 lead。
