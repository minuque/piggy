package transcript

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	scrollGlide = ui.Animation{Duration: theme.MotionSlow, Ease: kit.ChatEase}
	flashFrames = []ui.Keyframe{
		{Value: 0},
		{At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
		{At: 900 * time.Millisecond, Value: 1},
		{At: 1600 * time.Millisecond, Value: 0, Ease: ui.EaseInOut},
	}
)

type pendingGlide struct {
	id    string
	end   bool
	align style.Alignment
}

func (s *State) ScrollToEnd() {
	s.startGlide(s.activePane, pendingGlide{end: true, align: style.End})
}

func (s *State) ListFocused() bool {
	return s.activePane.listEl != nil && s.activePane.listEl.Focused()
}

func (s *State) stickToEnd() {
	p := s.activePane
	if p.listEl == nil || p.listEl.AtEnd() {
		return
	}
	ui.Flush()
	p.listEl.ScrollToEnd()
}

func newUserRowsAtEnd(prev, next []*RowSlot) bool {
	known := make(map[*RowSlot]struct{}, len(prev))
	for _, sl := range prev {
		known[sl] = struct{}{}
	}
	for i := len(next) - 1; i >= 0; i-- {
		sl := next[i]
		if sl.Role == "turn-tail" || sl.Role == "history-older" || sl.Role == "side-context" {
			continue
		}
		if _, ok := known[sl]; ok {
			return false
		}
		if sl.Role == "user" {
			return true
		}
	}
	return false
}

func (s *State) glideTo(i int, align style.Alignment) {
	p := s.activePane
	if i >= 0 && i < len(p.RowsSig.Peek()) {
		s.startGlide(p, pendingGlide{id: p.RowsSig.Peek()[i].ID, align: align})
	}
}

func (s *State) startGlide(p *SessionPane, g pendingGlide) {
	if p.listEl == nil {
		return
	}
	ui.Flush()
	i := p.glideRow(g)
	if i < 0 {
		return
	}
	first, last := p.listEl.Visible()
	span := max(1, last-first)
	switch {
	case i >= last+span:
		p.listEl.ScrollTo(i-span, style.End)
	case i < first-span:
		p.listEl.ScrollTo(i+span, style.Start)
	default:
		p.glide = nil
		p.listEl.ScrollTo(i, g.align, scrollGlide)
		return
	}
	p.glide = &g
}

func (p *SessionPane) glideRow(g pendingGlide) int {
	if g.end {
		return len(p.RowsSig.Peek()) - 1
	}
	return slices.IndexFunc(p.RowsSig.Peek(), func(sl *RowSlot) bool { return sl.ID == g.id })
}

const loadOlderDelay = 200 * time.Millisecond

func (p *SessionPane) stopLoadOlderTimer() {
	if p.loadOlderTimer != nil {
		p.loadOlderTimer.Stop()
		p.loadOlderTimer = nil
	}
}

func (s *State) canAutoLoadOlder(p *SessionPane) bool {
	if s.hub == nil || s.OlderLoading.Peek() || p.listEl == nil {
		return false
	}
	if p.listEl.ContentHeight() <= p.listEl.Size().Peek().Height+0.5 {
		return false
	}
	return slices.ContainsFunc(p.slots, func(sl *RowSlot) bool { return sl.Role == "history-older" })
}

func (s *State) noteTopScroll(p *SessionPane, first int) {
	if first > 0 {
		p.loadOlderDone = false
	}
	if first > 0 || !s.canAutoLoadOlder(p) {
		p.stopLoadOlderTimer()
		return
	}
	if p.loadOlderDone || p.loadOlderTimer != nil {
		return
	}
	hub := s.hub
	p.loadOlderTimer = time.AfterFunc(loadOlderDelay, func() {
		hub.RunUI(func() {
			p.loadOlderTimer = nil
			if p.listEl == nil || s.activePane != p {
				return
			}
			first, _ := p.listEl.Visible()
			if first > 0 || !s.canAutoLoadOlder(p) {
				return
			}
			p.loadOlderDone = true
			s.LoadOlder(hub)
		})
	})
}

func (s *State) afterFrame(p *SessionPane) {
	if p.listEl == nil || s.activePane != p {
		return
	}
	first, last := p.listEl.Visible()
	p.visible.Set([2]int{first, last})
	s.noteTopScroll(p, first)
	s.keepRevealed(p)
	s.applyPendingQuote(p)
	g := p.glide
	if g == nil {
		return
	}
	p.glide = nil
	if i := p.glideRow(*g); i >= 0 {
		p.listEl.ScrollTo(i, g.align, scrollGlide)
	}
}

func (p *SessionPane) listOverflows(rootSize ui.Reader[ui.Size], bottomInset func() float32) bool {
	if p.listEl == nil {
		return false
	}
	innerH := rootSize.Peek().Height - 32 - ui.Untrack(bottomInset)
	return innerH > 0 && p.listEl.ContentHeight() > innerH+0.5
}

func rowEnterAttr(p *SessionPane, sl *RowSlot, rootSize ui.Reader[ui.Size], bottomInset func() float32) style.Attr {
	fade := style.Of(ui.Animate(kit.RowFadeTx), style.Enter(style.Opacity(0)))
	if p.listOverflows(rootSize, bottomInset) {
		return fade
	}
	if c := ui.Current(); c != nil && ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
		return fade
	}
	switch sl.Role {
	case "event", "system", "history-older", "side-context":
		return fade
	case "task", "shell", "extension", "ask", "genui":
		return style.Of(ui.Animate(kit.RowEnterTx), style.Enter(style.Opacity(0), style.Y(8), style.Scale(0.99)))
	default:
		return style.Of(ui.Animate(kit.RowEnterTx), style.Enter(style.Opacity(0), style.Y(6)))
	}
}

func viewRowEntry(p *SessionPane, sl *RowSlot, rootSize ui.Reader[ui.Size], bottomInset func() float32, content func()) {
	if !sl.animateEnter {
		ui.Box().Style(style.Width(style.Fill)).Children(content)
		return
	}
	ui.Box().Style(style.Width(style.Fill), rowEnterAttr(p, sl, rootSize, bottomInset)).Children(content)
}

func (s *State) flashRow(p *SessionPane, id string) {
	if p.flash == nil || id == "" {
		return
	}
	p.flashID.Set(id)
	p.flash.Jump(0)
	p.flash.Play(flashFrames, ui.KeyframeOptions{Delay: scrollGlide.Duration, NonMotion: true})
}

func viewRowFlash(ts *theme.ThemeState, p *SessionPane, sl *RowSlot) {
	ui.Show(func() bool { return p.flashID.Get() == sl.ID }, func() {
		ui.Row().Style(
			style.Position(style.Absolute),
			style.Left(0),
			style.Right(0),
			style.Top(-6),
			style.Bottom(-6),
			style.Justify(style.Center),
		).PassThrough(true).Children(func() {
			ui.Box().Style(
				style.MaxWidth(func() float32 {
					if w := ts.ChatMaxWidth.Get(); w > 0 {
						return w + 24
					}
					return 1e6
				}),
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Radius(theme.RadiusLG),
				style.Background(theme.AccentSubtle),
				ui.LiveOpacity(p.flash),
			)
		})
	})
}
