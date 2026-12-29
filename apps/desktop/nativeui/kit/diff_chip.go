package kit

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func DiffChip[V ui.StringValue](ts *theme.ThemeState, text V, fg, bg s.Color) {
	diffChipBox(bg, func() {
		ui.Text(text).Style(diffChipText(ts, fg))
	})
}

func diffChipBox(bg s.Color, content func()) {
	ui.Box().Style(
		s.Padding(theme.SpaceHalf, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.Background(bg),
		s.NoShrink(true),
	).Children(content)
}

func diffChipText(ts *theme.ThemeState, fg s.Color) s.Attr {
	return s.Of(
		s.Font(ts.BodyFont),
		s.FontSize(func() float32 { return max(11, ts.ProcessSize()-2) }),
		s.FontWeight(theme.WeightMedium),
		s.TextColor(fg),
	)
}

func DiffPair(ts *theme.ThemeState, added, removed func() int) {
	ui.Row().Style(s.Radius(theme.RadiusXS), s.Overflow(s.Clip), s.NoShrink(true)).Children(func() {
		diffPairSide(ts, "+", added, s.Palette.Success, theme.SuccessSubtle)
		diffPairSide(ts, "-", removed, s.Palette.Danger, theme.DangerSubtle)
	})
}

func diffPairSide(ts *theme.ThemeState, sign string, count func() int, fg, bg s.Color) {
	shown := CountTween(count)
	ui.Show(func() bool { return count() > 0 }, func() {
		ui.Box().Style(s.Padding(theme.SpaceHalf, theme.Space1), s.Background(bg), s.NoShrink(true)).Children(func() {
			ui.Text(func() string { return sign + strconv.Itoa(shown()) }).Style(
				diffChipText(ts, fg),
				s.FontFeatures("tnum"),
				s.NoWrap(true),
			)
		})
	})
}
