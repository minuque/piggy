package nativeui

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const noticeSettle = 600 * time.Millisecond

const noticeTitleShift = (theme.IconMD + theme.Space2) / 2

func noticeCenter(t *testing.T, tt *ui.Tester, title string) float32 {
	t.Helper()
	for _, n := range tt.AccessAll() {
		if n.Name == title && n.Role != ui.RoleStatus {
			return n.Bounds.X + n.Bounds.W/2 - noticeTitleShift
		}
	}
	t.Fatalf("%q is not showing", title)
	return 0
}

func wantCenter(t *testing.T, tt *ui.Tester, title string, want float32) {
	t.Helper()
	if got := noticeCenter(t, tt, title); math.Abs(float64(got-want)) > 1 {
		t.Fatalf("%s center = %v, want %v", title, got, want)
	}
}

func TestToastCenterFollowsMainAndKeepsModalOrigin(t *testing.T) {
	wb, tt := newIdleWorkbench(t, nil)
	window := float32(550)
	mainCenter := func() float32 { return window + (wb.sidebar.Width.Peek()+framePad)/2 }
	toast := func(id, title string) {
		wb.uiCtx.AddToast(ui.Toast{ID: id, Title: title, Timeout: -1})
		tt.Frame()
		tt.Advance(noticeSettle)
	}

	wb.sidebar.Open.Set(false)
	tt.Advance(noticeSettle)
	toast("main", "FromMain")
	wantCenter(t, tt, "FromMain", window)
	wb.sidebar.Open.Set(true)
	tt.Advance(theme.MotionBase + 50*time.Millisecond)
	wantCenter(t, tt, "FromMain", mainCenter())

	wb.closeConfirmOpen.Set(true)
	tt.Advance(noticeSettle)
	wantCenter(t, tt, "FromMain", mainCenter())
	toast("modal", "FromModal")
	wantCenter(t, tt, "FromModal", window)

	wb.closeConfirmOpen.Set(false)
	for range 20 {
		tt.Advance(30 * time.Millisecond)
		wantCenter(t, tt, "FromModal", window)
	}
	toast("modal", "ModalUpdated")
	wantCenter(t, tt, "ModalUpdated", window)
	toast("later", "AfterModal")
	wantCenter(t, tt, "AfterModal", mainCenter())
	wantCenter(t, tt, "ModalUpdated", window)
}

func TestStackedNoticeCenterFollowsMain(t *testing.T) {
	wb, tt := newIdleWorkbench(t, nil)
	wb.notices.SyncPrefs(gateway.UserPreferences{NotifySessionPosition: "top-center", NotifyToastPosition: "top-right"})
	wantCard := func(want float32) {
		t.Helper()
		for _, n := range tt.AccessAll() {
			if n.Name == "Stacked" && n.Role == ui.RoleStatus {
				if got := n.Bounds.X + n.Bounds.W/2; math.Abs(float64(got-want)) > 1 {
					t.Fatalf("stacked notice center = %v, want %v", got, want)
				}
				return
			}
		}
		t.Fatal("the stacked notice is not showing")
	}
	wb.sidebar.Open.Set(true)
	wb.notices.Show(ui.Toast{ID: "stacked", Title: "Stacked", Timeout: -1})
	tt.Frame()
	tt.Advance(noticeSettle)
	wantCard(550 + (wb.sidebar.Width.Peek()+framePad)/2)
	wb.sidebar.Open.Set(false)
	tt.Advance(noticeSettle)
	wantCard(550)
}
