package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ShortcutTooltip(ts *ThemeState, anchor ui.Element, label, keys func() string) ui.Element {
	ui.TooltipBase(anchor, label, func(tip ui.Element) {
		tip.Style(tooltipStyle(ts.FontPx(12)), s.Direction(s.Horizontal), s.Gap(10), s.Align(s.Center))
		ui.Text(label())
		if k := keys(); k != "" {
			ui.Text(k).Style(s.FontSize(ts.FontPx(11)), s.TextColor(s.Palette.TextMuted))
		}
	})
	return anchor
}
