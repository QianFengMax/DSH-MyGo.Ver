# internal/attachmentdrop 接线说明

本包是官方 `ui-file-upload` / `ui-file-drag` / `ui-attachment` 三个 client 包的 Go 原生实现（官方实际目录为
`packages/client/file-upload`、`packages/client/ui-file-drag`、`packages/client/ui-attachment`），只依赖标准库，
**不 import 根包、不 import mygo**。接线只需要 Shell（composer 所在文件）实现两个东西：`Host` 接口，以及
`Options.Submit` 上传执行器。

写完本文件时，包内已通过 `go test ./internal/attachmentdrop`；接线由 composer owner 在根包里做，本包不改
根目录 `*.go`、不改其它包、不写 `dist\`。

---

## 1. 包的职责与入口

| 类型 | 作用 | 对应官方 |
| --- | --- | --- |
| `Tracker` | 拖拽状态机：enter/over/leave 计数、视口边缘 reset、token 拖拽只在 composer 内生效、drop 顺序 | `ui-attachment/src/client/drop-events.ts` 全文 |
| `Validator` | 批量预检（整批拒绝）+ 单文件校验（图片白名单/大小/尺寸、通用文件可选上限/白名单） | `ui-conversation/src/client/skeleton/InputBar.tsx:247-275`、`attachment-local/src/store.ts:61-103` |
| `Queue` | 待上传队列：FIFO、并发 2、进度、失败/拒绝、重试、删除取消、按 `File.Key()` 去重 | `ui-conversation/src/client/service.ts:382-460`、`file-upload/src/client/runtime.ts` |
| `PasteRouter` | 文档级粘贴路由：按 item 顺序提取文件、焦点 composer 优先、否则主 composer | `ui-conversation/src/client/input/file-intake.ts` 全文 |
| `Intake` | 上述四者 + `Host` 的粘合：drop → 预检 → 单文件校验 → `Host.SubmitBatch` → 入队；产出 overlay / toast | `ui-attachment/src/client/ComposerAttachments.tsx:34-169` |
| `Catalog` | 官方中文/英文文案（含插值），另有 2 条本地 key（通用文件上限/类型） | `ui-conversation/src/client/locales.ts:34-70` |
| `Metrics` | 官方 CSS 数值（overlay / file card / 缩略图 / rail / 消息图片 gallery） | `DropOverlay.module.css`、`FileCard.module.css`、`AttachmentRail.module.css`、`client/ComposerAttachments.module.css`、`MessageImage.module.css` |
| `SingleImageFit` | 单图展示框：长边 240、比例夹到 [0.25,4]、不放大、裁切锚点 | `MessageImage.tsx:36-48` |
| `FileFromPath` | 桌面路径 → `File`（名字、大小、mtime、MIME 按扩展名） | 桌面壳自备（浏览器用 `File`） |

最小用法：

```go
intake, err := attachmentdrop.NewIntake(host, attachmentdrop.Options{
    Submit: func(ctx context.Context, file attachmentdrop.File, progress func(int64, int64)) (attachmentdrop.Receipt, error) {
        return uploadFile(ctx, sessionID, file, progress) // 见 §4
    },
    Facts: attachmentdrop.Facts{
        Images:       func() (int, int64) { return drafts.ImageCount(), drafts.ImageBytes() },
        Continuable:  func() bool { return sessionIsContinuableChild() },
    },
})
```

---

## 2. 框架（mygo）拖拽 API 清单

现状以本仓库 vendored 的 `third_party/mygo` 为准。

| # | 需要的 API | 现状 | 位置 | 适配 |
| --- | --- | --- | --- | --- |
| R1 | 悬停判定（画 DropOverlay） | **已有** | `ui.Element.FileDragOver() bool`：`third_party/mygo/ui/drop.go:21`，包装 `ui/api_gen.go:5250` | 每帧读，喂 `Tracker.Observe(bool)`；返回 true 即 `Overlay().Active` |
| R2 | 一次 drop 的有序文件批 | **已有（只有路径）** | `ui.Element.DroppedFiles() []string`：`ui/drop.go:11`、`api_gen.go:5132`；窗口兜底 `Window.OnFileDrop(func(*FileDropEvent))`：`window.go:2141`，事件 `FileDropEvent{Paths,X,Y}`：`events.go:58`，派发在 `content.go:299` | `DroppedFiles` 每帧读一次（返回后应视为已消费），每个路径走 `FileFromPath`，`Dir=true` 的自然进 `Batch.Directories`；顺序即 `[]string` 顺序 |
| R3 | 拖入/移出计数（enter/leave/over count） | **缺** | 原生 `ui` 只有布尔 `FileDragOver`；`platform.FileDragLeave` 只在 webview 内容面产生（`third_party/mygo/internal/web/surface.go:313`），没有暴露给 Go 的 `ui.Element` | 现在用 R1 的布尔驱动 `Tracker.Observe` 即可（框架布尔本身反映真实悬停，不会残留 overlay）。若要精确复刻官方"嵌套计数 + 拖到视口外 reset"（`drop-events.ts:50-70`），需要框架新增下列之一：`ui.Element.FileDragEvents() []FileDragEvent`（每帧，含 Kind/X/Y/Paths），或 `Window.OnFileDrag(func(*FileDragEvent))`。`Tracker.Handle` 已按官方实现好，只等事件 |
| R4 | `preventDefault` / `dropEffect` | 原生不需要 | mygo 在 `content.go:293-299` 自己协商 `copy`/`none`，元素只要接受就不会用文件打开页面；webview 内容面在 `internal/web/surface.go:305-311` 已做 | `DragResult.PreventDefault` / `DropEffect` 留给未来走 web 内容或 e2e 测试用，原生忽略 |
| R5 | 目录识别 | **原生更强** | 原生给路径，`FileFromPath` 用 `os.Stat(path).IsDir()` 判定；官方靠 `webkitGetAsEntry().isDirectory`（`drop-events.ts:10-21`） | 无需框架改动 |
| R6 | 应用内拖拽（token） | **缺（当前也不需要）** | mygo 的 `StartDrag` 是向外导出文件（`bridge.go:351-353`）；官方 token 类型 `application/x-dsh-file`（`util/file-drag/src/index.ts:6`）只服务浏览器 `DataTransfer` | composer 若要接受应用内拖拽（例如从消息图片拖回输入框），框架需把被拖对象交回应用并调用 `Tracker.SetApplicationFileReader`；原生没有 DataTransfer，token 可省略 |
| R7 | 粘贴文件 | **已接线（文件列表）** | `Clipboard.ReadFiles() ([]string, error)`：`clipboard.go:227`；`official_input.go:161` 的 `pasteComposerFiles` 已进 composer，`official_input_test.go:1316` 覆盖 | 文件列表 → `FileFromPath` → 进入附件栏。**仍缺：剪贴板位图（截图）没有读取 API**（`third_party/mygo/clipboard.go:225-228` 只有 `ReadFiles`）；要支持“粘贴截图”需框架新增 `Clipboard.ReadImage()` 或粘贴事件直接给出位图，否则只能粘贴文件 |
| R8 | 粘贴路由输入 | **需 Shell 组合** | 官方取 `event.composedPath()` 首个元素是否命中 `input, textarea, select, [contenteditable]:not([contenteditable="false"])`（`file-intake.ts:14,66-70`） | Shell 提供三件事：焦点 composer（focusin → `PasteRouter.SetFocus(id)`）、是否已被编辑器消费（`PasteEvent.Prevented`）、来源是否可编辑（`PasteEvent.OriginEditable`）。mygo 的 richtext 编辑器会自己处理粘贴（`ui/richtext/clipboard.go`），所以路由只在编辑器之外触发（窗口级 paste 回调 / 非编辑区 Ctrl+V） |
| R9 | 拖到窗口任意处的兜底 | **已有** | `Window.OnFileDrop` 只收到元素/内容没接管的文件（`content.go:284-300`） | 官方是 document 级监听，任何位置拖入都进 composer；原生可让 composer 元素常驻 `DroppedFiles()`（R2）实现同样效果，窗口级 `OnFileDrop` 作为兜底 |

**结论：现在不发任何框架改动也能接线**（R1 + R2 + R7 + R8 足够：overlay 用 `Observe`，drop 用 `DroppedFiles`，粘贴用 `ReadFiles`）。
需要框架补的完整清单只有三项，按优先级：

1. R3：`ui.Element` 的 enter/leave/over 事件（或每帧事件切片），用于精确复刻官方计数语义与拖出窗口 reset；
2. R7：`Clipboard.ReadImage()`（截图粘贴）；
3. R6：应用内拖拽 token 回传（仅当要做应用内图片拖拽）。

---

## 3. Shell 必须实现的接口

```go
// Host 是唯一依赖接口（internal/attachmentdrop/intake.go）。
type Host interface {
    // 当前是否可接收（官方 ComposerAttachmentsProps.canAcceptDrop，
    // InputBar.tsx:277）。
    CanAcceptDrop() bool
    // 提交一批已校验文件；return error 表示 composer 拒绝（官方 addFiles 返回
    // t('attachment.dropBlocked')，apply.ts:529-532）。
    SubmitBatch(Batch) error
}
```

- `CanAcceptDrop` 按官方组合：`!uploadDenied && (subagent == nil || continuable) && !locked && !machineBusy && addFiles != nil`
  （`InputBar.tsx:277`）。`uploadDenied` 例如模型不支持图片。
- `SubmitBatch`：按 `Batch.Files` 顺序建草稿（图片/文件分类），`Batch.Directories` 转引用 chip（`apply.ts:504-524`）；
  目录只提交 chip、不进上传队列（`Intake` 已过滤）。**先提交成功再入队**（官方是先建草稿后加 chip，失败回滚；
  本包没有草稿注册表，因此顺序反过来，避免白传）。
- `Options.Facts.Images`：草稿里已有图片数与总字节（官方 `attachments.filter(kind==='image')`，`InputBar.tsx:259`）。
- `Options.Facts.Continuable`：subagent continuation composer，只收图片（`InputBar.tsx:251-255`）。

渲染侧每帧/每次状态变化读：

- `Intake.Overlay()` → DropOverlay：`Active`、`Disabled`、`Title`、`Desc`（`ComposerAttachments.tsx:56-61`、`labels.ts:40-50`）；
- `Intake.Notice()` / `DismissNotice()` → toast，`Notice.Sequence` 用于重启动画（`ui-file-drag/src/client/feedback.tsx:23-25`）；
  拖拽准备失败用 `Catalog().Text(KeyDragFailed, Params{})`（官方 `fileDrag.failed`，`ui-file-drag/src/client/locales.ts:2`）；
- `Intake.Queue().Uploads()` → FileCard：`Status`（uploading/ready/error）、`Loaded/Total`、`Receipt`、`Reason`；
  `Reason != ""` 时不可重试、显示 `Catalog().ErrorText(reason, limits)`（`ComposerAttachments.tsx:92-134`）；
  ready 文件的副标题用 `FileCardMeta(name, bytes)`（`FileCard.tsx:33-38`）；
- `Metrics()` + `Catalog()` 出样式与文案，字段含义见 `styles.go` 每个注释后的官方 CSS 行号。

粘贴接线：每个 composer 注册 `PasteTarget{ID, Primary, Focused, Addressable, Accepts, Add}`，
`Add` 直接调 `intake.Add(files, directories)`（与 drop 同一条校验/提交流程）。

---

## 4. `Options.Submit`：上传执行器需要 Host 提供什么

官方浏览器侧走两条通道（`file-upload/src/client/runtime.ts:192-212`），Host 侧是同一个 HTTP 路由
（`file-upload/src/protocol.ts:2`、`http-route.ts:23-72`）：

```
POST /api/session/uploadFileBinary?sessionId=<id>[&name=<name>][&mediaType=<image type>]
content-type: application/octet-stream
body: 原始字节（流式，不聚合）
```

响应 HTTP 200，JSON：

```json
{"ok":true,"value":{"receiptId":"…","file":{"attachmentId":"…","name":"…","bytes":123}}}
{"ok":true,"value":{"receiptId":"…","image":{"attachmentId":"…","mediaType":"image/png","bytes":1,"width":2,"height":3}}}
{"ok":false,"error":{"code":"session/attachment-invalid","message":"…","details":{"reason":"IMAGE_TOO_LARGE"}}}
```

Submitter 约定（`queue.go`）：

- 成功 → `Receipt{ReceiptID, AttachmentID, Name, Bytes[, MediaType, Width, Height]}`；
- **Host 拒绝**（`code` 为 `session/attachment-invalid` / `subagent/attachment-invalid`，`details.reason` 是官方 reason 码）
  → 返回 `&attachmentdrop.Refusal{Message, Reason}`，队列标记该条 `StatusError` + `Reason`，UI 显示本地化原因、不显示重试
  （官方 `service.ts:424-427`、`image-labels.ts:28-59`）；
- 其他失败（网络、HTTP 非 200、`gateway/internal`）→ 普通 `error`，队列保留重试入口（`Queue.Retry`）；
- 进度：用计数 `io.Reader`/`io.Copy` 报 `progress(loaded, total)`，`total` 未知时传 0（官方 `FileUploadProgress`，
  `file-upload/src/client/contract.ts:9-13`）；
- 取消：`ctx` 已绑定在请求上；用户删除草稿时 `Queue.Remove` 会 cancel，Submitter 直接返回 `ctx.Err()` 即可。

若本仓库的 Host 不是 dsh 的 HTTP 端点（参见 `internal/exportbridge/http.go` 的调用方式），按同样 JSON/receipt
语义实现一个 Submitter 即可，`Refusal` 映射保持不变。

---

## 5. 与根包现有内容的边界

- 根 `presentation.go` 的 `attachmentRecord` 只用于渲染**已收到消息**里的附件，不是草稿注册表；不要复用成 draft。
- 草稿顺序、去重、上传状态、删除、重试全部由 `Queue` 承担；Shell 不要再建第二套状态。
- `internal/attachmentdrop` 只新增本包内文件；根 `*.go`、其它包、`dist\` 都不动，接线由 composer owner 提交。

---

## 6. 验收

- 单元：`go test ./internal/attachmentdrop`（状态机抖动、0 字节/超大/非法类型、队列去重与顺序）。
- 手工：
  1. 拖 1 个 PDF → overlay 出现 → 松开 → FileCard「上传中…」→ ready 显示 `PDF 3B`；
  2. 拖 21 张图 → toast「一条消息最多添加 20 张图片」，composer 不新增；
  3. 拖一个文件夹（桌面）→ 引用 chip，不产生上传；
  4. 拖入后拖出窗口再拖回 → overlay 不残留（有 R3 时走 `Handle`，只有 R1 时走 `Observe`）；
  5. 编辑区外粘贴文件列表 → 进 composer；编辑器内粘贴仍由编辑器处理；
  6. 删除上传中的卡片 → 上传取消，不再回填进度。
