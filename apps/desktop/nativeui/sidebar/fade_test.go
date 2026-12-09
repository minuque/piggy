package sidebar

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestRowBg(t *testing.T) {
	hovered := ui.NewSignal(false)
	active := false
	bg := rowBg(hovered, func() bool { return active })

	if got := bg(); got != theme.SidebarBg {
		t.Fatalf("idle bg = %v, want SidebarBg", got)
	}
	active = true
	if got := bg(); got != theme.SelectedBg {
		t.Fatalf("active bg = %v, want SelectedBg", got)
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
