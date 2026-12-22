package kit

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type NumberMotion struct {
	roll  ui.ContentTransition
	width *ui.Transition
}

var (
	NumberPushed = numberMotion(ui.Smooth)
	NumberQuick  = numberMotion(ui.Animation{Duration: theme.MotionSlow, Ease: ChatEase})

	numberFade = ui.ContentTransition{Animation: ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut}}

	numberPattern = regexp.MustCompile(`-?\d+(?:\.\d+)?`)
)

func numberMotion(a ui.Animation) NumberMotion {
	return NumberMotion{
		roll:  ui.ContentTransition{Numeric: true, Animation: a},
		width: &ui.Transition{Animation: a, Width: true},
	}
}

func (m NumberMotion) EaseWidth() style.Attr {
	return style.Of(style.NoWrap(true), ui.Animate(m.width))
}

func NumberText(m NumberMotion, text func() string, attrs ...style.Attr) ui.Element {
	var el ui.Element
	shown := ""
	el = ui.Text(func() string {
		next := text()
		if el.Valid() && next != shown {
			if !reduceMotion() && numberRolls(shown, next) {
				el.ContentTransition(m.roll)
			} else {
				el.ContentTransition(numberFade)
			}
		}
		shown = next
		return next
	})
	return el.Style(attrs...).Style(style.FontFeatures("tnum")).ContentTransition(m.roll)
}

func LiveNumberText[L ui.BoolValue](m NumberMotion, text func() string, live L, attrs ...style.Attr) ui.Element {
	return ShimmerRow(live, func() {
		NumberText(m, text, attrs...)
	}, style.MinWidth(0))
}

func numberRolls(prev, next string) bool {
	if numberPattern.ReplaceAllString(prev, "#") != numberPattern.ReplaceAllString(next, "#") {
		return false
	}
	return !wordsShift(prev, next) && trend(prev, next) == rolledTrend(prev, next)
}

func wordsShift(prev, next string) bool {
	a, b := []rune(prev), []rune(next)
	for k := 1; k <= max(len(a), len(b)); k++ {
		var x, y rune
		if k <= len(a) {
			x = a[len(a)-k]
		}
		if k <= len(b) {
			y = b[len(b)-k]
		}
		if x != y && (unicode.IsLetter(x) || unicode.IsLetter(y)) {
			return true
		}
	}
	return false
}

func trend(prev, next string) int {
	a, b := numberPattern.FindAllString(prev, -1), numberPattern.FindAllString(next, -1)
	for i := range min(len(a), len(b)) {
		x, _ := strconv.ParseFloat(a[i], 64)
		y, _ := strconv.ParseFloat(b[i], 64)
		if c := cmp.Compare(y, x); c != 0 {
			return c
		}
	}
	return 0
}

func rolledTrend(prev, next string) int {
	joined := func(s string) (float64, error) {
		return strconv.ParseFloat(strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' || r == '.' || r == '-' {
				return r
			}
			return -1
		}, s), 64)
	}
	x, errX := joined(prev)
	y, errY := joined(next)
	if errX != nil || errY != nil {
		return 1
	}
	return cmp.Compare(y, x)
}
