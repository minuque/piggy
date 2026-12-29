package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCountTweenEasesWithoutMountJump(t *testing.T) {
	raw := ui.NewSignal(12)
	var shown func() int
	tt := ui.NewTester(func() {
		shown = CountTween(raw.Get)
	}, 200, 100)
	defer tt.Close()

	if got := shown(); got != 12 {
		t.Fatalf("initial = %d, want 12 without mount animation", got)
	}

	raw.Set(112)
	tt.Frame()
	first := shown()
	if first <= 12 || first >= 112 {
		t.Fatalf("after first frame = %d, want strictly between 12 and 112", first)
	}

	tt.Advance(200 * time.Millisecond)
	mid := shown()
	if mid <= first || mid >= 112 {
		t.Fatalf("midpoint = %d, want strictly between %d and 112", mid, first)
	}

	tt.Advance(250 * time.Millisecond)
	if got := shown(); got != 112 {
		t.Fatalf("settled = %d, want 112", got)
	}
}
