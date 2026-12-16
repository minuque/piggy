package board

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestViewNoticesStackTopRight(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState()
	st.hasUnfinished.Set(true)
	st.Outdated.Set(Outdated{Show: true})
	st.Banner.Set(Banner{
		SessionID: "s1",
		Items:     []BannerItem{{Key: "s:git", Lines: []string{"ExtStatusLine"}}},
	})
	items := ui.NewSignalFunc[[]ui.Toast](nil, nil)
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		theme.NoticeStack(ts, items, func() string { return "Close" }, nil, func(register theme.NoticeRegister) {
			ViewNotices(st, nil, register)
		})
	}, 1100, 720)
	tt.Frame()
	tt.Advance(600_000_000)

	texts := []string{
		locales.UnfinishedTurnNotice(),
		locales.ExtOutdatedNotice(),
		"ExtStatusLine",
	}
	lastY := float32(0)
	for _, text := range texts {
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("notice %q not showing", text)
		}
		if r.X <= 550 || r.X+r.W > 1088 {
			t.Fatalf("notice %q x = %v..%v, want in the right column", text, r.X, r.X+r.W)
		}
		if r.Y <= lastY {
			t.Fatalf("notice %q top = %v, want below the previous notice %v", text, r.Y, lastY)
		}
		lastY = r.Y
	}
}
