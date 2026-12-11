package nativeui

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	metricsUsageInterval = 2 * time.Second
	metricsLagInterval   = 250 * time.Millisecond
)

type ProcessUsage struct {
	CPU    float64
	Memory uint64
}

type ProcessUsageFunc func() (ProcessUsage, bool)

func formatMemory(b uint64) string {
	mb := float64(b) / (1024 * 1024)
	if mb >= 1024 {
		return fmt.Sprintf("%.2fGB", mb/1024)
	}
	return fmt.Sprintf("%.0fMB", mb)
}

func formatMetricsText(usage ProcessUsage, hasUsage bool, lag time.Duration) string {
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

func (w *Workbench) startTelemetry(c *ui.Context) {
	var stop chan struct{}

	run := func(stop <-chan struct{}) {
		var maxLag atomic.Int64
		lagTick := time.NewTicker(metricsLagInterval)
		usageTick := time.NewTicker(metricsUsageInterval)
		defer lagTick.Stop()
		defer usageTick.Stop()
		report := func() {
			var usage ProcessUsage
			ok := false
			if w.processUsage != nil {
				usage, ok = w.processUsage()
			}
			text := formatMetricsText(usage, ok, time.Duration(maxLag.Swap(0)))
			c.Post(func() {
				if w.showMetrics.Peek() {
					w.metricsText.Set(text)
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
		on := w.showMetrics.Peek()
		if on && stop == nil {
			stop = make(chan struct{})
			go run(stop)
			return
		}
		if !on && stop != nil {
			close(stop)
			stop = nil
			w.metricsText.Set("")
		}
	}

	sync()
	ui.Watch(w.showMetrics.Get, func(_, _ bool) {
		sync()
	})
	ui.OnCleanup(func() {
		if stop != nil {
			close(stop)
			stop = nil
		}
	})
}
