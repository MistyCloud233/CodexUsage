# CodexUsage — OpenAI Codex token usage tracker

English　[简体中文](README.zh-CN.md)

See how many tokens you used in Codex CLI and the Codex app, which projects used them, and what the same usage would cost at standard API rates. CodexUsage reads local logs on macOS and Windows. No terminal, sign-in, or API key required.

**[Download for macOS](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-macOS-universal.dmg)**　 **[Windows x64](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-Windows-x64.exe)**　 **[Windows ARM64](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-Windows-arm64.exe)**

**Check today’s total** in the Mac menu bar or Windows system tray, even with the dashboard closed.<br>
**Estimate API costs** with a daily check for OpenAI pricing changes and a local price history.<br>
**Keep your work private.** Usage analysis runs offline. Logs, prompts, and project names stay on your computer.

<picture>
  <source media="(prefers-reduced-motion: reduce)" srcset="assets/preview.png">
  <img src="assets/demo.gif" alt="CodexUsage live token counter and API cost estimate, filtering a day by project and model, then checking the macOS menu bar total">
</picture>

*Eight-second demo with sample data and an enlarged view of the Mac menu.*

## Install

| System | What to do |
| --- | --- |
| macOS 14 or later, Apple silicon or Intel | Open the DMG, drag CodexUsage into Applications, then eject the disk image. A [universal ZIP](https://github.com/MistyCloud233/CodexUsage/releases/latest/download/CodexUsage-macOS-universal.zip) is also available. |
| Windows 10 or 11, Intel or AMD | Open the x64 EXE. |
| Windows 11 on Arm | Open the ARM64 EXE. This build has not been tested on an Arm device. |

[Release notes and SHA-256 checksums](https://github.com/MistyCloud233/CodexUsage/releases/latest)

The Mac build is signed locally and has not been notarized by Apple. The Windows builds have no publisher signature. Your operating system may show a warning on first launch. Verify the download source and see [Apple’s guidance](https://support.apple.com/102445) if needed. Windows requires [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/).

## Track token usage by project and model

Open the app after running a Codex task. The first scan can take a moment. While the dashboard is visible, it checks for new usage about every two seconds. Use the refresh icon to rescan immediately.

Choose a date range, or set exact start and end times in your local time zone. Select a bar to filter the table to that interval, then switch between **Projects** and **Models**. Select the same bar again to clear the filter. Each arrow compares its own metric with the previous period. Hover for the direction of change.

The main counter shows the exact total. Hover or focus it to see a compact value. English uses **k, M, B** for thousands, millions, and billions. Choose **中文** in the toolbar for **万, 亿, 万亿**. Choose **EN** to switch back. The app remembers your choice.

The Mac menu bar displays today's count above the bars. On Windows, hover over the tray icon. Click either icon for the full count since local midnight. Changing the chart range leaves this daily counter unchanged. Choose **Quit CodexUsage** in the menu to exit completely.

## How API cost estimates work

The dashboard estimates the API equivalent of your usage. Your subscription price, remaining quota, and actual bill can differ. Open the circled question mark beside **Estimated API cost** to check rates, the last successful update, and tokens without a price.

<details>
<summary>Price history, cached input, and missing rates</summary>

CodexUsage starts with the saved price table or the [bundled rates](web/pricing.json). It checks [OpenAI’s public pricing document](https://developers.openai.com/api/docs/pricing.md) daily. After a successful check it waits until the next local day. If the check fails, it keeps the existing rates and retries after about 15 minutes. New models become eligible when their standard text rates appear in a supported format. A change to the source format or billing rules may require an app update.

A published effective date takes precedence. Otherwise, a rate change applies from the first time this computer observes it. Earlier usage is estimated at the earliest known rate for the model.

Uncached input, cached input, and output are priced separately. Cached input is already included in input, and reasoning tokens are included in output. Long-context rates apply to the entire request when the model threshold is exceeded. Tool charges, separate cache writes, and nonstandard service tiers are excluded. Cost comparisons use priced usage only.

</details>

## Local logs and privacy

CodexUsage reads JSONL and Zstandard-compressed logs in `sessions` and `archived_sessions` under `~/.codex` on macOS or `%USERPROFILE%\.codex` on Windows. Set `CODEX_HOME` in the app’s environment to use a different location. Only records available on this computer are counted. Deleted sessions, usage from other devices, and calls missing from the logs can make totals differ from other reports.

The app does not start a local website. Price checks fetch the same public document for everyone without sending your usage, model list, projects, or conversations. The local cache includes project names, counts, timestamps, model IDs, and identifiers for deduplication. It does not contain conversation text.

| System | Settings and price history | Rebuildable usage cache |
| --- | --- | --- |
| macOS | `~/Library/Application Support/CodexUsage` | `~/Library/Caches/CodexUsage` |
| Windows | `%APPDATA%\CodexUsage` | `%LOCALAPPDATA%\CodexUsage` |

Keep `prices-v1.json` to preserve price history. Quit the app before clearing the cache. Avoid sharing either directory publicly.

## Build from source

Install the Go toolchain specified in [go.mod](go.mod). The universal Mac build requires macOS, Xcode command line tools, and the system SDK. Build Windows executables on macOS or with Git Bash on Windows. Packages go to `dist`.

```sh
go mod verify
go test ./...
bash scripts/package.sh macos
bash scripts/package.sh windows
```

[Desktop checks](.github/workflows/test.yml) use temporary logs to test startup, live refresh, time filters, project and model views, pricing, and both languages. Test data is excluded from release builds.

## Credits and license

CodexUsage is an independent project. Its usage calculations adapt the cumulative deltas and snapshot deduplication from [CodexScope v0.1.9](https://github.com/JUk1-GH/CodexScope/tree/v0.1.9). The app uses [Wails](https://github.com/wailsapp/wails), [Cally](https://github.com/WickyNilliams/cally), and [fyne.io/systray](https://github.com/fyne-io/systray).

[MIT license](LICENSE) and [third-party notices](web/NOTICE.txt)
