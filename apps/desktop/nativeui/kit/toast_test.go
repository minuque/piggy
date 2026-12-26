package kit

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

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

func TestToastViewportTopCenter(t *testing.T) {
	ts := theme.NewThemeState()
	var ctx *ui.Context
	under := 0
	acted := false
	tt := ui.NewTester(func() {
		c := ui.Current()
		ctx = c
		ui.Effect(func() { ts.Apply(c) })
		ToastViewport(ts, nil, nil, nil)
		ui.Button("UnderBtn").Style(s.Position(s.Absolute), s.Left(10), s.Top(60), s.Width(120), s.Height(30)).OnClick(func() { under++ })
	}, 1100, 720)

	centered := func(title string) ui.Rect {
		row, ok := tt.Find(title)
		if !ok {
			t.Fatalf("toast %q not showing", title)
		}
		for _, n := range tt.AccessAll() {
			if n.Name != title || n.Role == ui.RoleStatus {
				continue
			}
			center := n.Bounds.X + n.Bounds.W/2 - (theme.IconMD+theme.Space2)/2
			if math.Abs(float64(center)-550) > 1 {
				t.Fatalf("toast %q center x = %v, want window center 550 (rect %v)", title, center, n.Bounds)
			}
			return row
		}
		t.Fatalf("toast %q shows no title", title)
		return row
	}

	wide := strings.Repeat("WideToast ", 6)
	ctx.AddToast(ui.Toast{ID: "wide", Title: wide, Timeout: time.Second})
	ctx.AddToast(ui.Toast{ID: "short", Title: "ShortB", Timeout: -1})
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	top := centered(wide)
	if math.Abs(float64(top.Y-54)) > 1 {
		t.Fatalf("wide toast top = %v, want 54", top.Y)
	}
	centered("ShortB")

	for range 10 {
		tt.Advance(100 * time.Millisecond)
		centered("ShortB")
	}
	if _, ok := tt.Find(wide); ok {
		t.Fatalf("wide toast still showing after its timeout")
	}
	if got := centered("ShortB"); math.Abs(float64(got.Y-54)) > 1 {
		t.Fatalf("short toast top after wide closed = %v, want 54", got.Y)
	}

	tt.ClickAt(ui.Point{X: 70, Y: 75})
	if under != 1 {
		t.Fatalf("click left of the toast hit under %d times, want 1", under)
	}

	ctx.AddToast(ui.Toast{ID: "timed", Title: "TimedToast", Timeout: 800 * time.Millisecond})
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	tt.MoveTo(centered("TimedToast").Center())
	tt.Advance(2 * time.Second)
	if !tt.HasText("TimedToast") {
		t.Fatalf("timed toast closed while the pointer rests on it")
	}
	tt.MoveTo(ui.Point{X: 100, Y: 400})
	tt.Advance(2 * time.Second)
	if tt.HasText("TimedToast") {
		t.Fatalf("timed toast stays after the pointer leaves and its time runs out")
	}

	ctx.AddToast(ui.Toast{ID: "action", Title: "ActionToast", Timeout: -1, Action: "UndoProbe", OnAction: func() { acted = true }})
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	if err := tt.Click("UndoProbe"); err != nil {
		t.Fatalf("click toast action: %v", err)
	}
	if !acted {
		t.Fatalf("toast action did not run")
	}
}

func TestNoticeStackTopRight(t *testing.T) {
	ts := theme.NewThemeState()
	items := ui.NewSignalFunc[[]ui.Toast](nil, nil)
	acted := false
	closed := ""
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		NoticeStack(ts, items, nil, nil, nil, func() string { return "Close" }, func(id string) {
			closed = id
			items.Update(func(list []ui.Toast) []ui.Toast {
				next := make([]ui.Toast, 0, len(list))
				for _, it := range list {
					if it.ID != id {
						next = append(next, it)
					}
				}
				return next
			})
		})
	}, 1100, 720)

	items.Set([]ui.Toast{{
		ID:          "sess:a:input",
		Type:        "warning",
		Title:       "InputNeeded",
		Description: "Answer the question",
		Timeout:     -1,
		Action:      "ViewSession",
		OnAction:    func() { acted = true },
	}})
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	r, ok := tt.Find("InputNeeded")
	if !ok {
		t.Fatalf("corner notice not showing")
	}
	if r.X < 550 || r.X+r.W > 1088 {
		t.Fatalf("notice title x = %v..%v, want in the right column", r.X, r.X+r.W)
	}
	if r.Y < 54 {
		t.Fatalf("notice top = %v, want below the top inset", r.Y)
	}
	if err := tt.Click("ViewSession"); err != nil {
		t.Fatalf("click notice action: %v", err)
	}
	if !acted {
		t.Fatalf("notice action did not run")
	}
	if closed != "sess:a:input" {
		t.Fatalf("notice dismiss id = %q", closed)
	}
	tt.Frame()
	if tt.HasText("InputNeeded") {
		t.Fatalf("corner notice stays after its action")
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

func TestNoticeStackPositions(t *testing.T) {
	ts := theme.NewThemeState()
	items := ui.NewSignalFunc[[]ui.Toast](nil, nil)
	pos := ui.NewSignal("bottom-left")
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		NoticeStack(ts, items, pos, nil, nil, func() string { return "Close" }, nil)
	}, 1100, 720)

	items.Set([]ui.Toast{{ID: "sess:pos", Type: "success", Title: "PosCard", Timeout: -1}})
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	r, ok := tt.Find("PosCard")
	if !ok {
		t.Fatalf("bottom-left notice not showing")
	}
	if r.X > 360 || r.Y < 500 {
		t.Fatalf("bottom-left rect = %v, want left-bottom area", r)
	}

	pos.Set("bottom-right")
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	r, ok = tt.Find("PosCard")
	if !ok {
		t.Fatalf("bottom-right notice not showing")
	}
	if r.X < 550 || r.Y < 500 {
		t.Fatalf("bottom-right rect = %v, want right-bottom area", r)
	}

	pos.Set("top-left")
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	r, ok = tt.Find("PosCard")
	if !ok {
		t.Fatalf("top-left notice not showing")
	}
	if r.X > 360 || r.Y < 54 || r.Y > 200 {
		t.Fatalf("top-left rect = %v, want left-top area", r)
	}
}

func TestNoticeStackCollapsesAndExpandsOnHover(t *testing.T) {
	for _, corner := range []string{"top-right", "bottom-right"} {
		t.Run(corner, func(t *testing.T) {
			ts := theme.NewThemeState()
			items := ui.NewSignalFunc[[]ui.Toast](nil, nil)
			pos := ui.NewSignal(corner)
			tt := ui.NewTester(func() {
				c := ui.Current()
				ui.Effect(func() { ts.Apply(c) })
				NoticeStack(ts, items, pos, nil, nil, func() string { return "Close" }, func(id string) {
					items.Update(func(list []ui.Toast) []ui.Toast {
						return slices.DeleteFunc(slices.Clone(list), func(it ui.Toast) bool { return it.ID == id })
					})
				})
			}, 1100, 720)
			defer tt.Close()

			var list []ui.Toast
			for _, id := range []string{"A", "B", "C", "D"} {
				list = append(list, ui.Toast{ID: id, Title: "Notice" + id, Description: "body", Timeout: -1, Action: "Open" + id})
				items.Set(list)
				tt.Frame()
				tt.Advance(600 * time.Millisecond)
			}
			rect := func(label string) ui.Rect {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("%s not found", label)
				}
				return r
			}
			spread := func(a, b string) float64 {
				return math.Abs(float64(rect(a).Y - rect(b).Y))
			}
			if got := spread("OpenD", "OpenC"); got > 16 {
				t.Fatalf("collapsed offset = %v, want a small peek", got)
			}
			front := rect("OpenD")
			tt.MoveTo(ui.Point{X: front.X - 40, Y: front.Y + front.H/2})
			tt.Advance(600 * time.Millisecond)
			if got := spread("OpenD", "OpenC"); got < 40 {
				t.Fatalf("expanded offset = %v, want separate cards", got)
			}
			if moved := math.Abs(float64(rect("OpenD").Y - front.Y)); moved > 1 {
				t.Fatalf("newest card moved %v on expand", moved)
			}
			c, d := rect("OpenC"), rect("OpenD")
			tt.MoveTo(ui.Point{X: d.X - 40, Y: (c.Y + c.H/2 + d.Y + d.H/2) / 2})
			tt.Advance(600 * time.Millisecond)
			if got := spread("OpenD", "OpenC"); got < 40 {
				t.Fatalf("stack collapsed with the pointer between cards")
			}
			if err := tt.Click("OpenB"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(600 * time.Millisecond)
			if tt.HasText("NoticeB") || !tt.HasText("NoticeA") {
				t.Fatalf("action must dismiss only its own card: %q", tt.Texts())
			}
			tt.MoveTo(ui.Point{X: 20, Y: 360})
			tt.Advance(600 * time.Millisecond)
			if got := spread("OpenD", "OpenC"); got > 16 {
				t.Fatalf("stack stays open after leaving: %v", got)
			}
		})
	}
}
