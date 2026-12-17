//go:build !windows

package platform

func windowIconSize(uintptr) int {
	return 0
}
