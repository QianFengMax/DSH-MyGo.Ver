---
status: active
记录日期: 2026-11-29
---

# dsh-TUI 运营体系学习记录

**范围：**依据公开 README、插件文档、准入说明与 release；这是外部案例研究，不是本项目的架构或运营决策。dsh-TUI 是独立参考对象，不是本项目的上游或依赖。

## 观察

- **分发与更新：**以 npm 包及安装器触达用户；release 同时说明 DSH 兼容线、升级方式、用户可见变化和修复。检索时可见版本为 v0.20.2。
- **开发者入口：**用社区组织、插件模板、参考插件和开发指南形成入口；扩展接口按稳定候选与实验性分级，让作者知道依赖风险。
- **插件治理：**要求插件声明契约与权限，在安装/启用环节披露信任边界，并按安装、启用、停用、卸载处理授权。其文档明确：插件同进程运行，授权不是沙箱。
- **策展不等于市场：**随包的首方清单按包名和精确版本匹配；公开说明称它不是远程订阅或在线市场。公开追踪资料也指出尚无运行时远程搜索/索引与在线 provenance 校验。

## 对本项目的参考

可研究并自行取舍：把入门文档、模板、参考插件、接口成熟度、兼容范围、权限说明和发布记录连成闭环。社区群只适合实时交流；问题与结论仍应回到可搜索的项目记录。以上是待评估方向，不代表已决定采用。

## 来源

- [dsh-TUI README](https://github.com/ccch1mneyyy/dsh-TUI)
- [插件开发指南](https://github.com/ccch1mneyyy/dsh-TUI/blob/main/docs/plugins.md) · [准入与开发指南](https://github.com/ccch1mneyyy/dsh-TUI/blob/main/tui-profile/docs/plugin-admission-and-development.md)
- [首方包清单说明](https://github.com/ccch1mneyyy/dsh-TUI/blob/main/tui-profile/feed/README.md) · [插件市场范围跟踪](https://github.com/ccch1mneyyy/dsh-TUI/issues/1247)
- [v0.20.2 release](https://github.com/ccch1mneyyy/dsh-TUI/releases/tag/v0.20.2)
