//go:build !windows

package main

func windowIconSize(uintptr) int {
	return 0
}
