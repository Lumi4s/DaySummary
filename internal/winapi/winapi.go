//go:build windows

package winapi

import (
	"fmt"
	"path/filepath"
	"syscall"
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

func (w *Winapi) GetActiveWindow() (app, title string, ok bool) {
	hwnd, _, _ := w.getForegroundWindow.Call()

	if hwnd == 0 {
		return "", "", false
	}

	buf := make([]uint16, 512)
	w.getWindowText.Call(
		hwnd,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)

	title = syscall.UTF16ToString(buf)

	var pid uint32
	w.getWindowThreadPID.Call(
		hwnd,
		uintptr(unsafe.Pointer(&pid)),
	)

	var err error
	app, err = getProcessName(pid)
	if err != nil {
		return "", "", false
	}

	fmt.Printf("PID: %d | Window: %s\n", pid, title)
	return app, title, true
}

func getProcessName(pid uint32) (string, error) {
	if pid == 0 {
		return "", nil
	}

	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(handle)

	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(handle, 0, &buf[0], &size); err != nil {
		return "", err
	}

	fullpath := windows.UTF16ToString(buf[:size])
	return filepath.Base(fullpath), nil
}
