package workspace

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestTreeSlideLaysOutReaderOnce(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Cwd.Set("/w/piggy")
	st.OpenFile(hub, "docs/a.md", 0)
	st.FileContent.Set(&gateway.FileTextResponse{Content: "body " + strings.Repeat("word ", 400)})
	st.FileLoading.Set(false)
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { Body(ts, st, hub, Actions{}) }, 1200, 800)
	defer tt.Close()
	tt.Advance(time.Second)
	reader := func() ui.Rect {
		r, ok := tt.Find("body " + strings.TrimSpace(strings.Repeat("word ", 400)))
		if !ok {
			t.Fatal("missing reader")
		}
		return r
	}
	for _, open := range []bool{false, true} {
		st.TreeOpen.Set(open)
		tt.Frame()
		start := reader()
		for range 30 {
			tt.Frame()
			if now := reader(); max(now.W-start.W, start.W-now.W) > 1 {
				t.Fatalf("目录树滑动期间正文要按终点宽度只排版一次：open=%v start=%v now=%v", open, start.W, now.W)
			}
		}
	}
}
