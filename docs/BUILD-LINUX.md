# Linux 构建（本 fork 增补）

上游只发布 Windows 桌面端；本 fork 增加 Linux 构建、发布与上游同步的 CI，并修掉
Linux 上启动时的一个真实缺陷。所有构建都在 GitHub Actions 上完成，本机不需要
Go 工具链，也不需要图形依赖。

## 工作流

| 文件 | 触发 | 作用 |
| --- | --- | --- |
| `.github/workflows/build-linux.yml` | 打 `v*` tag、手动 `workflow_dispatch`、被 `sync-upstream` 调用 | 交叉编译 linux/arm64 + linux/amd64，打 tar.gz 与 sha256；可选发布到 Releases |
| `.github/workflows/sync-upstream.yml` | 每天 03:17 UTC、手动 | 合并 `sakikoTGW/DSH-MyGo.Ver` 的最新提交；有变更就调用构建并发布 |

`build-linux.yml` 用 `matrix` 同时出两个架构，`CGO_ENABLED=0`、`GOTOOLCHAIN=local`，
所以不需要 runner 上装 GTK；二进制运行时才通过 `purego` 动态加载 GTK3 / WebKitGTK。

### 手动构建并发布

```bash
gh workflow run build-linux.yml \
  -f publish=true \
  -f tag=linux-20261130
```

### 打正式版本

```bash
git tag v0.1.0 && git push origin v0.1.0
```

tag 触发的发布是正式版；`workflow_dispatch` 手动发布、以及 nightly 前缀的 tag 都标为
prerelease。重复发布同一个 tag 会 `--clobber` 覆盖已有资产。

## 产物

| 文件 | 内容 |
| --- | --- |
| `dsh-mygo-<ver>-linux-aarch64.tar.gz` | ARM64 二进制 + LICENSE + README + RUN.txt |
| `dsh-mygo-<ver>-linux-x86_64.tar.gz` | x86_64 同上 |
| `*.tar.gz.sha256` / `dsh-mygo-*-linux-<arch>.sha256` | 校验和 |

## 运行

这个构建**不打包 DSH SDK 与 Node**：上游把运行时装进安装包是 Windows 安装器的
职责，Linux 上没有等价物。用 `DSH_MYGO_RUNTIME_ROOT` 指向一份已安装的 SDK
（目录里要有 `node_modules/@deepseek-ai/dsh/lib/profile-boot.js`）：

```bash
tar -xzf dsh-mygo-0.1.0-linux-aarch64.tar.gz
cd dsh-mygo-0.1.0-linux-aarch64
DSH_MYGO_RUNTIME_ROOT=/path/to/sdk ./dsh-mygo -state ~/.local/share/DSH-MyGo
```

系统依赖（Debian/Ubuntu）：

```bash
sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0 libcairo2 libgdk-pixbuf-2.0-0 \
  libatk1.0-0 libsecret-1-0 libayatana-appindicator3-1
```

## 本 fork 修的启动缺陷

第一次跑 Linux 构建时窗口能起来，但立刻停在「DSH 启动失败。dsh: RuntimeRoot must
name the installed DSH project」。三处问题，已在这一版修掉：

1. **没有任何环境变量入口。** 上游的 `discoverRuntime()` 只认 Windows 安装器留下的
   目录布局（`runtime/`、`Resources/runtime`、`DSH-Tauri-data/dependencies`），
   Linux 上从源码跑的二进制一个都命中不了，而文档里写的 `DSH_MYGO_RUNTIME_ROOT`
   其实只被测试用。现在 `runtimeRootCandidates()` 第一项就是它。
2. **应用内更新器装的运行时找不到。** 更新器把 SDK 装进 `<stateDir>/runtimes/<版本>`，
   但只有「保存过偏好」才能命中；偏好丢失（换 state 目录、迁移、清配置）之后即便
   SDK 就在盘上也起不来。现在会扫这个目录，版本号新的优先。
3. **偏好路径不做校验。** 原来只 `Stat` 一下 `package.json`，一个删了一半的运行时也会
   被当成有效根，随后每次连接都失败。现在用统一的 `isInstalledRuntimeRoot()` 校验
   `profile-boot.js` 必须是文件。

顺带的可用性改动：

- 连接失败时，如果根本原因是运行时缺失，提示改成 8 种语言里都有的
  「未找到 DSH 运行时 + 怎么指定」，不再把宿主内部的英文断言甩给用户；
- 每次连接前会再发现一次（`ensureRuntimeDir`），更新器换掉运行时后不用重启客户端。

### 验证

`internal/app/install_test.go` 覆盖：空目录不算运行时、`profile-boot.js` 是目录不算、
环境变量优先、`runtimes/<版本>` 里取最新、项目状态目录（十六进制名）不会被误认。
## 第三个缺陷：Linux 上整个设置页报「runtime exited before ready」

装好之后每个设置页都返回：

```text
无法读取设置：dsh: runtime exited before ready: EOF
（bridge: dsh: fatal uncaught exception:PlatformFailure [Error]: Platform service is unavailable
  … createNativePlatform (native_platform.mjs:75) … bridge.mjs:834）
```

不是设置页的问题。`native_platform.mjs` 在构造时就要求 `process.platform` 是
`win32` 或 `darwin`，否则直接抛 —— 而这个构造发生在 administration 运行时**启动途中**，
一抛整个运行时进程就死，于是所有复用该宿主的页面一起报废（报的却是 EOF）。

用量/充值这两个 Platform 文档本来就是签名版 Windows/macOS 客户端的功能；在不支持的
系统上，现在把「不支持」降级成服务级的能力差别，而不是构造期异常：

- 服务照常构造，`prepare()` 稳定返回 `platform/unavailable` 与一句说明；
- `close()` 之后返回 `platform/closed`，与既有语义一致；
- win32/darwin 路径完全没变，账号服务缺失仍然是构造期失败。

`internal/host/dsh/native_platform.test.mjs` 新增两条用例：不支持的平台降级且能关闭、
受支持平台仍然要求账号服务。

## 安装与 GNOME 入口

```bash
bash scripts/install-linux-desktop.sh [已解压的包目录]
```

写入位置（全部在用户自己的目录里）：

| 路径 | 内容 |
| --- | --- |
| `~/AIWORK/Applications/DSH-MyGo/dsh-mygo` | 二进制 |
| `~/AIWORK/Applications/DSH-MyGo/run-dsh-mygo.sh` | 启动器：找 SDK、把 TMPDIR/XDG_CACHE_HOME 指到可写目录、失败写日志 |
| `~/AIWORK/Applications/DSH-MyGo/data` | 默认数据目录（`-state`），日志在 `data/logs` |
| `~/.local/share/applications/dsh-mygo.desktop` | GNOME 应用入口（由 `.desktop.in` 展开绝对路径） |
| `~/.local/share/icons/hicolor/<size>/apps/dsh-mygo.png` | 图标，从 `assets/official/AppIcon.icns` 导出 |

启动器刻意不把 `TMPDIR` 留在 `/tmp`：这台机器的 `/run/user/1000` 与部分缓存目录
只读，GTK 加载图标失败会直接 `SIGABRT`（第一次跑就是这么崩的），日志里是一串
`gdk-pixbuf-glycin-tmp… 只读文件系统`。
## 第四个缺陷：ARM SoC 上 UI 全在 CPU 上画（软渲染）

启动日志里写着：

```text
mygo: native UI draws without the GPU: OpenGL draws on the CPU (llvmpipe (LLVM 21.1.8, 128 bits))
```

但机器是有 GPU 的：`/dev/dri/renderD128` 的驱动是 `msm_dpu`（骁龙 8 Gen 2 的 Adreno 740），
EGL 枚举出两个设备：

| 设备 | VENDOR | RENDERER | 说明 |
| --- | --- | --- | --- |
| 0 | `freedreno` | `FD740` | 真 GPU |
| 1 | `Mesa` | `llvmpipe` | CPU 软渲染 |

### 根因

`glContext()` 先问 GDK 要**桌面 OpenGL 3.3**，失败才退到 **OpenGL ES 3.0**。
ARM SoC 的 freedreno/Mali/Panfrost 通常**只实现 OpenGL ES**，没有桌面 GL。

关键在于这种 GPU 上要桌面 GL **不会失败**：Mesa 直接把请求交给 llvmpipe —— 它在 CPU 上
实现了桌面 OpenGL 3.3。于是：

1. `gdk_gl_context_realize()` 成功返回，没有任何错误；
2. 探针 `probeGL()` 拿到一个能 make current 的上下文；
3. 读 `GL_RENDERER` 得到 `llvmpipe`，`softwareGL()` 正确判定为软件；
4. 整个原生 UI 从此走 CPU 绘制，GPU 全程闲置。

所以**报错是对的，判断链在第一步就走错了**：flavor 选择不该先试桌面 GL 再退 ES，
而要「两种都试，谁给出硬件渲染器就用谁」。

### 修法

```go
// realizeGLContext：请求一种 flavor、realize、自己 make current 读 GL_RENDERER。
// 这是唯一能区分「真 GPU」与「Mesa 在 CPU 上」的办法。
func realizeGLContext(win ptr, es bool) (ctx, gerr ptr, renderer string)

// glContextWithRenderer：桌面 GL 与 GL ES 都试，硬件渲染器优先，
// 只有两者都软时才保留软上下文。
func glContextWithRenderer(win ptr) (ctx, gerr ptr, renderer string)

// glFlavor：把探针选中的 flavor 记一次，后续窗口直接复用，
// 避免 GtkGLArea 的回调里再做一次昂贵的探测、也避免选到另一个 flavor。
func setGLFlavor(es bool)
```

- `MYGO_GL=gl|es` 可强制 flavor，用于诊断；
- 成功时日志改为正向输出：`native UI draws with the GPU (FD740)`。

### 实测

```text
$ GDK_GL 未设置，直接启动
mygo: native UI draws with the GPU (FD740)

$ grep -icE 'llvmpipe|ZINK|MESA-LOADER|egl: failed to create dri2' data/logs/app.log
0
```

CPU 占用从软渲染时的 9.4% 降到 8.5%（同一 25 秒窗口内），且不再出现任何
`MESA-LOADER` / `ZINK` / `dri2 screen` 报错 —— 说明走的确实是 freedreno 的 DRM 路径。

### 验证

`internal/linux/glprobe_test.go` 新增：探针记下的 flavor 不会被后续窗口覆盖；
`softwareGL()` 认得 llvmpipe/softpipe/swrast，且不会把 `FD740`、`Mali-G715`、
`Panfrost`、NVIDIA、AMD、Apple 这些真渲染器误判成 CPU。
## 第五个改动：首次静默探测 + 设置里切换硬/软渲染

上一版修好了"有 GPU 却在 CPU 上画"，但探测是每次都跑的，而且用户没法干预
（一台 GPU 驱动有 bug 的机器，用户可能就想钉死软渲染）。现在：

### mygo 侧：把渲染方式变成一等配置

```go
type NativeUIMode string
const (
    NativeUIModeAuto NativeUIMode = "auto" // 默认：首次静默探测
    NativeUIModeGPU  NativeUIMode = "gpu"
    NativeUIModeCPU  NativeUIMode = "cpu"
)

mygo.App.SetNativeUIMode(mode)          // Run 之前调用
mygo.App.OnRenderProbed(func(p RenderProbe))  // 探测结果回来一次
```

`RenderProbe` 带 `Hardware / Renderer / Failure / ES` 四个字段，`ES` 说明拿到的是
OpenGL ES 上下文还是桌面 GL —— 这是判断 flavor 的唯一证据。

三种模式在 `gpuGL()` 里的行为：

| 模式 | 行为 | 日志 |
| --- | --- | --- |
| `auto` | 有 GPU 设备才探测；硬件渲染器就用 GL，否则退回 CPU | **静默**（成功不吭声） |
| `gpu` | 强制建 GL 上下文 | 只在探测异常时提示 |
| `cpu` | 完全不建上下文 | 不吭声 |

顺带修掉一个不一致：`MYGO_GL=gl|es` 强制 flavor 时原来不调用 `setGLFlavor`，
导致后续窗口又去探测、`ES` 字段恒为 false。现在强制分支也记录 flavor。

### shell 侧：设置页多一行

`client-preferences.json` 增加两项：

```json
{
  "renderMode": "auto",
  "renderProbe": { "hardware": true, "renderer": "FD740" }
}
```

设置 → 通用 → **图形渲染**，三档下拉：`自动` / `硬渲染（GPU）` / `软渲染（CPU）`，
描述行会写出当前实际用的是什么（`当前用 GPU 绘制：FD740`），并提示切换需重启 ——
因为 GtkGLArea 在窗口创建时就定了，进程内改不了。

### 实测（arm64，Adreno 740）

| renderMode | 探测结果 | MESA 报错 |
| --- | --- | --- |
| `auto` | `hardware=true, renderer=FD740` | 0 |
| `gpu` | `hardware=true, renderer=FD740` | 0 |
| `cpu` | `hardware=false, failure="software rendering chosen in settings"` | 0 |

强制 flavor 的验证：

```text
MYGO_GL=<unset> -> hardware=True  es=None  renderer='FD740'
MYGO_GL=es      -> hardware=True  es=True  renderer='FD740'
MYGO_GL=gl      -> hardware=True  es=None  renderer='FD740'
```

### 验证

- mygo：`glprobe_test.go` 增到 6 条（flavor 记录一次不被覆盖、强制 flavor 同样记录、
  `describeProbe` 四种组合、`softwareGL` 不误判真 GPU）
- shell：`official_settings_render_test.go` 4 条（三档往返、非法值回落到 auto、
  探测结果存得住、只接受三档）

> 注：`go test ./internal/app` 里有 3 条快捷键/布局用例在改动前的 `82b1625` 上同样失败
> （Linux 上期望的是 Windows 的 primary 修饰键），与本次改动无关，已用干净 worktree 复核。
## 迁移 dsh-our-free-model 到 DSH-MyGo

### 为什么不是"移植到 nativeplugin"

`internal/plugins/nativeplugin` 是 goja 沙箱，只给插件这些面：
`locale / slots / commands / contextMenus / shortcuts / sessions / logger / on / emit`。
**没有 `llm`、没有 `server`、没有 Node 内置模块**。

而 `dsh-our-free-model` 是 **22k 行**的 cordis bundle：`export const inject = ['llm']`，
依赖 `node:fs / node:http / node:child_process`，自带 vendor（channel-pack、magpie），
还有 6162 行浏览器半身。塞进 goja 等于重写它。

### 正确路径：它是 cordis bundle，而 MyGo 的 profile 就是 cordis 组合

MyGo 的 profile 与官方 DSH 同源（`loadProfileDirectory` + `runProfile`），
`dsh-base` bundle 里本来就有 `llm` 服务。所以插件作为 bundle 装进去就能工作。

关键一点：**admin 与每个项目 runtime 共用同一个 profile 目录** ——
`data/admin/profiles/native-desktop`（`DSH_RUNTIME_MANAGEMENT_HOME` 两侧都指向它），
所以装一次，两侧的模型选择器都有。

### 安装

```bash
bash scripts/install-ofm-plugin.sh [源包目录]
```

脚本做三件事：停掉应用（避免文件占用）、把包拷进 `<profile>/node_modules/`、
把 `dsh-our-free-model` 追加进 `package.json` 的 `dsh.profile.bundles`。

### 实测证据（headless 探针，真实 `runProfile`）

```text
llm.listProviders() =>
  deepseek-official, deepseek-account,
  our-free-model, our-free-model-region,     ← 本插件
  lobsterai, qoder, qodercn, trae, cline, loomy,
  raccoon, minimax, gemini, zcode            ← 插件接入的 13 个账号渠道

llm.listModels("our-free-model") =>
  deepseek-v4.1-flash-free  DeepSeek V4.1 Flash   1024K context
  glm-5.3-flash-free        GLM 5.3 Flash         1024K context
  mimo-v2.6-flash-free      MiMo V2.6 Flash       1024K context
  …（共 11 条 free 渠道 + kiloRows）
```

运行时留下的数据目录也证明各子系统都起来了：

| 目录 | 内容 |
| --- | --- |
| `admin/our-free-model/catalog.json` | 模型目录（11 条 free + kilo 行） |
| `admin/our-free-model/settings.json` | 插件设置（enabled、probeInterval、forward…） |
| `admin/our-free-model/session-map.json` | 会话映射 |
| `<runtime>/channel-pack/` | 渠道包目录 |
| `<runtime>/openai-gateway/api-key` | 本地 OpenAI 网关已生成密钥 |

### 已知边界

插件自带六页毛玻璃设置界面，靠 `ctx.inject(['webServer'])` 挂 `/api/our-free-model`
路由——**原生窗口不挂 Web 客户端**，所以那一半保持 pending，界面不出现。
这不影响模型本身：Host 半身注册的 provider 与模型照常可用，这正是插件作者
设计的降级方式（"a composition that omits the rest degrades a feature rather than
failing the plugin"）。

要在 MyGo 里配这些渠道（登录、账号池、积分），两条路：

1. **官方 Web 端点**：`dsh web` 在同一 `DSH_HOME` 下起一次，设置页在浏览器里改，
   改完写进同一份 `settings.json`，原生端下次启动读到；
2. **本地 OpenAI 网关**：插件已生成 `openai-gateway/api-key`，打开 `forward.enabled`
   后可用 OpenAI 兼容端点接入。
