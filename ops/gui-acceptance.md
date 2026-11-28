# MyGo 桌面端 GUI 验收清单

状态：本次完整 Go 回归通过，根包 146.544 秒；sessions 已执行独立包、root + Goja、真实 SDK 组合及搜索取消验证。下列“人工”项仍需要在真实 Windows 桌面上按步骤勾选。

## 0. 构建与启动

- [ ] `powershell -ExecutionPolicy Bypass -File ops\build-windows.ps1` 产出可运行 exe。
- [ ] 双击启动，窗口 1280×820，标题栏 40px，无白屏。
- [ ] `F12` 打开 DevTools；再次 F12 关闭。

## 1. 八语言

依次在 设置 → 通用 → 语言 切到 zh-CN / en / ja / es / fr / de / ru / pt：

- [ ] 设置页标题、按钮、说明随语言变化。
- [ ] 侧栏“新会话 / 搜索 / 设置 / 账号菜单”变化。
- [ ] 会话头部“更多操作”菜单变化。
- [ ] 轨迹视图工具栏与检查器标签变化。
- [ ] 重启后语言保持。
- [ ] 未翻译的自有文案回退英文，不出现中文残留。

## 2. 排队消息 Dock

- [ ] 运行中发送第二条消息，出现排队 Dock 与计数。
- [ ] 展开后可编辑、删除、立即发送（steer）。
- [ ] 队列清空后 Dock 消失。
- [ ] 停止本轮后，队列消息按顺序发送。

## 3. 轨迹视图

设置 → 开发者工具 → 轨迹：

- [ ] Turn/Step 分组、事件表、token/耗时显示。
- [ ] 时间线左键拖拽聚焦、点击选记录、双击/Esc 重置。
- [ ] 滚轮缩放，+/− 与百分比、重置缩放可用。
- [ ] 右键拖动平移；等宽/耗时模式切换。
- [ ] 检查器显示 原始 / Schema / 差异；Schema 来自真实 Host 工具定义。
- [ ] “加载更早”通过 follow cursor 分页，重复加载不重复行。

## 4. 导出

会话头部 → 更多操作 → 下载 Session 日志：

- [ ] 先发 HEAD 取文件名，再流式下载；大文件内存不飙升。
- [ ] 弹出系统保存对话框；取消后暂存文件被清理。
- [ ] 保存后的 ZIP 可解压，包含 session 日志与附件。
- [ ] 复制会话为 Markdown 写入剪贴板。

## 5. open-in-app

工作区 → 在应用中打开：

- [ ] 子菜单列出已安装应用。
- [ ] 应用图标异步出现；失败回退字形。
- [ ] 启动 VS Code / Explorer 成功。
- [ ] 启动即失败（退出码非 0）时提示失败，不假装成功。

## 6. 插件域

安装测试插件后：

- [ ] main：插件选中项替换会话主区，卸载后回退。
- [ ] rightbar：出现“插件”tab，渲染插件面板。
- [ ] deliverables：交付文件卡片右侧出现插件动作。
- [ ] workspace.toast：右上角出现插件 toast。
- [ ] shortcuts：插件命令出现在快捷键设置并可触发。
- [ ] configForms：已服务 namespace 读取值；写入进入设置草稿并保存。
- [ ] sessions：retain 立即返回，await ready 后初始历史与投影已可读；prompt/cancel/rename/updateQueue/command/readAttachment 走真实 Host；释放首个共享引用后其余引用仍收到更新。
- [ ] sessions.using：等待 ready 后调用回调，回调完成或失败都释放；最后 connection 引用释放断连，最后 conversation facet 释放缓冲旧页，再保留后可恢复；loadOlder/deferConsumption/consumeOlder/loadThrough 不丢并发新事件。
- [ ] sessions.fork：按 atSeq 分叉并拿到子会话 ID；sessions.search 返回 RemoteResult 的 items/hasMore；取消一个搜索后其他搜索与后续 Host 请求仍能完成。

## 7. App 更新

用本地 HTTP 服务提供 manifest（`DSH_MYGO_APP_UPDATE_URL`）：

- [ ] 有新版本时弹更新框，显示版本与说明。
- [ ] 下载进度更新，SHA-256 不匹配时报错并清理暂存。
- [ ] 安装后重启进入新版本。
- [ ] `mandatory.minVersion` 高于当前版本时没有“稍后”，只能下载/重启。
- [ ] 无更新源时“检查更新”仍走运行时更新。

## 8. 埋点

- [ ] 设置中开启产品分析后，启动/发送/切换模型/分支产生事件。
- [ ] 关闭后不再发送。
- [ ] OTLP 端点不可达时不影响使用。

## 9. 回归

- [ ] 缩窄到 <1024：侧栏折叠为 56px rail，账号入口可达。
- [ ] 宽屏折叠：零宽列，rail 不出现；标题栏按钮可展开。
- [ ] 队列、轨迹、设置、导出打开时 Esc/点击外部行为正确。
- [ ] 关闭窗口时运行中的任务按既有确认流程处理。
