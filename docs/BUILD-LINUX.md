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
