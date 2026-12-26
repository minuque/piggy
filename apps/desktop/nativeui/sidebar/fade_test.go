package sidebar

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSidebarSelectedBg(t *testing.T) {
	if got := theme.SidebarSelectedBg(false); got != theme.SidebarSolidSelectedBg {
		t.Fatalf("solid selected = %v, want SidebarSolidSelectedBg", got)
	}
	if got := theme.SidebarSelectedBg(true); got != theme.GlassSelectedBg {
		t.Fatalf("glass selected = %v, want GlassSelectedBg", got)
	}
}
