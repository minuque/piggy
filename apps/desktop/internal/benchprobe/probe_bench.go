//go:build bench

package benchprobe

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

const Enabled = true

var (
	mu     sync.Mutex
	starts = map[string]time.Time{}
	ready  = map[string]struct{}{}
	out    io.Writer = os.Stderr
)

func Start(name string) {
	mu.Lock()
	starts[name] = time.Now()
	delete(ready, name)
	mu.Unlock()
}

func End(name string) {
	mu.Lock()
	if _, ok := starts[name]; ok {
		ready[name] = struct{}{}
	}
	mu.Unlock()
}

func MarkFrame(name string) {
	mu.Lock()
	starts[name] = time.Now()
	ready[name] = struct{}{}
	mu.Unlock()
}

func FlushFrame() {
	mu.Lock()
	if len(ready) == 0 {
		mu.Unlock()
		return
	}
	now := time.Now()
	type sample struct {
		name string
		d    time.Duration
	}
	batch := make([]sample, 0, len(ready))
	for name := range ready {
		if t, ok := starts[name]; ok {
			batch = append(batch, sample{name: name, d: now.Sub(t)})
			delete(starts, name)
		}
		delete(ready, name)
	}
	w := out
	mu.Unlock()
	for _, s := range batch {
		writeSpan(w, s.name, s.d)
	}
}

func Record(name string, d time.Duration) {
	mu.Lock()
	w := out
	mu.Unlock()
	writeSpan(w, name, d)
}

func writeSpan(w io.Writer, name string, d time.Duration) {
	ms := float64(d) / float64(time.Millisecond)
	fmt.Fprintf(w, "piggy-bench: span %s %.3f\n", name, ms)
}
