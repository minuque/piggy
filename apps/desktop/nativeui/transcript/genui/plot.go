package genui

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	plotHeight        float32 = 220
	plotTicks                 = 4
	axisLabelMaxWidth float32 = 96
	barMaxWidth       float32 = 56
	dimmed            float32 = 0.35
)

type plot struct {
	chartProps
	numbers [][]float64
	stacks  [][]chart.Segment
	x       chart.Band
	xs      []float32
	y       chart.Linear
}

func newPlot(p chartProps) *plot {
	out := &plot{chartProps: p, numbers: p.values()}
	out.x = chart.NewBand(p.Labels...).Padding(0.24, 0.08)
	out.xs = make([]float32, len(p.Labels))
	for i := range out.xs {
		out.xs[i] = out.x.At(i)
	}
	var all []float64
	if p.Stacked {
		out.stacks = chart.Stack(out.numbers, chart.StackStandard)
		for _, layer := range out.stacks {
			for _, seg := range layer {
				all = append(all, seg.Lo, seg.Hi)
			}
		}
	} else {
		for _, values := range out.numbers {
			all = append(all, values...)
		}
	}
	lo, hi := chart.Extent(all...)
	if p.Kind == "bar" || p.Stacked || lo > 0 && lo < hi/2 || lo == hi {
		lo, hi = min(lo, 0), max(hi, 0)
	}
	if lo == hi {
		hi = lo + 1
	}
	out.y = chart.NewLinear(lo, hi).Nice(plotTicks)
	out.y.Format = func(v float64) string { return p.withAxisUnit(compactNumber(v)) }
	return out
}

func (p chartProps) withAxisUnit(number string) string {
	if len([]rune(p.Unit)) > 3 {
		return number
	}
	return p.withUnit(number)
}

func compactNumber(v float64) string {
	abs, suffix := math.Abs(v), ""
	for _, step := range []struct {
		size float64
		name string
	}{{1e12, "T"}, {1e9, "B"}, {1e6, "M"}, {1e4, "K"}} {
		if abs >= step.size {
			size := step.size
			if step.name == "K" {
				size = 1e3
			}
			v, suffix = v/size, step.name
			break
		}
	}
	return strconv.FormatFloat(v, 'g', 6, 64) + suffix
}

func thinTicks(ticks []chart.Tick, width, labelWidth float32) []chart.Tick {
	room := max(1, int(width/(labelWidth+theme.Space2)))
	step := (len(ticks) + room - 1) / room
	if step <= 1 {
		return ticks
	}
	out := make([]chart.Tick, 0, room)
	for i := 0; i < len(ticks); i += step {
		out = append(out, ticks[i])
	}
	return out
}

func labelWidth(label string, size float32) float32 {
	return ui.ShapeText(label, style.FontSize(size), 0).Width
}

func cutLabel(label string, size float32) string {
	if labelWidth(label, size) <= axisLabelMaxWidth {
		return label
	}
	runes := []rune(label)
	for len(runes) > 1 && labelWidth(string(runes)+"…", size) > axisLabelMaxWidth {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

func (p *plot) widestLabel(size float32) float32 {
	width := float32(0)
	for _, label := range p.Labels {
		width = max(width, labelWidth(label, size))
	}
	return min(width, axisLabelMaxWidth)
}

func viewPlot(c Context, props chartProps) {
	p := newPlot(props)
	selected := ui.NewSignal(-1)
	ticks := p.y.Ticks(plotTicks)
	name := p.label(c.Element.Alt)
	ui.Column().Role(ui.RoleGroup).Label(name).Style(style.Width(style.Fill), style.Gap(theme.Space3)).Children(func() {
		viewLegend(props)
		var size ui.Reader[ui.Size]
		frame := ui.Box().Style(style.Width(style.Fill))
		size = frame.Size()
		frame.Children(func() {
			chart.Plot(chart.Axes{
				Gap: theme.Space2,
				Ticks: func(side chart.Side) []chart.Tick {
					switch side {
					case chart.Left:
						return ticks
					case chart.Bottom:
						return thinTicks(p.x.Ticks(), size.Get().Width-theme.Space10, p.widestLabel(c.Theme.FontPx(theme.TextXS)))
					}
					return nil
				},
				Label: func(_ chart.Side, t chart.Tick) {
					ui.Row().Style(style.MaxWidth(axisLabelMaxWidth), style.NoShrink(true), style.Overflow(style.Clip)).Children(func() {
						ui.Text(cutLabel(t.Label, c.Theme.FontPx(theme.TextXS))).Style(theme.Text(theme.TextXS), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.NoWrap(true))
					})
				},
			}, func(area ui.Element) {
				area.Draw(func(painter *ui.Painter, r ui.Rect) { p.draw(painter, r, ticks, ui.Untrack(selected.Get)) })
				ui.Watch(selected.Get, func(_, _ int) { area.Repaint() })
				ui.DynamicOn(selected.Get, func(i int) {
					if i >= 0 && i < len(p.Labels) {
						p.viewTooltip(i)
					}
				})
				chart.Select(area, chart.Selection{
					Index:    selected,
					Xs:       func() []float32 { return p.xs },
					Label:    name,
					Describe: p.describe,
				})
			}).Style(style.Width(style.Fill), style.Height(plotHeight))
		})
	})
}

func (p *plot) draw(painter *ui.Painter, r ui.Rect, ticks []chart.Tick, selected int) {
	th := painter.Theme()
	grid := th.Resolve(theme.BorderSubtle)
	for _, tick := range ticks {
		at := chart.Y(r, tick.At)
		painter.Line(r.X, at, r.X+r.W, at, 1, grid)
	}
	if p.Kind == "bar" {
		p.drawBars(painter, r, selected)
		return
	}
	if selected >= 0 && selected < len(p.xs) {
		at := chart.X(r, p.xs[selected])
		painter.Line(at, r.Y, at, r.Y+r.H, 1, th.Resolve(style.Palette.Border))
	}
	p.drawLines(painter, r, selected)
}

func (p *plot) drawBars(painter *ui.Painter, r ui.Rect, selected int) {
	th := painter.Theme()
	slots := len(p.Series)
	if p.Stacked {
		slots = 1
	}
	for k := range p.Series {
		full := th.Resolve(chartColor(k))
		for i, v := range p.numbers[k] {
			if math.IsNaN(v) {
				continue
			}
			band := p.x.Band(i)
			if half := barMaxWidth * float32(slots) / 2 / max(1, r.W); band.Hi-band.Lo > 2*half {
				band = chart.Span{Lo: band.Mid() - half, Hi: band.Mid() + half}
			}
			seg := chart.Segment{Lo: min(v, 0), Hi: max(v, 0)}
			if p.Stacked {
				seg = p.stacks[k][i]
			} else {
				slot := (band.Hi - band.Lo) / float32(slots)
				band = chart.Span{Lo: band.Lo + slot*float32(k), Hi: band.Lo + slot*float32(k+1)}
			}
			color := full
			if selected >= 0 && selected != i {
				color = full.Alpha(dimmed)
			}
			left, right := chart.X(r, band.Lo), chart.X(r, band.Hi)
			if slots > 1 && right-left > 4 {
				right--
			}
			top, bottom := chart.Y(r, p.y.At(seg.Hi)), chart.Y(r, p.y.At(seg.Lo))
			painter.Fill(ui.Rect{X: left, Y: top, W: max(1, right-left), H: bottom - top}, color, min(theme.Radius2XS, (right-left)/2))
		}
	}
}

func (p *plot) drawLines(painter *ui.Painter, r ui.Rect, selected int) {
	th := painter.Theme()
	surface := th.Resolve(style.Palette.Background)
	for k := range p.Series {
		color := th.Resolve(chartColor(k))
		low, high := make([]float32, len(p.xs)), make([]float32, len(p.xs))
		for i, v := range p.numbers[k] {
			if p.Stacked {
				low[i], high[i] = p.y.At(p.stacks[k][i].Lo), p.y.At(p.stacks[k][i].Hi)
			} else {
				high[i] = p.y.At(v)
			}
		}
		if p.Stacked {
			painter.FillPath(chart.Area(r, p.xs, low, high, chart.CurveMonotone), color.Alpha(0.24))
		}
		painter.StrokePath(chart.Line(r, p.xs, high, chart.CurveMonotone), 2, color)
		for i, y := range high {
			alone := y == y && (i == 0 || high[i-1] != high[i-1]) && (i == len(high)-1 || high[i+1] != high[i+1])
			if alone || i == selected && y == y {
				px, py := chart.X(r, p.xs[i]), chart.Y(r, y)
				painter.Fill(ui.Rect{X: px - 5, Y: py - 5, W: 10, H: 10}, surface, 5)
				painter.Fill(ui.Rect{X: px - 3, Y: py - 3, W: 6, H: 6}, color, 3)
			}
		}
	}
}

func (p *plot) viewTooltip(i int) {
	at, side := p.xs[i]+0.02, style.Start
	if p.xs[i] > 0.5 {
		at, side = p.xs[i]-0.02, style.End
	}
	chart.Anchor(at, 1, side, style.Start, func() {
		ui.Column().Style(style.MinWidth(120), style.MaxWidth(240), style.Padding(theme.Space2, theme.Space3), style.Gap(theme.Space1), theme.TooltipSurface()).Children(func() {
			ui.Text(p.Labels[i]).Style(theme.Text(theme.TextSM), style.FontWeight(theme.WeightSemibold), style.MaxLines(2))
			for k, series := range p.Series {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2)).Children(func() {
					viewSwatch(chartColor(k))
					ui.Text(series.Name).Style(theme.Text(theme.TextXS), style.TextColor(style.Palette.TextMuted), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					ui.Text(p.format(p.numbers[k][i])).Style(theme.Text(theme.TextXS), style.FontWeight(theme.WeightMedium), style.FontFeatures("tnum"), style.NoWrap(true), style.NoShrink(true))
				})
			}
		})
	}).PassThrough(true)
}
