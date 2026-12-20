package kit

import (
	"strings"
	"testing"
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
