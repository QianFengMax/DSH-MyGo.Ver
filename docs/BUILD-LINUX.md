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
