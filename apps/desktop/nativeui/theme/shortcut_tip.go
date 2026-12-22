package theme

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ShortcutEntry struct {
	Label func() string
	Keys  func() string
}

func ShortcutTooltip(ts *ThemeState, anchor ui.Element, label, keys func() string) ui.Element {
	return ShortcutTooltipEntries(ts, anchor, ShortcutEntry{Label: label, Keys: keys})
}

func ShortcutTooltipEntries(ts *ThemeState, anchor ui.Element, entries ...ShortcutEntry) ui.Element {
	desc := func() string {
		parts := make([]string, 0, len(entries))
		for _, entry := range entries {
			if entry.Label == nil {
				continue
			}
			if label := entry.Label(); label != "" {
				parts = append(parts, label)
			}
		}
		return strings.Join(parts, " · ")
	}
	ui.TooltipBase(anchor, desc, func(tip ui.Element) {
		tip.Style(tooltipStyle(ts.FontPx(12)), s.Direction(s.Vertical), s.Gap(Space1))
		for _, entry := range entries {
			ui.Row().Style(s.Direction(s.Horizontal), s.Gap(Space2), s.Align(s.Center)).Children(func() {
				if entry.Label != nil {
					ui.Text(entry.Label())
				}
				if entry.Keys != nil {
					if k := entry.Keys(); k != "" {
						ui.Text(k).Style(s.FontSize(ts.FontPx(TextXS)), s.TextColor(s.Palette.TextMuted))
					}
				}
			})
		}
	})
	return anchor
}
