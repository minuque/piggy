package sidebar

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestRowBgDraftIgnoresHover(t *testing.T) {
	hovered := ui.NewSignal(false)
	active := false
	bg := rowBg(hovered, func() bool { return active }, true)

	if got, want := bg(), theme.WarningSubtle.Over(theme.SidebarBg); got != want {
		t.Fatalf("inactive draft bg = %v, want WarningSubtle over SidebarBg", got)
	}
	hovered.Set(true)
	if got, want := bg(), theme.WarningSubtle.Over(theme.SidebarBg); got != want {
		t.Fatalf("hovered inactive draft bg = %v, want WarningSubtle over SidebarBg", got)
	}
	active = true
	if got, want := bg(), theme.WarningSubtle.Over(theme.SelectedBg); got != want {
		t.Fatalf("active draft bg = %v, want WarningSubtle over SelectedBg", got)
	}
	hovered.Set(false)
	if got, want := bg(), theme.WarningSubtle.Over(theme.SelectedBg); got != want {
		t.Fatalf("active draft bg after hover = %v, want WarningSubtle over SelectedBg", got)
	}
}

func TestRowBgDraftStaysFlatUnderFade(t *testing.T) {
	hovered := ui.NewSignal(false)
	active := false
	bg := rowBg(hovered, func() bool { return active }, true)

	for _, isActive := range []bool{false, true} {
		active = isActive
		c := bg()
		if c.A != 255 {
			t.Fatalf("active=%v draft bg alpha = %d, want opaque so the row and its fade paint one color", isActive, c.A)
		}
		for _, t0 := range []float32{0, 0.25, 0.5, 1} {
			if got := c.Alpha(1 - t0).Over(c); got != c {
				t.Fatalf("active=%v fade at %v = %v, want %v", isActive, t0, got, c)
			}
		}
	}
}

func TestRowBgNonDraft(t *testing.T) {
	hovered := ui.NewSignal(false)
	active := false
	bg := rowBg(hovered, func() bool { return active }, false)

	if got := bg(); got != theme.SidebarBg {
		t.Fatalf("idle bg = %v, want SidebarBg", got)
	}
	active = true
	if got := bg(); got != theme.SelectedBg {
		t.Fatalf("active bg = %v, want SelectedBg", got)
	}
	hovered.Set(true)
	if got := bg(); got != theme.HoverBg {
		t.Fatalf("hovered bg = %v, want HoverBg", got)
	}
}
