# 参考研究：DSH Go（ccch1mneyyy）怎么桥接官方 Host

来源：<https://github.com/ccch1mneyyy/dsh-go> 的 `docs/architecture.md`、`docs/guide/zh/03-engine-hosts.md`（只读引用，结论以源码为准）。

## 结论一句话

DSH Go 是 **Flutter 原生客户端**（无 Chromium），它和 Host 之间走的是 **官方 Web API：HTTP + WebSocket**；
本机引擎由原生层启动 `dsh web --host 127.0.0.1 --port 3080 --no-open`，**从 stdout 解析 launch token**，
再用 token 换 cookie（`dsh-auth-<base64url(sha256(authority))>`，30 天，绑定 host:port），
之后 HTTP/WS 都带 cookie、**不带 Origin**。

## 关键事实（架构文档 §5.6 / §4.1 / §5.2）

| 项 | 事实 |
|---|---|
| 引擎启动 | Android 原生层：`dsh web --host 127.0.0.1 --port 3080 --no-open`，从 stdout 解析 token |
| 认证 | token 换 cookie：`dsh-auth-<base64url(sha256(authority))>`，绑定 host:port，30 天 |
| HTTP | `POST /api/<namespace>/<method>`，body `{type:"client-request",rpcId,method,payload:{args}}`；响应 `{type:"server-response",rpcId,result:{ok,value|error}}` |
| 事件 | WS `/api/remote.mux`；每世代先开 `$events`，首帧 `ready`；帧词汇 `open/item/end/cancel`（上行）、`item/end/error`（下行） |
| 业务错误 | HTTP 200 + `result.ok:false`；只有传输拒绝用 4xx |
| Web 兜底 | WebView 直接开 `http://127.0.0.1:3080/?token=…` |
| 额外能力 | 引擎侧另装 **`dsh-go-bridge` Cordis 插件**（`/dsh-go/v1/*`：原生插件协议、删除会话、配置、伙伴等），通过 `dsh web --patch /etc/dsh-app/dsh-web.patch.yml` 注入；这是他们超出官方 API 的“桥” |
| 远程 | SSH 隧道到远端 127.0.0.1 + DSHRemote 加密通道，复用同一个 `DshClient`（Dart） |
| iOS | 同一个 Dart 客户端；引擎是 App 内 NodeMobile，仍走 127.0.0.1 的 HTTP/WS |

## 对我们 MyGo 的映射

1. **本机引擎**：由外壳启动 `node <runtimeRoot>/node_modules/@deepseek-ai/dsh/lib/bin.js web --host 127.0.0.1 --port 0 --no-open`
   （`--port 0` 由 OS 分配，官方支持；Tauri 壳用固定 3080/3081），`DSH_HOME` 指向我们的状态目录
2. **拿凭据**：读 stdout 的 `dsh web: http://127.0.0.1:<port>/?token=…` → `GET /?token=`（不跟随重定向）→
   捕获 `Set-Cookie: dsh-auth-…`；后续请求带该 cookie、不带 Origin（我们已有 `internal/hostbridge` 的 Discover/Launch/CookieHeader）
3. **能力路由**：`/api/session.markdown`、`/api/session.export`（已实现于 `internal/exportbridge`）、
   `/open-in-app/apps|open`（已实现于 `internal/openinapp`）
4. **官方 API 覆盖不到的**（原生插件协议等）：需要像 `dsh-go-bridge` 一样在引擎侧加 Cordis 插件，
   用 `--patch` 注入 —— 这就是“桥接层”，交由桥接块负责，我们 UI 侧只按接口消费
5. **我们的现状差异**：当前 `internal/dsh` 走 stdio SDK 桥（`bridge.mjs` + profile-boot）。
   短期用 HTTP 只补 host 路由能力（导出/打开应用）；中期若要像 DSH Go 一样全量走 Web API，
   再把会话/事件迁移到 HTTP/WS（RPC + `$events`），stdio 保留为后备

## 待验证

- `dsh web --port 0` 在本机运行时（`dsh-0.2.1-rc.5`）能否在合理时间内打印 launch URL（此前 20s 探针未捕获，需更长超时/env 对齐）
- 与现有 stdio 桥共用同一 `DSH_HOME` 是否安全（profile 锁 / SQLite 并发）；DSH Go 让引擎独占运行，不存在这问题
