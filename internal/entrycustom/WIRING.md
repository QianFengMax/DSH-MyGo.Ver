# internal/entrycustom 接线说明（WIRING）

官方包：`@deepseek-ai/dsh-client-ui-entry-customization`
（`.research/upstream/dsh-full/packages/client/ui-entry-customization`）。

本包是它的 Go 原生实现：入口模型、排序/显示规则、More 菜单行合成、固定文案与样式数值、
pin 内存状态、以及宿主自有的 JSON 持久化文档。**不含 React / Cordis / 根包依赖**，
唯一内部依赖是 `dsh-mygo/internal/storeapi`（官方 `createSnapshotStore` 的 Go 镜像，
用在 `Pins` 上）。本目录之外没有改动任何文件；根包接线由 lead 按本文执行。

---

## 1. 官方对接点（必须对齐的四处）

| 项 | 官方值 | 本包 API |
|---|---|---|
| 三个 slot | `sidebar.panellist.actions` / `conversation.session.header.views.actions` / `sidebar.right.tab.guide.actions` | `Region.SlotName()`、`RegionFromSlot()` |
| 注册 id | `entry-customization` | `RegistrationID` |
| locale 命名空间 | `entryCustomization`（8 语言） | `LocaleNamespace`、`Translate()`、`Languages()` |
| 产品事件 | `more_menu_item_click` + `{region, action}`，先关菜单、再上报、再动作 | `AnalyticsEvent`、`Host.SelectEntry/Browse/Create` |

同一份行集注册进三个区域（`src/client/index.ts:54-65`），由各区域 owner 提供
`entries` 与导航回调；包本身**不保存菜单开合状态**，宿主先关菜单再执行动作。

---

## 2. 接线步骤

### 2.1 语言

根包现有 `officialLanguageID(c.Locale())` 只返回 `"zh"` / `"en"` / `""`
（`official_locale.go:30-39`）。映射：

```go
lang := entrycustom.LangEN
switch officialLanguageID(c.Locale()) {
case "zh":
    lang = entrycustom.LangZH
case "":
    // 官方 locale 服务的兜底是英文（README/官方 locale: FALLBACK_LOCALE = 'en'）
}
```

本包另带 ja/es/fr/de/ru/pt 全量文案；以后语言选择器扩展时直接传对应 `Lang` 即可。

### 2.2 侧栏「更多」菜单（`official_sidebar.go:214-321`）

现在 `sidebarMoreFlyout` 里硬编码了两行（浏览插件 / 创建你的插件）。接成数据驱动：

```go
// 1) 面板名册：root 当前的面板清单，按官方排序规则（order 升序，同 order 保持注册顺序）
panels := []entrycustom.Panel{
    {ID: entrycustom.FixedPanelID, Label: "插件", Order: 0}, // 固定入口，永不进菜单
    {ID: "schedules", Label: "自动化任务", Order: 1},
    // ... 其余面板
}
panels = entrycustom.SortPanels(panels)

// 2) 面板 -> 菜单条目：自动排除 plugins，读 pin 状态，标记当前面板
entries := entrycustom.PanelsToEntries(panels, a.entryPins, a.panel)

// 3) 合成行：侧栏只列未固定条目；browseAvailable = 当前 Peer 能否进入插件页
menu := entrycustom.BuildMenu(entrycustom.RegionSidebar, entries, browseAvailable, lang)
```

渲染每行时：

- `Row.Kind == RowEntry`：16px 面板图标（官方走 `sidebar.panel.icon` factory，
  `IconPanel`，参数 `{id, size: 16, active}`；root 用现有 `glyph`）、标题、
  `Row.Active` 时显示行尾对勾并把 `aria-current` 置为 `page`；
  `Row.Pinnable` 时画 22×22 pin 按钮（tooltip `Row.PinTooltip`，
  `aria-label` `Row.PinLabel`），点击只调 `a.entryPins.SetPinned(id, true)` 并关菜单，
  **不打开面板**。
- `Row.Kind == RowBrowse`：pinwheel 图标 + `Row.Label`；`Row.SeparatorBefore` 时先画分隔线。
- `Row.Kind == RowCreate`：plus 图标 + `Row.Label`；同样遵循 `Row.SeparatorBefore`。

分隔线规则（官方 `EntryMenuContent.tsx:62,66`）：有可见条目时，browse 行前有分隔线；
**没有** browsing 时，create 行前才有分隔线。当前 root 的 288px 菜单、40px 行高、
16px 图标、14px 标签（`official_sidebar.go:242-251,277-289`）保持不变。

### 2.3 工作区/会话两区的「更多」

官方正文明确：工作区/会话的更多菜单同样以 **browse + create** 收尾，会话区还会列
「收起的 View」。root 现有位置：

- 工作区视图选项菜单：`official_sidebar.go:391-398` 已有 `创建你的插件`；
  用 `entrycustom.BuildMenu(entrycustom.RegionConversation, nil, browseAvailable, lang)`
  取行集，在现有分隔线之后渲染（顺序：browse → create）。
- 会话标题菜单：`official_sidebar.go:586-592` 已有 `创建你的插件`；同上。
- 会话 View 注册表就绪后，把「未显示在标签条上的 View」按注册顺序放进
  `entries`；会话区**不按 pin 过滤**（官方三种区域规则里只有侧栏过滤），
  pin 只影响标签条宽度预算。

### 2.4 右侧栏 guide 菜单

右侧栏 guide 卡片的 More 菜单只画两个动作行，**忽略 owner 传入的 entries**
（官方 `EntryMenuContent.tsx:38`）：

```go
menu := entrycustom.BuildMenu(entrycustom.RegionRightbar, nil, browseAvailable, lang)
// => 只有 browse（可选）与 create
```

### 2.5 行动作（`Host`）

官方三条点击路径都**先 `onDismiss()` 再动作**（`EntryMenuContent.tsx:47,63,67`），
本包把它固化在 `Host` 里，宿主不需要自己保证顺序：

```go
host := entrycustom.Host{
    // 关菜单：区域 owner 的 onDismiss
    Dismiss: func() { a.sidebarMoreFlyout.open = false },
    // 打开条目：只导航，不改 pin（官方 onOpen）
    OpenEntry: func(entry entrycustom.Entry) {
        a.panel = entry.ID
    },
    // 可选：没有产品分析服务时传 nil，行为不变且不上报（官方同样可选）
    Track: func(event string, attributes entrycustom.EventAttributes) {
        // event == entrycustom.AnalyticsEvent
        // attributes.Region / attributes.Action
    },
    // 可选：插件页导航不可用时传 nil；为 nil 时 browse 行仍可上报，只是不跳转
    OpenPlugins: func() { a.panel = "plugins" },
    // 可选：创建草稿；官方 startSession(undefined, {agentPreset:'cordis',
    // prompt, whenDraftExists:'append'})
    StartDraft: func(spec entrycustom.DraftSpec) {
        // spec.AgentPreset == "cordis"，spec.WhenDraftExists == "append"
        a.createPluginDraftForSpec(spec) // 见下
    },
}

// 渲染层按行调用（顺序由 Host 保证：Dismiss -> Track -> 动作）：
host.SelectEntry(entry)   // 条目行
host.Browse(region)       // browse 行：Dismiss -> Track(browse_plugins) -> OpenPlugins
host.Create(region, lang) // create 行：Dismiss -> Track(create_plugin) -> StartDraft
host.Dismiss()            // pin 按钮：只关菜单，随后 a.entryPins.SetPinned(id, true)
```

`createPluginDraftForSpec` 可复用现有 `createPluginDraftFor`
（`official_sidebar.go:310-321`）：新建空白/可复用空白 Session；
`strings.TrimSpace(a.draft) != ""` 时 `a.draft += "\n\n" + spec.Prompt`，否则
`a.draft = spec.Prompt`；绝不发送。现有 `pluginCreationPrompts` map 可整段删除，
改由 `entrycustom.CreatePrompt(region, lang)` 提供（8 语言、与官方逐字一致）。

`browseAvailable` 对应官方可选的 `pluginNavigation` 服务：插件页有权限时为 true，
否则为 false —— 只影响 browse 行，不影响 More 按钮、条目行和 create 行
（官方 `README.md:37`）。

---

## 3. Pin 状态与持久化（宿主自有）

官方 pin 只在区域 owner 内存里：插件重载恢复默认，**不读不写 localStorage**
（`README.md:68-69`；`ui-sidebar/src/client/panel-pins.ts:21-35`）。
`Pins` 保持同一语义，只是多了一个可选的宿主持久化出口：

```go
// 启动：没有文件时用 NewPins()；有文件时先校验，坏文件整份回退默认值
raw, _ := os.ReadFile(filepath.Join(a.stateDir, "entry-customization.json"))
settings, err := entrycustom.DecodeSettingsOrFallback(raw) // 非法 -> DefaultSettings + 错误
a.entryPins = entrycustom.NewPinsFromSettings(settings)

// 变更：SetPinned 返回是否真的变了；只有变了才需要写盘
if a.entryPins.SetPinned(id, pinned) {
    if raw, err := a.entryPins.Settings().Encode(); err == nil {
        // 宿主自行原子写 entry-customization.json（0600），包不碰文件系统
    }
}
```

也可以把 `Pins.Settings()` 的值嵌进现有 `client-preferences.json`
（`official_settings.go:1143-1196`）的某个键；无论放哪，**JSON 文档结构就是
`Settings`**：

```json
{"version":1,"unpinned":["schedules"]}
```

字段与校验（`settings.go`）：

| 字段 | 规则 |
|---|---|
| `version` | 必须是 `1`；缺失/其它值 → 整份文档非法 → 回退默认 |
| `unpinned` | 面板 id 数组；`null`/缺失 = 空；空字符串非法；重复取首次；`plugins` 自动丢弃（固定入口永不可取消固定）；未注册 id **保留**（插件回来时恢复 pin 选择） |
| 未知字段 | 忽略（`version` 负责演进） |

`MergeSettings(base, update)` 是纯函数：按 base 顺序 + update 新增 id 求并集，
用于「内存里的 pin 变更」与「上次存盘文档」合并。

---

## 4. 样式数值（`style.go`）

`Styles()` 是 `EntryMenu.module.css:1-32` 的逐条结构化副本（40 条声明、16 个选择器，
已与官方 CSS 逐条核对）；原生渲染直接取常量：

| 用途 | 值 |
|---|---|
| 行内图标 | `EntryIconBox = 16`，`PanelIconSize = 16` |
| 图标/标题间距 | `EntryNameGap = 8` |
| 侧栏标题右留白（给 pin 让位） | `EntryNameRightPadding = 28` |
| pin 按钮 | `PinButtonSize = 22`，图标 `PinIconSize = 14` |
| 对勾位置 | `ActiveMarkRightOffset = 9` |
| pin 锚点位置 | `PinAnchorRightOffset = 6` |
| 颜色 | `TokenLabelTertiary`（pin 静息）、`TokenLabelPrimary`（pin 悬停）、`TokenInteractiveBgHover`（整行悬停） |

交互动效（官方 CSS 已覆盖，原生渲染按同一规则实现）：可悬停设备上，行内对勾默认隐藏、
pin 隐藏；行悬停或键盘聚焦时二者互换（对勾淡出、pin 淡入）；pin 悬停只改图标颜色，
整行保持高亮；不可悬停设备直接显示 pin 按钮。

---

## 5. 验收

```powershell
go test ./internal/entrycustom -count=1
```

覆盖：默认配置（三区域默认只有 create 行）、非法配置回退（版本/结构/字段级校验）、
排序稳定性（同 order 保持注册顺序、输入不被修改）、三区域显示规则、分隔线规则、
pin 幂等/固定入口/未知 id、8 语言 56 条文案与 8 条包元数据（与官方逐字一致）、
样式选择器与数值、`Host` 的「关菜单 → 上报 → 动作」顺序。

## 6. 边界

- 本包不注册 slot、不建 UI 树；`Menu`/`Row` 只是数据，slot 注册与渲染仍归 root
  （或 `internal/kernel/slots`）。
- 本包不写文件、不读环境、不持有全局状态：`Pins` 由 root 的 `desktop` 持有，
  持久化路径与写盘时机由 root 决定。
- 官方 `css-modules.d.ts` 与 React 组件/CSS Modules 运行时不在 Go 侧镜像范围内。
