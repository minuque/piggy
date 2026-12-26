package sidebar

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const testSidebarWidth = 272

func newFoldersView(t *testing.T) (*State, *ui.Tester) {
	t.Helper()
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	var metas []gateway.SessionMetadata
	for p := range 3 {
		cwd := fmt.Sprintf(`C:\work\project-%d`, p)
		st.ExpandedFolders[session.ProjectName(cwd)] = true
		for i := range 20 {
			metas = append(metas, gateway.SessionMetadata{ID: fmt.Sprintf("s-%d-%d", p, i), SessionName: fmt.Sprintf("会话 %d-%d", p, i), Cwd: cwd, UpdatedAt: int64(9000 - p*100 - i)})
		}
	}
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: metas})
	st.Rebuild(hub)
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(testSidebarWidth), style.Height(style.Fill)).Children(func() { View(ts, st, hub, Actions{}) })
	}, 400, 500)
	t.Cleanup(tt.Close)
	tt.Frame()
	return st, tt
}

func TestSessionsAreCutOffUnderTheStuckHeader(t *testing.T) {
	st, tt := newFoldersView(t)
	top := func() float32 {
		row, _ := tt.Find("project-0")
		return row.Y
	}()
	if st.listClip().IsSet() {
		t.Fatal("the list must show whole before it scrolls")
	}
	for _, step := range []struct {
		y      float32
		header string
	}{{60, "project-0"}, {800, "project-1"}} {
		st.listScroll.ScrollTo(0, step.y)
		tt.Advance(time.Second)
		tt.Frame()
		found := 0
		for _, info := range tt.AccessAll() {
			if info.Bounds.Y >= top+rowHeight-0.5 || info.Bounds.Y+info.Bounds.H <= top+0.5 {
				continue
			}
			if strings.HasPrefix(info.Name, "会话 ") && info.Bounds.Y < top+rowHeight-0.5 {
				t.Fatalf("scrolled to %v, %q shows through the stuck header at %v", step.y, info.Name, info.Bounds)
			}
			if info.Name == step.header {
				found++
			}
		}
		if found == 0 {
			t.Fatalf("scrolled to %v, the header %q must stay at the top", step.y, step.header)
		}
	}
}

func TestStuckHeaderScrollsAndCollapsesItsFolder(t *testing.T) {
	st, tt := newFoldersView(t)
	st.listScroll.ScrollTo(0, 60)
	tt.Advance(time.Second)
	tt.Frame()
	header, ok := tt.Find("project-0")
	if !ok {
		t.Fatal("stuck header not found")
	}
	tt.Wheel(header.Center(), 0, 100, false, 0)
	tt.Advance(time.Second)
	tt.Frame()
	if y := ui.Untrack(st.listScroll.Y); y <= 60 {
		t.Fatalf("the wheel over the stuck header must scroll the list, still at %v", y)
	}
	tt.ClickAt(header.Center())
	tt.Advance(time.Second)
	tt.Frame()
	if !st.IsCollapsed("project-0") {
		t.Fatal("clicking the stuck header must collapse its folder")
	}
}

func TestSessionRowsStayClearOfTheScrollbar(t *testing.T) {
	_, tt := newFoldersView(t)
	row, ok := tt.Find("会话 0-0")
	if !ok {
		t.Fatal("session row not found")
	}
	thumbLeft := testSidebarWidth - float32(contentInset) + scrollGutter - (theme.ScrollTrack+4)/2
	if right := row.X + row.W; right > thumbLeft {
		t.Fatalf("session row ends at %v, under the scrollbar thumb at %v", right, thumbLeft)
	}
	if want := float32(testSidebarWidth - contentInset); row.X+row.W < want-0.5 {
		t.Fatalf("session row ends at %v, want it to reach the sidebar's content edge %v", row.X+row.W, want)
	}
}
