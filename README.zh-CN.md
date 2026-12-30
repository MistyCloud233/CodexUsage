# CodexUsage — 本地查看 OpenAI Codex 的 Token 用量

[English](README.md)　简体中文

在 Mac 或 Windows 上打开 CodexUsage，就能查看 Codex CLI 和桌面应用用了多少 Token、哪些项目用得最多，以及按 API 标准单价估算的费用。无需命令行、登录或 API Key。

**[下载 Mac 版](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-macOS-universal.dmg)**　 **[下载 Windows x64 版](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-Windows-x64.exe)**　 **[下载 Windows ARM64 版](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-Windows-arm64.exe)**

**随时看今日用量。** 关掉看板窗口，Mac 菜单栏和 Windows 托盘仍会更新。<br>
**自动核对单价。** 每天检查 OpenAI 官方价格，按本机保存的历史单价分段估算费用。<br>
**用量在本机统计。** 断网也能看，日志、对话和项目名都留在你的电脑上。

<picture>
  <source media="(prefers-reduced-motion: reduce)" srcset="assets/preview-zh.png">
  <img src="assets/demo-zh.gif" alt="CodexUsage 实时更新用量和费用，点选日期查看各项目和模型的用量，再从 Mac 菜单栏查看今天的总量">
</picture>

*演示使用模拟数据，末尾放大了 Mac 菜单栏。*

## 安装

| 系统 | 安装包 | 打开方式 |
| --- | --- | --- |
| macOS 14 及以上，Apple 芯片和 Intel 通用 | [下载 DMG](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-macOS-universal.dmg) 或 [下载 ZIP](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-macOS-universal.zip) | 打开 DMG，把 CodexUsage 拖入「应用程序」，推出安装盘后打开应用。使用 ZIP 时先解压，再把应用移入「应用程序」。 |
| Windows 10 / 11，Intel 或 AMD 处理器 | [下载 x64 版](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-Windows-x64.exe) | 双击 EXE 运行 |
| Windows 11，ARM 处理器 | [下载 ARM64 版](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-Windows-arm64.exe) | 双击 EXE 运行。此版本尚未在 ARM 设备上实测。 |

[查看发布说明和 SHA-256 校验值](https://github.com/MistyCloud233/CodexUsage/releases/latest)

Mac 版采用本地签名，尚未获得 Apple 开发者 ID 签名和公证。Windows 版尚无发布者签名。首次运行可能会出现系统安全提示。请确认下载来源，遇到验证问题时参阅 [Apple 的说明](https://support.apple.com/zh-cn/guide/mac-help/mh40616/mac)。Windows 版使用 [Microsoft Edge WebView2 运行时](https://developer.microsoft.com/microsoft-edge/webview2/)，缺少该组件时系统会提示安装。

首次打开时，应用会读取当前用户的 Codex 日志。日志较多时，首次统计需要一些时间。

## 查看用量

看板可见时约每两秒检查一次本机日志。Codex 写入新用量后，Token 总量和估算费用会逐位滚动。系统开启「减少动态效果」时，数字会直接更新。

应用默认使用英文。点右上角的「中文」切换到中文，点「EN」切回英文。下次打开会沿用你的选择。

看板默认显示完整的 Token 数。鼠标移到总量上或用 Tab 键聚焦时，中文按万、亿、万亿显示，英文用 k、M、B 表示千、百万、十亿。移开鼠标或焦点后恢复完整数字。

两个标题旁的箭头分别表示 Token 用量和估算费用相对上期的变化。悬停在百分比上可展开文字说明。缺少可比时段或上期为零时，不显示对应百分比。

Mac 菜单栏的方形图标在柱状图正上方显示今日用量。Windows 将简写放在托盘图标的悬停提示里。点击图标可查看从本机今天零点起的完整 Token 数。日期筛选只影响主看板。关闭窗口后应用仍在后台更新，点击「打开看板」可返回，选择「退出 CodexUsage」可完全退出。

点击顶部日期，选择今天、昨天、近 1 小时、近 24 小时、近 7 天、近 30 天、本周、本月或全部记录。也可以在日历上点选起止日期，填入时间后点击「应用」。左右箭头切换相邻时段，日期按本机时区计算。

点击图中的柱子，下方会列出对应时段的项目。可以切换到「模型用量」，也可以取消时段筛选，回到整个区间。右上角的刷新图标会更新日志，保留当前时间范围和分组。

点击「API 估算费用」旁的圈问号可查看计价明细，包括所选时段的模型单价、上次核对时间和未计价的 Token 数。估算费用仅包含有明细且能查到单价的用量。实际支出以账单为准。

<details>
<summary>计价明细</summary>

启动时先使用本机保存的价格或[内置价格表](web/pricing.json)，再从 [OpenAI 官方价格文档](https://developers.openai.com/api/docs/pricing.md)读取文本模型和 Codex 的 Standard 单价。按本机日期每天成功核对一次。应用保持打开时也会检查是否跨日。下载失败或表格无法识别时继续使用原价，约 15 分钟后重试。新模型出现在支持的标准价表后，应用会重新估算本机已有用量。

调价有明确的生效日期时按该日期计算，否则从本机首次读到新价时算起。更早的记录保留原价，早于首份价格记录的用量按该模型最早可查的价格估算。历史记录只覆盖本机保存的价格版本。官方更改表格结构或计费方式时，可能需要更新应用。

未缓存输入、缓存读取、输出分别计价。缓存读取已包含在输入量里，推理输出已包含在输出量里。达到长上下文条件时整次请求使用对应单价。估算不包含工具调用、专门的缓存写入费或非标准服务档位的差价。

</details>

## 数据范围与隐私

CodexUsage 在本机读取会话目录中的 JSONL 和 Zstandard 压缩日志。默认位置是 macOS 的 `~/.codex` 和 Windows 的 `%USERPROFILE%\.codex`。如果启动应用的环境设置了 `CODEX_HOME`，则使用该目录。应用会扫描 `sessions` 和 `archived_sessions`。

统计仅覆盖这台电脑上有日志的会话。其他设备的用量、已删除的记录或未写入日志的调用无法计入。项目根据日志中的工作目录归类。未找到数据时，请先在本机完成一次 Codex 任务，再点击刷新。

核对价格时仅下载同一份公开文档，不会将模型名称、项目、日志或用量发送给 OpenAI。历史价格保存在 macOS 的 `~/Library/Application Support/CodexUsage/prices-v1.json` 或 Windows 的 `%APPDATA%\CodexUsage\prices-v1.json`。删除该文件会丢失本机记录的历次调价。

应用不需要启动本地网站，不会上传会话或用量数据。为了加快后续读取，应用会缓存 Token 数、时间、模型、项目名和用于去重的标识摘要，不保存对话正文。缓存包含项目名，请勿公开分享。退出后可以删除以下目录，下一次打开时将重新生成缓存。

| 系统 | 缓存目录 |
| --- | --- |
| macOS | `~/Library/Caches/CodexUsage` |
| Windows | `%LOCALAPPDATA%\CodexUsage` |

## 从源码构建

安装 [go.mod](go.mod) 指定的 Go 工具链。Mac 通用版需要 macOS、Xcode 命令行工具和系统 SDK。Windows 版可在 Mac 上交叉编译，也可在 Windows 的 Git Bash 中构建。打包脚本使用 Bash，输出位于 dist 目录。

```sh
go mod verify
go test ./...
bash scripts/package.sh macos
bash scripts/package.sh windows
```

[桌面测试](.github/workflows/test.yml)使用临时目录和模拟日志，覆盖首次启动、刷新、日期选择、项目与模型切换、新模型计价、计价明细和中英文单位。测试构建使用独立编译标记，正式应用不包含模拟日志。

## 致谢与许可

CodexUsage 由独立开发者维护。用量计算沿用 [CodexScope v0.1.9](https://github.com/JUk1-GH/CodexScope/tree/v0.1.9) 的累计差值和快照去重逻辑，桌面窗口基于 [Wails](https://github.com/wailsapp/wails)，日历使用 [Cally](https://github.com/WickyNilliams/cally)，Windows 托盘使用 [fyne.io/systray](https://github.com/fyne-io/systray)。

[MIT 许可](LICENSE) 和 [第三方许可](web/NOTICE.txt)
