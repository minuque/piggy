package kit

import (
	"image"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestElideMiddleKeepsTail(t *testing.T) {
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current() }, 400, 200)
	defer tt.Close()
	attr := s.Of(s.FontSize(13), s.NoWrap(true))
	mark := ctx.ShapeText(ellipsis, attr, 0).Width
	cases := []struct {
		full string
		tail int
		keep string
	}{
		{"/Users/dev/projects/piggy/apps/desktop/nativeui", PathTail("/Users/dev/projects/piggy/apps/desktop/nativeui"), "desktop/nativeui"},
		{"Quarterly-Report-2026-v3-final.pdf", FileTail("Quarterly-Report-2026-v3-final.pdf"), "v3-final.pdf"},
		{"INV-2026-10-0431-SETTLED", IDTail("INV-2026-10-0431-SETTLED", 12), "0431-SETTLED"},
	}
	for _, c := range cases {
		l := ctx.ShapeText(c.full, attr, 0)
		width := l.Width * 0.6
		got := elideMiddle(l, mark, width, c.tail)
		if !strings.HasSuffix(got, c.keep) || !strings.Contains(got, ellipsis) {
			t.Fatalf("%q at %.0f: got %q, want it cut in the middle ending in %q", c.full, width, got, c.keep)
		}
		if w := ctx.ShapeText(got, attr, 0).Width; w > width+0.5 {
			t.Fatalf("%q: %q is %.1f wide, more than %.1f", c.full, got, w, width)
		}
		if fits := elideMiddle(l, mark, l.Width+1, c.tail); fits != c.full {
			t.Fatalf("%q fits but became %q", c.full, fits)
		}
	}
}

func TestElideMiddleKeepsGraphemes(t *testing.T) {
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current() }, 400, 200)
	defer tt.Close()
	attr := s.Of(s.FontSize(13), s.NoWrap(true))
	mark := ctx.ShapeText(ellipsis, attr, 0).Width
	full := "项目👨‍👩‍👧‍👦家庭相册👍🏽备份目录/最终版.zip"
	l := ctx.ShapeText(full, attr, 0)
	for w := l.Width - 1; w > mark; w -= 3 {
		got := elideMiddle(l, mark, w, FileTail(full))
		if !utf8.ValidString(got) {
			t.Fatalf("invalid utf-8 at %.0f: %q", w, got)
		}
		for _, part := range strings.Split(got, ellipsis) {
			if strings.HasSuffix(part, "\u200d") || strings.HasPrefix(part, "\u200d") || strings.HasPrefix(part, "\U0001F3FD") {
				t.Fatalf("cut inside an emoji sequence at %.0f: %q", w, got)
			}
		}
	}
}

func paintedFrom(img *image.RGBA, left int) int {
	blank := img.RGBAAt(img.Rect.Dx()-1, img.Rect.Dy()-1)
	n := 0
	for y := range img.Rect.Dy() {
		for x := left; x < img.Rect.Dx(); x++ {
			if img.RGBAAt(x, y) != blank {
				n++
			}
		}
	}
	return n
}

func spillWhileResizing(t *testing.T, view func(full func() string)) int {
	t.Helper()
	worst := 0
	for _, full := range []string{
		"cd /g/AICode/piggy && go test ./apps/desktop/nativeui/... -run TestWorkbench -bench BenchmarkWorkbench -benchmem",
		"packages/gateway/src/domains/session/very/long/path/session-runtime.ts",
		"检查所有会话的流式输出并且逐个对比长命令省略效果以及窗口变窄之后的表现",
	} {
		width := ui.NewSignal(float32(700))
		tt := ui.NewTester(func() {
			ui.Row().Style(s.Width(width.Get), s.Height(40)).Children(func() {
				view(func() string { return full })
			})
		}, 900, 60)
		tt.Advance(1700 * time.Millisecond)
		for _, next := range []float32{500, 650, 300, 120, 60, 20, 4, 400, 40} {
			width.Set(next)
			tt.Frame()
			worst = max(worst, paintedFrom(tt.Image(), int(next)+1))
		}
		tt.Close()
	}
	return worst
}

func shimmerFont() s.Attr { return s.FontSize(13) }

func TestLongTextStaysInItsShimmerRowWhileResizing(t *testing.T) {
	if n := spillWhileResizing(t, func(full func() string) {
		ShimmerLayers(func() bool { return true }, func(masked bool) {
			MiddleTextInShimmer(masked, full, SmartTail, shimmerFont).Style(s.Grow(0))
		}, s.Grow(1), s.MinWidth(0))
	}); n > 0 {
		t.Fatalf("a running row painted %d pixels past its edge as the window narrowed", n)
	}
	if n := spillWhileResizing(t, func(full func() string) {
		MiddleTextFunc(full, SmartTail, shimmerFont).Style(s.Grow(0))
	}); n > 0 {
		t.Fatalf("a middle-cut text painted %d pixels past its box as the window narrowed", n)
	}
}

func TestMaskedCopyHasNoClipOfItsOwn(t *testing.T) {
	if n := spillWhileResizing(t, func(full func() string) {
		MiddleTextInShimmer(true, full, SmartTail, shimmerFont).Style(s.Grow(0))
	}); n == 0 {
		t.Fatal("the shimmering copy clips itself inside the mask: mygo then rasterizes the mask on the CPU for every running row on every frame, and scrolling many running tools drops to about 30 fps")
	}
}
