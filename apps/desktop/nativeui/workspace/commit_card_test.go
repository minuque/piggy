package workspace

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestCommitCardStaysWhilePointerIsInIt(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub, _ := loadHub(&loadClient{})
	st := NewState()
	st.CommitsOpen.Set(true)
	st.GitCommits.Set([]gateway.GitCommit{{Hash: "a1", ShortHash: "a1", Subject: "subject line", Body: "full body"}})
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			ui.Box().Style(style.Width(300)).Children(func() {
				viewCommitsDrawer(ts, st, hub, Actions{}, func() float32 { return 600 })
			})
		})
	}, 900, 600)
	defer tt.Close()

	hover := func(text string) {
		t.Helper()
		if err := tt.Hover(text); err != nil {
			t.Fatal(err)
		}
	}
	row, ok := tt.Find("subject line")
	if !ok {
		t.Fatal("提交行没有显示")
	}
	rowY := row.Y + row.H/2
	hover("subject line")
	tt.Advance(commitTipDelay / 2)
	if tt.HasText("full body") {
		t.Fatal("悬停不够久时不能弹出")
	}
	tt.Advance(commitTipDelay)
	if !tt.HasText("full body") {
		t.Fatalf("悬停后要显示提交说明: %v", tt.Texts())
	}
	hover("full body")
	tt.Advance(time.Second)
	if !tt.HasText("full body") {
		t.Fatal("鼠标移进卡片后要保持显示")
	}
	tt.MoveTo(ui.Point{X: 890, Y: 590})
	tt.Advance(time.Second)
	if tt.HasText("full body") {
		t.Fatal("鼠标离开后要关闭")
	}
	hover("subject line")
	tt.Advance(2 * commitTipDelay)
	tt.ClickAt(ui.Point{X: 40, Y: rowY})
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("full body") || st.GitCommit.Peek() != "a1" {
		t.Fatal("点击提交后要选中并关闭卡片")
	}
}
