package kit

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestNoticeToneColors(t *testing.T) {
	if noticeToneColor(NoticeDanger) != s.Palette.Danger {
		t.Fatal("danger tone must use the danger color")
	}
	if noticeToneColor(NoticeWarning) != s.Palette.Warning {
		t.Fatal("warning tone must use the warning color")
	}
	if noticeToneColor(NoticeInfo) != theme.Cyan {
		t.Fatal("info tone must use the info color")
	}
}

func TestDockNoticeListRendersSources(t *testing.T) {
	ts := theme.NewThemeState()
	shown := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	second := ui.NewSignal(false)
	clicks := 0
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		DockNoticeList(ts,
			func() (DockNotice, bool) {
				if !shown.Get() {
					return DockNotice{}, false
				}
				return DockNotice{
					Tone:        NoticeDanger,
					Icon:        "circle-alert",
					Message:     "ConnLost",
					ActionLabel: "RetryNow",
					ActionKey:   "banner-retry",
					ActionBusy:  busy.Get(),
					OnAction:    func() { clicks++ },
				}, true
			},
			func() (DockNotice, bool) {
				if !second.Get() {
					return DockNotice{}, false
				}
				return DockNotice{
					Tone:        NoticeWarning,
					Icon:        "rotate-cw",
					Message:     "ExtStale",
					ActionLabel: "ReloadNow",
					ActionKey:   "ext-reload",
				}, true
			},
		)
	}, 900, 600)

	tt.Frame()
	if tt.HasText("ConnLost") || tt.HasText("ExtStale") {
		t.Fatal("hidden sources rendered notices")
	}

	shown.Set(true)
	tt.Frame()
	if !tt.HasText("ConnLost") {
		t.Fatal("shown source did not render")
	}
	first, ok := tt.Find("ConnLost")
	if !ok {
		t.Fatal("notice message missing")
	}
	if err := tt.Click("RetryNow"); err != nil {
		t.Fatalf("click notice action: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("notice action ran %d times, want 1", clicks)
	}

	busy.Set(true)
	tt.Frame()
	info, ok := tt.AccessNamed("RetryNow")
	if !ok {
		t.Fatal("busy action button missing")
	}
	if !info.Disabled {
		t.Fatal("busy action button must be disabled")
	}
	_ = tt.Click("RetryNow")
	if clicks != 1 {
		t.Fatalf("busy action ran %d times, want no extra click", clicks)
	}

	second.Set(true)
	tt.Frame()
	both, ok := tt.Find("ExtStale")
	if !ok {
		t.Fatal("second source did not render")
	}
	if both.Y <= first.Y {
		t.Fatalf("second notice y = %v, want below first notice y = %v", both.Y, first.Y)
	}

	shown.Set(false)
	tt.Frame()
	if tt.HasText("ConnLost") {
		t.Fatal("hidden source stayed rendered")
	}
	if !tt.HasText("ExtStale") {
		t.Fatal("second source vanished with the first")
	}
}
