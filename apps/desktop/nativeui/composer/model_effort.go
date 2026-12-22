package composer

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	effortActiveBg     = theme.Raised(theme.SurfaceCard)
	effortActiveBorder = s.LightDark(s.Transparent, s.Palette.Border)
)

func viewEffortSection(ts *theme.ThemeState, sp ModelPickerSpec) {
	k := sp.KeyPrefix
	ui.Dynamic(func() {
		levels := sp.Levels()
		if len(levels) == 0 {
			return
		}
		initIdx := max(0, slices.Index(levels, sp.Thinking()))
		selIdx := ui.NewSignal(initIdx)
		ui.Watch(sp.Thinking, func(cur, _ string) {
			if idx := slices.Index(levels, cur); idx >= 0 {
				selIdx.Set(idx)
			}
		})

		ui.Column().Key(k+"model-effort-section").Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space3, theme.Space3, theme.Space3), s.Gap(theme.Space2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(locales.ThinkingLevel()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.Text))
				ui.Spacer()
				ui.Text(func() string {
					idx := min(max(selIdx.Get(), 0), len(levels)-1)
					return thinkingDescLabel(levels[idx])
				}).Key(k+"effort-desc-text").
					Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})

			seg := ui.SegmentedBase(selIdx)
			seg.Group.Key(k+"thinking-segmented").Label(locales.ThinkingLevel()).
				Style(
					s.Width(s.Fill),
					s.Padding(theme.SpaceHalf),
					s.Gap(theme.SpaceHalf),
					s.Radius(theme.RadiusMD),
					s.Background(s.Palette.Surface),
					s.BorderWidth(1),
					s.BorderColor(theme.BorderSubtle),
				).
				OnChange(func() {
					idx := selIdx.Peek()
					if idx >= 0 && idx < len(levels) {
						sp.OnThinking(levels[idx])
					}
				})
			seg.Group.Children(func() {
				for i, lvl := range levels {
					idx := i
					level := lvl
					isActive := func() bool { return selIdx.Get() == idx }
					item := seg.Segment().Key(k+"effort:"+level).Label(thinkingLevelLabel(level)).
						Style(
							s.Grow(1),
							s.Height(theme.ControlMD),
							s.Padding(0, theme.Space1),
							s.Radius(theme.RadiusSM),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
							theme.RaisedHover(isActive),
							theme.RaisedLift(isActive),
							s.Background(func() s.Color {
								if isActive() {
									return effortActiveBg
								}
								return s.Transparent
							}),
							s.BorderWidth(func() float32 {
								if isActive() {
									return 1
								}
								return 0
							}),
							s.BorderColor(effortActiveBorder),
						)
					item.Children(func() {
						ui.Text(thinkingShortLabel(level)).Style(
							theme.Text(theme.TextSM),
							s.FontWeight(func() s.Weight {
								if isActive() {
									return s.Semibold
								}
								return s.Regular
							}),
							s.TextColor(func() s.Color {
								if isActive() {
									return s.Palette.Text
								}
								return s.Palette.TextMuted
							}),
							s.MaxLines(1),
						)
					})
				}
			})
		})
	})
}

func thinkingShortLabel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "off":
		return "Off"
	case "minimal":
		return "Min"
	case "low":
		return "Low"
	case "medium":
		return "Medium"
	case "high":
		return "High"
	case "xhigh":
		return "Xhigh"
	case "max":
		return "Max"
	default:
		return level
	}
}

func thinkingLevelLabel(level string) string {
	return locales.ThinkingLevelValue(thinkingShortLabel(level))
}

func thinkingDescLabel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "off":
		return locales.ThinkingOff()
	case "minimal":
		return locales.ThinkingMinimal()
	case "low":
		return locales.ThinkingLow()
	case "medium":
		return locales.ThinkingMedium()
	case "high":
		return locales.ThinkingHigh()
	case "xhigh":
		return locales.ThinkingXHigh()
	case "max":
		return locales.ThinkingMax()
	default:
		return level
	}
}
