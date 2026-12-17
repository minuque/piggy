//go:build windows

package platform

import "golang.org/x/sys/windows"

var (
	user32DLL               = windows.NewLazySystemDLL("user32.dll")
	procGetDpiForWindow     = user32DLL.NewProc("GetDpiForWindow")
	procGetDpiForSystem     = user32DLL.NewProc("GetDpiForSystem")
	procGetSystemMetricsDpi = user32DLL.NewProc("GetSystemMetricsForDpi")
)

func windowIconSize(hwnd uintptr) int {
	const smCxIcon = 11
	dpi := 96
	if hwnd != 0 && procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(hwnd); d != 0 {
			dpi = int(d)
		}
	} else if procGetDpiForSystem.Find() == nil {
		if d, _, _ := procGetDpiForSystem.Call(); d != 0 {
			dpi = int(d)
		}
	}
	if procGetSystemMetricsDpi.Find() == nil {
		if n, _, _ := procGetSystemMetricsDpi.Call(smCxIcon, uintptr(dpi)); n != 0 {
			return int(n)
		}
	}
	return 32 * dpi / 96
}
