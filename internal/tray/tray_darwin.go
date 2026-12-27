package tray

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
void cuInstall(void);
void cuRemove(void);
void cuSetTotal(const char *value);
*/
import "C"

import "unsafe"

// AppKit owns the menu on the main thread. Don't block it on a Wails call.
var showDashboard, quitApp func()

//export cuShowDashboard
func cuShowDashboard() { go showDashboard() }

//export cuQuit
func cuQuit() { go quitApp() }

func install(_ []byte, updates <-chan string, show, quit func()) func() {
	showDashboard, quitApp = show, quit
	C.cuInstall()
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			case text := <-updates:
				ptr := C.CString(text)
				C.cuSetTotal(ptr)
				C.free(unsafe.Pointer(ptr))
			}
		}
	}()
	return func() { close(stop); C.cuRemove() }
}
