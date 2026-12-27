package kit

import (
	"strings"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestToastTimeout(t *testing.T) {
	base := 3 * time.Second
	if got := ToastTimeout(base, "Saved", ""); got != base {
		t.Fatalf("short text: got %v, want %v", got, base)
	}
	long := strings.Repeat("x", 140)
	if got, want := ToastTimeout(base, long, ""), base+2500*time.Millisecond; got != want {
		t.Fatalf("long text: got %v, want %v", got, want)
	}
	veryLong := strings.Repeat("x", 500)
	if got, want := ToastTimeout(base, veryLong, ""), base+4*time.Second; got != want {
		t.Fatalf("very long text: got %v, want %v", got, want)
	}
	if got := ToastTimeout(base, "Saved", strings.Repeat("y", 100)); got != base+1625*time.Millisecond {
		t.Fatalf("description counts: got %v", got)
	}
}

func TestErrorToastCopy(t *testing.T) {
	ts := theme.NewThemeState()
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		c := ui.Current()
		ctx = c
		ui.Effect(func() { ts.Apply(c) })
		ToastViewport(ts, nil, nil, nil)
	}, 1100, 720)

	ctx.AddToast(ui.Toast{ID: "err", Type: "error", Title: "BoomToast", Description: "detail line", Timeout: -1})
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	if err := tt.Click(locales.CommonCopy()); err != nil {
		t.Fatalf("click toast copy: %v", err)
	}
	if got, want := tt.Clipboard(), "BoomToast\ndetail line"; got != want {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}
}

func TestNoticeStackCloseDismisses(t *testing.T) {
	ts := theme.NewThemeState()
	items := ui.NewSignalFunc[[]ui.Toast](nil, nil)
	closed := ""
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		ui.ButtonBase().Label("Under").OnClick(func() { closed = "under" }).Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
		NoticeStack(ts, items, nil, nil, nil, func() string { return "CloseNotice" }, func(id string) { closed = id })
	}, 1100, 720)

	items.Set([]ui.Toast{{ID: "sess:a:complete", Type: "success", Title: "Done", Timeout: -1}})
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	r, ok := tt.Find("CloseNotice")
	if !ok {
		t.Fatalf("notice close not showing")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W - 2, Y: r.Y + 2})
	if closed != "sess:a:complete" {
		t.Fatalf("notice dismiss id = %q, want sess:a:complete", closed)
	}
}
