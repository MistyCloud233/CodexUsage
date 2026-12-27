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
			total := systray.AddMenuItem("正在读取今日用量", "")
			total.Disable()
			systray.AddSeparator()
			open := systray.AddMenuItem("打开看板", "")
			exit := systray.AddMenuItem("退出 CodexUsage", "")
			go func() {
				for {
					select {
					case <-stop:
						return
					case value := <-updates:
						label := "今日用量  " + value.full + " Token"
						tip := "CodexUsage  今日用量 " + value.short + " Token"
						if value.short == "—" {
							label = "暂时无法读取今日用量"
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
