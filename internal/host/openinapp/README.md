# openinapp — 官方「在应用中打开」（`menu.openIn`）能力的 Go 桥接

`internal/openinapp` 是官方 DSH 桌面的 open-in-app 能力的 Go 实现：菜单侧是
`@deepseek-ai/dsh-client-ui-open-in-app`，能力侧是 `@deepseek-ai/dsh-host-open-in-app`。
本包只依赖标准库，不是 Web 客户端的一部分，也不改 `go.mod` / `go.sum`。

## 1. 读过的官方文件（只读）

| 文件 | 读到的能力事实 |
| --- | --- |
| `packages/client/ui-open-in-app/README.md` | 「在应用中打开」子菜单由本插件以菜单项形式贡献；可用性/图标/启动都来自 host 包；没有 host 或没有可命名应用时不出这一项；应用列表按 host 顺序、子菜单里没有默认项；选择只在启动成功后才持久化；iOS/Android 成功提示「已在其它设备打开」，桌面客户端成功静默、失败出 toast。 |
| `packages/client/ui-open-in-app/src/client/session-open-with.ts` | `menu.openIn` 的注册方式：`contextMenus.register({ id: 'open-in-app.openWith', target: 'session' / 'sessionHeader', order: 500 })`，子项 id 为 `app:<catalogId>`，标签取 `t('app.<id>')`，图标 URL 为 `open-in-app/icon/<id>`；启动进行中父项和子项都禁用；没有会话目录或没有可命名应用时返回空菜单。 |
| `packages/client/ui-open-in-app/src/client/applications.ts` | `APP_LABEL_KEY`：catalog id → 文案键 `app.<id>`；字典里没有的 id 不显示（README 的「字典为菜单设门」）。 |
| `packages/client/ui-open-in-app/src/client/locales.ts` | `menu.openIn`：中文「在应用中打开」/ 英文 `Open in`；产品名（`PRODUCT_NAMES`）各语言相同，Finder/Explorer/文件管理器/终端在各语言字典里另有本地化；中文是键集基准。 |
| `packages/client/ui-open-in-app/src/client/controller.ts` | 两条 HTTP 调用：`GET open-in-app/apps`（`accept: application/json`，只读一次）/ `POST open-in-app/open`（`content-type: application/json`，体 `{app, path}`）；非 2xx 视为打开失败；启动中重复手势返回 `skipped`；选择存 `dsh.open-in-app.choice`，不可用时回退到第一个可命名应用。 |
| `packages/client/ui-open-in-app/tests/controller.client.spec.ts` | 路由是文档相对路径（`open-in-app/apps`、`open-in-app/open`，不是 `/open-in-app/...`）；非 OK / 非数组回答都收敛成空列表；404 与网络异常同样报 `openError`。 |
| `packages/host/open-in-app/README.md` | 三条 `webServer` 路由；路由要求 WebServer 准入与 owner Peer，非 owner 在探测/图标/启动之前就 403；固定白名单目录（编辑器与 IDE、Git GUI、终端、各平台文件管理器）；分辨率惰性、每 host 进程一次；卸载自愈、新装要重启；`probeTimeoutMs` / `iconTimeoutMs` / `launchWatchMs` 三个必填配置；SSH 启动时列表为空；图标平台差异。 |
| `packages/host/open-in-app/src/shared.ts` | 路由常量与线格式：`/open-in-app/apps`、`/open-in-app/icon`（前缀）、`/open-in-app/open`；响应 `{apps: string[]}`，请求 `{app, path}`。 |
| `packages/host/open-in-app/src/index.ts` | 路由实现细节：apps 与 open 除 403 外的方法限制（405 + `Allow`）；open 只接受 `application/json` 本质（否则 415），64 KiB 上限（413），体必须是含 string `app`/`path` 的 JSON（400），应用必须在「已解析且可用」集合内（400），路径必须非空且绝对（400），必须 `stat` 成目录（404）；成功 200 `{ok:true}`，启动失败 502 `{code:'launch-failed'}`；启动器 ENOENT 时对该条重新解析一次再重试；`cache-control: no-store`。 |
| `packages/host/open-in-app/src/catalog.ts` | 34 个 catalog id、菜单顺序、每平台探测链（`fixed` / `app` / `xcode` / `cli` / `file` / `scan` / `app-paths` / `install-record` / `github-desktop` / `desktop`）、`{path}` 参数 token、`shell-open` 只给文件管理器（`explorer.exe <dir>` 直接 spawn 不能可靠弹窗）。Windows 实际声明的条目见 §5。 |
| `packages/host/open-in-app/src/resolver.ts` | Windows 探测规则：`reg.exe query <root> /s`（App Paths 两个根、Uninstall 三个根，一次解析共享）、`parseRegistryDump`（默认值标记随语言本地化，按 `REG_*` 列对齐）、`recordLauncher`（`InstallLocation` + 相对启动器，或 `DisplayIcon` 去掉 `,<index>`）、`expandCandidate`（`${VAR}` + `~/`）、版本目录按 `numeric` 排序、`github-desktop` 需要 `GitHubDesktop.exe` 与 `resources/app/cli.js` 同时在、PATH 名字在进程内解析（无 shell）；启动 `launchDetachedApp`：`detached`、`stdio: 'ignore'`、凭证清洗环境、去掉 `ELECTRON_RUN_AS_NODE`、`launchWatchMs` 窗口内非零退出算失败、窗口到点仍在跑算成功且不杀；`shell-open` 走 `openNativePath`；`launchArgs` 只在参数里没有 `{path}` 时才把目录追加到 argv。 |
| `packages/host/open-in-app/tests/host-routes.spec.ts` | 路由行为基准：403/401 在探测前返回；apps 顺序 = catalog 顺序；一次分辨率服务 apps/open/icon；ENOENT 后重解析并在无法解析时从列表移除；405/415/400/404/413 的边界；空 catalog 的平台返回 `{apps: []}`；插件 dispose 后三条路由 404。 |
| `packages/host/open-in-app/tests/launch-detached.spec.ts` | 监听窗口结束后进程事件（exit 0 / exit 3 / error）都不再影响结果，`unref` 只调用一次、从不 `kill`。 |
| `packages/host/authentication-token/README.md`、`src/index.ts`、`src/browser-auth.ts` | 浏览器/API 的鉴权通道：根路径带启动 token 换 303 + Cookie；`GET /connect?token=<launch token>` 换 302 + 签名 Cookie `dsh-auth-<authority>`（`Path=/; HttpOnly; SameSite=Strict`，成功响应 `Location: ./api/remote.mux`），token 不匹配 401；所有受保护路由用该 Cookie 认人。 |
| `packages/host/authentication-desktop/README.md` | 桌面私有凭据通道：Electron 主进程与 host 之间用固定 Cookie 名 `dsh-desktop-session`，不经浏览器 Cookie 罐；这是另一条提供方，与 token 提供方并列。 |
| `packages/host/webserver/README.md` | 路由声明 `auth: 'required'` 由 Connection 的凭据校验裁决；没有决定时受保护路由 503。 |
| `packages/util/native-command/src/path-opener.ts` | Windows「打开」动词：把目标编成 file URI（`,` → `%2C`，`=` → `%3D`，非 ASCII 的百分号转义还原成字面字符）交给 `explorer.exe`，且 Explorer 委派给已运行桌面进程后退出码 1 视为成功。 |
| `packages/subprocess/subprocess/src/index.ts` | 子进程环境清洗：`SENSITIVE_ENV_PATTERN = /KEY|PASSWORD|SECRET|TOKEN/i`，再剔除全部 `DSH_*`（大小写不敏感），`PATH`/`HOME`/locale/代理保留。 |
| `packages/client/ui-open-in-app/src/client/open-path.ts`、`packages/api/session-controller/src/index.ts` | 另一条相邻但不同的通道：文件「默认应用打开 / 显示文件位置」走 Session Remote（`session.canOpenWorkspacePath`、`workspacePathApplications`、`openWorkspacePath`），文件关联由 `native-command` 提供；它不属于 `menu.openIn` 的目录应用目录。 |
| `apps/desktop/src/file-actions.ts` 及 `apps/desktop/src` 全目录 grep | **桌面端没有任何 open-in-app 通道**：`grep -i "open-in-app|openInApp|OPEN_IN_APP|workspacePathApplications|openWorkspacePath"` 无匹配；`file-actions.ts` 只做下载、另存、剪贴板图片读取。所以「在应用中打开」的唯一通道就是 host 的三条 HTTP 路由，不存在 Electron IPC / host 服务形态。 |

## 2. 能力事实（结论）

1. **子菜单来源**：客户端在每个 Session 的 Header「更多」菜单和行/标题右键菜单里注册一项 `openWith`，标签 `menu.openIn`（「在应用中打开」），子项来自 host 的应用列表，按 host 顺序排列；没有 host、没有会话目录或没有可命名应用时整项不出现。
2. **名单从哪来**：host 侧固定白名单（34 个 id），按当前平台声明探测链，惰性解析一次/进程；`GET /open-in-app/apps` 只回 id 数组，**不回名称、不回类别**；名称与图标是客户端的事（客户端字典 + `/open-in-app/icon/<id>`）。
3. **通道**：host 的 `webServer` 三条 HTTP 路由（无 IPC、无 host 服务、无桌面通道）。鉴权 = WebServer 准入 + owner Peer；凭据载体是 Cookie（浏览器 303/`/connect` 换签，桌面用私有 `dsh-desktop-session`）。
4. **执行**：`POST /open-in-app/open` 用 host 已解析好的「已验证启动器」直接启动，不在点击时重新探测；argv spawn（detached、无 stdio、清洗环境）或操作系统 shell 的 open 动词（文件管理器）；成功 = host 接受了这次操作，不等于目标应用加载完成。
5. **与「文件」侧能力的分界**：文件默认应用打开/在文件夹中显示走 Session Remote 与 `native-command` 的文件关联，不是本目录的子菜单通道。

## 3. 公开 API

```go
type App struct {
    ID    string // host catalog id，即线格式身份
    Label string // 显示名（官方 zh 字典，键为 "app." + ID）
    Kind  string // 派生分组：file-manager / editor / git / terminal（线格式无此字段）
}

type Opener interface {
    List(ctx context.Context) ([]App, error)
    Open(ctx context.Context, appID, target string) error
}

func NewHostOpener(baseURL, token string) *HostOpener
func (o *HostOpener) List(ctx context.Context) ([]App, error)
func (o *HostOpener) Open(ctx context.Context, appID, target string) error
type HostError struct { Path string; Status int; Code, Message string; Class error }

type Unavailable struct{}
func (Unavailable) List(ctx context.Context) ([]App, error)
func (Unavailable) Open(ctx context.Context, appID, target string) error

func NewLocalOpener() *LocalOpener
func (o *LocalOpener) List(ctx context.Context) ([]App, error)
func (o *LocalOpener) Open(ctx context.Context, appID, target string) error
```

哨兵错误（`errors.Is` 可用）：`ErrNotConnected`、`ErrUnauthorized`、`ErrRejected`、
`ErrLaunchFailed`、`ErrUnknownApp`、`ErrInvalidTarget`、`ErrTargetNotFound`。

## 4. HostOpener：照官方路由实现

- `GET {base}/open-in-app/apps`：`Accept: application/json`，解析 `{apps: [...]}`，保留 host 顺序，字典无法命名的 id 丢弃（与官方客户端「字典设门」一致）。
- `POST {base}/open-in-app/open`：`Content-Type: application/json`，体 `{"app":...,"path":...}`，2xx 即成功；target 原样发送（官方路由自己校验，客户端也从不预校验）。
- 鉴权：token 非空时先做官方 API 换取——`GET {base}/connect?token=<token>`，接受 302 并取走 `Set-Cookie`（`net/http` CookieJar 按 host/path 处理），同一 opener 只换一次；token 为空则跳过换取、直接请求（匿名路由或调用方自带凭据）。
- base URL 允许尾斜杠与挂载前缀（`/mount` 会保留）。
- 状态码 → 哨兵：401/403 → `ErrUnauthorized`；400/405/413/415 → `ErrRejected`；connect/apps 的 404 → `ErrNotConnected`（组合缺 token 通道或缺插件）；open 的 404 → `ErrTargetNotFound`（官方「目录不存在」）；502 → `ErrLaunchFailed`；其余状态只给 `HostError`，`HostError.Code/Message` 保留线格式的 `code`/`message`。
- 传输失败（连不上/被拒）→ `ErrNotConnected`（调用方的 ctx 取消则原样返回 `context.Canceled`）。

## 5. LocalOpener：照官方 Windows 探测规则在本机实现

官方能力在 host 进程内做本机探测；本包把同一套规则搬到 Go，供没有 Node host 的组合使用。
平台只实现 Windows（本桌面只发 Windows），其他平台解析为空列表——这正是官方
`specFor` 对「catalog 未声明该平台」的处理，不是悄悄吞掉。

Windows 条目（19 个，官方 catalog 顺序与探测链，逐条对应 `catalog.ts` 的 win32 段）：

| id | 探测链（按序） | 启动 |
| --- | --- | --- |
| explorer | fixed `shell-open` | `explorer.exe <file URI>`（`,`→`%2C`、`=`→`%3D`、非 ASCII 还原；不等待退出，因此不需要 Explorer 的委派退出码 1 特判） |
| cursor | App Paths `Cursor.exe` → Uninstall `Cursor` → `${LOCALAPPDATA}/Programs/cursor/Cursor.exe` | 目录追加到 argv |
| vscode | App Paths `Code.exe` → Uninstall `Microsoft Visual Studio Code` + `Code.exe` → `${LOCALAPPDATA}/Programs/Microsoft VS Code/Code.exe` → `${ProgramFiles}/Microsoft VS Code/Code.exe` | 同上 |
| vscodeinsiders | App Paths `Code - Insiders.exe` → Uninstall `Microsoft Visual Studio Code Insiders` + `Code - Insiders.exe` → `${LOCALAPPDATA}/Programs/Microsoft VS Code Insiders/Code - Insiders.exe` | 同上 |
| windsurf | App Paths `Windsurf.exe` → Uninstall `Windsurf` → `${LOCALAPPDATA}/Programs/Windsurf/Windsurf.exe` | 同上 |
| sublimetext | App Paths `sublime_text.exe` → Uninstall `Sublime Text` → `${ProgramFiles}/Sublime Text/sublime_text.exe` | 同上 |
| androidstudio | Uninstall `Android Studio` + `bin/studio64.exe` → `${ProgramFiles}/Android/Android Studio/bin/studio64.exe` | 同上 |
| intellij / pycharm / webstorm / phpstorm / goland / rider / rustrover | `${ProgramFiles}/JetBrains` 下 `产品名` 前缀的最新版本目录 + `bin/<exe>` → Uninstall `产品名` + `bin/<exe>` | 同上 |
| fork | Uninstall `Fork` → `${LOCALAPPDATA}/Fork/Fork.exe` | 同上 |
| github | `${LOCALAPPDATA}/GitHubDesktop/app-*` 中最新且同时有 `GitHubDesktop.exe` 与 `resources/app/cli.js` | `GitHubDesktop.exe <cli.js> open <dir>`，环境 `ELECTRON_RUN_AS_NODE=1`，隐藏窗口 |
| sublimemerge | App Paths `sublime_merge.exe` → Uninstall `Sublime Merge` → `${ProgramFiles}/Sublime Merge/sublime_merge.exe` | 目录追加 |
| windowsterminal | PATH `wt` | `wt -d <dir>` |
| gitbash | Uninstall `Git version` + `git-bash.exe` → `${ProgramFiles}/Git/git-bash.exe` | `git-bash.exe --cd=<dir>` |

探测细节与官方一致：`${VAR}` 展开（Windows 环境变量大小写不敏感）、`~/` 展开、`%VAR%`
注册表值展开、`App Paths` 只收 `.exe` 且用户 hive 优先、Uninstall 记录必须由磁盘上真实
可执行文件证明（`InstallLocation` + 相对启动器，或去掉 `,<index>` 的 `DisplayIcon`）、
版本目录按数字感知排序（`3.4.10` > `3.4.2`）、PATH 名字用 `exec.LookPath` 在进程内解析
（无 shell、无 `which`）。解析一次/opener（官方一次/进程）；启动遇到
`fs.ErrNotExist` 时对该条重解析一次并重试，证明不了就从后续列表移除（官方
`refreshResolution`）。启动参数里没有 `{path}` 才追加目录（官方 `launchArgs`）。

启动进程：`exec.Command` + `Start` + `Process.Release`，子进程 detached（Windows：
`DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP`）、无 stdio 管道、环境清洗（`KEY`/
`PASSWORD`/`SECRET`/`TOKEN` 与全部 `DSH_*` 剔除，去掉继承的 `ELECTRON_RUN_AS_NODE`；
官方 `scrubbedParentEnv` + launcher 自己的过滤）。调用方 ctx 在启动前检查，启动后不杀子进程。

目标校验（与官方 open 路由同序）：应用必须存在 → target 非空且绝对（`ErrInvalidTarget`）
→ `stat` 必须是目录（`ErrTargetNotFound`）。**不做目录穿越检查**：官方只判
`isAbsolute` + `stat().isDirectory()`，`...\child\..` 这种绝对路径会被接受，
本实现同样接受并原样传给启动器（测试 `TestLocalOpenerAcceptsAnAbsolutePathWithParentReference`
固定这一行为）。

## 6. Unavailable：什么时候标「能力不可用」

`Unavailable{}` 的两个方法都返回 `ErrNotConnected`，语义是「本组合没有这个能力」：

- 组合没有挂 `@deepseek-ai/dsh-host-open-in-app`（apps 路由 404）；
- 连不上 host（传输层失败），或桥接还没接线；
- 想先验证本机目录再放出菜单的调用方；
- 没有 token 通道可用的桌面私有凭据部署（见 §7）。

## 7. 找不到依据 / 明确没做的部分

| 项 | 状态 | 依据/说明 |
| --- | --- | --- |
| 图标 | **不在本包 API** | 官方有 `GET /open-in-app/icon/<id>`（PNG/SVG，1 小时缓存，缺失 404），但要求的 `App` 只有 `ID/Label/Kind`，没有图标字段。需要图标的 shell 自己 GET 该路由；本包不代取。 |
| 桌面私有凭据（`dsh-desktop-session` Cookie） | **未接** | 官方 Electron 主进程自己附加该 Cookie（`authentication-desktop`）。`NewHostOpener` 只实现 token 的 `/connect` 通道；对这类 host 会读成 `ErrUnauthorized`。Go 桌面若要接，需要拿到那条私有凭据值并按固定 Cookie 名附加，目前没有消费方证据，故不猜。 |
| 文件「默认应用打开 / 显示文件位置」 | **不在本包** | 那是 Session Remote（`session.openWorkspacePath` 等）+ `native-command` 文件关联的通道，不是目录应用目录。 |
| `launchWatchMs` 早退观察 | **未实现** | 官方在 `launchWatchMs` 窗口内（配置示例 1s，必填项）把「启动器立刻非零退出」归为失败、窗口到点仍在跑归为成功。本包以 `exec.Start` 成功即「已启动」，不占住调用方，也不为每个应用挂一个直到退出的等待 goroutine；因此也没有 Explorer 委派退出码 1 的特判。 |
| macOS / Linux 本机探测 | **未实现** | 官方有 darwin（`.app` 目录、`xcode-select`、`open -a`）与 linux（XDG desktop entry、`xdg-open`）spec；本桌面只发 Windows，其他平台按官方「未声明平台」语义返回空列表。 |
| 应用列表缓存 | **与官方客户端不同** | `HostOpener.List` 每次请求（host 侧本身只解析一次，成本是一条 HTTP）；官方浏览器 controller 每页只读一次。想要官方语义的调用方缓存第一次结果。 |
| 401 后自动重换凭据 | **未实现** | 凭据过期需调用方重建 opener（或先调 `Unavailable` 隐藏菜单）；包内不做隐式重试，避免把「host 拒绝」伪装成成功。 |
| 超时 / 三个配置项 | **不进 API** | 官方 host 要求 `probeTimeoutMs`/`iconTimeoutMs`/`launchWatchMs` 必填；本包由调用方的 `ctx` 控制超时（`http.Client` 不设 `Timeout`），没有配置面。 |
| 新增 catalog id | **需同步字典** | host 若新增 id，本包字典未收录就按官方「字典设门」隐藏，需要同时加 `apps.go` 一行。 |

## 8. 与官方行为不一致之处（逐条）

1. **错误不再被吞掉**：官方浏览器 controller 把可用性失败变成空列表、把启动失败变成
   `openError` toast；`HostOpener` 把失败作为 error 返回，由 shell 决定隐藏菜单、记日志或重试。
2. **不缓存可用性**：见 §7。
3. **`filepath.IsAbs` 与 Node `path.win32.isAbsolute` 的边界不同**：Node 认为 `\dir`
   （只有根分隔符、无盘符）是绝对路径，Go 的 `filepath.IsAbs` 认为不是。会话目录实际总是
   盘符或 UNC 路径，此差异只影响病态输入，记录在此。
4. **路径分隔符规范化**：catalog 模板用 `/` 拼路径，官方原样把 `C:\...\Local/Programs/...`
   交给 spawn（Windows 接受）；本包 `filepath.Clean` 成单一 `\` 写法再启动，指向同一文件。
5. **没有早退观察窗口**：见 §7（`launchWatchMs`）。
6. **没有 explorer 退出码 1 特判**：因为不等待退出，委派退出码不会出现。
7. **`Kind` 是派生字段**：官方线格式与客户端字典都没有类别，本包按 host README 的四组
   （文件管理器 / 编辑器与 IDE / Git GUI / 终端）补上，便于菜单分组。
8. **`Label` 固定用官方中文（zh）字典**：官方按当前 locale 绑定 `app.<id>`；本包没有
   locale 入参，所以取 zh（键集基准）并注明键名，调用方可按 `App.ID` 用 `"app." + ID` 重新本地化。

## 9. 测试

只覆盖公开契约与可注入的行为，**不启动任何外部程序**：host 用 `httptest` 假服务，
本地探测的每一条外部副作用（`reg.exe`、PATH 解析、进程启动）都换成记录型桩函数。

```powershell
$env:GOTOOLCHAIN='local'; $env:GOMODCACHE='E:\mygo-desktop-dsh\.research\windows-probe\go-mod'
$env:GOCACHE='E:\mygo-desktop-dsh\.research\go-build'; $env:GOPATH='E:\mygo-desktop-dsh\.research\go-path'
$env:GOPROXY='off'; $env:TEMP='E:\mygo-desktop-dsh\.research\tmp'; $env:TMP=$env:TEMP
$env:CGO_ENABLED='0'; $env:GOOS='windows'; $env:GOARCH='amd64'
& 'E:\mygo-desktop-dsh\.research\windows-probe\toolchain-950351860e524ba29a6aa554cf2e6127\go\bin\go.exe' test ./internal/openinapp -count=1
```

覆盖点：

| 测试 | 覆盖的官方行为 |
| --- | --- |
| `TestHostOpenerListReadsHostOrderAndDropsUnnamedIDs` | host 顺序保留、字典外 id 隐藏、一次凭据换取、apps 请求带 Cookie/`Accept` |
| `TestHostOpenerListSkipsTheExchangeWithoutAToken` | 空 token 不换凭据 |
| `TestHostOpenerReportsRefusedCredential` | `/connect` 401 → `ErrUnauthorized`，且不触碰 routes |
| `TestHostOpenerReportsAMissingCapability` | apps 404 → `ErrNotConnected` |
| `TestHostOpenerReportsAMissingTokenChannel` | connect 404 → `ErrNotConnected`（缺凭据通道） |
| `TestHostOpenerRejectsAnUnreadableAppsPayload` | 非数组 `apps` 回答报错 |
| `TestHostOpenerOpenPostsTheOfficialBody` | POST 体、媒体类型、Cookie |
| `TestHostOpenerClassifiesOpenRefusals` | 400/404/413/415/502/403/500 的分类 |
| `TestHostOpenerReportsAnUnreachableHost` | 传输失败 → `ErrNotConnected` |
| `TestHostOpenerHonorsContextCancellation` | ctx 取消原样返回 |
| `TestHostOpenerRequiresAnAbsoluteBaseURL`、`TestHostOpenerRoutesKeepAMountPath` | base URL 校验与挂载前缀 |
| `TestUnavailableReportsNotConnected` | 哨兵（值形态与接口形态） |
| `TestAppDictionaryNamesEveryOfficialID`、`TestLocalCatalogNamesOnlyDictionaryIDs` | 34 个官方 id、19 个 Windows 条目与字典一致 |
| `TestLocalOpenerListsTheResolvedWindowsCatalogOnce` | 探测顺序、标签/类别、注册表读取只一轮（2+3 次 `reg.exe`） |
| `TestLocalOpenerResolvesNoCatalogOffWindows` | 未声明平台返回空目录、不跑命令 |
| `TestLocalOpenerRejectsTargetsTheOfficialRouteRejects` | 相对路径/空路径 → `ErrInvalidTarget`；不存在/非目录 → `ErrTargetNotFound`；未知应用 → `ErrUnknownApp`；且从不启动 |
| `TestLocalOpenerAcceptsAnAbsolutePathWithParentReference` | 官方不做目录穿越检查（绝对路径含 `..` 且是目录则接受，target 原样传给启动器） |
| `TestLocalOpenerSubstitutesThePathToken` | `--cd={path}` 替换 |
| `TestLocalOpenerResolvesTheNewestVersionedInstall` | `app-3.4.10` > `app-3.4.2`、GitHub Desktop 的 cli/env/隐藏窗口 |
| `TestLocalOpenerDropsAStaleLauncherAfterOneRefresh`、`TestLocalOpenerRetriesOnceAfterARefresh` | ENOENT → 重解析一次 → 重试或移除 |
| `TestLocalOpenerReportsALaunchFailure` | 启动失败 → `ErrLaunchFailed` 并保留底层原因 |
| `TestLocalOpenerHonorsACancelledContext` | ctx 取消原样返回且不启动 |
| `TestLocalOpenerShellOpenHandsExplorerAFileURI`、`TestExplorerTargetEscapesFieldSeparatorsAndKeepsNonASCII` | `explorer.exe` + file URI、`,`/`=` 转义、非 ASCII 还原、UNC |
| `TestParseRegistryDumpReadsTheLocalizedDefaultMarker`、`TestRecordLauncherVerifiesTheExecutableAnInstallRecordProves`、`TestExpandCandidateReportsUnsetVariables` | 注册表解析、Uninstall 记录验证、`${VAR}`/`~/` 展开 |
| `TestChildEnvScrubsCredentialsAndHarnessNames` | 环境清洗（凭证名 + `DSH_*` + `ELECTRON_RUN_AS_NODE`，`PATH` 保留） |
| `TestNewLocalOpenerIsUsable` | 构造函数完整（不触发探测） |
