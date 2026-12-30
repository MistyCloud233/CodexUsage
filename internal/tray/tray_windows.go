package tray

import (
	"runtime"

	"fyne.io/systray"
)

// The Windows notification icon has its own message window and message pump.
func install(icon []byte, updates <-chan counter, show, quit func()) func() {
	stop := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		systray.Run(func() {
			systray.SetIcon(icon)
			systray.SetTooltip("CodexUsage")
			total := systray.AddMenuItem("Reading today’s usage", "")
			total.Disable()
			systray.AddSeparator()
			open := systray.AddMenuItem("Open dashboard", "")
			exit := systray.AddMenuItem("Quit CodexUsage", "")
			go func() {
				chinese := false
				for {
					select {
					case <-stop:
						return
					case value := <-updates:
						today, unit := "Today  ", " tokens"
						openLabel, quitLabel := "Open dashboard", "Quit CodexUsage"
						if value.chinese {
							today, unit = "今日用量  ", " Token"
							openLabel, quitLabel = "打开看板", "退出 CodexUsage"
						}
						if chinese != value.chinese {
							chinese = value.chinese
							open.SetTitle(openLabel)
							exit.SetTitle(quitLabel)
						}
						label := today + value.full + unit
						tip := "CodexUsage  " + today + value.short + unit
						if value.short == "—" {
							label = today + value.full
							tip = "CodexUsage  " + label
						}
						total.SetTitle(label)
						systray.SetTooltip(tip)
					case <-open.ClickedCh:
						show()
					case <-exit.ClickedCh:
						quit()
						return
					}
				}
			}()
		}, nil)
	}()
	return func() { close(stop); systray.Quit() }
}
