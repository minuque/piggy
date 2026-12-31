package composer

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestRebuiltInputYieldsToAnInlineRename(t *testing.T) {
	for _, taken := range []bool{false, true} {
		ts, st, hub := benchComposer(t, 1)
		st.FocusTaken = func() bool { return taken }
		tt := ui.NewTester(func() { View(ts, st, hub, Actions{}) }, 900, 400)
		tt.Advance(time.Second)
		st.RefocusInput = true
		st.Multiline.Update(func(v bool) bool { return !v })
		tt.Advance(time.Second)
		if got := tt.Focused(locales.ComposerInputLabel()); got == taken {
			t.Fatalf("正在改名=%v：输入框重建后拿到焦点=%v，改名时不能抢走焦点，平时要还回来", taken, got)
		}
		tt.Close()
	}
}
