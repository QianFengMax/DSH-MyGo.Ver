---
verified-at: d05a532dda0844214fc540d884838f443e6227f972d0df54feb8633d2310b327
管辖: MyGo 原生桌面的范围、本批源码冻结与验收入口
不管: MyGo 底层架构、计费界面、未来 SDK 新增接口
---

# MyGo 原生桌面

主窗口使用 MyGo 和 Go UI；DSH 运行时拥有会话与执行状态，桌面端拥有项目顺序、会话选择和草稿。

R9 的回归、同源构建与打包验收已收尾。本批唯一结论见机器生成的[验收汇总](../.cache/final-package-prep/runs/r9-final-20261128/verification.json)；命令、输入指纹、产物 SHA-256、跳过项和失败后的修正记录均从原件汇总。可用[回归汇总](../.cache/final-package-prep/runs/r9-final-20261128/proof/regression-summary.json)与[源码指纹及验收记录归档](../.cache/final-package-prep/runs/r9-final-20261128/final-source-proof.zip)复核。旧批次记录继续只对应其各自输入。

本批产物为 `dev` 验证版。Windows 生产程序与自动化程序独立构建；[实窗截图](../.cache/final-package-prep/runs/r9-final-20261128/evidence/native-desktop/)对应自动化变体，真实更新助手验收使用本批生产程序。

保留的能力与验证边界：

- 同步 Context 仍以原生会话代际投影、可序列化 Wire 与拥有者泵送为边界；繁忙提供方的释放回调延后执行，不作完整同步释放语义承诺。
- 安装的官方 SDK `0.2.1-rc.5` 缺少新版通知 API，按实际能力提示升级；配置和 profile 夹具不作为新版 SDK 完整启动证明。
- Windows 后续[修正版验收](<E:/DSH-MyGo-Windows-20261128/verification.json>)已覆盖 E 盘中文目录安装、原路径重装、正常卸载及全部 25,983 个载荷文件；旧构建文件继承 Low 完整性标签，发布流程现已拦截。自动启动初始线程须单次恢复，尚无普通双击无辅助启动证明；仍为未签名验证版。
- macOS arm64 为完整未签名包，真机运行、签名与公证未验证；macOS amd64 和 Linux amd64/arm64 只有交叉编译证据。
