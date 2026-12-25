package dailynotes

import (
	"slices"
	"sort"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/richtext"
)

type layout []int

func layoutOf(list []richtext.Paragraph) layout {
	return layout{0}.extended(list, 0)
}

func (l layout) extended(list []richtext.Paragraph, spare int) layout {
	out := slices.Grow(slices.Clip(l), len(list)+spare)
	at := l[len(l)-1]
	for _, p := range list {
		at += runeLen(p) + 1
		out = append(out, at)
	}
	return out
}

func (l layout) spliced(at, end int, with []richtext.Paragraph) layout {
	rest := l[end+1:]
	out := l[:at+1].extended(with, len(rest))
	shift := out[len(out)-1] - l[end]
	for _, start := range rest {
		out = append(out, start+shift)
	}
	return out
}

func (l layout) paragraphAt(offset int) int {
	last := len(l) - 2
	return max(sort.Search(last, func(i int) bool { return l[i+1] > offset }), 0)
}

func (l layout) bounds(index int) (start, end int) {
	if index < 0 || index >= len(l)-1 {
		end = l[len(l)-1] - 1
		return end, end
	}
	return l[index], l[index+1] - 1
}

func (l layout) rangeOf(at, end int) (int, int) {
	if at >= end {
		return 0, 0
	}
	start, _ := l.bounds(at)
	_, stop := l.bounds(end - 1)
	return start, stop
}

func runeLen(p richtext.Paragraph) int {
	n := 0
	for _, r := range p.Runs {
		n += utf8.RuneCountInString(r.Text)
	}
	return n
}
