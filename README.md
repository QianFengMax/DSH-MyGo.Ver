<!-- 发布前替换：BV1xxxxxxxxx → 视频 BV 号；文末补许可证 -->

# DSH-MyGo

**DeepSeek Harness 的原生 Windows 桌面端。用 Go 写，不是 WebView 套壳。**

会话、轨迹、终端、文件、子智能体、定时任务，收进一个双击就能打开的窗口。

[下载安装包](https://github.com/sakikoTGW/DSH-MyGo.Ver/releases) ｜ [B 站演示](https://www.bilibili.com/video/BV1xxxxxxxxx) ｜ [反馈问题](https://github.com/sakikoTGW/DSH-MyGo.Ver/issues)

![DSH-MyGo](promo/assets/github-hero.png)

## 四件事

1. 完全抛弃 Chromium，MyGo 像素级重绘
2. 协议层直接兼容原有生态
3. 更强而有效的交互表达反馈
4. 接口为官方的超集

## 为什么还要一个桌面端

DSH 很好用，但它的日常入口是终端和浏览器标签页。真拿它干活的时候，你会一直在几件事之间切：对话、终端、看文件、看它改出来的页面。标签页一关，任务就断了；文件管理器永远在另一个窗口。

DSH-MyGo 做的事很简单：把同一套 DSH 运行时装进一个原生 Windows 程序，把散在外面的东西放回一个窗口。

- 主窗口由 Go + mygo 直接绘制，没有 Chromium，也没有 WebView 进程
- 界面按官方前端的设计系统重建，右键菜单、拖拽、快捷键、托盘都按桌面软件的习惯来
- 安装包自带 Node 与 DSH 运行时，不需要先装环境

## 你能用它做什么

### 一条消息，看得见它怎么想

消息可以展开成轨迹：每一步工具调用、耗时、token 用量、缓存命中，都在时间线上。跑失败了，直接翻到出错的那一步，不用从日志里猜。

![会话与轨迹](promo/assets/shot-session.png)

### 一次派活，几个人同时干

智能体团队：把任务拆给子智能体并行跑，共享任务看板能看见谁在做什么、卡在哪。层级、成员数量、各自用哪个模型都能配。

![智能体团队](promo/assets/shot-team.png)

### 定个时间，让它自己上班

定时任务按规则自己跑：每天 9 点的日报、周一早上的巡检、盯一个页面有没有更新。跑完写进运行记录，关掉窗口它还在托盘里待着。

![定时任务](promo/assets/shot-schedule.png)

### 终端、文件、浏览器，都在手边

内置终端；工作区文件右键直接用外部程序打开；右侧栏可以停靠，放网页、设计预览或者别的面板。

### 插件让界面长出新东西

插件可以往侧边栏、右侧栏、消息流里加自己的区块，也可以只加一条命令。装、发现、启用都在插件页里。

![插件](promo/assets/shot-plugins.png)

界面支持简体中文、English、日本語、Español、Français、Deutsch、Русский、Português。

## 安装

系统要求：Windows 10 / 11（x64）。

到 [Releases](https://github.com/sakikoTGW/DSH-MyGo.Ver/releases) 下载：

| 包 | 用法 |
| --- | --- |
| `DSH-MyGo-Setup-<版本>.exe` | 安装版，装完即用，支持中文路径 |
| `DSH-MyGo-<版本>-windows-amd64.zip` | 绿色版，解压后双击 `DSH-MyGo.exe` |

首次启动会引导你登录 DeepSeek 账号（或者填自己的模型配置），然后就能开新会话了。

## 被 SmartScreen 拦住了？

当前版本没有代码签名，Windows 会提示「已保护你的电脑」。点**更多信息 → 仍要运行**即可。

每个 Release 都附了 SHA256，下载后可以自己核对：

```powershell
Get-FileHash .\DSH-MyGo-Setup-<版本>.exe -Algorithm SHA256
```

## 数据放在哪

- 安装版：`%APPDATA%\DSH-MyGo`
- 绿色版：exe 旁边的 `DSH-MyGo-data`
- 想换位置：`DSH_MYGO_DATA` 环境变量，或 `-state` 启动参数

启动失败会在 `logs\startup-error.log` 里写清楚原因，并弹窗告诉你。

## 从源码构建

需要 Go 1.27+。

```powershell
git clone https://github.com/sakikoTGW/DSH-MyGo.Ver
cd DSH-MyGo.Ver
go build -o DSH-MyGo.exe ./cmd/dsh-mygo
```

源码结构（构建入口与职责边界）：

```text
cmd/dsh-mygo/                 main 入口
internal/app/                 应用装配，以及仍与 desktop 耦合的界面/应用集成
internal/features/            conversation、sidebar、rightbar、plugins 功能
internal/core/                commandcatalog、sessionlayer、sessionstate、shortcuts、workspace
internal/host/                dsh、hostbridge、exportbridge、openinapp
internal/plugins/             kernel、nativeplugin、pluginmanifest、slotsapi、storeapi、slotrender
internal/ui/                  commandui、contextmenus、entrycustom、locale、artwork
internal/platform/            平台适配
assets/                       内置素材
packages/                     相关包与协议资料
tools/ scripts/ ops/          工具、验收脚本与运维入口
```

会话状态、快捷键、语言与桌面词典、图标、敏感信息处理、trajectory ledger 和请求匹配已提取到各自子包。`internal/app/` 保留应用装配及尚未拆开的 desktop 集成。架构检查会拦截反向依赖、未知源码目录和根目录 Go 文件。SDK 集成测试需设置 `DSH_MYGO_RUNTIME_ROOT`（已解包的 SDK 目录）和 `DSH_MYGO_TEST_NODE`（Node 可执行文件）。常用验证命令：

```powershell
go test ./...
.\ops\check-green.cmd
```

打安装包需要 NSIS，并且指定要一起打包的 SDK 运行时目录：

```powershell
$env:DSH_MYGO_PACKAGE_RUNTIME = "<SDK 根目录>"
.\scripts\build-installer.ps1 -Version 0.1.0
```

## 已知限制

- 未签名，安装和更新时会有系统提示
- Windows 是主平台；macOS arm64 有未签名的构建，没有公证；Linux 只有交叉编译产物
- 少数插件标了「实验性」，默认关闭
- 官方 SDK 还在 rc 阶段，接口变动时这里会跟着改

## 许可证

<!-- TODO: 选一个（MIT / Apache-2.0 / 暂不开源，只发二进制） -->

## 反馈

提 Issue 就行。启动不了的话，把 `logs\startup-error.log` 一起贴上来。
