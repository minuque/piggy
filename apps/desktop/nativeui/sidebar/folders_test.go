package sidebar

import (
	"fmt"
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

func TestStuckHeaderHidesTheRowsUnderItOnGlass(t *testing.T) {
	st, tt := newFoldersView(t)
	st.showing = func() bool { return true }
	top, second := st.Rows[0].Key(), st.Rows[21].Key()
	if st.headerBg(top) != style.Transparent {
		t.Fatal("a header with nothing under it must let the glass through")
	}
	st.listScroll.ScrollTo(0, 60)
	tt.Advance(time.Second)
	tt.Frame()
	if st.headerBg(top) != theme.FrameBg {
		t.Fatal("the header stuck at the top must be opaque, or the sessions scrolling under it show through")
	}
	if st.headerBg(second) != style.Transparent {
		t.Fatal("only the stuck header may cover the glass")
	}
	st.listScroll.ScrollTo(0, 800)
	tt.Advance(time.Second)
	tt.Frame()
	if st.headerBg(top) != style.Transparent || st.headerBg(second) != theme.FrameBg {
		t.Fatal("the opaque background must move on to the header now stuck")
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
