//go:build e2e && !bench

package platform

import (
	"runtime"

	_ "github.com/egoist/mygo/plugins/automation"
)

const (
	StartHidden          = runtime.GOOS != "linux"
	DesktopNotifications = false
)
