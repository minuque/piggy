package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCoalesceNumberTextLeadingAndTrailingBurst(t *testing.T) {
	raw := ui.NewSignal("+1")
	var shown func() string
	var updates []string
	started := false
	tt := ui.NewTester(func() {
		shown = coalesceNumberText(raw.Get, streamNumberCooldown)
		ui.Watch(shown, func(next, prev string) {
			if !started {
				started = true
				return
			}
			if next != prev {
				updates = append(updates, next)
			}
		})
	}, 200, 100)

	if got := shown(); got != "+1" {
		t.Fatalf("initial = %q, want +1", got)
	}

	raw.Set("+2")
	tt.Frame()
	if got := shown(); got != "+2" {
		t.Fatalf("leading update = %q, want +2", got)
	}

	tt.Advance(50 * time.Millisecond)
	raw.Set("+3")
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	raw.Set("+7")
	tt.Frame()
	if got := shown(); got != "+2" {
		t.Fatalf("during cooldown got %q, want +2", got)
	}

	tt.Advance(150 * time.Millisecond)
	if got := shown(); got != "+7" {
		t.Fatalf("after first cooldown got %q, want +7", got)
	}

	tt.Advance(80 * time.Millisecond)
	raw.Set("+16")
	tt.Frame()
	if got := shown(); got != "+7" {
		t.Fatalf("during second cooldown got %q, want +7", got)
	}

	tt.Advance(200 * time.Millisecond)
	if got := shown(); got != "+16" {
		t.Fatalf("after trailing cooldown got %q, want +16", got)
	}

	tt.Advance(300 * time.Millisecond)
	raw.Set("+17")
	tt.Frame()
	if got := shown(); got != "+17" {
		t.Fatalf("post-idle leading update = %q, want +17", got)
	}

	want := []string{"+2", "+7", "+16", "+17"}
	if len(updates) != len(want) {
		t.Fatalf("updates = %v, want %v", updates, want)
	}
	for i := range want {
		if updates[i] != want[i] {
			t.Fatalf("updates[%d] = %q, want %q (all: %v)", i, updates[i], want[i], updates)
		}
	}
}

func TestCoalesceNumberTextIgnoresBounceBack(t *testing.T) {
	raw := ui.NewSignal("+1")
	var shown func() string
	changes := 0
	started := false
	tt := ui.NewTester(func() {
		shown = coalesceNumberText(raw.Get, streamNumberCooldown)
		ui.Watch(shown, func(next, prev string) {
			if !started {
				started = true
				return
			}
			if next != prev {
				changes++
			}
		})
	}, 200, 100)

	raw.Set("+2")
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	raw.Set("+5")
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	raw.Set("+2")
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	if got := shown(); got != "+2" {
		t.Fatalf("shown = %q, want +2", got)
	}
	if changes != 1 {
		t.Fatalf("changes = %d, want 1", changes)
	}
}
