//go:build !e2e

package main

import "testing"

func TestHeadlessNeedsE2EBuild(t *testing.T) {
	if installHeadless() == nil {
		t.Fatal("普通构建不该带上离屏桌面")
	}
}
