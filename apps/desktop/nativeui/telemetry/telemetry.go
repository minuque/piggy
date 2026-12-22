package telemetry

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	usageInterval = 2 * time.Second
	lagInterval   = 250 * time.Millisecond
)

type Usage struct {
	CPU    float64
	Memory uint64
}

type UsageFunc func() (Usage, bool)

func formatMemory(b uint64) string {
	mb := float64(b) / (1024 * 1024)
	if mb >= 1024 {
		return fmt.Sprintf("%.2fGB", mb/1024)
	}
	return fmt.Sprintf("%.0fMB", mb)
}

func formatText(usage Usage, hasUsage bool, lag time.Duration) string {
	parts := make([]string, 0, 3)
	if hasUsage {
		if usage.CPU >= 0 {
			parts = append(parts, fmt.Sprintf("CPU %.1f%%", usage.CPU))
		}
		parts = append(parts, "RAM "+formatMemory(usage.Memory))
	}
	parts = append(parts, fmt.Sprintf("UI %dms", lag.Milliseconds()))
	return strings.Join(parts, " · ")
}

func Start(c *ui.Context, show *ui.Signal[bool], text *ui.Signal[string], usageOf UsageFunc) {
	var stop chan struct{}

	run := func(stop <-chan struct{}) {
		var maxLag atomic.Int64
		lagTick := time.NewTicker(lagInterval)
		usageTick := time.NewTicker(usageInterval)
		defer lagTick.Stop()
		defer usageTick.Stop()
		report := func() {
			var usage Usage
			ok := false
			if usageOf != nil {
				usage, ok = usageOf()
			}
			line := formatText(usage, ok, time.Duration(maxLag.Swap(0)))
			c.Post(func() {
				if show.Peek() {
					text.Set(line)
				}
			})
		}
		report()
		for {
			select {
			case <-stop:
				return
			case <-lagTick.C:
				posted := time.Now()
				c.Post(func() {
					d := int64(time.Since(posted))
					for {
						cur := maxLag.Load()
						if d <= cur || maxLag.CompareAndSwap(cur, d) {
							return
						}
					}
				})
			case <-usageTick.C:
				report()
			}
		}
	}

	sync := func() {
		on := show.Peek()
		if on && stop == nil {
			stop = make(chan struct{})
			go run(stop)
			return
		}
		if !on && stop != nil {
			close(stop)
			stop = nil
			text.Set("")
		}
	}

	sync()
	ui.Watch(show.Get, func(_, _ bool) {
		sync()
	})
	ui.OnCleanup(func() {
		if stop != nil {
			close(stop)
			stop = nil
		}
	})
}
