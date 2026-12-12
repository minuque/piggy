package theme

import (
	"strings"
	"testing"
	"time"
)

func TestToastTimeout(t *testing.T) {
	base := 3 * time.Second
	if got := ToastTimeout(base, "Saved", ""); got != base {
		t.Fatalf("short text: got %v, want %v", got, base)
	}
	long := strings.Repeat("x", 140)
	if got, want := ToastTimeout(base, long, ""), base+2500*time.Millisecond; got != want {
		t.Fatalf("long text: got %v, want %v", got, want)
	}
	veryLong := strings.Repeat("x", 500)
	if got, want := ToastTimeout(base, veryLong, ""), base+4*time.Second; got != want {
		t.Fatalf("very long text: got %v, want %v", got, want)
	}
	if got := ToastTimeout(base, "Saved", strings.Repeat("y", 100)); got != base+1625*time.Millisecond {
		t.Fatalf("description counts: got %v", got)
	}
}
