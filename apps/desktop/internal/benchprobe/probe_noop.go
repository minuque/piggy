//go:build !bench

package benchprobe

import "time"

const Enabled = false

func Start(string)                {}
func End(string)                  {}
func MarkFrame(string)            {}
func FlushFrame()                 {}
func Record(string, time.Duration) {}
