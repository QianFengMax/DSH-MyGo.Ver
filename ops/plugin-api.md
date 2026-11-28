# 插件接口超集审计：官方 DSH 客户端扩展面 → MyGo 原生承接面

只读审计。唯一真源 `.research/upstream/dsh-full`；路径一律相对各自仓库根。`未确认` = 没有读到证据，不做推断。
统计口径：**一项 = 一个可被官方插件触及的扩展面单元**（清单字段、注册选项、kind 语义、渲染座位、注入服务族、菜单/快捷键/桌面面、i18n/主题座位）。共 **64 项：covered 9 / partial 20 / missing 35**（逐项见 §2）。最危险的是 §3.1 的「5 个 slot 域缺失」与「inject 服务面缺失」，以及 §3.2 的 keyed/chain/hoc/single/registerFactory/store 六项语义缺口。

> **2026-11-26 复核：本审计写于 11-24，数字与 §3 结论已部分过时。** 当前代码已把 slot 域扩到 **19 个**、kind 支持 **5 种**（single/list/keyed/chain/hoc）、注册期实现 `registerFactory/store/locale`、inject 服务 **7 个**、`--dsw-*` token **61 个**、primitives **22 个组件/70 个导出**。§3 的 1/5/7/9/10/12/14/17 已补或部分补齐；仍缺的是服务 provider（shortcuts/layout/configForms/theme/sessions）、5 个域的**实际渲染**、preload `__DSH_*` 面与约 40 个 primitives。逐项以当前代码为准，本文件保留为历史审计。

## 0. 数字速览

| 维度 | 官方 | 我们 |
|---|---|---|
| 带 `dsh.client` 的客户端包 | 74（`packages/client/*/package.json`，实测统计） | 装载清单镜像 4 字段全覆盖 |
| 真正调用 `ctx.slots.register*` 的包 | 58（57 个按名字注册 + ui-layout 注册 `root`） | — |
| slot 名 | 声明 121 条（21 个 `SlotMap` 声明块）+ `root`；注册侧 110 个不同名；并集 **140** | 运行期按字符串受理，11 个官方域中只认 6 个 |
| slot kind | single 46 / list 47 / keyed 20 / chain 5 / hoc 3；`inline` 9 | 运行期只有「有序列表」一种；`settings.*` 域另按后者胜 |
| slot scope | root 59 / session 57 / session-maybe 5 | 无 scope 概念 |
| Cordis `inject` 服务 | 74 个源文件、280 条边、**56 个服务名** | 插件 ctx 无任何服务（`internal/nativeplugin/engine.go:341-354`） |
| 主题 token | 454 个唯一 `--dsw-*`（694 处定义，`packages/client/ui-theme/src/styles/`） | 29 个（`internal/nativeplugin/primitives/tokens.go`） |
| ui-primitives | 104 个导出（约 60 个组件 + hooks/工具） | 16 个组件 + 3 个 passthrough |
| 桌面 preload | 11 个 `__DSH_*`/`dsh*` world 键、35 条 IPC channel | 无对应面（Go 原生宿主，只有 `hostCall`） |

## 1. 官方扩展面清单

### 1.1 `dsh.client` 清单字段（4 个，全部必解析语义）

| 字段 | 语义 | 官方位置 |
|---|---|---|
| `platform` | 必填；`'web'` 是唯一被消费的值 | `packages/client/modules/src/index.ts:928`（`decl.platform !== 'web'` 即丢弃）、`modules/src/client/manifest.ts:188-197` |
| `inject` | 包名依赖边，**仅信息性**（预检/HMR diff），不决定激活顺序 | `modules/src/client/manifest.ts:52-54,131`（读取）；`packages/client/hmr/package.json` 等 80 个清单 |
| `external` | 非基线模块表请求，精确匹配，`/client` 后缀别名 | `modules/src/client/manifest.ts:192`（`optionalStringArray`）；`ui-session-status/package.json` |
| `immediately` | 启动第一阶段预取层 | `modules/src/client/manifest.ts:193`、`:139`；`connection/package.json`、`ui-renderer/package.json` |
| 隐含要求 | 声明 `dsh.client` 必须有 `exports["./client"]` | `packages/client/AGENTS.md`（新包清单第 3 条），镜像 `internal/pluginmanifest/pluginmanifest.go:33-35` |

官方把对象**按这四个字段重建**，未知成员被丢弃（`packages/util/package-manifest/src/types.ts` 为类型源，经 `internal/pluginmanifest/pluginmanifest.go:37-48` 记录；该文件本次未直接阅读，标 `未确认`）。

### 1.2 slot 声明契约

| 契约元素 | 成员 | 官方位置 |
|---|---|---|
| `SlotMap` / `SlotFactoryMap` / `LocaleNamespaceMap` / `ResourceProtocolMap` | 四个声明合并表 | `packages/client/ui-slots/src/index.ts:26,29,39,47` |
| `SlotKind` | `single`/`list`/`keyed`/`chain`/`hoc` | `ui-slots/src/index.ts:101` |
| `SlotScope` | `root`/`session-maybe`/`session` | `ui-slots/src/index.ts:104` |
| `SlotEntryDef` | `kind` `scope` `inline?` `owner?` `keyProps?` `hookContext?` `inject?` | `ui-slots/src/index.ts:116-140` |
| 注册选项（kind 相关） | keyed: `key`,`priority`；list: `id`,`order`,`label`,`priority`；chain: `select`,`priority`；hoc: `id`,`key?`,`order`,`priority`；其他: `priority` | `ui-slots/src/index.ts:802-846` |
| 注册选项（公共） | `name` `children` `store` `locale` `registrant` | `ui-slots/src/index.ts:864-887` |
| 组件 props（五份股份） | `PropsRuntime`/`PropsRenderSlots`/`PropsRenderFactories`/`PropsStore`/`InjectFace`/`MatchedShare`/`HocShare`/`PropsLocale` | `ui-slots/src/index.ts:638-647` |
| 渲染座位 | `renderSlot` 409-434、`renderSlotChain` 431、`SessionProvider` 434、`renderFactorySlot` 521-533 | `ui-slots/src/index.ts` |
| 组件级 hooks | `use<Name>`（inject hooks 绑定）、`KeyedSnapshotSelectorHook`、`useFactorySlot` | `ui-slots/src/index.ts:594-613,508-512` |
| 注册产物 | `StoredEntry`（component/options/select/inject/children/store/locale/registrant/module） | `ui-slots/src/index.ts:894-911` |
| `ctx.slots` | `register` `registerFactory` `inject(声明等待)` `install` `snapshot` `renderSlot('root')` | `ui-renderer/src/client/registry.ts:205,216,233,399-411` |
| `root` slot | 唯一 a-priori 座位，single/root | `ui-renderer/src/client/registry.ts:44` |

### 1.3 逐包 slot 面（58 个注册方；★ = 该包另声明了 `SlotMap`）

| 包 | 注册进的 slot（kind/scope 见 1.4） | `inject`（Cordis） |
|---|---|---|
| ★ui-layout | `root`（声明 `sidebar` `main` `rightbar` `shell.bottom` `shell.overlay` `shell.leading`） | locale, slots(renderer), session, theme, shortcuts |
| ★ui-conversation | `main.conversation` `conversation.session` `conversation.header` `conversation.session.header` `conversation.composer.bar` `conversation.content` `conversation.input.dock` `conversation.user.text` `conversation.user.text.node` `settings.general.item` | 10 项（session-controller/file-upload/locale/layout/renderer/session/session-status/settings/workspace/context-menus） |
| ★ui-chat | `conversation.chat.flow` `conversation.chat.node` `conversation.chat.reasoning.body` `conversation.chat.markdown.fence` `conversation.composer.dock` `conversation.view` `conversation.approval.detail` `shell.overlay` `settings.general.item` 等 11 | 15 项 |
| ★ui-sidebar | `shell.leading` `sidebar.panel.icon` `sidebar.panel.trailing`（声明 10 个） | 7 项 |
| ★ui-workspace | `contextMenu.icon` `contextMenu.content` `conversation.hero.workspace` `shell.overlay` `sidebar.workspaces` `sidebar.workspaces.session.menu.item` `sidebar.workspaces.session.row.action` `workspace.picker` `workspace.toast` `workspace.toast.content` | 14 项 |
| ★ui-settings | （只声明 10 个 settings 座位；由各子包注册） | remote |
| ★ui-sidebar-right | `rightbar.session` `sidebar.right.pane.tab` `sidebar.right.pane.tab.title` `contextMenu.icon` `contextMenu.content` `conversation.session.header.corner` | 7 项 |
| ★ui-settings-models | `settings.section` `settings.onboarding` | 3 项 |
| ★ui-model-selection | `conversation.input.model` `conversation.input.model.label` | 4 项 |
| ★ui-session-panel | `conversation.session.panel.section` `conversation.session.panel.environment.row` `conversation.session.panel.details` `conversation.session.panel.fold` `conversation.chat.aside` `conversation.session.header.utilities` | 7 项 |
| ★ui-plugin-manager | `settings.section` `shell.overlay` `sidebar.panellist` | 5 项 |
| ★ui-tool | `tool.call.toolview` `conversation.chat.node` | 5 项 |
| ★ui-sidebar-documentpreview | `sidebar.right.pane.tab` `sidebar.right.pane.tab.title` `sidebar.right.tab.document` `sidebar.right.tab.document.action` `sidebar.right.tab.document.office.pdf` | 10 项 |
| ★ui-trajectory | `conversation.view` | 5 项 |
| ★ui-user-questions | `conversation.chat.node` `conversation.composer` | 7 项 |
| ★ui-approval | `conversation.approval.card` `conversation.composer` | 6 项 |
| ★ui-workspace(toast) | `workspace.toast`(keyed × 8 键) `workspace.toast.content`(factory) | — |
| ★ui-context-menu | `contextMenu.button` `shell.overlay`（声明 `contextMenu.icon` `contextMenu.content`） | locale, layout, shortcuts |
| ★remote-connection | `settings.remoteConnection.content` `settings.remoteConnection.extensions` `settings.section` `shell.overlay` | 5 项 |
| ★ui-deliverables | `conversation.chat.turnTail` `sidebar.right.pane.tab` `tool.call.toolview` | 10 项 |
| ★ui-settings-account | `settings.launcher` `settings.notice` `settings.section` `shell.overlay` | 6 项 |
| ★ui-sidebar-files | `sidebar.files.navigator` `.navigator.toggle` `.tree` `sidebar.right.pane.tab` `.title` | 6 项 |
| ui-action-cards | `conversation.chat.turnTail` `conversation.chat.markdown.fence` `settings.general.item` | remote, locale, conversation, chat, session, settings, actionCards |
| ui-agent-preset | `conversation.hero.agentPreset` `conversation.session.header.actions` `plugins.add.actions` `settings.section` | 8 项 |
| ui-agent-team | `conversation.chat.commandview` `conversation.input.model.options` `.pane` `conversation.session.panel.section` `.actions` `shell.overlay` | 7 项 |
| ui-attachment | `conversation.chat.message.images` `conversation.chat.user.images` `conversation.images.content` `conversation.input.attachments` `conversation.trajectory.images` `tool.call.images` | 9 项 |
| ui-brand-official | `conversation.hero.frame` `sidebar.brand.mark` `sidebar.brand.name` | slots, sidebar, conversation |
| ui-commands | `conversation.input.overlay` | inputTriggers, sessions, remote, remote.commands, locale |
| ui-connector-account | `plugins.bundle.activation` `plugins.bundle.config` `plugins.detail.badge` `shell.overlay` | 4 项 |
| ui-directory-picker-browse / -native | `conversation.hero.workspace.directoryFlow` `sidebar.workspaces.directoryFlow` `workspace.picker.directoryFlow` | 4 / 2 项 |
| ui-entry-customization | `conversation.session.header.views.actions` `sidebar.panellist.actions` `sidebar.right.tab.guide.actions` | 3 项 |
| ui-file-actions | `contextMenu.icon` | locale, context-menu, workspace-files, session-controller |
| ui-file-drag | `shell.overlay` | layout |
| ui-goal | `conversation.chat.node` `conversation.input.dock` `conversation.user.text.node` | 7 项 |
| ui-input-trigger | `conversation.input.overlay` | 4 项 |
| ui-jobs | `conversation.session.panel.section` `.indicator` | jobs, locale, primitives, session-panel |
| ui-message-feedback | `conversation.input.overlay` | 5 项 |
| ui-open-in-app | `contextMenu.icon` `deliverables.file.actions` `deliverables.review.file.actions` `shell.overlay` `sidebar.right.tab.document.actions` `.unpreviewable` `sidebar.right.tab.files.actions` | 14 项 |
| ui-permission-presets | `conversation.input.permission` `settings.general.item` | 7 项 |
| ui-plan | `conversation.chat.turnTail` `conversation.input.plan` `sidebar.right.pane.tab` `.title` | 8 项 |
| ui-plugin-market / -recommendations | `plugins.tab` | 3 / 4 项 |
| ui-reference | `contextMenu.icon` `conversation.user.text.node` | 9 项 |
| ui-schedule | `conversation.chat.turnTail` `conversation.session.header.utilities` `shell.overlay` `sidebar.panellist` `sidebar.right.pane.tab` `.title` `sidebar.session.row.hover` `.leading` | 12 项 |
| ui-secret-mask | `conversation.user.text.node` | locale, conversation, renderer |
| ui-settings-agent-loop / -shell / -subagent / -web-search | `plugins.item` | 3 / 3 / 4 / 4 项 |
| ui-settings-general | `settings.section` `settings.header` `settings.trigger` `settings.close` `settings.action` `settings.section.view` `settings.general.item` `shell.overlay` `sidebar.settings` `sidebar.toggle.badge` | 8 项 |
| ui-settings-session-log | `settings.general.item` `shell.overlay` | 3 项 |
| ui-shortcuts | `settings.general.item` `shell.overlay` | 4 项 |
| ui-sidebar-browser | `sidebar.right.pane.tab` `.title` | 3 项 |
| ui-sidebar-terminal | `conversation.session.header.actions` `shell.overlay` `sidebar.right.pane.tab` `.title` `sidebar.right.tab.guide.entry` | 5 项 |
| ui-skill | `conversation.user.text.node` `tool.call.toolview` | 8 项 |
| ui-subagent | `conversation.composer` `conversation.session.header.lineage` `conversation.session.panel.section` `.actions` `.indicator` `shell.overlay` `sidebar.chat.conversation` `sidebar.right.pane.tab` | 11 项 |
| ui-theme | `settings.general.item` | 6 项 |
| ui-workflow-run | `conversation.chat.node` | 8 项 |
| ui-account-notifications | `settings.launcher.notifications` | 3 项 |
| locale | `settings.general.item` | 4 项 |

其余 16 个带 `dsh.client` 的包（`config` `connection` `file-upload` `hmr` `modules` `product-analytics` `resources` `script-realm` `script-realm-iframe` `shortcuts` `ui-creation-recommendations` `ui-plugin-recommendations` `ui-renderer` `ui-session` `ui-session-status` `ui-settings`）不注册 slot 或只做基建（`ui-settings` 只声明 settings 座位，由子包填充）。`ui-primitives`、`ui-slots`、`store`、`ui-dockkit` 不带 `dsh.client`（纯模块，不计入 74）。

### 1.4 slot 清单（121 条声明，按域）

| 域 | 数量 | slot（kind/scope；`!`=inline） |
|---|---|---|
| conversation | 52 | `conversation.composer`(chain/session)、`conversation.input.placeholder`(chain/session!)、`conversation.chat.user.before`(chain/session)、`conversation.user.text.node`(keyed/session!)、`conversation.chat.node`(keyed/session)、`conversation.chat.commandview`(keyed/session)、`conversation.chat.text-interaction`(keyed/session)、`conversation.input.model.pane`(keyed/session)、`conversation.session.panel.section.actions`(keyed/session)、`conversation.chat.markdown.fence`(hoc/session)、`conversation.hero.frame`(hoc/root)、`conversation.chat.flow`(single/session)、`conversation.session`(single/session)、`conversation.header`(single/session-maybe)、`conversation.composer.bar`(single/session-maybe)、`conversation.input.attachments`(single/session-maybe)、`conversation.session.header`(single/session)、`conversation.session.header.lineage`(single/session)、`conversation.session.header.corner`(single/session)、`conversation.chat.aside`(single/session)、`conversation.chat.message.images`(single/session)、`conversation.chat.user.images`(single/session)、`conversation.chat.reasoning.body`(single/session)、`conversation.trajectory.images`(single/session)、`conversation.input.activity`(single/session)、`conversation.input.plan`(single/session)、`conversation.input.permission`(single/session)、`conversation.input.model`(single/session)、`conversation.input.model.label`(single/session!)、`conversation.hero.workspace`(single/root)、`conversation.hero.brand.mark`(single/root)、`conversation.hero.agentPreset`(single/session-maybe)、`conversation.approval.detail`(single/session)、`conversation.header.leading`(single/root)、`conversation.view`(list/session)、`conversation.session.header.actions`(list/session)、`.utilities`(list/session)、`conversation.session.header.views.actions`(list/root)、`conversation.hero.options`(list/session)、`conversation.input.dock`(list/session)、`conversation.input.overlay`(list/session)、`conversation.composer.dock`(list/session)、`conversation.input.left`(list/session)、`conversation.input.right`(list/session)、`conversation.session.panel.section`(list/session)、`.indicator`(list/session!)、`.environment.row`(list/session)、`conversation.input.model.options`(list/session)、`conversation.chat.turnTail`(list/session)、`conversation.chat.assistant-actions`(list/session)、`conversation.plan-review.actions`(list/session) |
| sidebar | 28 | `sidebar.workspaces`(single/root)、`sidebar.session.action`(hoc/root)、`sidebar.right.tab.guide`(chain/session)、`sidebar.right.pane.tab`(keyed/session)、`.tab.title`(keyed/session)、`.tab.guide.entry`(keyed/session)、`.tab.document`(keyed/session)、`.tab.document.action`(keyed/session)、`sidebar.brand.mark/name`(single/root)、`sidebar.toggle.badge`(single/root)、`sidebar.settings`(single/root)、`sidebar.workspaces.directoryFlow`(single/root)、`sidebar.session.row.leading/trailing`(list/root!)、`.hover`(list/root)、`sidebar.panellist`(list/root)、`.panellist.trailing`(list/root!)、`.panellist.actions`(list/root)、`.footer.action`(list/root)、`sidebar.workspaces.session.menu.item`(list/root)、`.session.row.action`(list/root)、`sidebar.right.tab.files.actions`(list/session)、`.document.actions`(list/session)、`.document.unpreviewable`(list/session)、`.tab.guide.actions`(list/root)、`.tab.menu.item`(list/session) |
| settings | 16 | `settings.section`(list/root)、`.section.icon`(list/root!)、`.general.item`(list/root)、`.action`(list/root)、`.onboarding`(list/root)、`settings.models.provider-card`(keyed/root)、`.models.footer`(list/root)、`.models.sign-in`(single/root)、`settings.remoteConnection.content`(single/root)、`.extensions`(list/root)、`settings.launcher/notice/trigger/header/close`(single/root)、`settings.launcher.notifications`(single/root) |
| plugins | 9 | `plugins.item`(list/root)、`plugins.tab`(list/root)、`plugins.add.actions`(list/root)、`plugins.detail.actions/badge/section`(list/root)、`plugins.bundle.activation`(keyed/root)、`plugins.bundle.config`(keyed/root)、`plugins.row.config`(keyed/root) |
| shell | 4 | `shell.overlay`(list/root)、`shell.bottom`(single/root)、`shell.leading`(single/root)、`shell.quota-notice`(chain/root) |
| tool | 2 | `tool.call.toolview`(keyed/session)、`tool.call.images`(single/session) |
| contextMenu | 2 | `contextMenu.icon`(keyed/root!)、`contextMenu.content`(keyed/root) |
| deliverables | 2 | `deliverables.file.actions`(list/session)、`.review.file.actions`(list/session) |
| main / rightbar / workspace | 6 | `main`(keyed/root)、`main.conversation`(single/session-maybe)、`rightbar`(single/root)、`rightbar.session`(single/session)、`workspace.toast`(keyed/root)、`workspace.picker.directoryFlow`(single/root) |

`owner` props 契约（要求字段清单）：121 条逐一展开会超出本文预算，取数规则如下，字段以类型声明为准——`SidebarOwnerProps`(ui-layout:70)、`RightbarOwnerProps`(ui-layout:89)、`ConversationHeaderActionOwnerProps`(ui-conversation:254)、`ComposerChainProps`(ui-conversation:290)、`InputZone`(:305)、`ChatFlowOwnerProps`/`ChatNodeOwnerProps`(ui-chat:450,462)、`ToolCallOwnerProps`(ui-tool:21)、`SessionPanelSectionOwnerProps`(ui-session-panel:24)、`SettingsSectionOwnerProps`(ui-settings:80)、`PluginConfigViewProps`(ui-plugin-manager:152)、`SessionRowOwnerProps`(ui-workspace:210)、`DirectoryFlowOwnerProps`(ui-workspace:146)、`DocumentBodyOwner`(ui-sidebar-documentpreview:51)、`MessageImagesOwnerProps`(ui-trajectory:103)。行内已实测的字段样例：`{ view?: string }`(ui-conversation:234)、`{ hideChrome: boolean }`(:242)、`{ actionUrl, available, pending, onAction }`(ui-deliverables/file-actions.ts:11-18)、`{ absolutePath }`(:sidebar-files/index.ts:50)、`{ review, requestKey }`(ui-user-questions:21)、`{ icon: ContextMenuIcon }`(ui-context-menu:41)。

### 1.5 注入服务面（56 个服务名，280 条边）

| 频次带 | 服务名 |
|---|---|
| ≥30 | `slots`(50)、`locale`(46)、`remote`(33) |
| 6–16 | `sessions`(16)、`configForms`(13)、`uiConversation`(8)、`remoteAccess`(8)、`sidebarRight`(8)、`shortcuts`(8)、`sidebarRightTabs`(7)、`uiWorkspace`(6)、`remote.session`(6) |
| 2–5 | `uiSession`(5)、`layout`、`resources`、`modules`、`theme`、`remote.workspaceFiles`、`actionCards`、`remote.settings`、`remote.commands`、`remote.account`、`contextMenus`、`inputTriggers`、`uiSession.sessionStatus`、`fileDrag`、`remote.pluginRegistryProbe`、`connection` |
| 1 | `commandUi`、`remote.{messageFeedback,userQuestions,sessionFeedback,pluginRecommendations,pluginMarket,productAnalytics,skills,credentials,web,toolResults,goals,actionCards,pluginInventory,pluginManager,connectorAccounts}`、`webTerminals`、`clientModules`、`workspaceChanges`、`sandboxPolicy`、`accountUi`、`sessionQuery`、`jobs`、`scriptRealms`、`sessionController`、`fs`、`workspaceFiles`、`loader` |

服务定义位置：`slots`→`ui-renderer/src/client/registry.ts:144`（`SlotRegistry extends Service`）；`locale`→`locale/src/client/index.ts:166`；`shortcuts`→`shortcuts/src/client/index.ts:31`；`layout`→`ui-layout/src/client/service.ts:57`；`theme`→`ui-theme/src/client/index.ts:181`；`commandUi`→`ui-commands/src/client/service.ts:78`；`contextMenus`→`ui-context-menu/src/client/registry.ts:57`；`configForms` 定义位置 `未确认`（消费点见 `ui-action-cards/src/client/mount.ts:57`）。

### 1.6 命令 / 菜单 / 快捷键注册面

| 面 | 成员 | 官方位置 |
|---|---|---|
| 客户端命令 `ctx.commandUi` | `register(contribution)`、`decorate(decoration)`、`dismiss(name)`、`popupFor` | `ui-commands/src/client/contract.ts:129-141`；实现 `service.ts:141,156,172` |
| 命令 UI 形状 | `CommandContribution{name,label,description,icon,available,ui}`、`PopupSelectSpec`、`ActionSpec`、`SelectOption{id,label,badge,detail,group,active,confirmation}` | `contract.ts:12-127` |
| 宿主命令回执 | `ctx.commands.registerFileReceiptResolver(resolve)` | `file-upload/src/index.ts:76` |
| 上下文菜单 `ctx.contextMenus` | `register({target,id,order,resolve})`、`open(target,{x,y})`、`resolve(target)`、`active`(observable)、`notify(title,ok?,action?)` | `ui-context-menu/src/client/registry.ts:57`；`ui-open-in-app/src/client/session-open-with.ts:47`；`ui-workspace/src/client/index.ts:339,344` |
| 菜单行渲染座位 | `contextMenu.icon`(keyed)、`contextMenu.content`(keyed) | `ui-context-menu/src/client/index.ts:41,43` |
| 快捷键 `ctx.shortcuts` | `register`、`registerFixed`、`catalog`、`config`、`fixedCatalog`、`platform`、`runtime`、`edit`、`recording`、`describeBinding`、`closeWindow` | `shortcuts/src/client/index.ts:31,35,88,94,119`；消费 `ui-layout/src/client/index.ts:206`、`ui-sidebar-browser/src/client/index.ts:47` |
| 布局 `ctx.layout` | `panelInfo`(observable)、`selectPanel`、`beginNavigation`、`toggleSidebar` | `ui-layout/src/client/service.ts:30,36,41,43` |

### 1.7 i18n / 主题 token 座位

| 座位 | 形状 | 官方位置 |
|---|---|---|
| `ctx.locale.register(ns, localeOrDicts, dict?)` | 8 语言（zh/en/ja/es/fr/de/ru/pt），typed 形式 + 单语言形式，重复注册抛错 | `locale/src/client/index.ts:379-421` |
| `ctx.locale.bind(ns)` | 返回 typed `Translate`，每 ns 稳定 | `locale/src/client/index.ts:444-460` |
| `t(key, params?)` | `{name}` 模板参数；`common` 命名空间回退链 | `ui-slots/src/index.ts:54-70` |
| slot 级 `locale:` | 注册声明命名空间 → 框架合成 `t` 座位 | `ui-slots/src/index.ts:884`、`PropsLocale` 93-98 |
| 主题快照 | `ThemeSnapshot{preference,fontSizes,fontFamilies,active.theme,active.icons,active.colorScheme,themes,revision}` | `ui-theme/src/client/index.ts:100-117` |
| 主题写面 | `overrideTokens(source, tokens)`、`inspectTokens()`、`theme/change` 事件 | `ui-theme/src/client/index.ts:388,238,144` |
| CSS token | 454 个唯一 `--dsw-*`；14 个 `BUILTIN_INSPECT_TOKENS` | `ui-theme/src/styles/*.css`；`index.ts:153-168` |

### 1.8 桌面端 preload / IPC 面

| 面 | 成员 | 官方位置 |
|---|---|---|
| product API | `dshDesktop{file.save, clipboard.readClipboardImage, fileDrag.prepare/cancel/start/release, deviceInfo, shortcuts.{closeWindow,get,edit,recording,onChange,onInput}, updates.{channel.get/set, status, open, onPresentation}, onboarding.{hasApiKey,setActive}, updatesChannel, boot.ready/failed, platform.open/setBounds/close}` | `apps/desktop/src/preload-app.ts:16-123` |
| world 键 | `dshDesktop`、`dshOnboarding`、`__DSH_DIRECTORY_PICKER__`、`__DSH_HOST_PATHS__`、`dshDesktopBoot`、`dshPlatform`、`__DSH_LOCALE__` | `preload-app.ts:90,104,110,113,117,128,131` |
| 其他窗口 | `dshWelcome`、`dshMandatoryUpdate`、`dshUpdateDialog`、`dsh`(platform account) | `preload-welcome.ts:29`、`preload-mandatory.ts:16`、`preload-update-dialog.ts:14`、`preload-platform-account.ts:30` |
| IPC channel | 35 条（`DESKTOP_IPC`） | `apps/desktop/src/ipc.ts`（129 行） |
| 菜单 | `preload-menu.ts`（菜单项 → 命令桥） | `apps/desktop/src/preload-menu.ts` |

## 2. 承接状态表

`covered` = 形状与语义都能承接；`partial` = 有承接但语义不全/未接线；`missing` = 官方插件用到而我们无对应接口（子集违规）。
我们的对应实现缩写：**R**=`.research/native-plugin/spec` 转译层、**np**=`internal/nativeplugin`、**kp**=`internal/nativeplugin/primitives`、**ks**=`internal/kernel/slots`、**sa**=`internal/slotsapi`、**cu**=`internal/commandui`、**cm**=`internal/contextmenus`、**st**=`internal/storeapi`、**pm**=`internal/pluginmanifest`、**cp**=`tools/native-plugin-compiler/src/compile.ts`。

| # | 官方扩展面 | 我们的实现（文件:行） | 状态 |
|---|---|---|---|
| A1 | `dsh.client.platform` | `pm` `pluginmanifest.go:105,147-151` | covered |
| A2 | `dsh.client.inject` | `pluginmanifest.go:107` | covered |
| A3 | `dsh.client.external` + 基线表 | `pluginmanifest.go:74-93,108-110` | covered |
| A4 | `dsh.client.immediately` | `pluginmanifest.go:112` | covered |
| A5 | `exports["./client"]` 必填 | `pluginmanifest.go:139-144` | covered |
| A6 | Cordis `export const inject=[...]` 声明 | IR 无字段；`cp` 不读取该导出（`compile.ts:5839-5851` 只合成 apply） | **missing** |
| A7 | `apply()` 的非 slot 副作用（服务注册/装配） | `cp` 丢弃原 apply 体，只按静态扫描合成（`compile.ts:5839-5851`；自述见 `compile.ts:5964`） | **missing** |
| A8 | `ctx.effect(fn,label)` 生命周期 | np 无 effect 座位（引擎 ctx 只有 state/local/t/hostCall，`engine.go:392-418`） | **missing** |
| A9 | `ctx.slots.inject(name, cb)` 等声明再注册 | `cp` 会进入 callback 扫描（`compile.ts:684`），但无「等待声明/撤销级联」语义（`slots.go:243-280` 只做一次性 seat） | partial |
| B1 | 注册 `name` | `slots.go` 声明与受理 `slots.go:243-280`；`ir.go:96-97` | covered |
| B2 | 注册 `id` | `ir.go:102`；`ks` 以 ID 做页/座 | covered |
| B3 | 注册 `order` | `ir.go:105`、`slots.go:540-545` | covered |
| B4 | 注册 `label: string \| (() => string)` | `ir.go:103` 的 `Title` 为静态串，thunk 无法表达；回退见 `slots.go:80-96` | partial |
| B5 | 注册 `priority`（同 cell 遮蔽） | `ir.go:96-105` 无 priority；np 全收全渲染 | **missing** |
| B6 | 注册 `key`（keyed 派发键） | 无字段；`cp` 只取 name/id/title/icon/order（`compile.ts:899-947`） | **missing** |
| B7 | 注册 `select`（chain 路由） | 无字段 | **missing** |
| B8 | 注册 `children`（声明+授权） | 无 IR 字段；`sa` 有 `ChildrenDecl`（`types.go:91-104`）但生产链路未用 | **missing** |
| B9 | 注册 `store`（store 座位） | 无 IR 字段；`st` 有完整实现（`define.go:10-49`） | **missing** |
| B10 | 注册 `locale`（t 座位） | 无 IR 字段 | **missing** |
| B11 | 注册 `inject`（slot 级 face / hooks） | 只有手工 `props.__hooks` 透传（`state.go:96-100`、`materialize.go:306-310`） | partial |
| B12 | `registrant` / `module` 诊断 | `SlotContribution.Plugin`（`slots.go:310-318`） | partial |
| C1 | kind `single`（同 cell 只渲染最低 priority） | 运行期按名全渲染；仅 settings 域特例后者胜（`slots.go:635-637,641-646`） | partial |
| C2 | kind `list`（id/order 排序） | `slots.go:485-545` 有序目录 | covered |
| C3 | kind `keyed` | 无 key 概念 | **missing** |
| C4 | kind `chain` | 无 select/fallback | **missing** |
| C5 | kind `hoc`（包裹 children） | 无 children 传递 | **missing** |
| C6 | `inline: true` 语义 | 无（一律块级） | **missing** |
| C7 | scope `root`/`session`/`session-maybe` | 无 scope；`sa` 有类型（`types.go:31-51`）但未接线 | **missing** |
| C8 | `owner` props 契约（类型/字段） | `Render(c, props map[string]any)`（`slots.go:50-52`），无契约校验 | partial |
| D1 | `props.renderSlot(name, props)` | slot IR 节点 + `slotContents`（`slots.go:582-604`；`compile.ts:1595-1621`） | partial |
| D2 | `renderSlot(name, props, {children})`（hoc） | 选项被编译期判死（`compile.ts:1612-1618` 对 options 报错） | **missing** |
| D3 | `props.renderSlotChain` | `cp` 只识别 `renderSlot`/`renderFactorySlot`（`compile.ts:1573`） | **missing** |
| D4 | `props.renderFactorySlot` | 同名 lowering（`compile.ts:1569-1578`），但无 Factory 定义/局部组件选择 | partial |
| D5 | `props.useStore` / `props.actions` | `st` 有 store 引擎，无 `useStore/actions` 组件座位 | **missing** |
| D6 | `useSession`/`useSessions`/`useWorkspaces`/`useResource` 标准座位 | 无 | **missing** |
| D7 | `SessionProvider`（session-scope 子槽注入） | 无 | **missing** |
| D8 | `use<Name>`（inject hooks 绑定） | 编译成 `ctx.props.__hooks.<name>`（`compile.ts:2031-2074`），由宿主手工填（`state.go:96-100`） | partial |
| D9 | `keyedHooks` / `KeyedSnapshotSelectorHook` | 无 | **missing** |
| E1 | `ctx.slots`（register/inject/registerFactory/snapshot） | 渲染期是 `[]string`（`engine.go:397,1044`），apply 期是 `{register}`（`engine.go:341-348`） | partial |
| E2 | `ctx.locale` | 只有 `ctx.t(text)` 单参（`engine.go:415`；`official_locale.go:11-30`） | partial |
| E3 | `ctx.remote.*`（20 个子面，33 条边） | 仅通用 `hostCall(method,payload)`（`bridge.go:50-53`、`engine.go:425-431`） | partial |
| E4 | `sessions`/`sessionController`/`remoteAccess`/`workspaceFiles`/`jobs`/`resources`/`inputTriggers` | 无（HostServices 名单 `bridge.go:5-21`） | **missing** |
| E5 | `configForms` | 无 | **missing** |
| E6 | `shortcuts` | 无（`ks` 的 `RegisterShortcutCommands` 是原生命令面板，非官方面，`commands.go:1-3` 自述） | **missing** |
| E7 | `layout` | 无 | **missing** |
| E8 | `contextMenus` | `cm` 有 registry（`contextmenus.go:58-156`），但只 2 个 scope、无 open/resolve/notify/active，且未接插件 | partial |
| E9 | `theme` | 无（只有 `kp` 静态 Palette，`tokens.go:24-40`） | **missing** |
| E10 | `commandUi` | `cu` 完整（`commandui.go:139-273`），但仓库内零引用（未接线） | partial |
| E11 | 其余 40+ 服务（`sidebarRight`、`uiConversation`、`modules`、`uiSession`…） | 无 | **missing** |
| E12 | `ctx.commands.registerFileReceiptResolver` | 无 | **missing** |
| F1 | `commandUi.register` | `cu` `commandui.go:159-185`（未接线） | partial |
| F2 | `commandUi.decorate` | `commandui.go:190-213`（未接线） | partial |
| F3 | `contextMenus.register` | `contextmenus.go:79-115`（scope 仅 session/workspace，`contextmenus.go:20-25`） | partial |
| F4 | `contextMenus.open/resolve/notify/active` | 无 | **missing** |
| F5 | `shortcuts.register/registerFixed/catalog` | 无 | **missing** |
| F6 | 桌面 preload 面（`dshDesktop.*`、35 IPC） | 无对应（Go 原生宿主） | **missing** |
| F7 | 原生 app 菜单（`preload-menu.ts` + main 菜单） | 未确认 | **missing** |
| G1 | `locale.register` 8 语言 + 命名空间 | 扁平中文键 + 英文表（`official_locale.go:11-30`，2 语言） | partial |
| G2 | `t(key, {params})` 占位符 | `ctx.t(text string)` 单参（`engine.go:415`） | **missing** |
| G3 | `common` 命名空间回退链 | 无 | **missing** |
| G4 | `theme.getTheme()` / `ThemeSnapshot` | 无 | **missing** |
| G5 | `overrideTokens` / `inspectTokens` | 无 | **missing** |
| G6 | `--dsw-*` 454 token | 29 个别名（`tokens.go`） | partial |
| G7 | ui-primitives ~60 组件 | 16 个（`primitives/bindings.go:104-326`）+ 3 passthrough（`passthrough.go:21-54`） | partial |

### 2.1 extra：我们比官方**多**的接口（允许的超集，均为新增）

| 我们的接口 | 语义 | 与官方关系 |
|---|---|---|
| `supportedDomains` 额外 7 个域：`input` `message` `session` `model` `account` `dialog` `worker` | 官方 slot 名域之外的域也受理，进目录不报错 | 新增（官方域之外的自有座位） |
| `SlotContribution.Render/renderAt(at string)` | 宿主可直接以 Go 函数生成 slot 内容，带帧 key 前缀 | 新增（官方只有组件注册） |
| `Options.SlotContent(name)` | 宿主级单内容钩子，命中即独占该座 | 新增 |
| `HostServices{OwnerProps,Translate,OpenURL,Read/WriteClipboard,HostCall,Now}` | 插件可用的宿主能力集（`bridge.go:5-21`） | 新增（官方走 `remote.*` 服务） |
| `Runtime.Partials()` / `MissingIcons()` / `SlotSeatNotes()` | 覆盖率与降级自述 | 新增（官方无此诊断面） |
| `ks` 的 `Priority` 遮蔽+恢复 | 同 ID 高 priority 胜，撤销后恢复被遮蔽项（`kernel/slots/registry.go:1-40`） | 新增（官方同 cell 同 priority 直接抛错） |
| `st` 的 `WithPersist/WithStorage/FlushBatched/WithPanicReporter` | 快照 store 的持久化与批量刷新 | 新增（官方 store 无持久化） |
| `sa`（`internal/slotsapi`） | 官方 SlotCore 的 Go 逐条镜像（5 kind/3 scope/children/inject） | 新增镜像，**尚未接线** |
| `pm` 的 `Check/CheckSet` 额外校验 | 基线重复、自请求、缺供方、重复行 | 新增（官方只做形状窄化） |

## 3. 子集缺口清单（按「挡住多少官方插件」排序）

排序依据：受影响包数（`packages/client` 中带 `dsh.client` 的 74 个包）。

### 3.1 P0 — 整包加载失败 / 全场失效

`影响面` 行是上一行的量化（受影响包/席位），不是独立缺口。

| # | 缺口 | 官方声明位置 | 插件真实用法 | 需要补的形状 | 建议块 |
|---|---|---|---|---|---|
| 1 | **5 个官方 slot 域缺失**：`main` `rightbar` `workspace` `contextMenu` `deliverables` | 域名单见 1.4；`ui-layout/src/client/index.ts:75,89`、`ui-workspace/src/client/contract/toast.ts:53`、`ui-context-menu/src/client/index.ts:41`、`ui-deliverables/src/client/file-actions.ts:8` | `ui-workspace/src/client/index.ts:337`（`contextMenu.icon`）、`:397`（`contextMenu.content`）、`toast/register.ts:25`（`workspace.toast`）、`ui-sidebar-right/src/client/index.ts:243`（`rightbar.session`）、`ui-conversation/src/client/apply.ts:338`（`main.conversation`）、`ui-open-in-app/src/client/index.ts:143`（`deliverables.file.actions`） | 把 `slots.go:91-107` 的白名单扩到 11 个官方域；IR 校验 `ir.go:491-493` 改为按域受理 | np-runtime（`slots.go`+`ir.go`） |
| 2 | 影响面：**8 个包硬失败**（ui-sidebar-right、ui-workspace、ui-context-menu、ui-file-actions、ui-reference、ui-open-in-app、ui-deliverables、ui-conversation）；覆盖 conversation 主界面、context menu、右侧栏、交付物 | — | — | — | — |
| 3 | **Cordis `inject` 服务面整体缺失**（56 个服务名） | 声明形式 `export const inject=[...]`，例 `ui-action-cards/src/client/mount.ts:31`、`ui-jobs/src/client/index.ts:29`；服务定义见 §1.5 | `ui-action-cards/src/client/mount.ts:31,57`（`configForms.get`）、`ui-jobs/src/client/index.ts:29`（`jobs`）、`ui-settings-models/src/client/index.ts:97`（`configForms.describe`） | IR 增 `plugin.inject[]` + `apply` 的服务调用面；先落 6 个高频服务：`slots` `locale` `remote` `sessions` `configForms` `shortcuts` | np-compiler + np-integration |
| 4 | 影响面：**74/74 包**在 apply 面触及；13 包 `configForms`、16 包 `sessions`、33 包 `remote`、8 包 `shortcuts` | — | — | — | — |

### 3.2 P1 — 渲染错/静默丢（违反「不许静默降级」）

| # | 缺口 | 官方声明位置 | 插件真实用法 | 需要补的形状 | 建议块 |
|---|---|---|---|---|---|
| 5 | **keyed 无 `key`**：同名的 N 个 keyed 贡献全部一起渲染，按 key 派发失效 | `ui-slots/src/index.ts:189-202,807-811` | `ui-conversation/src/client/apply.ts:182-183`（`conversation.user.text.node` key `text`/`session`）、`ui-chat/src/client/fence/register.ts:14,17,20`、`ui-tool/src/client/contract/slots.ts:21`（`tool.call.toolview` 按工具名） | `IrSlot.key`、`SlotDecl.Key`；`slotContents` 按 owner 的 entryKey 过滤；`contextMenu.icon`/`plugins.item` 等 keyed 座位按 key 取 | np-compiler + np-runtime |
| 6 | 影响面：**17 个包**用了 keyed 注册（ui-agent-team、ui-chat、ui-conversation、ui-deliverables、ui-goal、ui-open-in-app、ui-plugin-manager、ui-reference、ui-schedule、ui-secret-mask、ui-sidebar-right、ui-skill、ui-subagent、ui-tool、ui-user-questions、ui-workflow-run、ui-workspace） | — | — | — | — |
| 7 | **chain 无 `select`**：`renderSlotChain` 不可编译，composer 覆写/占位提示/配额通知全链失效 | `ui-slots/src/index.ts:306-316,819-824` | `ui-approval/src/client/index.ts:100`（`conversation.composer` 的 select）、`ui-conversation/src/client/input/editor/DraftEditor.tsx:65`（`conversation.input.placeholder`）、`ui-chat/src/client/chat/QuotaNoticeHost.tsx:22`（`shell.quota-notice`）、`ui-sidebar-right/src/client/contract/slots.ts:84`（`sidebar.right.tab.guide`） | IR `select`（编译到 logic.js 函数 id）+ 运行期链序选举 + `matched` prop + fallback | np-compiler + np-runtime |
| 8 | 影响面：**6 个包**（ui-approval、ui-chat、ui-conversation、ui-sidebar-right、ui-subagent、ui-tool） | — | — | — | — |
| 9 | **hoc 无 children 包裹** | `ui-slots/src/index.ts:289-303,825-839,377-378` | `ui-brand-official/src/client/index.ts:17`（`conversation.hero.frame`）、`ui-chat/src/client/contract/slots.ts:433`（fence）、`ui-action-cards/src/client/mount.ts:54`、`ui-sidebar/src/client/contract/slots.ts:100`（`sidebar.session.action`） | IR slot 节点 `children` + 运行期逐层包壳 | np-runtime |
| 10 | **single 语义错**：同 cell 多贡献全渲染（官方最低 priority 一个赢） | `ui-slots/src/index.ts:788-800,840-846` | `ui-conversation/src/client/apply.ts:338`（`main.conversation` 单座）、`ui-settings-general/src/client/index.ts:268`（`settings.trigger` 单座）、`ui-brand-official/src/client/index.ts:24-25` | 运行期 kind 表 + priority 遮蔽；settings 域特例（`slots.go:635-637`）回归通用规则 | np-runtime |
| 11 | 影响面：单座 46 个 slot，几乎所有包 | — | — | — | — |
| 12 | **`registerFactory` 编译期只记 note、不报错** | `ui-slots/src/index.ts:769-788` | `ui-workspace/src/client/toast/register.ts:22`、`ui-chat/src/client/apply.ts:196`、`ui-attachment/src/client/index.ts:24`、`ui-approval/src/client/index.ts:93`、`ui-conversation/src/client/apply.ts:164,344`、`ui-settings-general/src/client/index.ts:268`、`ui-session-panel/src/client/index.ts:60`、`ui-context-menu/src/client/index.ts:134`、`ui-sidebar-files/src/client/index.ts:165` | 先改为**编译失败**（硬门槛 3），再补 Factory 定义 + `renderFactorySlot` + 局部组件选择 | np-compiler → np-runtime |
| 13 | 影响面：**10 个包**用 registerFactory（ui-approval、ui-attachment、ui-chat、ui-context-menu、ui-conversation、ui-session-panel、ui-settings-general、ui-sidebar、ui-sidebar-files、ui-workspace） | — | — | — | — |
| 14 | **store / `useStore` / `actions` 无座位** | `ui-slots/src/index.ts:876-877,604-607` | `ui-workspace/src/client/index.ts:390`、`ui-jobs/src/client/index.ts:47`、`ui-chat/src/client/apply.ts:268`、`ui-chat/src/client/chat/ChatGroupSeat.tsx:156`（`props.useStore(selectOpen)`） | IR `store` 引用 `st` handle；组件 props 增 `useStore(selector)`/`actions`；注册期建实例、dispose 回收 | np-runtime（复用 `st`） |
| 15 | 影响面：**13 个包**注册 store，全部带 useStore 的组件 | — | — | — | — |
| 16 | **ui-primitives 缺 40+ 组件** | `ui-primitives/src/index.ts`（104 导出） | `Menu`/`MenuSurface`(ui-workspace、ui-context-menu)、`Modal`、`SegmentedControl`/`SegmentedTabs`、`JsonTree`/`DiffBlock`/`CodeBlock`/`TerminalBlock`/`WebBlock`/`SearchBlock`/`ReadBlock`、`ImagePreview`/`ImageLightbox`/`DraggableImage`、`Pill`/`Tag`、`BrandWordmark`/`FishLogo`、`CommandText`/`PathLabel`/`ReferenceChip`/`SiteGlyph`/`FileTypeIcon`/`CodeFileIcon`、`UserMessageBubble`/`UserTextRun`、`RiskConfirmation`/`InlineEditor`/`DetailDocument`/`ZoomControls`/`TextShimmer`/`FoldToggle`/`AnimatedRows`、`MarkdownText`/`FenceCodeBlock`/`FenceMathBlock` | 按官方 README 组件目录逐个补渲染器（`kp`），未补的保持 passthrough + `Partials()` 可见 | np-primitives |

### 3.3 P2 — 局部能力缺失（不阻塞加载，但功能对不上）

| # | 缺口 | 官方声明位置 | 插件真实用法 | 需要补的形状 | 建议块 |
|---|---|---|---|---|---|
| 17 | slot/组件级 i18n：`locale:` 座位、`t(key,{params})`、`common` 回退、8 语言 | `ui-slots/src/index.ts:884,54-70`；`locale/src/client/index.ts:403` | `ui-attachment/src/client/index.ts:33`、`ui-agent-preset/src/client/index.ts:228`、`ui-settings-web-search/src/client/index.ts:73`（`locale: NS`） | IR `slots[].locale` + 运行期 `t(ns,key,params)`；语言包扩到 8 个 | np-compiler + np-runtime |
| 18 | 影响面：**33 个包**用了 `locale:` | — | — | — | — |
| 19 | `theme` 服务：`getTheme()`/`overrideTokens`/`inspectTokens` | `ui-theme/src/client/index.ts:181,229,388` | `ui-layout/src/client/index.ts:238`、`ui-sidebar-terminal/src/client/index.ts:84`、`ui-settings-account/src/client/index.ts:58,224` | 宿主把 Palette 暴露成 `ctx.theme` + `theme/change` 事件；token 覆盖层 | np-runtime + np-primitives |
| 20 | `--dsw-*` token 表 454 → 29 | `ui-theme/src/styles/*.css` | 所有官方 `.module.css` 颜色/圆角/字号 | 生成器从官方 CSS 提取全量 token，`kp` 用查表替代 29 个别名 | np-primitives |
| 21 | `commandUi` 未接线 | `ui-commands/src/client/contract.ts:129-141` | `ui-model-selection/src/client/index.ts:107,125`（`inject=['commandUi',…]` + `scope.commandUi`） | 插件 apply 期能取到 `ctx.commandUi`，`register` 结果进命令面板 | np-integration（消费 `cu`） |
| 22 | `contextMenus` 面窄且未接线 | `ui-context-menu/src/client/registry.ts:57` | `ui-workspace/src/client/index.ts:339,344`、`ui-open-in-app/src/client/session-open-with.ts:47`、`ui-reference/src/client/context-menu.ts:28` | `cm` 扩成官方 target 表（`contextMenu.icon/content` 的 key 即 target）、补 `open/resolve/active/notify` | np-integration（消费 `cm`） |
| 23 | `shortcuts` 服务 | `shortcuts/src/client/index.ts:31,88` | `ui-layout/src/client/index.ts:206`、`ui-sidebar-browser/src/client/index.ts:47`、`ui-settings-general/src/client/index.ts:214`、`ui-sidebar-terminal/src/client/index.ts:55`、`ui-open-in-app/src/client/index.ts:86`、`ui-context-menu/src/client/index.ts:175` | `ctx.shortcuts.{register,registerFixed,catalog,describeBinding,closeWindow}` + 16 条内置命令目录 | np-integration + np-primitives(ShortcutKeys 已有) |
| 24 | `layout` 服务 | `ui-layout/src/client/service.ts:30-43` | `ui-workspace/src/client/navigation.ts:319,530`、`ui-plugin-manager/src/client/index.ts:158-169`、`ui-open-in-app/src/client/index.ts:79` | `ctx.layout.{panelInfo,selectPanel,beginNavigation,toggleSidebar}` | np-integration |
| 25 | `configForms` 服务 | 定义位置未确认；消费 `ui-action-cards/src/client/mount.ts:57`、`ui-settings-models/src/client/index.ts:97` | 同上 + 13 个包 | `ctx.configForms.{get,describe,whileServed}` + 设置写回 `hostCall` | np-integration |
| 26 | `sessions`/`remoteAccess`/`remote.*` 类型化方法 | `ui-chat`、`ui-conversation` 等 16/33 个包（`useWorkspaces` 消费点 `ui-workspace/src/client/WorkspacePicker.tsx:82`、`ui-conversation/src/client/skeleton/ConversationContent.tsx:36`） | `useSessions/useSession` 组件座位 + `remote.<domain>.<method>` 目录 | np-runtime（`hostCall` 之上加方法目录） |
| 27 | 桌面 preload 面（文件保存/拖拽/剪贴板图/设备信息/更新） | `apps/desktop/src/preload-app.ts:16-123`、`apps/desktop/src/ipc.ts` | `file-upload`、`ui-file-drag`、`ui-directory-picker-native`、`ui-open-in-app` 的宿主侧动作 | 原生对应面（或明确标注「平台差异，不承接」并给出 `dshDesktop` 兼容 shim） | np-integration（需 lead 决定） |

### 3.4 低危 / 待确认

| # | 项 | 状态 |
|---|---|---|
| 28 | `inline: true`（9 个 slot）：官方用 `span` 锚点与行内错误占位；我们一律块级 | missing（行内渲染时再补） |
| 29 | scope `session-maybe`（5 个）：`conversation.header`、`conversation.composer.bar`、`conversation.input.attachments`、`conversation.hero.agentPreset`、`main.conversation` | missing（随 session 通路一起补） |
| 30 | `keyedHooks` / `KeyedSnapshotSelectorHook` | missing（无消费证据，暂列 P2 之后） |
| 31 | `hookContext`（菜单开合、Tab 信息） | missing |
| 32 | `src/client/apply.ts` 之外的注册位置（`registerAgentTeamUi` 等 helper）已被扫描（`compile.ts:762-770`），标 covered | covered |
| 33 | `dsh.client` 未知成员：官方静默丢弃，我们保留到 `Client.Unknown` | covered |
| 34 | 扫描中 19 个「只在注册侧出现」的 slot 名（如 `conversation.user.text`、`sidebar.files.tree`、`sidebar.panel.icon`、`conversation.session.panel.fold`、`workspace.picker`） | 声明位置 `未确认`（可能来自 `.tsx` 内的声明块或非 client 组），不影响缺口结论 |
| 35 | `native plugin` 版本面：官方 `package.json` 与我们的 IR 版本无对应关系 | 未确认 |

## 4. 附加接口建议（明确标注：超集新增，不替换官方语义）

| 建议接口 | 语义 | 与官方关系 |
|---|---|---|
| `slots[].native.virtualList` | 大列表窗口化渲染（flow/tool 行、对话长列表） | 新增：官方用 `@tanstack/react-virtual`（基线模块），我们原生实现，官方 IR 照旧可跑 |
| `slots[].native.gpuEffect` | 模糊/阴影/过渡的 GPU 通道 | 新增：官方 `--dsw-*` 渐变阴影（`gradient-shadow-text.css`）之外的原生加速 |
| `slots[].native.dialog` | 原生文件/目录/确认对话框（`ui-directory-picker-native` 的宿主侧） | 新增：官方走 preload `__DSH_DIRECTORY_PICKER__.pick`，我们给等价原生面 + 该 world 键 shim |
| `native.scroll` 事件 | 原生滚动/滚动边界（`conversation.chat.flow` 的 viewport hooks 需要） | 新增：官方靠 CSS scroll-state container，我们给事件 |
| `native.dragSource` | 原生文件拖出（`ui-file-drag`、附件拖拽） | 新增：官方 `fileDrag.prepare/start/release` 的原生等价 |
| `native.textMeasure` | CJK 文本度量（spec 00-overview:55 的关键风险） | 新增：官方由浏览器排版负责 |
| `slot.priority` + `slot.cell` 显式化 | 暴露遮蔽单元，便于插件自检 | **新增字段**，不改变官方 `priority` 语义 |
| `SlotContribution.Render/renderAt(at)`、`Options.SlotContent` | 宿主生成 slot 内容 | 新增（见 2.1） |
| `Runtime.Partials()/MissingIcons()` | 降级自述 | 新增 |

红线：以上都只能**新增字段/新增座位**，不得改变 `name`/`key`/`priority`/`children`/`store`/`locale`/`select` 的官方语义。

## 5. 验证建议：用自动化证明「官方插件零改动可跑」

### 5.1 验收样例（5 个，覆盖不同扩展面）

括号内行号相对于该包根（如 `ui-brand-official` 的 `src/client/index.ts:17`）。

| 样例 | 用到的 slot | 用到的 inject | 其他扩展面 | 为什么选它 |
|---|---|---|---|---|
| **ui-brand-official** | `conversation.hero.frame`(hoc) `sidebar.brand.mark` `sidebar.brand.name`（`src/client/index.ts:17,24,25`） | `['slots']`（:10） | 生成器多注册（yield） | 最小的 hoc + 单座用例，先跑通 |
| **ui-jobs** | `conversation.session.panel.section`(:40) `.indicator`(:58) | `['jobs','slots','locale']`(:29) | `locale.register`(:36)、`store`(:47)、`primitives` | 覆盖 locale 座位 + store + 面板座 |
| **ui-settings-models** | `settings.section`(:143)、`settings.onboarding`(:154,160)、`settings.models.provider-card`(keyed)、`.models.footer`(list) | 8 项（:72） | `configForms.describe/get`(:97,116)、`locale`(:91) | 覆盖 settings 域 + keyed + 我们已接的 kernel 座 |
| **ui-action-cards** | `conversation.chat.turnTail`(:42)、`conversation.chat.markdown.fence`(hoc,:54)、`settings.general.item`(:58) | `['slots','locale','remote','remote.actionCards','configForms']`(:31) | `configForms.whileServed`(:58)、`locale.register`(:41) | 覆盖 `ctx.slots.inject` 包装、hoc、远程服务 |
| **ui-sidebar-right**（负例→转正） | `rightbar.session`(:243)、`sidebar.right.pane.tab`、`contextMenu.icon/content` | 7 项 | `ctx.contextMenus.register`(:141)、`ctx.shortcuts.closeWindow`(:196)、tab 类型注册 | 今天必须**编译失败并报 `rightbar.session`**；补齐域与 menus 后必须渲染 |

追加一个纯负例：**ui-context-menu**（`contextMenu.button`，`src/client/index.ts:135`）——用于证明「未支持即失败且带 `文件:行号`」，而不是静默降级。

### 5.2 转译器 e2e 用例清单（每条一个断言）

| 用例 | 输入 | 期望 |
|---|---|---|
| e2e-clist | 5 个包 `package.json` | 解析出 platform/inject/external/immediately，`./client` 缺失时报错 |
| e2e-hooks-inject | ui-brand-official | `inject:['slots']` 记入 IR；`apply` 只走 `ctx.slots.inject` 仍能发现注册 |
| e2e-hier | ui-chat `conversation.chat.node` | 每个 `key` 一条 IR 注册；渲染按 owner entryKey 只出 1 条 |
| e2e-chain | ui-approval `conversation.composer` | `select` 编成函数 id，运行期按 priority 链序选举，`matched` 注入，全 null 走 fallback |
| e2e-hoc | ui-brand-official `conversation.hero.frame` | 层包裹 children，空贡献原样返回 |
| e2e-keyed-menu | ui-context-menu / ui-workspace | `contextMenu.icon` 的 `key` 与 target 一致才渲染 |
| e2e-store | ui-jobs | `store` 建实例、`useStore(sel)` 读、dispose 回收 |
| e2e-locale | ui-settings-models | `locale: NS` 合成 `t`，`t('x',{n})` 带参；缺语言回退链 |
| e2e-fail-loud | 每个未支持面各一例（未知 slot 域、registerFactory、renderSlotChain、useContext、未支持 CSS/hook） | **编译失败 + `文件:行号`**；失败清单进 CI |
| e2e-primitives | 5 例渲染 | `Partials()` 为空集，或列出未补组件并阻止达标 |

### 5.3 门槛

1. `gofmt -l`、`go vet ./...` 无输出；`go test ./internal/nativeplugin/... -count=1` 通过（`.research/native-plugin/spec/00-overview.md:47-48`）。
2. 转译器覆盖率报告（`compile.ts:5946-5964` 的 metadata）里 `deferred`/`partial` 必须为空，否则不许标「零改动可跑」。
3. 每个样例截图存 `.research/native-plugin/shots/`（`00-overview.md:50`）。
4. 缺口 1–16 逐条关掉时同步更新本文 §2/§3 的状态与计数。

## 6. 补接口顺序（建议）

1. **P0-a 域扩展**（缺口 1）：`slots.go:91-107` + `ir.go:491-493` → 解 8 包硬失败。
2. **P0-b IR 字段补齐**（缺口 5/7/9/10/14/17）：`key` `priority` `select` `children` `store` `locale` + `plugin.inject`，编译期缺一即失败。
3. **P0-c 运行时按 kind 派发**（缺口 5/9/10/14）：single 遮蔽、keyed 派发、chain 选举、hoc 包裹、store 座位。
4. **P1 primitives**（缺口 16）：优先 `Menu/MenuSurface/Modal/SegmentedTabs/JsonTree/DiffBlock/CodeBlock/TerminalBlock`（对话与设置最常用）。
5. **P1 服务接线**（缺口 3/21/22/23/24/25）：`commandUi`→`contextMenus`→`shortcuts`→`layout`→`configForms`→`sessions`。
6. **P2 i18n/主题**（缺口 17/19/20）：`t(ns,key,params)` + 8 语言 + token 全量表。
