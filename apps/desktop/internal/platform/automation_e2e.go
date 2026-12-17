//go:build e2e && !bench

package platform

import _ "github.com/egoist/mygo/plugins/automation"

const (
	StartHidden          = true
	DesktopNotifications = false
)
