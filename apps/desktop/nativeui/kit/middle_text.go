package kit

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const ellipsis = "…"

var cutTipPlacement = ui.Placement{Side: ui.SideTop, Align: style.Start, Offset: 4}

func CutTip(el ui.Element) ui.Element {
	return el.TooltipTruncated().TooltipPlacement(cutTipPlacement)
}

func MiddleText(full string, tailStart int, font func() style.Attr, look ...style.Attr) ui.Element {
	return MiddleTextFunc(func() string { return full }, func(string) int { return tailStart }, font, look...)
}

func MiddleTextFunc(full func() string, tail func(string) int, font func() style.Attr, look ...style.Attr) ui.Element {
	return middleTextFunc(full, tail, font, true, true, look...)
}

func MiddleTextInShimmer(masked bool, full func() string, tail func(string) int, font func() style.Attr, look ...style.Attr) ui.Element {
	return middleTextFunc(full, tail, font, false, !masked, look...)
}

func middleTextFunc(full func() string, tail func(string) int, font func() style.Attr, withTip, clipped bool, look ...style.Attr) ui.Element {
	c := ui.Current()
	value := ui.NewMemo(full)
	measure := ui.NewMemo(func() style.Attr { return style.Of(font(), style.NoWrap(true)) })
	shaped := ui.NewMemo(func() *ui.TextLayout { return c.ShapeText(value.Get(), measure.Get(), 0) })
	box := ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Width(func() float32 { return shaped.Get().Width + 1 }))
	if clipped {
		box.Style(style.Overflow(style.ClipX))
	}
	size := box.Size()
	mark := ui.NewMemo(func() float32 { return c.ShapeText(ellipsis, measure.Get(), 0).Width })
	shown := ui.NewMemo(func() string {
		v := value.Get()
		return elideMiddle(shaped.Get(), mark.Get(), size.Get().Width, tail(v))
	})
	box.Children(func() {
		ui.Text(shown.Get).Style(style.Dynamic(measure.Get)).Style(look...).Label(value.Get)
	})
	if withTip {
		box.Tooltip(func() string {
			if v := value.Get(); shown.Get() != v {
				return v
			}
			return ""
		}).TooltipPlacement(cutTipPlacement)
	}
	return box
}

func SmartTail(v string) int {
	if strings.ContainsAny(v, `/\`) && !strings.ContainsAny(v, " \t") {
		return PathTail(v)
	}
	return utf8.RuneCountInString(v)
}

func elideMiddle(l *ui.TextLayout, mark, width float32, tailStart int) string {
	full := string(l.Runes)
	if width <= 0 || l.Width <= width {
		return full
	}
	n := len(l.Runes)
	tailStart = min(max(tailStart, 0), n)
	x := func(i int) float32 {
		cx, _, _ := l.Caret(i)
		return cx
	}
	tail := tailStart
	for tail < n && l.Width-x(tail)+mark > width {
		tail = l.NextBoundary(tail)
	}
	fits := func(head, tail int) bool { return x(head)+mark+l.Width-x(tail) <= width }
	head := 0
	for grew := true; grew; {
		grew = false
		if next := l.NextBoundary(head); next <= tail && fits(next, tail) {
			head, grew = next, true
		}
		if prev := l.PreviousBoundary(tail); prev >= head && prev < tail && fits(head, prev) {
			tail, grew = prev, true
		}
	}
	if head == 0 && tail == n {
		return ellipsis
	}
	return strings.TrimRight(string(l.Runes[:head]), " ") + ellipsis + string(l.Runes[tail:])
}

func PathTail(p string) int {
	p = strings.TrimRight(p, `/\`)
	cut := strings.LastIndexAny(p, `/\`)
	if cut > 0 {
		if prev := strings.LastIndexAny(p[:cut], `/\`); prev >= 0 {
			cut = prev
		}
	}
	return utf8.RuneCountInString(p[:max(cut, 0)])
}

func FileTail(name string) int {
	n := utf8.RuneCountInString(name)
	keep := n - 10
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		keep = min(keep, utf8.RuneCountInString(name[:dot]))
	}
	return max(keep, 0)
}

func IDTail(id string, keep int) int {
	return max(utf8.RuneCountInString(id)-keep, 0)
}
