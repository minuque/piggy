package nativeui

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	frameSampleCap      = 120
	frameIdleGap        = 250 * time.Millisecond
	defaultFrameBudget  = 1000.0 / 60.0
	metricsUIInterval   = 500 * time.Millisecond
	metricsMemInterval  = 2 * time.Second
)

type frameSample struct {
	deltaMs float64
	workMs  float64
}

type frameBudgetSnapshot struct {
	fps      int
	budgetMs float64
	p95Ms    float64
	maxMs    float64
	over     int
	total    int
}

type frameBudgetMeter struct {
	samples [frameSampleCap]frameSample
	scratch [frameSampleCap]float64
	idx     int
	count   int
}

func (m *frameBudgetMeter) reset() {
	m.idx = 0
	m.count = 0
}

func (m *frameBudgetMeter) record(delta, work time.Duration) {
	if work < 0 || work > 5*time.Second {
		return
	}
	deltaMs := 0.0
	if delta > 0 && delta <= frameIdleGap {
		deltaMs = float64(delta) / float64(time.Millisecond)
	}
	workMs := float64(work) / float64(time.Millisecond)
	m.samples[m.idx] = frameSample{deltaMs: deltaMs, workMs: workMs}
	m.idx = (m.idx + 1) % frameSampleCap
	if m.count < frameSampleCap {
		m.count++
	}
}

func (m *frameBudgetMeter) snapshot() (frameBudgetSnapshot, bool) {
	if m.count == 0 {
		return frameBudgetSnapshot{}, false
	}

	budgetN := 0
	deltaSum := 0.0
	deltaN := 0
	for i := 0; i < m.count; i++ {
		d := m.samples[i].deltaMs
		if d > 0 {
			deltaSum += d
			deltaN++
			if d >= 2.0 && d <= 20.0 {
				m.scratch[budgetN] = d
				budgetN++
			}
		}
	}

	budgetMs := defaultFrameBudget
	if budgetN >= 5 {
		slices.Sort(m.scratch[:budgetN])
		p20 := m.scratch[(budgetN-1)/5]
		budgetMs = max(3.5, min(p20, defaultFrameBudget))
	}

	fps := 0
	if deltaN > 0 && deltaSum > 0 {
		fps = int(math.Round(1000.0 / (deltaSum / float64(deltaN))))
	}

	over := 0
	for i := 0; i < m.count; i++ {
		s := m.samples[i]
		m.scratch[i] = s.workMs
		if s.workMs > budgetMs || (s.deltaMs > 0 && s.deltaMs > budgetMs*1.5) {
			over++
		}
	}
	slices.Sort(m.scratch[:m.count])
	p95Idx := max(0, int(math.Ceil(0.95*float64(m.count)))-1)

	return frameBudgetSnapshot{
		fps:      fps,
		budgetMs: budgetMs,
		p95Ms:    m.scratch[p95Idx],
		maxMs:    m.scratch[m.count-1],
		over:     over,
		total:    m.count,
	}, true
}

func formatMetricsText(snap frameBudgetSnapshot, hasFrame bool, heapMB, sysMB float64) string {
	if !hasFrame {
		return fmt.Sprintf("Heap %.1fMB · Sys %.1fMB", heapMB, sysMB)
	}
	return fmt.Sprintf(
		"%dfps · p95 %.1fms · max %.1f/%.1fms · over %d · Heap %.1fMB · Sys %.1fMB",
		snap.fps, snap.p95Ms, snap.maxMs, snap.budgetMs, snap.over, heapMB, sysMB,
	)
}

func (w *Workbench) startTelemetry(c *ui.Context) {
	meter := &frameBudgetMeter{}
	var heapMB, sysMB float64
	var lastMemAt time.Time
	var cancel func()
	var frameStart time.Time
	var lastDelta time.Duration
	var pending bool

	onFrameDone := func() {
		pending = false
		meter.record(lastDelta, time.Since(frameStart))
	}

	loop := ui.OnFrame(func(f ui.Frame) bool {
		if !w.showMetrics.Peek() || w.win == nil {
			return false
		}
		frameStart = time.Now()
		lastDelta = f.Delta
		if !pending {
			pending = true
			c.Post(onFrameDone)
		}
		return true
	})
	loop.Stop()

	sampleMem := func(now time.Time) {
		if !lastMemAt.IsZero() && now.Sub(lastMemAt) < metricsMemInterval {
			return
		}
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		heapMB = float64(ms.HeapAlloc) / (1024 * 1024)
		sysMB = float64(ms.Sys) / (1024 * 1024)
		lastMemAt = now
	}

	render := func() {
		sampleMem(time.Now())
		snap, ok := meter.snapshot()
		w.metricsText.Set(formatMetricsText(snap, ok, heapMB, sysMB))
	}

	var tick func()
	tick = func() {
		if !w.showMetrics.Peek() {
			return
		}
		render()
		cancel = c.After(metricsUIInterval, tick)
	}

	sync := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if !w.showMetrics.Peek() {
			loop.Stop()
			meter.reset()
			pending = false
			return
		}
		if w.win != nil {
			loop.Start()
		}
		render()
		cancel = c.After(metricsUIInterval, tick)
	}

	w.syncTelemetry = sync
	ui.Watch(w.showMetrics.Get, func(_, _ bool) {
		sync()
	})
	ui.OnCleanup(func() {
		if w.syncTelemetry != nil {
			w.syncTelemetry = nil
		}
		loop.Stop()
		if cancel != nil {
			cancel()
		}
	})
}
