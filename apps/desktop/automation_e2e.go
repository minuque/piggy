//go:build e2e && !bench

package main

import _ "github.com/egoist/mygo/plugins/automation"

const (
	startHidden          = true
	desktopNotifications = false
)
