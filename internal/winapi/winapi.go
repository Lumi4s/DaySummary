package winapi

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Winapi struct {
	user32              *windows.LazyDLL
	getForegroundWindow *windows.LazyProc
	getWindowText       *windows.LazyProc
	getWindowThreadPID  *windows.LazyProc
}

func CreateWinapi() *Winapi {
	user32 := windows.NewLazySystemDLL("user32.dll")
	getForegroundWindow := user32.NewProc("GetForegroundWindow")
	getWindowText := user32.NewProc("GetWindowTextW")
	getWindowThreadPID := user32.NewProc("GetWindowThreadProcessId")

	return &Winapi{user32: user32,
		getForegroundWindow: getForegroundWindow,
		getWindowText:       getWindowText,
		getWindowThreadPID:  getWindowThreadPID}
}

func (w *Winapi) StartWinapi() {
	for {
		time.Sleep(500 * time.Millisecond)
		hwnd, _, _ := w.getForegroundWindow.Call()

		if hwnd == 0 {
			continue
		}

		buf := make([]uint16, 512)
		w.getWindowText.Call(
			hwnd,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
		)

		title := syscall.UTF16ToString(buf)

		var pid uint32
		w.getWindowThreadPID.Call(
			hwnd,
			uintptr(unsafe.Pointer(&pid)),
		)

		fmt.Printf("PID: %d | Window: %s\n", pid, title)
	}
}
