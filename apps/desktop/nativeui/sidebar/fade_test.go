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
