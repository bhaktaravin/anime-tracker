package ui

import (
	"os"
	"syscall"
	"unsafe"
)

func init() {
	enableVirtualTerminal()
}

// enableVirtualTerminal enables ANSI escape code processing on Windows.
func enableVirtualTerminal() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	setConsoleMode := kernel32.NewProc("SetConsoleMode")
	getConsoleMode := kernel32.NewProc("GetConsoleMode")

	for _, f := range []*os.File{os.Stdout, os.Stderr} {
		var mode uint32
		handle := f.Fd()
		ret, _, _ := getConsoleMode.Call(handle, uintptr(unsafe.Pointer(&mode)))
		if ret == 0 {
			continue
		}
		const ENABLE_VIRTUAL_TERMINAL_PROCESSING = 0x0004
		mode |= ENABLE_VIRTUAL_TERMINAL_PROCESSING
		setConsoleMode.Call(handle, uintptr(mode))
	}
}
