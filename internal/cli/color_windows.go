package cli

import (
	"os"
	"syscall"
)

var setConsoleMode = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

// enableColor switches on virtual terminal processing, which Windows consoles need to show ANSI colours. If that
// fails, as on older Windows versions, the output stays plain.
func enableColor(f *os.File) bool {
	const enableVirtualTerminalProcessing = 0x0004
	h := syscall.Handle(f.Fd())
	var mode uint32
	if syscall.GetConsoleMode(h, &mode) != nil {
		return false
	}
	ok, _, _ := setConsoleMode.Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing))
	return ok != 0
}
