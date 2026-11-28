# 与 DSH 本体源码的偏差登记（集中在此，不在对话里反复列）

规则：实现必须走官方接口途径；凡是**行为**与官方不一致、或官方有而本仓库暂时没有的能力，
都登记在这里并写清「为什么」——是官方也没有、还是通道不在我们这侧、还是待办。
对话里只报阻塞项，不再重复这些清单。

## internal/exportbridge（会话 Markdown / ZIP 日志导出）

官方：`packages/session-query/session-log-export/src/index.ts`
- `/api/session.markdown` GET/HEAD → `text/markdown; charset=utf-8`
- `/api/session.export` GET/HEAD → `application/zip`，`includeDescendants=true`，文件名 `dsh-session-<safe-id>.zip`
- 鉴权：Connection Cookie（Desktop 为 `dsh-desktop-session=<secret>`），不经 `Authorization`

| 偏差 | 原因 | 状态 |
|---|---|---|
| 不自动做 Web `/connect` token 交换 | 交换属于调用方会话建立阶段，不是导出能力本身；Desktop 直连 secret 不需要 | 由调用方传完整 Cookie 即可，非阻塞 |
| ~~ZIP 全量缓冲 + 128MiB 上限~~ **已补**：桌面下载走 `StreamingExporter.DownloadLogTo` 直接流入暂存文件；`DownloadLog` 缓冲接口保留给内存调用方 | 2026-11-27 |
| ~~不做 HEAD 预检~~ **已补**：`HeadLog` 先发 HEAD 取文件名再流式 GET | 2026-11-27 |
| 不跟随重定向、严格校验 200 media type | 防止 Cookie 被重定向带走 | 有意为之 |
| 无「保存到 Host/原生路径」路由 | 官方源码里不存在该路由（README 列为未来工作） | 官方也没有，不伪造；**归属**：保存流程是外壳职责（见下「外壳待办」） |
| 空 sessionId 客户端提前拒绝 | 官方会真发请求拿 400 | 等价结果，差异可忽略 |

**外壳待办（不是导出能力的缺口，是 Electron 下载管理器的替代）**
- 官方把 ZIP 交给浏览器下载管理器，由 Chromium 弹「另存为」。我们没有 Chromium，需要外壳实现保存流程。
  当前：MyGo 的 `Dialog.SaveCopy`（`third_party/mygo/dialog.go:178`）已用于文件动作和 **Session 日志导出**；导出先流到 `<stateDir>/exports/` 的暂存文件，再弹系统保存对话框，取消/失败会清理暂存。
- 复制 Markdown 不需要落盘，直接写剪贴板。

## internal/openinapp（在应用中打开）

官方：`packages/host/open-in-app`（`GET /open-in-app/apps`、`GET /open-in-app/icon/<id>`、`POST /open-in-app/open`）+ `packages/client/ui-open-in-app`

| 偏差 | 原因 | 状态 |
|---|---|---|
| ~~不取图标~~ **已补**：`HostOpener.Icon` 读取 `GET /open-in-app/icon/<id>`，子菜单异步解码为 `ui.ImageSource`；失败回退字形 | 2026-11-27 |
| 只实现 token 的 `/connect` 换 Cookie | 桌面私有 Cookie 由主进程注入，无消费方证据 | 待桌面宿主提供 |
| ~~无 `launchWatchMs` 早退观察~~ **已补**：`launchProcess` 观察 700ms，提前退出且非 0 报 `ErrLaunchFailed` | 2026-11-27 |
| ~~无 explorer 退出码 1 特判~~ **已补**：`explorer.exe` 退出 1 视为正常 shell-open | 2026-11-27 |
| 非 Windows 无本机探测 | 本桌面只发 Windows；官方对未声明平台返回空目录 | 与官方一致 |
| 错误不再被吞成空列表/toast | Go 侧返回 error 由调用方决定展示 | 有意为之 |
| 路径校验用 `filepath.IsAbs` | Node 认 `\dir`，Go 不认；会话目录总是盘符/UNC | 记录在案 |
| 本机应用探测同步执行，整轮 2 秒上限 + `WaitDelay` | 官方在 Host 侧缓存/异步检测；原生渲染不能被子进程拖死，超时只保留“在文件夹中显示” | 有意收紧（2026-11-26 修复全量测试挂起） |

## internal/storeapi（快照 store）

官方：`packages/client/store`
| 偏差 | 原因 |
|---|---|
| immer draft → 函数式 mutator | Go 无法代理任意值 |
| `flush:'raf'` → 显式 `Flush()` | 无浏览器帧时钟，时机归宿主 |
| 不冻结快照 | 等价官方 production 跳过 `devFreeze` |
| 持久化后端注入 | 官方是 localStorage |
| 派发时复制监听表 | 与官方 raf 模式和 Notifier 一致 |
| 值类型状态根无引用同一性 | 需指针根表达「新对象即变化」 |
| actions 参数擦成 `...any` | 单表无法带每项类型参数 |
| 不含 React hook/选择器 | 官方该包产物也是裸 observable |

## internal/slotsapi（slots 契约）

官方：`packages/client/ui-slots`（`src/index.ts`、`src/renderer.ts`、`src/store.ts`）
| 偏差 | 原因 |
|---|---|
| 无 Cordis 包装（`inject` 等待声明、fiber 生命周期、`slots/changed`） | 该层属宿主运行时；本包只做纯 registry 核心 |
| 无 React 渲染器（SlotRenderer/SessionProvider/scope adapter） | 留给 Go UI 层；`internal/slotrender` 已提供 Go 适配 |
| ~~store 实例轴不完整~~ **已补**：`StoreSpec/StoreInstance/StoreHandle`（`internal/slotsapi/store.go:21-75`） | 原偏差失效 |
| ~~Factory per-occurrence 局部选择未执行~~ **已补**：`RegisterFactory` + `LocalSlot`（`registry.go:229-245`） | 原偏差失效 |
| 无编译期声明合并检查 | Go 无 declaration merging，改运行时校验 |
| 通知时序适配（显式 Flush） | 无 microtask |
| 错误统一为 `*Error`+code | 官方抛多个子类 |

## internal/pluginmanifest（`dsh.client` 清单）

官方：`packages/client/AGENTS.md`、`web/src/platform.ts`、`modules/src/client/manifest.ts`、`scripts/verify-client-packages.ts`
| 偏差 | 原因 |
|---|---|
| `platform != web` 在 `Validate` 报错 | 官方运行时静默过滤；保留 `WebRow()` 表达过滤语义 |
| 未知字段保留到 `Unknown` | 官方重建对象丢弃；不改变判定 |
| 说明符语法校验为 Go 新增 | 官方 gate 只查空/重复/baseline/自请求/供应方 |
| `inject` 要求纯包名 | 官方归一化不报错 |
| 供应方只认 web 行 | 以运行时真相为准 |
| 未覆盖 feature external 限 api 行、stale declaration、同步 external 环、staticLinked 互斥、node_modules 第三方定位 | 需要整仓/源码/构建信息 |

## internal/commandui（`ctx.commandUi`）

官方：`packages/client/ui-commands/src/client/contract.ts`
- 服务面已实现（`internal/nativeplugin/command_wiring.go`），候选合成与官方菜单分组由 UI 层决定。
- **仍差接入**：`Runtime.Commands()` 目前只有测试消费，候选还没进命令面板/斜杠菜单；Add 段与 Commands 段的顺序仍由宿主自己的触发菜单实现。

## internal/contextmenus（`ctx.contextMenus`）

官方：`packages/client/ui-shortcuts`/session-log-export/ui-open-in-app 的注册
- 图标路由（`open-in-app/icon/<id>`）仍由 shell 自行取，尚未接（menu 子项无 IconKey）。
- 注册面只有 `session`/`workspace` 两个 scope（`internal/contextmenus/contextmenus.go:17-25`），插件菜单与 shell 自建菜单尚未合并。
