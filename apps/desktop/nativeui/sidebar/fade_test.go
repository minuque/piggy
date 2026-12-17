package sidebar

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestRowBg(t *testing.T) {
	hovered := ui.NewSignal(false)
	active := false
	glass := false
	bg := rowBg(hovered, func() bool { return active }, func() bool { return glass })

	if got := bg(); got != theme.FrameBg {
		t.Fatalf("idle bg = %v, want FrameBg", got)
	}
	active = true
	if got := bg(); got != theme.SelectedBg {
		t.Fatalf("active bg = %v, want SelectedBg", got)
	}
	glass = true
	if got := bg(); got != theme.GlassSelectedBg {
		t.Fatalf("active glass bg = %v, want GlassSelectedBg", got)
	}
	hovered.Set(true)
	if got := bg(); got != theme.HoverBg {
		t.Fatalf("hovered active bg = %v, want HoverBg", got)
	}
	active = false
	if got := bg(); got != theme.HoverBg {
		t.Fatalf("hovered idle bg = %v, want HoverBg", got)
	}
}
