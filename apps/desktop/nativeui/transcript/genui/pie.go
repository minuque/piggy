package genui

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	pieSize     float32 = 160
	pieHole     float32 = 0.58
	pieGapAngle         = 0.02
)

func viewPie(c Context, p chartProps) {
	values, total := p.values()[0], p.total()
	gap := pieGapAngle
	if len(values) == 1 {
		gap = 0
	}
	slices := chart.Pie(values, gap)
	share := func(i int) string {
		return strconv.FormatFloat(max(0, values[i])/total*100, 'f', 1, 64) + "%"
	}
	parts := make([]string, len(values))
	for i, label := range p.Labels {
		parts[i] = label + " " + p.format(values[i]) + " (" + share(i) + ")"
	}
	selected := ui.NewSignal(-1)
	ui.Row().Role(ui.RoleGroup).Label(p.label(c.Element.Alt)).Style(style.Width(style.Fill), style.Gap(theme.Space5), style.Align(style.Center), style.Wrap(true)).Children(func() {
		ring := ui.Box().Role(ui.RoleImage).Label(strings.Join(parts, ", ")).Style(style.Width(pieSize), style.Height(pieSize), style.NoShrink(true))
		ring.Draw(func(painter *ui.Painter, r ui.Rect) {
			th, active := painter.Theme(), ui.Untrack(selected.Get)
			for i, slice := range slices {
				if values[i] > 0 {
					color := th.Resolve(chartColor(i))
					if active >= 0 && active != i {
						color = color.Alpha(dimmed)
					}
					painter.FillPath(chart.Sector(r.X+r.W/2, r.Y+r.H/2, r.W/2*pieHole, r.W/2, slice), color)
				}
			}
		})
		ring.OnPointerMove(func(x, y float32) {
			i, ok := chart.SliceAt(slices, x-pieSize/2, y-pieSize/2, pieSize/2*pieHole, pieSize/2)
			if !ok {
				i = -1
			}
			selected.Set(i)
		})
		ring.OnHover(func(in bool) {
			if !in {
				selected.Set(-1)
			}
		})
		ui.Watch(selected.Get, func(_, _ int) { ring.Repaint() })
		ui.Column().Style(style.Grow(1), style.Width(narrowWidth), style.MinWidth(0), style.Gap(theme.SpaceHalf)).Children(func() {
			for i, label := range p.Labels {
				row := ui.Row().Style(
					style.Width(style.Fill),
					style.Padding(theme.SpaceHalf, theme.Space2),
					style.Gap(theme.Space2),
					style.Align(style.Center),
					style.Radius(theme.RadiusXS),
					style.Background(func() style.Color {
						if selected.Get() == i {
							return theme.HoverBg
						}
						return style.Transparent
					}),
				)
				row.OnHover(func(in bool) {
					if in {
						selected.Set(i)
					} else if selected.Peek() == i {
						selected.Set(-1)
					}
				})
				row.Children(func() {
					viewSwatch(chartColor(i))
					ui.Text(label).Style(theme.Text(theme.TextSM), style.LineHeight(theme.LineCompact), style.Grow(1), style.MinWidth(0))
					ui.Text(p.format(values[i])).Style(theme.Text(theme.TextSM), style.FontWeight(theme.WeightMedium), style.FontFeatures("tnum"), style.NoShrink(true))
					ui.Text(share(i)).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.TextAlign(style.End), style.MinWidth(theme.Space10), style.NoShrink(true))
				})
			}
		})
	})
}
