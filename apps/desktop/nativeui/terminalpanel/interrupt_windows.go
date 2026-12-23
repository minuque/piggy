package terminalpanel

import (
	"fmt"

	"golang.org/x/sys/windows"
)

var setConsoleCtrlHandler = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleCtrlHandler")

func ignoreInterrupts(ignore bool) error {
	var add uintptr
	if ignore {
		add = 1
	}
	if ok, _, err := setConsoleCtrlHandler.Call(0, add); ok == 0 {
		return fmt.Errorf("SetConsoleCtrlHandler: %w", err)
	}
	return nil
}

func letChildrenInterrupt() error { return ignoreInterrupts(false) }
