# CodexUsage

在 Mac 和 Windows 上查看本机 Codex 的 Token 用量、项目分布和 API 估算费用。所有统计都在本机完成。

[下载桌面应用](https://github.com/MistyCloud233/CodexUsage/releases/latest)

首次打开时，应用会读取本机的 Codex 会话和归档日志，包括压缩日志。点击右上角的刷新图标即可更新用量。点击顶部日期可以切换时间范围，点击图中的柱子可以查看对应时段的项目和模型。

费用按内置的 OpenAI API 单价估算，实际订阅费用以账单为准。缺少单价或用量明细的 Token 仍计入用量，未计入费用。

本项目基于 [CodexScope](https://github.com/JUk1-GH/CodexScope) 的用量统计逻辑开发，使用 [Wails](https://github.com/wailsapp/wails) 和 [Cally](https://github.com/WickyNilliams/cally)。详见 [MIT 许可](LICENSE) 和 [第三方许可](web/NOTICE.txt)。
