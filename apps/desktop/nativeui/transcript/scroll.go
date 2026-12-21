package transcript

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var scrollGlide = ui.Animation{
	Duration: 320 * time.Millisecond,
	Ease:     ui.CubicBezier(0.1991947, 0.0106445, 0.2792094, 0.9102539),
}

type pendingGlide struct {
	id    string
	end   bool
	align style.Alignment
}

func (s *State) ScrollToEnd() {
	s.startGlide(pendingGlide{end: true, align: style.End})
}

func (s *State) glideTo(i int, align style.Alignment) {
	if i >= 0 && i < len(s.RowsSig.Peek()) {
		s.startGlide(pendingGlide{id: s.RowsSig.Peek()[i].ID, align: align})
	}
}

func (s *State) startGlide(g pendingGlide) {
	if s.listEl == nil {
		return
	}
	ui.Flush()
	i := s.glideRow(g)
	if i < 0 {
		return
	}
	first, last := s.listEl.Visible()
	span := max(1, last-first)
	switch {
	case i >= last+span:
		s.listEl.ScrollTo(i-span, style.End)
	case i < first-span:
		s.listEl.ScrollTo(i+span, style.Start)
	default:
		s.glide = nil
		s.listEl.ScrollTo(i, g.align, scrollGlide)
		return
	}
	s.glide = &g
}

func (s *State) glideRow(g pendingGlide) int {
	if g.end {
		return len(s.RowsSig.Peek()) - 1
	}
	return slices.IndexFunc(s.RowsSig.Peek(), func(sl *RowSlot) bool { return sl.ID == g.id })
}

func (s *State) afterFrame() {
	if s.listEl == nil {
		return
	}
	first, last := s.listEl.Visible()
	s.visible.Set([2]int{first, last})
	g := s.glide
	if g == nil {
		return
	}
	s.glide = nil
	if i := s.glideRow(*g); i >= 0 {
		s.listEl.ScrollTo(i, g.align, scrollGlide)
	}
}
