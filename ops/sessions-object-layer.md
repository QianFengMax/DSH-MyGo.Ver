# sessions 对象层移植蓝图（retain / SessionReference / SessionFace / SessionEventSource / fork·search）

status: archaeology

本文件保留移植前的源码研究；其中“当前缺失”和文件行号已过时。当前验收以 `ops/status-2026-11-26.md` 的 sessions 行和对应可执行测试为准。

只读研究，唯一产出本文件。官方真源：`.research/upstream/dsh-full`（下称**快照**）；本机安装并实际启动的运行时是
`E:\DSH-Tauri-data\dependencies\dsh-0.2.1-rc.5-41234040595\node_modules\@deepseek-ai\*`（下称**安装版**；`discoverRuntime()` 找到它，
启动校验要求 `node_modules/@deepseek-ai/dsh/lib/profile-boot.js` 存在，见 `main.go:67-78`、`internal/dsh/dsh.go:939-952`）。两者在
retain 合约上**不一致**，先看第 0.2 节，否则会把新合约当成"已发货"。

口径：`未确认` = 没读到证据，不推断。路径除特别说明外相对 `.research/upstream/dsh-full/packages`。

---

## 0. 速览

### 0.1 五条结论

1. **retain 的产物是"精确一代（exact generation）的租约"，不是一个 Session 视图**：`SessionReference` 只持
   `{sessionId, binding, ready, release()}`，真正的共享对象是 `ScopeRecord`（fiber + ctx + binding + retention），
   引用计数归零即 `retireScope` → `manager.drop` → `Session.dispose()`，客户端对象被销毁
   （`api/session-controller/src/client/sessions/service.ts:175-182, 568-593, 613-622`）。
2. **`ready` 不是"打开成功"，而是"共享的首次 open 结算"**：它 resolve 成 `binding`，open 失败或被 `release()` 抢占
   都 reject；`using()` 的唯一价值是"先 await ready 再跑回调，finally 必 release"（`service.ts:191-202, 222-247, 322-334`）。
3. **facets / connection 是"降级开关"，不是新数据**：最后一个保留 connection 的引用走了 → `session.disconnect()`
   （保留对象、丢掉事件窗口）；最后一个 facet 走了 → `session.bufferOlder()`（只留最后一页，旧的进 buffer）
   （`service.ts:167-173, 577-587`；`sessions/session.ts:690-706, 713-727`）。
4. **fork 是纯 Host 侧拷贝，客户端不复制任何 transcript**：RPC `session/fork`，参数名 `request`，入
   `{sessionId, atSeq?, allowMigration?}`，出 `{sessionId}`；`atSeq` 是**闭区间的真实事件 seq**，省略则由 Host 选
   "最近一个完整 turn 的边界"，切在开着的 turn 里由 Host 补合成 closer
   （`api/session-controller/src/index.ts:422-433`、`src/commands.ts:230-314`、`src/types.ts:301-313`）。
5. **我们 bridge 已经能发 fork 和 search**（`admin.call` 两条路由都在），真正缺的是 **Go 侧对象层**：没有引用计数/
   租约、没有 per-session 事件窗口、没有 projection store，`ctx.sessions` 的 goja 面只有 list/retainInfo/create，
   且 `retainInfo` 字段名是错的（`internal/dsh/administration.mjs:44-52, 897-929`；`native_sessions_provider.go:14-66`）。

### 0.2 快照 vs 安装版：retain 合约已经换代

| 事实 | 快照（`.research/upstream/dsh-full`） | 安装版（0.2.1-rc.5） |
|---|---|---|
| `retain(target, options)` 选项 | `{source, connection?, facets?, signal?}` | `{source, signal?}` |
| `retainScope` 签名 | `(id, source, facets, connected)` | `(id, source)` |
| `SessionRetainInfo` | `{referenceCount, retainedBy, retainedFacets?, connectionCount?}` | `{referenceCount, retainedBy}` |
| 计数结构 | `sessions/facets.ts:40-54`（含 facet/connection 计数） | `lib/client.js:4059-4087`（只有 referenceCount/retainedBy） |
| retain 是否一定打开连接 | 否，`connection:false` 只建对象（`service.ts:314`） | 是，`attachOpening(this.manager.get(id).open(), signal)`（`lib/client.js:3842-3855`） |
| 释放最后连接后 | `disconnect()` + `bufferOlder()`（`service.ts:167-173`） | 无降级，仅计数归零即 dispose |
| 证据 | `src/client/sessions/service.ts`、`sessions/facets.ts`、`client/contract/sessions.ts` | `lib/client.js:3752-3787, 3842-3887, 4059-4087` |

**移植含义**：目标合约按快照实现（它是接口演进方向），但**必须能跑在安装版上**——安装版的 retain 语义更弱，
所以 Go 侧不能假设 `retainedFacets/connectionCount` 一定来自 JS；这两个字段应当由 **Go 自己计数**（我们本来就是对象层的
所有者），而不是从 JS 读回。第 4 节的设计据此把 RetainInfo 放在 Go 里算。

---

## 1. 官方 retain 的精确生命周期

### 1.1 入口：`ClientSessions.retain`（快照 `service.ts:306-320`）

    retain(target, options)                    // target: SessionId | SubagentAddress
      signal?.throwIfAborted()                 // 309  先看调用方是否已取消
      if (this.closed) throw 'Session Controller is disposed'   // 310
      id = manager.resolveTarget(target)       // 311  解析"能不能寻址"，不建对象
      reference = retainScope(id, source, heldFacets(facets), options.connection !== false)  // 308,312
      try { reference.attachOpening(connected ? manager.get(id).open() : Promise.resolve(), signal)  // 314
            return reference }                 // 315  立即返回，不等 open
      catch (e) { reference.release(); throw e } // 316-319

三个要点：

- **同步返回**。`retain` 从不 await；需要"打开完了"的调用方自己 `await reference.ready`。
- **`connection` 默认 true**（`service.ts:308` 的 `options.connection !== false`），只有显式 `false` 才跳过 open。
- **异常路径必 release**，否则引用计数泄漏（`service.ts:316-319`）。

### 1.2 `resolveTarget`（`sessions/manager.ts:140-152`）

    id = typeof target === 'string' ? target : target.childSessionId
    address = typeof target === 'string' ? subagentAddress(id) : target
    if (string && !sessions.has(id) && !summaries.some(id) && address === undefined)
        throw 'sessions.retain: unknown session ' + id
    if (address) addresses.set(id, address)
    sessions.get(id)?.configureSubagent(address)

- 字符串 id 只有在 **三种证据之一**成立时才合法：已有实例、已在 list 摘要里、或能解析出 subagent 地址；
  否则同步抛 `unknown session`。这是 retain 唯一的"存在性"校验，且它**不碰持久层**。
- 传 `SubagentAddress` 时不做上面那道检查（调用方被信任），只登记地址并配置实例。

`subagentAddress`（`manager.ts:160-181`）的解析顺序：本进程保留的地址 → `subagentCatalog` 投影（跳过 `mode:'external'`）
→ list 行里的 `origin==='subagent' && parentSessionId` 合成 `mode:'unknown'`。**地址不承担生命周期**（`contract/sessions.ts:21-22`）。

### 1.3 `retainScope`：scope 物化 + 计数（`service.ts:568-593`）

    record = scopes.get(id) ?? materializeScope(id)      // 574
    use = { source, facets, connected }
    record.retention = shiftRetention(record.retention, use, +1)   // 576
    reference = new ClientSessionReference(id, record, releaseFn)  // 577
      releaseFn: if (!record.live) return                 // 578 已退休的 record 不再扣
                 before = record.retention
                 record.retention = shiftRetention(before, use, -1)  // 580
                 if (retention.referenceCount === 0) retireScope(id, record); return  // 581-583
                 publishRetention(id); releaseConnectionWork(session, before, after) // 585-586
    if (list 里没这行 && 能解析出 subagent 地址) projectList()   // 588-590  让子会话在列表里有行
    publishRetention(id)                                  // 591

`materializeScope`（`service.ts:625-643`）：

    {fiber, ctx} = createScope(rootCtx, id)   // 每个 scope 一个 no-op plugin fiber + 带 tag 的 ctx
    session = manager.get(id)                 // 懒建 Session（不 auto-open）
    session.bindScope(ctx)                    // 单写：二次 bind 抛错（session.ts:224-227）
    binding = { sessionId, session, eventSource: session.eventSource, ctx }
    record = { fiber, ctx, binding, session, retention: EMPTY_RETAIN_INFO, live: true }
    scopes.set(id, record)
    ctx.effect(() => () => retireScope(id, record, false), 'session-controller: exact generation')  // 641

`createScope`（`client/scope.ts:44-58`）挂一个空 plugin fiber，并用 `Context.filter` 把 listener 过滤成
"untagged 全局 + 同代 tagged"；`scopeIdentityOf` 读的是 ctx 上的私有 Symbol（`scope.ts:74-76`）。
**这是"同一 id 换一代"能被区分开的唯一机制**——不是版本号，是 Symbol 身份。

### 1.4 引用计数结构（`sessions/facets.ts`）

    EMPTY_RETAIN_INFO = Object.freeze({ referenceCount: 0, retainedBy: Object.freeze(Object.create(null)) })  // 31

    shiftRetention(info, use, delta)   // 40-54
      referenceCount += delta; 若 == 0 直接返回 EMPTY_RETAIN_INFO      // 41-42
      retainedBy[source] += delta（<=0 的 key 被删）                   // 43-45
      retainedFacets = shiftFacetCounts(info.retainedFacets, use.facets, delta)  // 46, 63-77
      connectionCount = (info.connectionCount ?? 0) + (use.connected ? delta : 0) // 47
      返回 Object.freeze({referenceCount, retainedBy, ...(facets?{retainedFacets}:{}), ...(count?{connectionCount}:{})})

三条不可丢的语义：

1. **只保留正数 key**：`retainedBy`、`retainedFacets` 里计数到 0 的条目**消失**（不是留 0），所以消费者必须写
   `(info.retainedFacets?.conversation ?? 0) > 0`（`contract/sessions.ts:57-63` 的注释就是这么要求的）。
2. **快照不可变**：每次变更都 freeze 一个新对象；`retainInfo()` 的比较靠**引用相等**（`service.ts:608-610`：
   `observer.published === snapshot` 才跳过通知）。
3. **`retainedBy` 的原型被置 null**（`facets.ts:25-28, 74-75`），因为 source 名可能是 `constructor` 之类的字典键。

### 1.5 `ready` Promise（`service.ts:204-252`）

    class ClientSessionReference {
      released = new AbortController()
      readiness = Promise.withResolvers<SessionBinding>()
      ready = this.readiness.promise
      constructor(...) { this.ready.catch(() => {}) }   // 214 防 unhandled rejection

      get binding() { if (record===undefined || !record.live) throw '... is released'; return record.binding }  // 217-220

      attachOpening(opening, signal)                    // 222-237
        waitSignal = signal ? AbortSignal.any([released.signal, signal]) : released.signal
        waitForOpen(opening, waitSignal).then(
          () => { waitSignal.throwIfAborted(); readiness.resolve(this.binding) },
          e  => readiness.reject(e))

      release()                                         // 239-247
        released.abort(reason); readiness.reject(reason); record = undefined; releaseReference = undefined; release?.()
      [Symbol.dispose]() { this.release() }             // 249-251
    }

`waitForOpen`（`service.ts:191-202`）：`Promise.race([opening, aborted])`，abort 时 reject `signal.reason`，
且**不取消共享 open**（注释 190：A cancelled waiter releases only its own reference, not the shared opening）。

由此得到 ready 的四种结局：

| 情形 | ready | 说明 |
|---|---|---|
| open 成功 | resolve(binding) | 得到**当次** record.binding（同一引用，不是拷贝） |
| open 失败（RemoteFailure） | reject(错误) | 引用仍被持有，调用方必须自己 release |
| `release()` 先到 | reject（"Session reference ... is released"） | 即使 open 稍后成功也不会 resolve（`throwIfAborted` 再拦一次） |
| `signal` abort | reject(signal.reason) | 同上，只有自己的引用被释放 |

`SessionBinding` 是"身份稳定的逻辑绑定"（`service.ts:105-113`）：`{sessionId, session: SessionFace, eventSource, ctx}`，
注释明确 feature code never sees the concrete class。

### 1.6 `release` → 退休链路

    release()                  // 引用层：abort + reject ready + 清指针 + 调 releaseFn
    └─ releaseFn               // 计数层（service.ts:577-587）
       ├─ referenceCount>0 → publishRetention() + releaseConnectionWork(before, after)
       └─ ==0 → retireScope(id, record)                       // 613-622
            record.live = false; scopes.delete(id)
            record.session.unbindScope()                      // session.ts:230-232
            sessionDisposal = manager.drop(id, record.session) // manager.ts:191-198
            projectList(); publishRetention()
            startScopeDrop(id, record, disposeFiber=true, sessionDisposal)
                 └─ Promise.allSettled([sessionDisposal, record.fiber.dispose()])  // 742-748

`Session.dispose`（`session.ts:733-746`）会：把未结算的本地回显按失败退休 → `openGeneration++` → `clearOlderHistory()`
→ `events?.dispose()`（关 Remote 迭代器）。**注意 `manager.drop` 在实例不匹配时是 no-op**（`manager.ts:191-193`），
防止旧引用的释放拆掉新的一代。

`releaseConnectionWork`（`service.ts:167-173`）：

    if (before.connectionCount > 0 && after.connectionCount === undefined) { void session.disconnect(); return }
    if (before.retainedFacets !== undefined && after.retainedFacets === undefined) session.bufferOlder()

`Session.disconnect`（`session.ts:713-727`）保留对象与草稿，只清窗口、回到 `openState:'cold'`；下次 `open()` 重新连接。
`Session.bufferOlder`（`session.ts:690-706`）把窗口压到最后一页，旧的交给 `SessionEventStream.bufferOlder`
（`client/transport.ts:199-203`），再往前翻页先读 buffer、不打断 Host。**顺序是"先 disconnect，再 bufferOlder"**，
两个分支互斥（return）。

根上下文销毁时（`service.ts:286-302`）：`closed = true` → 所有 scope `live=false` + `unbindScope` → `manager.dispose()`
→ 逐个 `startScopeDrop` + `publishRetention` → `drainScopeDrops()` → await manager → 全部静默。

### 1.7 connection / facets / source 的语义差异

| 概念 | 类型 | 谁定义 | 语义 | 证据 |
|---|---|---|---|---|
| `source` | `SessionReferenceSource`（声明合并） | 消费者各自 augment | **只用于计数归属**，控制器不解释 | `client/index.ts:79-88`；`ui-session/src/client/index.ts:171-175`（`mainView`）、`ui-conversation/src/client/input/hub.ts:57-61`（`draft`）、`ui-workspace/src/client/index.ts:122-128`（`recentViews`/`workspaceOperation`）、`ui-commands/src/client/service.ts:41-46`（`commandCatalog`）、`ui-sidebar-right/src/client/session-view.ts:6-10`（`sidebarView`） |
| `connection` | `boolean`，默认 true | 控制器 | 这个引用是否**替所有人**保持事件连接与窗口 | `contract/sessions.ts:38-43` |
| `facets` | `{ [facet]: true }`，引用生命周期内固定 | facet 所有者 augment | 这个引用是否要求某个**派生计算**继续跑（缺失 key = 不计算） | `contract/sessions.ts:44-48`、`client/index.ts:90-97` |
| `retainedFacets` | 计数快照 | 控制器 | 所有者读自己的 facet，如 `(retainedFacets?.conversation ?? 0) > 0` | `contract/sessions.ts:57-61` |
| `connectionCount` | 计数快照 | 控制器 | 还有几个引用保持连接 | 同上 `:62-63` |

快照里只有 **1 个 facet** 被官方客户端声明：`conversation`（`ui-conversation/src/client/conversation/assembly.ts:30-39`）。

### 1.8 插件真正会读的字段（按真实调用点统计）

统计方式：`packages/**/src` 里 `sessions.<method>` 的出现（排除 session-controller 自身与 tests）。

| 面 | 真实调用点（文件:行） | 真正被读的字段/成员 |
|---|---|---|
| `sessions.list`（50 处） | `ui-workspace/src/client/navigation.ts:246,352,447`；`ui-session-status/src/client/status.ts:137,176`；`ui-user-questions/src/client/index.ts:299` | `getSnapshot()` 的 `ids`、`byId`、`phase`（`navigation.ts:357`）；行字段：`id/displayTitle/title/running/blank/updatedAt/cwd/origin/parentId/projectionValues/retainedBy/formatStatus` |
| `sessions.binding`（46 处） | `ui-conversation/src/client/apply.ts:376,527`；`ui-chat/src/client/apply.ts:111,249,270`；`ui-commands/src/client/service.ts:102` | **身份比较**（`binding(id) !== binding` 判断"还是不是这一代"）→ `binding.session`、`binding.eventSource`、`binding.ctx` |
| `sessions.retain`（7 处） | `ui-workspace/src/client/navigation.ts:540`；`ui-conversation/src/client/input/hub.ts:262`；`ui-subagent/src/client/sidebar-chat/index.tsx:120`；`ui-workspace/src/client/recent-views.ts:134` | 返回值的 `sessionId`、`binding`、`release()`；`ui-subagent` 还传 `signal` |
| `sessions.retainInfo`（7 处） | `ui-conversation/src/client/conversation/assembly.ts:374-381`；`ui-session/src/client/index.ts:447,465,627`；`ui-agent-preset/src/client/index.ts:94`；`ui-conversation/src/client/input/hub.ts:277` | `retainedFacets?.conversation`、`retainedBy.mainView`、`retainedBy.draft`；**没人读 `referenceCount`** |
| `sessions.using`（6 处） | `ui-workspace/src/client/index.ts:221-228`（rename）；`ui-commands/src/client/service.ts:105`；`ui-goal/src/client/index.ts:117` | 只把 `reference.binding.session.<verb>()` 的结果带出来 |
| `sessions.scope` / `sessionOf` / `scopeOf` | `ui-conversation/src/client/queue/QueueDock.tsx:404`；`ui-conversation/src/client/input/hub.ts:130`；`ui-approval/src/client/index.ts:45` | 从 ctx 反查 session / 拿 scoped remote |
| `sessions.fork`（2 处） | `ui-workspace/src/client/navigation.ts:333-344`（`increaseTitle:true`）；`ui-chat/src/client/apply.ts:321-331`（`atSeq` + `onCreated`） | 返回 childId；`onCreated` 在"目录里已有 child、但还没改名"时被调用 |
| `sessions.search`（1 处） | `ui-workspace/src/client/index.ts:181-185` | `result.ok` / `result.value.{items,hasMore}` |
| `sessions.subagentAddress`（14 处） | `ui-conversation/src/client/input/hub.ts:261`；`ui-workspace/src/client/recent-views.ts:132` | 是否有地址（决定按子会话寻址还是普通寻址） |
| `sessions.create`（5 处） | `ui-workspace/src/client/navigation.ts:271` | 返回 sessionId，随后 `refreshProjections` |

**结论**：插件真正依赖的只有 (a) 列表快照行、(b) binding 身份 + `session` 动词 + `eventSource`、(c) `retainedBy`/
`retainedFacets` 的布尔化读取、(d) `searchResultLimit`。`referenceCount`、`connectionCount` 是**实现内部**，外部目前不读
（但 `connectionCount` 是 disconnect 降级的唯一判据，Go 侧必须留）。

`SessionSnapshot` 里真正被消费的字段（`contract/snapshot.ts:69-94`）：`running`、`blank`、`openState`、`openError`、
`hasMore`、`subagent`（`ui-conversation/src/client/apply.ts:527` 判 `subagent === null`）、`historyLoadStatus`、
`loadingOlder`、`pendingSubmissions`、`promptError`、`lastAgentError`、`removed`、`awaitingFirstTurn`。

---

## 2. 最小可用子集

标注：**必须** = 第一阶段就得有；**可后补** = 接口留位、实现可以空/降级；**不需要** = 移植目标里没有对应物。

### 2.1 `SessionReference`（`contract/sessions.ts:25-33`）

| 成员 | 形状 | 判定 | 说明 |
|---|---|---|---|
| `sessionId` | `string` | 必须 | 所有 UI 都要（`navigation.ts:543`） |
| `binding` | `SessionBinding`（**getter**，release 后抛错） | 必须 | 抛错而不是返回 nil，是"用后即失效"的运行时护栏（`service.ts:217-220`） |
| `ready` | `Promise<SessionBinding>` | 必须 | Go 侧用 `<-chan struct{}` + `Err()` 表达，JS 侧再包成 Promise |
| `release()` | `void`，幂等 | 必须 | 二次 release 是 no-op（record 已 undefined + `!record.live` 双保险） |
| `[Symbol.dispose]` | `void` | 可后补 | JS `using` 语法糖；Goja 若不支持 `Symbol.dispose` 可省 |
| 内部：`released` AbortController、`readiness` | — | 必须（语义） | 可用 mutex+chan 实现，不需要真 AbortController |

### 2.2 `SessionBinding`（`service.ts:105-113`）

| 字段 | 形状 | 判定 | 说明 |
|---|---|---|---|
| `sessionId` | `string` | 必须 | |
| `session` | `SessionFace` | 必须 | 见 2.3 节 |
| `eventSource` | `SessionEventSource` | 必须 | 见 2.4 节；与 `session` 同代同源，不能各自新建 |
| `ctx` | `AgentContext`（带 scope tag 的 ctx） | 可后补（Go 侧用 `*Scope`） | 官方用它做 `ctx.effect` 挂清理（`assembly.ts:355-359`）与 scoped remote；Go 侧对应"scope 上的清理函数列表" |

### 2.3 `SessionFace` = `ISession & ObservableSnapshot<SessionSnapshot>`（`contract/session.ts:174`）

**必须**（有真实调用方）：

| 成员 | 签名 | 调用点 |
|---|---|---|
| `sessionId` | `string` | 多处 |
| `projections.faceOf(key)` | `ObservableSnapshot<unknown>` | 标题/`subagentCatalog`（`client/sessions/session.ts:167-180`） |
| `prompt(content, mode, signal?, requestId?)` | `Promise<RemoteResult<{accepted:true}>>` | 发送（桥已有） |
| `cancel()` | `Promise<RemoteResult<{accepted:true}>>` | 停止 |
| `rename(title)` | `Promise<RemoteResult<{title,seq}>>` | `ui-workspace` 的 rename 走 `using`（`index.ts:221-228`） |
| `loadOlder({deferConsumption?})` / `consumeOlder()` / `loadThrough(seq)` | 翻页三件套 | `ui-chat/src/client/apply.ts:307-309` |
| `getSnapshot()` / `subscribe(fn)` | `SessionSnapshot` / 退订函数 | uSES 直连（`session.ts:610-621`） |
| `readAttachment(ref)` | `Promise<RemoteResult<{attachment,data}>>` | 历史图片（`historical-images.ts:38-77`），可延后到需要时 |
| `updateQueue(itemId, action)` / `command(line)` | 排队/斜杠命令 | 有 UI，但非对象层必需 |

**可后补**：`beginSubmission`（本地回显，纯客户端体验；先不实现会退化为"等服务端事件才显示"）、`projections` 的
完整 push store（先只保留 title/`agentAvailable` 这类 list 级投影）。

**不需要**（移植目标里没有对应物）：`SessionSnapshot.historyWasPartial` 的跨替换语义、`settle-assistant` 的
transient 行替换（我们的事件流没有 assistant-stream 的 transient 概念时可省，见 2.4 节）。

### 2.4 `SessionEventSource`（`contract/events.ts:97-204`）

    SessionEventWindow = { entries: SessionEventLikeEntry[], hasMore: boolean, revision: number, change: SessionEventChange }
    SessionEventChange = {kind:'replace',entries} | {kind:'prepend',entries} | {kind:'append',entries}
                       | {kind:'settle-assistant', attemptId, entry?}
    SessionEventSource = ObservableSnapshot<SessionEventWindow>   // getSnapshot()/subscribe()
    SessionEventLikeEntry = {type:'event', event: SessionWireEvent} | {type:'transient', event: AssistantLiveChunkEvent}

**必须**：`entries`、`hasMore`、`revision`、`change`（append/prepend/replace 三种）、`getSnapshot()`、`subscribe()`。
理由：会话装配要靠 `change.kind` 做增量 fold，靠 `revision` 去重，靠 `hasMore` 决定能不能往上翻
（`events.ts:108-114`；`session.ts:781-802` 的 `acceptEventChange` 就是按 kind 分派）。

**可后补**：`settle-assistant`（只在有"进程内 assistant 流帧"时才需要；我们的事件来自 durable 事件 + 完整 snapshot，
没有 attempt 级 transient 时不必实现，保留 kind 不产出即可）。

**不需要**：`EventWindowNode` 的 concat 树 + 懒 materialize（`events.ts:37-95`）——那是为了 O(1) append 与
零拷贝快照；Go 侧用 `[]Entry` + 上限裁剪即可，等有性能证据再换。

### 2.5 `ISessions` 的取舍

| 方法 | 判定 | 依据 |
|---|---|---|
| `retain` / `using` / `retainInfo` | 必须 | 第 1 节 |
| `list`（`ObservableSnapshot<SessionListState>`） | 必须 | 50 处调用 |
| `binding` / `scope` / `sessionOf` / `scopeOf` | 必须（`binding` 最热） | 46 处 + `ui-commands` |
| `fork` / `search` / `searchResultLimit` | 必须（fork/search 已有 Host 通道） | 第 3 节 |
| `create` | 必须（已有 `nativeSessionCreate`） | 第 3.4 节 |
| `subagentAddress` | 可后补（我们已有 parents map 的等价物） | `official_subagent_nav.go:44-90` |
| `refresh` / `refreshProjections` | 可后补 | list 刷新；投影按需读 |
| `retainAgentScope`（gateway 源） | 不需要（没有 typert scoped ctx 概念） | `service.ts:524-527` |

---

## 3. fork / search 的 Host 调用链

### 3.1 RPC 名与线格式

| 层 | 事实 | 证据 |
|---|---|---|
| RPC 名 | `session/fork`、`session/search`（namespace `session`，method `fork`/`search`） | `api/session-controller/lib/typert.remote-client.d.ts:55,67,94,106` |
| Host 方法 | `SessionController.fork(request)` / `.search(request, signal)`，服务名 `sessionController` | `src/index.ts:108,152,422-433,268-272` |
| 参数名 | 单个 JSON 参数 **`request`**（不是展开的字段） | 安装版 `lib/typert.host.js:1588-1600`（fork）、`:1847-1859`（search） |
| Client 调用编码 | `connection.rpc.call('/api', endpoint, { args })`；`args` 按 descriptor 的 wire 名装配 | `api/gateway/src/client/index.ts:459, 519-541` |
| 结果信封 | `{ok:true, value}` / `{ok:false, error:{code,message,details}}`；传输抛错被折成 `gateway/internal`，调用方取消折成 `gateway/cancelled` | `typert/protocol/src/types.ts:119-132`；`api/gateway/src/client/index.ts:462-474, 833-848` |
| 进程内调用 | `typertGateway.invoke({namespace, method, args})` **直接 Reflect.apply**，业务错误是**抛出** `RemoteError`（不是 `{ok:false}`） | `api/gateway/src/index.ts:401-423` |

所以 `session/fork` 的线上 JSON 请求是：

    {"args": {"request": {"sessionId": "session-…", "atSeq": 1234, "allowMigration": false}}}

响应：`{"ok": true, "value": {"sessionId": "session-…"}}`。

### 3.2 `session/fork`

**请求**（`src/types.ts:301-308`）：

| 字段 | 类型 | 语义 |
|---|---|---|
| `sessionId` | `SessionId` | 源会话（可寻址即可，不要求已 attach） |
| `atSeq?` | `number`（非负安全整数） | **闭区间**的真实事件 seq；省略 = "最近一个完整 turn 的边界" |
| `allowMigration?` | `boolean` | `false` = 先检查迁移状态，需要迁移就拒；省略 = Host 默认（允许） |

**响应**（`src/types.ts:310-313`）：`{ sessionId }` —— 新 child 的 id，**与源 id 必然不同**。

**Host 实现**（`src/commands.ts:230-314`）逐步语义：

1. `atSeq` 转 `SessionSeq`，非法 → `gateway/bad-request`（atSeq must be a non-negative safe integer，`:231-236`）。
2. `observeSession(sessionId)`（冷读，不激活 Agent）：找不到 → `session/not-found`（`:241-246`）；其它失败 → `gateway/internal`。
3. `boundary = atSeq ?? latestCompletedPrefixBoundary(events)`；若 `boundary === undefined` 或 `events[boundary].seq !== boundary`
   → `session/fork-unavailable`，消息区分两种情况（没有完整 turn 可切 / event N 不存在，最后 seq 是 M，`:254-263`）。
4. `seed = buildForkSeed(events, boundary)`：从 durable 事件**重放**出 child 的初始前缀；`endSeq` 记录到
   `parentSource: {sessionId, endSeq}`、`inheritedEventCount = boundary + 1`（`:264-265, 280-294`）。
5. `childId = "session-" + randomUUID()`（`:276`），`agents.create` 失败 → `gateway/internal`（`:295-301`）。
6. 若源属于某个 workspace：`workspace.attachSession(childId)` 失败 → **`session/workspace-attach-failed`**，details
   里带 `{sessionId: childId, workspaceId}`（`:302-312`）——**此时 child 已经存在**。客户端专门为此兜底：
   `workspaceAttachSessionId(error)` 从 details 取出 childId 当作成功（`manager.ts:547-555, 855-857`）。

**错误码总表**：

| code | 触发 | details | 客户端处理 |
|---|---|---|---|
| `gateway/bad-request` | `atSeq` 非法 | `{}` | `SessionForkError`（`service.ts:497`） |
| `session/not-found` | 源不存在 | `{sessionId}` | 同上 |
| `session/fork-unavailable` | 没有可切边界 / seq 不存在 | `{sessionId}` | 同上 |
| `session/migration-required` | `allowMigration:false` 且需要迁移 | `{sessionId}` | 同上（`src/index.ts:424-431`） |
| `session/workspace-attach-failed` | child 已建、挂 workspace 失败 | `{sessionId: childId, workspaceId}` | **当作成功**，用 details 的 childId |
| `gateway/internal` | observe/create/fork 内部失败 | `{}` | 报错 |
| `gateway/cancelled` | 调用方取消 | `{}` | 报错 |

**客户端封装语义**（`ClientSessions.fork`，`service.ts:482-508`）——这三条容易被忽略：

1. `increaseTitle: true` 时**先**从 list 快照取源标题，fork 成功后**再** `manager.rename(childId, increasedForkTitle(...))`，
   跳过已被占用的编号（`service.ts:139-161, 489-506`）。**改名失败会抛普通 `Error`，但 child 已经建好了**
   （`service.ts:504-505`；`ui-chat/src/client/apply.ts:328-330` 因此 `.catch` 里什么都不做）。
2. `onCreated(childId)` 在 rename **之前**调用（`service.ts:500`），给 UI 一个"目录里已经有它"的时机。
3. `manager.fork` 会立刻塞一条 placeholder 摘要（`blank:true`、继承源 cwd），不等下一次 list
   （`manager.ts:547-555`）。注释强调 fork 不建立 durable 的父子关系（`manager.ts:528-537`）——亲子关系只在
   subagent 路径上存在。

**客户端侧可能的半成功**：`fork` 抛错但 child 已存在，只有 `session/workspace-attach-failed` 这一种被官方识别；
其他错误都当纯失败。

### 3.3 `session/search`

**请求**：`{ query: string }`（`src/types.ts:248-251`）。**响应**：`{ items: {sessionId, snippet}[], hasMore }`
（`src/types.ts:253-257`）。

**Host 语义**（`src/index.ts:268-272` + `src/list.ts:168-268`）：

| 规则 | 值 | 证据 |
|---|---|---|
| 结果条数上限 | `SESSION_SEARCH_RESULT_LIMIT = 20` | `src/types.ts:167-168` |
| 单条 snippet 上限 | `SESSION_SEARCH_SNIPPET_MAX_CODE_POINTS = 240`（按 Unicode code point 截断） | `src/types.ts:170-171`、`list.ts:245` |
| 检索面 | 只搜 `user/message` + `assistant/message`，且 `surface:'current'` | `list.ts:204-207, 239-241` |
| 去重 | 每个 session 只出**第一条**命中 | `list.ts:187, 242` |
| `hasMore` | 在 `remoteAccess.allows()` 过滤**之前**判定（bounded result before that filtering） | `src/index.ts:260-272` |
| 授权过滤 | 非 owner 只看得到 `allows({kind:'session', id})` 的命中 | `src/index.ts:271` |
| 空查询 | 允许（`normalizeSearchQuery` 会规范化），但客户端不传空白 | `list.ts:169` |
| provider 调用预算 | 有上限（`SEARCH_PROVIDER_CALL_LIMIT`），超了抛错 | `list.ts:194-196` |
| 取消 | provider abort → `gateway/cancelled` | `list.ts:263-265` |
| 其它失败 | `gateway/internal`（含本部署没装 session-query） | `list.ts:172-178, 266` |

**客户端封装**只做一次浅拷贝并把 `RemoteResult` 原样返回（`manager.ts:468-481`）；`ui-workspace` 直接
`result.ok ? result.value : throw new Error(result.error.message)`（`ui-workspace/src/client/index.ts:181-185`）。

### 3.4 我们 bridge 现在能不能发

**能，两条都在。** 调用链是：

    Go: client.Call(ctx, "session", "fork", {sessionId, atSeq?, allowMigration?})
     → stdio {"op":"call","service":"session","method":"fork","args":[ {...} ]}      internal/dsh/dsh.go:1432-1444
     → bridge handle() case "call" → admin.call("session","fork",[request])          internal/dsh/bridge.mjs:394
     → routes "session/fork": ["request"] → methodsArgs → args.request             administration.mjs:44-52, 138-149
     → 守卫 assertSession(request.sessionId)（cwd 归属 + 子会话地址）                administration.mjs:904-906
     → invoke("session","fork",{request:{...}})  → typertGateway.invoke             administration.mjs:603-605, 909
     → SessionController.fork(request)                                             安装版 lib/index.js:3206
     ← {sessionId} → 若 result.ok===false 抛错，否则返回 result.value ?? result     administration.mjs:910-917

现有 Go 侧唯一使用者是**分支会话**：`official_subagent_nav.go:317-330`（`forkSessionAt`，30s 超时）→
`:351-380`（`requestSessionFork`，`allowMigration:false`，`atSeq>0` 才带）→ `:382+`（列表刷新 + 错误分类）。
`search` 在 Go 侧**没有**任何封装，只有通用 `Call`。

三条已实现但需要知道的限制：

1. `session/fork` 与 `session/search` 在 **administration 运行时被显式拒绝**（`administration.mjs:898, 920`），
   只有"项目运行时"能发。
2. fork 前会 `assertSession(request.sessionId)`：它 `inspect` 一次会话并要求 cwd 等于 `DSH_RUNTIME_CWD`
   （`bridge.mjs:199-219`、`administration.mjs:906`）。**跨项目 fork 直接失败**，不是 Host 的错误码。
3. `atSeq` 校验只查整数，`0`/负数会透传到 Host，由 Host 回 `gateway/bad-request`
   （`administration.mjs:902` vs `src/commands.ts:231-236`）。现有 Go 代码 `atSeq>0 才带`
   （`official_subagent_nav.go:352-355`），所以 **seq 0 的边界不可达**（实际也无意义，0 是首事件）。

### 3.5 缺什么（按"要能跑官方客户端语义"这个标准）

| 缺项 | 现状 | 影响 |
|---|---|---|
| Go 类型化的 `Fork` / `Search` / `Rename` / `Prompt` 封装 | 只有 `Call`；fork 写在 UI 文件里（`official_subagent_nav.go:351`） | 对象层要调它们，不能反向依赖 UI 文件 |
| `ctx.sessions.fork/search/retain/using/binding/scope/sessionOf/scopeOf/subagentAddress` | goja 面只有 list/retainInfo/create（`native_sessions_provider.go:53-65`） | 官方插件调 `ctx.sessions.fork(...)` 会拿到 undefined |
| `retainInfo` 的正确形状 | 返回 `{count, retainedBy}`（`native_sessions_provider.go:45-52`） | 官方读 `referenceCount`/`retainedFacets` → 永远是 undefined/错值 |
| **引用计数 + 租约** | 完全没有；`internal/nativeplugin/sessions_catalog.go:7-41` 只声明了 `SessionsCatalog`/`SessionLease`/`SessionEventSource` 接口，**无实现、无消费者**（全仓库仅此一处出现） | retain/release/facet 降级全部缺失 |
| per-session 事件窗口 | bridge follower 把帧摊平成 `{type,text,raw}` 的公共事件（`bridge.mjs:267-296`），Go 侧只有当前会话的 `transcript`+`sessionMeta`（`desktop.go:57-59`、`runtime.go:92-124`） | 没有 `entries/hasMore/revision/change`，无法做多会话装配与并发保留 |
| projection store（按 session 的 push 模型） | 只有 `sessionMeta` 的 key fold（`session_meta.go:679-742, 757-782`） | 没有 `projections.faceOf(key)`，标题/子代理目录只能靠 list 行 |
| 子代理地址 | bridge 用 `childAddresses` map + `subagents/listChildren`（`bridge.mjs:433-445`、`official_subagent_nav.go:118`） | 没有统一 `subagentAddress(id)`，对象层要自己聚合 |
| 事件订阅推给 goja | 没有通道（只有帧重建 + `setState`） | 插件拿不到会话事件流 |

---

## 4. Go 侧对象层设计

### 4.1 分层与所有权

    ┌─ internal/dsh（现有）───────────── RPC/stdio：Call, events, 一个进程一个 project ─┐
    │   fork/search/prompt/rename/page/cancel/create 都从这里发                        │
    └───────────────▲──────────────────────────────────────────────────────────────────┘
                    │ Host 接口（可 fake）
    ┌───────────────┴────────── internal/sessionobj（新增）────────────────────────────┐
    │ Sessions（目录 + 引用计数 + retainInfo）  Session（verbs + 快照）                │
    │ Scope（一代：fiber 等价物 + 清理列表）    EventSource（窗口 + revision + change）│
    │ Projections（按 session 的 key→值 + seq）                                        │
    └───────────────▲──────────────────────────────────────────────────────────────────┘
                    │ 同步 API + 帧内回调（UI 线程）
    ┌───────────────┴────────── internal/nativeplugin（现有）──────────────────────────┐
    │ ctx.sessions 面：retain/using/retainInfo/list/binding/scope/fork/search/create   │
    │ goja：vm.NewPromise + Pump 结算；订阅回调只在帧内被调用                          │
    └──────────────────────────────────────────────────────────────────────────────────┘

**所有权**：`Sessions` 是引用计数与租约的唯一所有者；`desktop` 不再持有"当前会话"作为事实来源，只持有"当前选中
的 lease"。这与官方一致：`ClientSessions.scopes` 是唯一 map（`service.ts:267`）。

### 4.2 结构体与接口

    // 引用来源与 facet 都是开放集合：Go 侧用 string，注册表只用于诊断。
    type RefSource string   // "mainView" | "draft" | "recentViews" | "commandCatalog" | "sidebarView" | ...

    type RetainOptions struct {
        Source     RefSource
        Connection bool        // 默认 true（用显式构造器避免零值歧义）
        Facets     []string    // 生命周期内固定
    }

    type RetainInfo struct {          // 不可变快照；每次变更换新值，指针相等即"没变"
        ReferenceCount  int
        RetainedBy      map[RefSource]int   // 只有正数 key
        RetainedFacets  map[string]int      // 空 == nil
        ConnectionCount int                 // 0 == 省略
    }

    type Binding struct {
        SessionID string
        Session   *Session
        Events    *EventSource
        Scope     *Scope
    }

    type Lease interface {
        SessionID() string
        Binding() (*Binding, error)   // release 后返回错误（对应官方 getter 抛错）
        Ready() <-chan struct{}       // 关闭即"结算"
        Err() error                   // ready 关闭后才有意义
        Release()                     // 幂等
    }

    type Host interface {             // internal/dsh 适配器实现；测试用 fake
        Fork(ctx context.Context, req ForkRequest) (childID string, err error)  // err 带 code/details
        Search(ctx context.Context, query string) (SearchResult, error)
        Create(ctx context.Context, cwd, preset string) (string, error)
        Rename(ctx context.Context, id, title string) (string, int64, error)
        Page(ctx context.Context, addr Address, beforeSeq int64, maxMessages int) (Page, error)
        Follow(ctx context.Context, addr Address, out chan<- Frame) error   // 由 Sessions 起一个 goroutine
        Prompt(ctx context.Context, id string, content []ContentPart, mode string) error
        Cancel(ctx context.Context, id string) error
    }

    type Sessions struct {
        mu        sync.Mutex
        host      Host
        scopes    map[string]*scopeRecord          // 唯一事实来源
        observers map[string]*retainObserver       // 稳定 per-id，跨代存活
        frames    *Dispatcher                      // 帧内回调泵（UI 线程）
        closed    bool
    }

    type scopeRecord struct {
        id        string
        scope     *Scope
        binding   *Binding
        session   *Session
        retention RetainInfo
        live      bool
        cancel    context.CancelFunc   // 关 follower
    }

    type retainObserver struct {
        published RetainInfo
        listeners map[int]func()
    }

    type EventSource struct {
        mu        sync.Mutex
        entries   []Entry      // 连续窗口
        hasMore   bool
        revision  uint64
        change    Change
        listeners map[int]func()
    }

    type Change struct {
        Kind    ChangeKind    // replace | prepend | append
        Entries []Entry
    }

`Session` 上的 verbs 全部走 `Host`，自己不持连接；`Session` 只持 `id`、`projections`、`snapshot`（`running/blank/openState/…`）
与 `eventSource` 指针。**这与官方一致**：`Session` 自己不实现传输，`SessionEventStream` 才实现（`session.ts:755-778`）。

### 4.3 并发与生命周期

1. **状态单写者**：`Sessions.mu` 保护 `scopes/observers/closed`；`EventSource.mu` 保护窗口。两者不嵌套获取
   （`EventSource` 的回调在锁外派发，顺序见 4.4 节）。
2. **UI 线程约束**：Goja 不是线程安全的（`internal/nativeplugin/engine.go:740-742` 注释明说）。所以对象层的
   **所有 JS 可见回调（lease ready、事件订阅、list 订阅）都由 `Dispatcher` 在帧内统一派发**，工作 goroutine 只入队。
   现有代码已有同构机制：`startHostCall` 起 goroutine 入 `h.hostCalls`，`PumpHostCalls` 在帧内结算
   （`engine.go:743-797`）；`runtime.go:92-124` 也是"批量 128 → `window.Update` → 逐个 apply"。
3. **一个 session 一个 follower**：follower 由 `scopeRecord.cancel` 拥有；`retireScope` 时先 cancel、再等它退出
   （`drainScopeDrops` 的等价物），最后才 `Session.dispose`。绝不允许多个 follower 同 id（否则 revision 会跳）。
4. **降级必须在 release 里做，且只看计数变化**：

    func (s *Sessions) release(rec *scopeRecord, use retainedUse) {
        if !rec.live { return }                       // 已退休的 record 不再扣（官方 service.ts:578）
        before := rec.retention
        rec.retention = shift(before, use, -1)
        if rec.retention.ReferenceCount == 0 { s.retire(rec); return }
        s.publishRetention(rec.id)
        if before.ConnectionCount > 0 && rec.retention.ConnectionCount == 0 {
            go s.session.disconnect()                 // 保留对象、丢窗口
        } else if before.RetainedFacets != nil && rec.retention.RetainedFacets == nil {
            s.session.bufferOlder()                   // 只留最后一页
        }
    }

5. **一代的判定用指针身份，不用 id**：`Binding` 比较用 `*Binding`（官方 `this.sessions.binding(id) !== owner`，
   `ui-conversation/src/client/conversation/assembly.ts:343`）。Go 侧同理：`old != rec.binding` 即"换代"。
6. **关闭顺序**（对应 `service.ts:286-302`）：`closed=true` → 所有 record `live=false`+`unbind` → 逐个
   `retire`（含 publishRetention）→ 等全部 drop 完成。关闭后 `Retain` 返回 `Session Controller is disposed`。

### 4.4 事件分发

    follower goroutine                                  UI 线程（帧）
      Frame{snapshot|event|projection|assistant}  ──►  Dispatcher.Enqueue
                                                         │ 每帧一次 Drain：
                                                         ├─ 维护 entries/hasMore/revision，构造 Change
                                                         ├─ session.applySnapshot(...)（running/blank/openState）
                                                         ├─ projections.apply(key, val, seq)（seq 更高者胜）
                                                         └─ 通知订阅者（每个 listener 一次，带 Change）

四条纪律（都有官方对应）：

1. **先改窗口再通知**：`MutableSessionEventSource.publish` 先换 snapshot、`revision+1`，再通知（`events.ts:198-204`）。
2. **append 只携带增量**：`change.entries` 只放新条目，`revision` 是全量版本号；消费者自己做去重
   （`session.ts:781-802` 就是按 kind 做增量）。
3. **replace 是"重来"**：重置 buffer、重置基线（`transport.ts:178-181` 里 `replace` 会清 buffered）。
4. **不要在回调里做 IO**：订阅回调只在帧内跑，任何 Host 调用都必须 `go` 出去并回到 Dispatcher 结算（同 `startHostCall`）。

### 4.5 与 Goja 的边界

| 边界 | 做法 | 依据/风险 |
|---|---|---|
| `retain()` 返回值 | `vm.NewObject()`：`sessionId`（值）、`binding`（**accessor**，release 后 `panic(vm.NewTypeError(...))`）、`ready`（`vm.NewPromise`）、`release`（Go 函数）、`Symbol.dispose`（可后补） | 官方 getter 抛错（`service.ts:217-220`）；goja 支持 `DefineAccessorProperty`（`engine.go:699-705` 已有先例） |
| `ready` | 用 `vm.NewPromise()` 创建，**由 Dispatcher 在帧内** resolve/reject；release 时 reject 一个带 `released` 标记的 Error | `engine.go:630-636, 743-797` 的模式；**绝不能**在 goroutine 里调用 resolve |
| `using(target, opts, cb)` | JS 层不要硬依赖 `Symbol.asyncDispose`：在 Go 实现 `using`，`await ready` → 调 cb → `defer release`。若插件确实调用 `ctx.sessions.using`，返回值是 Promise | 官方语义：ready 失败也 release（`service.ts:331-333`） |
| 事件订阅 `eventSource.subscribe(fn)` | 存 JS 函数引用 + 一个 token；帧内 `fn(snapshot)`；返回退订函数（Go 闭包）；**必须**在 scope 释放时清掉该 token，否则回调泄漏到已释放会话 | 官方 `subscribe` 返回退订函数（`events.ts:138-141`） |
| 传给 JS 的快照 | 每次都构造新的 `map[string]any`（Go 侧不可变即可）；`entries` 只放本轮 change 的条目，避免整窗拷贝 | 与官方 `entries` getter 语义等价（`events.ts:86-93`） |
| 线程 | 任何进入 goja 的路径都必须在 UI 线程。`Retain` 可以同步（只建对象、起 follower goroutine），`Ready` 必须异步 | `engine.go:740-742` |
| 错误 | Go 错误 → `vm.NewGoError(err)`；带 code 的用自定义 Error 对象（`{code, message, details}`），与现有 `jsonError` 形状一致 | `bridge.mjs:62-71`、`engine.go:788` |

**不要**做的事：不要把 lease 实现成 GC 依赖（Go 没有 finalizer 时机保证）；不要用 `runtime.SetFinalizer` 释放引用，
官方是显式 `release()`/`Symbol.dispose`。

### 4.6 与现有 desktop 的迁移

| 现状 | 迁移目标 |
|---|---|
| `desktop.sessionID/sessionMeta/transcript`（`desktop.go:57-59`） | 变成 `Sessions.Current()`（当前 lease）+ 该 lease 的 `Session`；`transcript` 变成 `EventSource` 的消费者（fold 输出缓存） |
| `desktop.sessionMetas map[string]*sessionMeta`（`desktop.go:59`） | 变成 `Session.projections`/`Session.snapshot`；`sessionMeta.apply` 的 fold 逻辑搬进 `Projections.Apply`（保留"seq 更高者胜 + 只保留正数 key"两条，`session_meta.go:757-782`） |
| `a.transcript` 的 `seen/index/openTools`（`transcript.go:13-31`） | 保留为**装配缓存**（纯函数输入 = EventSource），不再是事实来源 |
| bridge follower 直推 `{type,text,raw}`（`bridge.mjs:267-296`） | follower 帧改成"窗口变更"：`snapshot`（含 header/projections/cursor/records）→ `replace`；`event` → `append`；`assistant-stream` → 可丢弃或独立通道 |
| `childAddresses` map（`bridge.mjs:47,442`） | 提升为对象层的 `addresses map[string]Address` + `subagentAddress(id)` |
| `SessionsCatalog`（`sessions_catalog.go:7-41`） | **直接实现它**（形状已经对了：`Retain/Open/Create/Fork/Search`、`SessionLease.Ready() <-chan struct{}`、`SessionEventSource.Subscribe(func(map[string]any))`）——它显然是为这个目的写的，只差实现 |

### 4.7 分阶段实现顺序（每阶段可独立验收）

| 阶段 | 内容 | 验收（可执行） |
|---|---|---|
| **P0** | `internal/dsh` 增类型化 `Fork(ctx, ForkRequest)`、`Search(ctx, query)`、`Rename`；错误保留 `code/details` | 单测：`session/fork-unavailable`、`session/not-found`、`session/workspace-attach-failed`（details 取 childId）、`gateway/cancelled` 都能被分类；`atSeq=0` 不下发 |
| **P1** | `Sessions` 的 retain/using/release + `RetainInfo` 计数 + `retainInfo(id)` 稳定源 + list 行 `retainedBy`；**不接事件** | 单测：计数只留正数 key；release 幂等；release 后 ready 必 reject；两个 source 各自计数；`ReferenceCount==0` 时实例被 drop 且**新一代**再 retain 得到**不同** `*Binding` |
| **P2** | `EventSource`（entries/hasMore/revision/change）+ follower 归属 + `Session.getSnapshot/subscribe` + `openState` | 单测：append 只带增量；replace 清空；prepend 后 `hasMore` 正确；`revision` 单调；两代 follower 不会并存（retire 时 cancel 生效） |
| **P3** | facets/connection 降级（disconnect/bufferOlder）+ `Projections`（key→(value,seq)，seq 更高者胜） | 单测：最后一个 `conversation` facet 释放 → `bufferOlder` 被调用一次；connection 归零 → `disconnect`；重新 retain 后 `open()` 重新连上且窗口从 Host 重建 |
| **P4** | goja 面：`retain/using/binding/scope/sessionOf/scopeOf/fork/search/subagentAddress/searchResultLimit`；`ready` Promise 由 Dispatcher 结算；订阅回调帧内派发 | 插件夹具：`using(..., r => r.binding.session.rename('x'))` 成功；release 后 `binding` 抛错；`fork` 返回新 id 且 list 立即有行；`search` 返回 `{items,hasMore}` |
| **P5** | 把 `desktop` 的会话状态迁到对象层；`SessionsCatalog` 由 `Sessions` 实现；删除 `nativeSessionsFace` 的临时 map | 回归：现有 `official_subagent_nav`/`official_session_*` 测试全绿；标签页切换不再重建 transcript |

**顺序理由**：P0 单独就能用（分支/搜索 UI），P1 是引用计数的地基（没有它，P2 的 follower 归属无处挂），
P2 决定多会话能不能同时保留（`ui-subagent` 的 sidebar chat 就是并行 retain），P3 是内存/连接的正确性，P4 才对插件可见。
不要先做 P4：goja 面一旦暴露、内部语义再改就是破坏性变更（官方也把 `ISessions` 的扩展当成显式动作，
`contract/sessions.ts:1-6`）。

---

## 5. 证据索引

### 5.1 快照（`.research/upstream/dsh-full/packages`）

| 文件 | 关键行 | 内容 |
|---|---|---|
| `api/session-controller/src/client/sessions/service.ts` | 105-113 | `SessionBinding` 四字段 |
| 同上 | 139-161 | fork 标题自增（半/全角括号） |
| 同上 | 167-173 | `releaseConnectionWork`（disconnect / bufferOlder） |
| 同上 | 191-202 | `waitForOpen`（只释放自己的引用） |
| 同上 | 204-252 | `ClientSessionReference`：ready / binding getter / attachOpening / release / dispose |
| 同上 | 286-302 | 根销毁：closed → unbind → drop → drain |
| 同上 | 306-320 | `retain` 五步（含 connection 默认 true） |
| 同上 | 322-334 | `using` |
| 同上 | 336-354 | `retainInfo` 稳定源 |
| 同上 | 482-508 | `fork`（increaseTitle / onCreated / rename 失败） |
| 同上 | 515-517, 524-527, 537-539, 550-557, 564-566 | scope / retainAgentScope / scopeOf / sessionOf / binding |
| 同上 | 568-593 | `retainScope`（计数 + release 闭包） |
| 同上 | 599-611 | `publishRetention`（list 行 + observer） |
| 同上 | 613-622, 625-643 | `retireScope` / `materializeScope` |
| `.../client/sessions/facets.ts` | 12-15, 18-22, 31, 40-54, 63-77 | heldFacets / RetainedUse / EMPTY / shiftRetention / facet 计数 |
| `.../client/sessions/manager.ts` | 140-152 | `resolveTarget` |
| 同上 | 160-181 | `subagentAddress` 三级来源 |
| 同上 | 191-198, 204-218 | `drop` / `dispose` |
| 同上 | 243-270, 272-289 | `get`（懒建）/ `createSession` |
| 同上 | 395-459 | `refreshList` 与 `session/list` |
| 同上 | 468-481, 490-526, 538-557, 565-571 | search / create / fork / rename 的 RPC 封装 |
| 同上 | 855-857 | `workspaceAttachSessionId`（半成功兜底） |
| `.../client/contract/sessions.ts` | 21-50, 53-64, 67-186 | SessionTarget / SessionReference / RetainOptions / RetainInfo / ISessions |
| `.../client/contract/session.ts` | 57-65, 68-167, 174 | ProjectionsFace / ISession / SessionFace |
| `.../client/contract/events.ts` | 7-35, 97-117, 120-204 | 事件类型 / Change / Window / MutableSessionEventSource |
| `.../client/contract/snapshot.ts` | 60-66, 69-94 | OpenState / PromptError / SessionSnapshot |
| `.../client/scope.ts` | 44-58, 65-67, 74-76 | createScope / scopeOf / scopeIdentityOf |
| `.../client/index.ts` | 79-97, 106-115, 121-157 | source/facet 声明表 / inject / apply（control 流 + client adapter） |
| `.../client/transport.ts` | 118-137, 151-188, 199-203, 206-255 | control 流 / SessionEventStream / bufferOlder / follow |
| `.../client/sessions/session.ts` | 183, 224-232, 421-430, 610-621, 646-653, 690-706, 713-727, 733-746, 751-802 | eventSource / bindScope / open / subscribe / configureSubagent / bufferOlder / disconnect / dispose / doOpen + acceptEventChange |
| `.../client/sessions/notifier.ts` | 31-55 | markDirty / markFrameDirty / notifyNow |
| `.../client/sessions/lineage.ts` | 22-45, 54-96 | SessionListEntry / flattenLineage |
| `.../client/sessions/remotes.ts` | 39-44 | `SessionRemotes` |
| `api/session-controller/src/index.ts` | 108-160, 254-272, 279-282, 410-433, 505-530, 583-585 | Host 服务与 list/search/create/rename/fork/page/observeEvent/follow |
| `api/session-controller/src/list.ts` | 168-268 | search 全流程（20/240/去重/hasMore/授权） |
| `api/session-controller/src/commands.ts` | 202-221, 230-314 | rename / fork（含 6 个错误分支） |
| `api/session-controller/src/types.ts` | 146-159, 162-171, 200-201, 248-257, 301-313, 398-406, 425-437, 465-490, 551-589, 669-705 | SessionSummary / 搜索上限 / 错误 details / search+fork 类型 / 地址 / header / page+follow / 帧 / api-session 事件 |
| `api/session-controller/lib/typert.remote-client.d.ts` | 55, 67, 94, 106 | `session/fork`、`session/search` 生成签名 |
| `api/gateway/src/client/index.ts` | 445-475, 500-547, 822-871 | invoke / args 装配 / 失败折叠 |
| `api/gateway/src/index.ts` | 401-423 | Host 侧 `invoke` 直接 apply（业务错误抛出） |
| `typert/protocol/src/types.ts` | 103-132 | `RemoteErrorDetailsMap` / `RemoteResult` |
| `client/ui-workspace/src/client/navigation.ts` | 333-344, 524-565 | fork / replaceMain（mainView + conversation facet） |
| `client/ui-workspace/src/client/index.ts` | 122-128, 181-185, 221-228 | recentViews / search / using(rename) |
| `client/ui-conversation/src/client/conversation/assembly.ts` | 30-39, 339-381 | conversation facet / binding 身份 / retainedFacets 读法 |
| `client/ui-conversation/src/client/input/hub.ts` | 57-61, 261-277 | draft 源 / connection:false / retainedBy.draft |
| `client/ui-chat/src/client/apply.ts` | 111, 321-331 | binding 身份 / forkAt(atSeq) |
| `client/ui-subagent/src/client/sidebar-chat/index.tsx` | 113-129 | 按地址 retain + signal + finally release |
| `client/ui-session/src/client/index.ts` | 171-175, 447, 465, 627 | mainView 源 / retainedBy.mainView |
| `client/ui-commands/src/client/service.ts` | 41-46, 101-105 | commandCatalog 源 / using + binding |
| `client/ui-agent-preset/src/client/index.ts` | 91-100, 127 | binding 身份 + retainedBy.mainView |

### 5.2 安装版（`...\dsh-0.2.1-rc.5-41234040595\node_modules\@deepseek-ai\dsh-api-session-controller`）

| 文件 | 行 | 内容 |
|---|---|---|
| `lib/client.js` | 357 | `SESSION_SEARCH_RESULT_LIMIT = 20` |
| 同上 | 3007-3012 | `resolveTarget`（安装版） |
| 同上 | 3370-3390 | `manager.fork`（含 `{ok:false,error}` 分支） |
| 同上 | 3752-3787 | `ClientSessionReference`（与快照同构） |
| 同上 | 3842-3864 | `retain`（**无 facets/connection**）/ `using` |
| 同上 | 3991-4000 | `ClientSessions.fork` |
| 同上 | 4023 | `retainAgentScope` → `retainScope(id,"gateway")` |
| 同上 | 4059-4087 | `retainScope`（2 参）/ release（无降级） |
| `lib/index.js` | 755, 827, 849 | `create` / `rename` / `fork`（Host 命令层） |
| 同上 | 3046-3054 | `inspect(sessionId, signal)`（**快照已无此方法**，bridge 依赖它） |
| 同上 | 3075-3080, 3090, 3196, 3206 | `search` / `create` / `rename` / `fork`（Remote 层） |
| `lib/typert.host.js` | 509-510, 1271-1272 | `atSeq` / `allowMigration` 的 schema 描述 |
| 同上 | 1588-1610 | `session/fork` descriptor：`service:'sessionController'`，单参数 `request` |
| 同上 | 1847-1860 | `session/search` descriptor：单参数 `request` |
| `lib/typert.remote-client.d.ts` | 24, 36 | `fork` / `search` 的生成签名 |

### 5.3 我方（`E:\mygo-desktop-dsh`）

| 文件 | 行 | 内容 |
|---|---|---|
| `native_sessions_provider.go` | 9-66 | 现有 `ctx.sessions` 面（list/retainInfo/create，其余返回 nil） |
| 同上 | 45-52 | `retainInfo` 返回 `{count, retainedBy}`（字段名与官方不符） |
| 同上 | 71-93 | `sessions.create` → `client.CreateWithPreset` |
| `native_plugins_integration.go` | 229-234 | `Services["sessions"] = a.nativeSessionsFace()` |
| `internal/nativeplugin/sessions_catalog.go` | 7-41 | **已声明未实现**的 `SessionsCatalog`/`SessionLease`/`SessionEventSource` |
| `internal/nativeplugin/services.go` | 34-61 | 官方服务名全集 + 本运行时装的服务 |
| `internal/nativeplugin/engine.go` | 217-234 | Promise 拒绝跟踪 |
| 同上 | 624-637, 740-797 | `ctx.hostCall` 返回 Promise / goroutine + 帧内 Pump |
| `internal/dsh/dsh.go` | 370-401, 411-420 | 请求/响应命令与错误信封 |
| 同上 | 1432-1444, 1446-1499 | `Call` 与单次请求（取消只停止等待） |
| `internal/dsh/bridge.mjs` | 199-219 | `inspectSession`（`sessionController.inspect`，要求 cwd 一致） |
| 同上 | 267-296 | `startFollower`：follow → 摊平成公共事件 |
| 同上 | 399-445 | list / create / open / open-subagent |
| 同上 | 480-508 | send / page |
| 同上 | 874-882 | 请求循环 + 错误 → `{ok:false,error:{code,message,details}}` |
| `internal/dsh/administration.mjs` | 42-52 | `session/fork`、`session/search` 路由与参数名 |
| 同上 | 138-149 | `methodsArgs`（位置参数 → 命名参数） |
| 同上 | 597-605 | `invoke` → `typertGateway.invoke` |
| 同上 | 897-929 | fork/search 的守卫、invoke、错误码透出 |
| `official_subagent_nav.go` | 307-330 | `forkSession` / `forkSessionAt`（30s 超时） |
| 同上 | 342-380 | `requestSessionFork`（`allowMigration:false`，`atSeq>0` 才带）+ 列表校验 |
| 同上 | 382-420 | `completeSessionFork`（错误分类与提示） |
| 同上 | 44-90, 96-140 | 子会话目录（parents map + `subagents/listChildren`） |
| `session_meta.go` | 13-31, 679-742, 757-782 | `sessionMeta` / `apply`（snapshot/projection） / `seed`+`replace`（seq 更高者胜） |
| `transcript.go` | 11-67 | `transcript` 行存储（装配缓存） |
| `desktop.go` | 57-59 | `transcript` / `sessionMeta` / `sessionMetas` |
| `runtime.go` | 92-124 | 事件批量 128 → `window.Update` → `applyEvent` |
| `ops/plugin-api.md` | — | 既有审计口径（本文件沿用"文件:行号 + 未确认"写法） |

---

## 6. 未确认与已知风险

1. **`inspect` 的归属**：安装版把 `inspect` 放在 `SessionController` 上（`lib/index.js:3046-3054`），快照源码里**没有**
   （全包 grep 只有注释）。bridge 依赖它做 `open/history/page`。结论：本机能用，但**升级运行时可能断**；对象层应把
   "读会话历史"收敛到 `session/page` + `session/follow`（两者在快照里都还在），不依赖 `inspect`。
2. **facets 在安装版不存在**：如果 Go 侧把 `retainedFacets` 当成"JS 会告诉我们"，在 0.2.1-rc.5 上永远是 nil。
   本文的设计把 RetainInfo 完全放在 Go 侧计算，正是为了绕开这个版本差。
3. **`session/fork` 的 `atSeq` 语义边界**：Host 只校验"这个 seq 存在且能切"（`commands.ts:254-263`），
   不保证它是一行的开始；我们 `messageBoundarySeq` 会剥掉 `:blockIndex`（`official_subagent_nav.go:332-340`），
   对多块 assistant 行是必要的，但对 `tool` 行是否合法未验证。
4. **`session/search` 的 snippet 单位**：上限按 code point（`list.ts:245`），不是字节也不是 UTF-16 单元；
   Go 侧若要截断必须按 rune。
5. **`hasMore` 的含义**：它是"授权过滤前"的判定（`src/index.ts:260-267`），所以非 owner 可能拿到 `hasMore:true`
   但 items 不满 20。UI 不要用它推"还有多少条"。
6. **未读证据**：`packages/sdk` 与 `typert` 生成器如何把 `@Remote` 变成 descriptor 的细节没有逐行核对
   （只核对了产物 `typert.host.js` 与 `typert.remote-client.d.ts`）。`session-query` 的 SQLite FTS 实现未读
   （只按 `list.ts` 的调用面描述其契约）。
