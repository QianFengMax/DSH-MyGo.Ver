# 接线说明：internal/sidebarfiles → 根包

本包是官方 `@deepseek-ai/dsh-client-ui-sidebar-files` 的 Go 原生实现，**不 import 根包 `main`**，也不 import `internal/nativeplugin`（IR 编译器）。
根包要接的只有两件事：**在哪些 View 里调用哪几个导出函数**，以及**给 `sidebarfiles.Deps` 填什么**。

所有根文件改动属 lead，本包不动。

---

## 1. 调用点（谁调用谁）

| 根包位置（现状） | 改成调用 | 说明 |
|---|---|---|
| `official_rightbar.go:485` `rightbarFilesBody` | `sidebarfiles.Page(c, deps, PageInput{...})` | `files` tab 的整页：header + 全高 navigator（替代现在的 `nativeWorkspacePathRow` + `nativeWorkspaceTree`/`nativeWorkspacePreview` 组合） |
| `official_rightbar.go:236` `rightbarTabTitle`（kind `files` 分支） | `sidebarfiles.Title(c, deps, "文件")` | 官方 `FilesTitle.tsx:17-24`：文件夹图标 + tab 标题 |
| `official_rightbar.go:468-484` `init()` 注册 `files` 类型 | 不变 | 仍是 `registerRightbarTab(...)`；`Body` 指向新的 `rightbarFilesBody` |
| `official_native_workspace.go:357` `nativeWorkspacePathRow` | 不再由 files 页调用 | 若侧栏（`official_sidebar.go`）仍要旧路径行，可保留 |
| `official_native_workspace.go:395` `nativeWorkspaceTree` / `:416` `nativeWorkspaceRows` / `:474` `nativeWorkspacePreview` | 不再由 files 页调用 | 删除或留给旧侧栏；行样式数值已由本包承担 |
| `official_document_preview.go`（预览页 header 的目录树开关，若存在） | `sidebarfiles.NavigatorToggle(c, deps, open)` | 官方 `NavigatorToggle.tsx:42-66`；本包只画控件，点击语义由根包接 |

`Page` 内部只调用本包的 `Header`、`Navigator`、`Tree`、`SearchBar`、`SearchStatus`、`searchFailure`、`searchNotes`、`note`。根包不需要再直接调这些，除非要单独嵌一块树（例如预览页旁挂）：

```
sidebarfiles.Page(...)            // 整页（files tab）
sidebarfiles.Navigator(...)       // 单 pane 的导航器（预览页旁挂）
sidebarfiles.Tree(...)            // 只有树（自绘容器）
sidebarfiles.Title(...)           // chip 标题
sidebarfiles.NavigatorToggle(...) // 显示/隐藏文件树
```

## 2. 一层 Controller 就是官方 face 的目录半边

```go
controller := sidebarfiles.NewController(deps, state, sessionID, paneID, root)
controller.Start()                                  // hold(): 列根 + 开 watch
controller.ShowHidden = preferences.ShowHidden      // 来自搜索偏好
controller.CanOpen = func(e sidebarfiles.TreeEntry) bool { ... } // 有没有 viewer
treeInput  := controller.TreeInput(currentFile)     // 树的输入（nil = 还没开始）
searchTree := controller.SearchTreeInput(currentFile)
paneState  := controller.PaneState()                // 读 query / width / open / search
controller.Toggle / Open / Reload / SetAutoRefresh / Close
controller.Search(search, preferences)              // 每个绘制帧后可调；query 没变就什么都不做
controller.RetrySearch(search, preferences)
controller.CancelSearch()
```

- `state` 每个 Session 一份：`sidebarfiles.NewFilesState()`，建议挂在根包的 `nativeWorkspaceSession` 上（`official_native_workspace.go:32-42`），键用 rightbar pane id（根包现在只有一个 pane，用 `a.sessionID` 即可）。
- `controller.Search` 内部起 goroutine 跑传进去的 `SearchWorkspace`，结束后写 store 并调 `Deps.Redraw`；`query` 通过 `paneState.Query` 的指针交给 `SearchBar`（`ui.TextInput` 直接写字符串），所以**每帧画完调一次 `controller.Search`** 即可，不需要额外的输入回调。
- `root` 用 `a.project.Path`（官方是 Session 的 cwd）。

## 3. Deps 逐字段：根包要给什么

| 字段 | 根包来源 | 备注 |
|---|---|---|
| `List func(dir string) (sidebarfiles.DirLevel, error)` | 参考 `readNativeWorkspace`（`official_native_workspace.go:210-245`）：`os.OpenRoot` + `os.ReadDir` 一层 | 返回 `Name` + `Type`（`KindDirectory`/`KindFile`）；错误文案进 `RemoteFailure.Message`，code 固定 `workspace-file/unavailable`（本包 `Controller.listLocked`） |
| `Watch func(dir string, changed func()) (stop func(), err error)` | mygo 的 watch（根包已有 `watch.go`/`mygo.Watch*` 用法） | `changed` 可能在**别的 goroutine** 回调；本包已加锁，tap 结束后调 `Redraw`。没能力时返回 `nil, nil`（合法：等于不监听） |
| `Theme *ui.Theme` | `c.Theme()` | 只提供颜色/边框 |
| `Colors *sidebarfiles.Colors` | 可选。根包若想用官方 `--dsw-alias-*` 精确色（`interactive-bg-hover`/`active`、`label-secondary/tertiary`、`state-business-primary`），填这里覆盖 | nil 时由 `ThemeColors(theme)` 推 |
| `Glyph func(c *ui.Context, name string, size float32) ui.Element` | 根包 `glyph`（`view.go:47-52`）签名**完全一致**，直接传 `glyph` | 需要的图标名：`folder`、`folder-close-regular`、`folder-open-regular`、`file`、`refresh-outline-regular`、`search-outline-regular`、`close-outline-regular`、`eye-outline-regular`、`eye-off-outline-regular`（`assets/official/*.svg` 里都有） |
| `Text sidebarfiles.Text` | `nil` 用中文（`locales.ts` zh）；多语言时传一个 `func(key sidebarfiles.Key, vars ...sidebarfiles.KV) string`，可复用 `sidebarfiles.Zh` 兜底 | 官方 zh 文案逐条在 `locales.go` |
| `Toggle func(entry sidebarfiles.TreeEntry, expand bool)` | `controller.Toggle` | 树行点击 |
| `Open func(entry sidebarfiles.TreeEntry)` | `controller.Open` | 文件行点击（`Deps.Open` 里再调 `a.openNativeWorkspaceFile`，见下） |
| `Reload func()` | `controller.Reload` | header 的“重新读取” |
| `SetAutoRefresh func(bool)` | `controller.SetAutoRefresh` | 官方把该控件画在 `hidden` 的 span 里，所以本包不画；留着接口 |
| `FocusSearch func()` | 让搜索栏出现并聚焦：`searchBarOpen=true` + `controller.PaneState().SearchBarShown` | header 的放大镜 |
| `ClearSearch func()` | `pane.Query = ""` + `controller.CancelSearch()` | 搜索栏的 × |
| `ToggleHiddenEntries func()` | 翻转该 workspace 的 `ShowHidden` 偏好（`controller.ShowHidden` 同步） | 搜索栏的眼睛 |
| `RetrySearch func()` | `func(){ controller.RetrySearch(search, preferences) }` | 搜索失败的重试 |
| `Redraw func()` | `c.Invalidate()` | 点击后重画 |

`Deps.Open` 建议实现为：

```go
Open: func(entry sidebarfiles.TreeEntry) {
    rel, ok := sidebarfiles.UnderRoot(entry.Path, a.project.Path) // 绝对路径 → 相对
    if !ok { return }
    a.openNativeWorkspaceFile(pane, rel)   // official_native_workspace.go:182
}
```

`Controller.CanOpen` 建议实现为“有没有 tab 类型声明能打开该地址”：

```go
controller.CanOpen = func(entry sidebarfiles.TreeEntry) bool {
    address := sidebarfiles.SessionFileAddress(a.sessionID, entry.Path)
    return len(a.rightbarCandidates(address)) > 0 // 根包的 tab 注册表，对位 face.ts canOpenOf
}
```

## 4. 搜索：`SearchWorkspace`

`Controller.Search` 需要：

```go
type SearchWorkspace func(sessionID string,
    request sidebarfiles.WorkspaceSearchRequest,
    canceled <-chan struct{}) (sidebarfiles.WorkspaceSearchAnswer, *sidebarfiles.RemoteFailure)
```

三种接法：

1. **Host 有 `workspaceFiles.search`**（官方路径）：把请求翻成 Host 调用，`Matches` 用 `Kind` 表达 file/directory，`RemoteFailure.Code/Message` 直接带回来。请求体用 `sidebarfiles.WorkspaceSearchRequest`（对位 `search-workspace.ts:12-22`），排除路径用 `sidebarfiles.EnabledPaths`（已在 `SearchRequestOf` 里拼好）。
2. **本地搜索**（无 Host 时）：在根包按 `request.Query`/`ExcludedPaths`/`IncludeHidden`/`RespectGitignore` 走目录；规则语义直接复用本包：`NormalizeRulePath`、`IsHiddenEntry`、`AddRule`、`RemoveRule`、`EnabledPaths`、`IsDefaultRules`。
3. `nil`：`Controller.Search` 直接返回，树照常工作。

结果写回（`Controller` 内部做）：`SearchResultOf` / `SearchFailureOf`，后者文案走 `FailureLine`。

## 5. 每一帧的调用形状（`rightbarFilesBody`）

```go
func (a *desktop) rightbarFilesBody(c *ui.Context) {
    pane := a.nativeWorkspace.sessions[a.sessionID]
    if pane == nil {
        a.rightbarNote(c, sidebarfiles.Zh(sidebarfiles.KeyNoWorkspace))
        return
    }
    ctl := a.files[pane.id]                       // *sidebarfiles.Controller，按 session 建一次
    deps := a.filesDeps(c, pane, ctl)             // 上面第 3 节
    sidebarfiles.Page(c, deps, sidebarfiles.PageInput{
        Workspace:   a.project.Path,              // 空串 → “这个会话没有工作区目录。”
        AutoRefresh: autoRefreshPtr(pane),        // 没列过树时给 nil
        Navigator: sidebarfiles.NavigatorInput{
            Page:          true,                  // files 页：始终显示、占满
            Width:         ctl.PaneState().Width, // 260 默认
            RowWidth:      nil,                   // 有测量再给；决定了 push/overlay/fill 的宽度
            Query:         &ctl.PaneState().Query,
            ShowHidden:    ctl.ShowHidden,
            SearchBarOpen: searchBarOpen(pane),
            Search:        ctl.PaneState().Search,
            Tree:          ctl.TreeInput(currentFileRel),
            SearchTree:    ctl.SearchTreeInput(currentFileRel),
        },
    })
    ctl.Search(a.filesSearch, a.filesPreferences) // 每帧一次；query 没变是空操作
}
```

`currentFileRel` 是 tab 里那个文件相对 workspace 的路径（官方 `relativeFileOf`）：
`sidebarfiles.RelativeFileOf(address, sessionID, root)`，再 `sidebarfiles.LocateFile(tree, rel)` 取 `location.Current`；没有 tab 文件时传 `""`。

## 6. 偏好与持久化

- 官方按 workspace root 存一份搜索偏好（`search-preferences.ts`）：键用 `sidebarfiles.WorkspaceKey(cwd)`，存储键 `sidebarfiles.SearchPreferencesStorageKey`。
- 读：`sidebarfiles.ReadSearchPreferences(jsonValue)`（每字段独立兜底；规则条数/合法性过滤）。
- 写：`sidebarfiles.ChangedSearchPreferences(prefs)` 得到“只含与默认不同的字段”的 map，`nil` 表示删掉该 root 的条目。
- `ShowHidden` 同时决定树是否列隐藏项：给 `controller.ShowHidden` 和 `NavigatorInput.ShowHidden`。

## 7. 本包**没有**画的官方部分（都是有意的，接的时候别以为是 bug）

| 官方 | 原因 / 建议 |
|---|---|
| `FileTree.tsx:111,123` row accessory slot（`sidebar.files.tree` 的 `accessory`） | 纯 slot 机制；本包 `Deps` 没有跨包 slot。若根包要挂，自己在行右侧另画一列 |
| `FilesBody.module.css:56-65` 拖动分隔条、`FileNavigator.tsx:306-348` 键盘调宽 | 根包 pane 宽度归 dock/layout 管；宽度只经 `NavigatorInput.Width` + `NavigatorGeometry` |
| `FileNavigator.tsx:423-428` 搜索设置面板（`SearchSettings.tsx`） | 本次任务清单里没有这个文件，故未实现；排除规则编辑用第 4 节的纯函数，面板可以另起一块 |
| `FileNavigator.tsx:93-109` ↑/↓ 在行间移动焦点 | 原生控件焦点由 mygo 处理；要接可在 `Deps` 外自建 |
| `face.ts:587-607` reveal（展开并滚动到当前文件）、`:732-737` 滚动位置记忆、`:738-749` 隐藏后焦点交还 | 需要滚动/焦点 API，根包已有部分能力；本包只给 `Controller.TreeInput(current)`，reveal 需要根包自己展开祖先 |
| `FilesBody.tsx:78-85` 自动刷新按钮 | 官方自己画在 `hidden` 的 span 里（不可见），故不画 |

## 8. 注册对位（slots）

官方 `index.ts:165-184` 注册的 5 个位置，对应本包：

| 官方 slot | 本包 | 根包 |
|---|---|---|
| `sidebar.files.tree`（root，Factory） | `Tree` + `TreeInput` | 若已有 `slotsapi` 注册表可注册；否则 `Page` 里已内联 |
| `sidebar.files.navigator`（session，Factory） | `Navigator` + `NavigatorInput` | 同上 |
| `sidebar.files.navigator.toggle`（session，Factory） | `NavigatorToggle` | 同 `rightbar` 注册 |
| `sidebar.right.pane.tab`（key = `files`） | `Page` | `registerRightbarTab` 的 `Body`（已存在） |
| `sidebar.right.pane.tab.title`（key = `files`） | `Title` | `rightbarTabTitle` |
| `sidebar.right.tab.files.actions`（list） | `HeaderInput.Actions` | 根包在 header 尾部追加自己的按钮（现在有“在文件管理器中显示”） |

## 9. 验证

```
go test ./internal/sidebarfiles/ -count=1
```

覆盖：树构建（含隐式目录、排序、自然序）、搜索规则（规范化/增删启停/默认/存储读回）、可见行（展开折叠、loading/failure/empty/hidden-only/truncated 注记、current/inactive/hidden）、搜索树与高亮、store 各 action、目录节点形态、渲染（行高 30 / 缩进 22 / 注释行 12px / 点击 / 文案）。
