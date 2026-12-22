package nativeui

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func isDangerRed(img *image.RGBA, x, y float32) bool {
	c := img.RGBAAt(int(x), int(y))
	return c.R > 180 && c.G < 100 && c.B < 100
}

func TestDangerMenuItemHighlightRed(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)

	if err := tt.RightClick("主会话"); err != nil {
		t.Fatalf("right click session: %v", err)
	}
	tt.Frame()
	r, ok := tt.Find("删除会话")
	if !ok {
		t.Fatalf("delete session menu item not found")
	}
	midY := r.Y + r.H/2
	if isDangerRed(tt.Image(), r.X+2, midY) {
		t.Fatalf("delete item must not be filled before highlight")
	}
	if err := tt.Hover("删除会话"); err != nil {
		t.Fatalf("hover delete session: %v", err)
	}
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if !isDangerRed(img, r.X+2, midY) {
		t.Fatalf("delete item left edge must be danger-filled on highlight")
	}
	if !isDangerRed(img, r.X+r.W-3, midY) {
		t.Fatalf("delete item right edge must be danger-filled on highlight")
	}
}

func TestDeleteEnabledForIdleActiveAndDisabledForRunningSession(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "当前会话", Cwd: `G:\AICode\piggy`},
			{ID: "s2", SessionName: "运行会话", Cwd: `G:\AICode\piggy`},
		},
		RunningSessions: map[string]int64{"s2": 1},
	})
	wb.hub.ActiveSessionID = "s1"
	tt := ui.NewTester(wb.View, 1100, 720)

	for _, tc := range []struct {
		title string
		open  bool
	}{{"运行会话", false}, {"当前会话", true}} {
		if err := tt.RightClick(tc.title); err != nil {
			t.Fatalf("right click %s: %v", tc.title, err)
		}
		tt.Frame()
		if _, ok := tt.Find("删除会话"); !ok {
			t.Fatalf("delete session menu item not found for %s", tc.title)
		}
		_ = tt.Click("删除会话")
		tt.Frame()
		if got := wb.sidebar.DeleteConfirmOpen.Peek(); got != tc.open {
			t.Fatalf("delete confirm open=%v for %s, want %v", got, tc.title, tc.open)
		}
	}
}

func TestMenuItemIconMutedUntilHighlighted(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`}},
	})
	wb.hub.ThemeOverride = 2
	wb.syncThemePrefs()
	tt := ui.NewTester(wb.View, 1100, 720)

	if err := tt.RightClick("主会话"); err != nil {
		t.Fatalf("right click session: %v", err)
	}
	tt.Frame()
	r, ok := tt.Find("重命名")
	if !ok {
		t.Fatalf("rename menu item not found")
	}
	countBright := func() int {
		img := tt.Image()
		n := 0
		for y := r.Y + r.H/2 - 8; y < r.Y+r.H/2+8; y++ {
			for x := r.X + 6; x < r.X+26; x++ {
				c := img.RGBAAt(int(x), int(y))
				if c.R > 200 && c.G > 200 && c.B > 200 {
					n++
				}
			}
		}
		return n
	}
	if n := countBright(); n != 0 {
		t.Fatalf("rename icon must be muted before highlight, got %d bright pixels", n)
	}
	if err := tt.Hover("重命名"); err != nil {
		t.Fatalf("hover rename: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if n := countBright(); n == 0 {
		t.Fatalf("rename icon must lift to the highlight text color on highlight")
	}
}

func TestDangerConfirmButtonRedAndCancelFocused(t *testing.T) {
	forced := 0
	wb := NewWorkbench(WorkbenchOptions{
		WindowControls: true,
		ForceClose:     func() { forced++ },
	})
	tt := ui.NewTester(wb.View, 1100, 720)

	if err := tt.Click("关闭窗口"); err != nil {
		t.Fatalf("click close window: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !wb.closeConfirmOpen.Peek() {
		t.Fatalf("close confirmation did not open")
	}
	if !tt.Focused("取消") {
		t.Fatalf("cancel must hold focus when the confirmation opens")
	}
	img0 := tt.Image()
	tr, ok := tt.Find(locales.QuitTitle())
	if !ok {
		t.Fatalf("danger confirm title not found")
	}
	reddest := -1
	for y := tr.Y + 2; y < tr.Y+40; y++ {
		for x := tr.X + 2; x < tr.X+48; x++ {
			c := img0.RGBAAt(int(x), int(y))
			if d := int(c.R) - int(c.G); d > reddest {
				reddest = d
			}
		}
	}
	if reddest < 40 {
		t.Fatalf("danger confirm title must carry a red alert icon on its left, reddest diff=%d title=%+v", reddest, tr)
	}
	img := tt.Image()
	r, ok := tt.Find("关闭")
	if !ok {
		t.Fatalf("confirm close button not found")
	}
	if !isDangerRed(img, r.X+6, r.Y+r.H/2) {
		t.Fatalf("destructive button must be filled danger red")
	}
	cr, ok := tt.Find("取消")
	if !ok {
		t.Fatalf("cancel button not found")
	}
	if isDangerRed(img, cr.X+6, cr.Y+cr.H/2) {
		t.Fatalf("cancel button must not be filled danger red")
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if wb.closeConfirmOpen.Peek() || forced != 0 {
		t.Fatalf("escape must dismiss without closing, open=%v forced=%d", wb.closeConfirmOpen.Peek(), forced)
	}
}
