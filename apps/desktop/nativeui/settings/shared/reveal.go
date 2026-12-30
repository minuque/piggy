package shared

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const revealHold = 2500 * time.Millisecond

type revealTarget struct {
	key string
	seq int
}

var (
	revealed     = ui.NewSignal(revealTarget{})
	revealCancel func()
	revealFade   = &ui.Transition{Animation: ui.Animation{Duration: theme.MotionSlow}, Colors: true}
)

func Reveal(rowKey string) {
	ClearReveal()
	seq := revealed.Peek().seq + 1
	revealed.Set(revealTarget{rowKey, seq})
	revealCancel = ui.Current().After(revealHold, ClearReveal)
}

func ClearReveal() {
	if revealCancel != nil {
		revealCancel()
		revealCancel = nil
	}
	revealed.Set(revealTarget{seq: revealed.Peek().seq})
}

func Revealed() string {
	return revealed.Get().key
}

func RevealedAt() (string, int) {
	t := revealed.Get()
	return t.key, t.seq
}

func Revealable(el ui.Element, rowKey string) {
	hit := func() int {
		if t := revealed.Get(); t.key == rowKey {
			return t.seq
		}
		return 0
	}
	el.Style(ui.Animate(revealFade), s.Background(func() s.Color {
		if hit() != 0 {
			return theme.AccentSubtle
		}
		return s.Transparent
	}))
	ui.Watch(hit, func(seq, _ int) {
		if seq != 0 {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, NearestContainer: true})
		}
	})
}
