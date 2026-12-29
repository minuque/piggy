package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDelayedLoadingSkipsFastLoadsAndHoldsMinimum(t *testing.T) {
	busy := ui.NewSignal(false)
	var shown ui.Reader[bool]
	tt := ui.NewTester(func() {
		shown = DelayedLoading(busy.Get)
	}, 200, 100)

	busy.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if shown.Peek() {
		t.Fatalf("expected hidden before 300ms reveal delay")
	}
	busy.Set(false)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if shown.Peek() {
		t.Fatalf("fast load under 300ms should never show loading")
	}

	busy.Set(true)
	tt.Frame()
	tt.Advance(320 * time.Millisecond)
	if !shown.Peek() {
		t.Fatalf("expected visible after 300ms reveal delay")
	}
	busy.Set(false)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if !shown.Peek() {
		t.Fatalf("expected minimum 500ms hold after showing")
	}
	tt.Advance(350 * time.Millisecond)
	if shown.Peek() {
		t.Fatalf("expected hidden once minimum hold elapsed")
	}
}
