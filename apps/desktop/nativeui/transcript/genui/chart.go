package genui

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type chartSeries struct {
	Name   string     `json:"name"`
	Values []*float64 `json:"values"`
}

type chartProps struct {
	Kind    string        `json:"kind"`
	Labels  []string      `json:"labels"`
	Series  []chartSeries `json:"series"`
	Stacked bool          `json:"stacked"`
	Unit    string        `json:"unit"`
}

var chartColors = []style.Color{
	theme.ContextMessages,
	theme.ContextSkills,
	theme.ContextMcp,
	theme.ContextPrompt,
	theme.ContextTools,
	theme.ContextMemory,
	theme.Cyan,
	theme.ContextReserved,
}

func chartColor(i int) style.Color { return chartColors[i%len(chartColors)] }

func (p chartProps) check() error {
	if len(p.Labels) == 0 || len(p.Series) == 0 {
		return errors.New("chart has no data")
	}
	switch p.Kind {
	case "bar", "line":
		return nil
	case "pie":
		if p.total() <= 0 {
			return errors.New("pie has no positive value")
		}
		return nil
	}
	return fmt.Errorf("unknown chart kind %q", p.Kind)
}

func (p chartProps) values() [][]float64 {
	out := make([][]float64, len(p.Series))
	for k, series := range p.Series {
		out[k] = make([]float64, len(p.Labels))
		for i := range out[k] {
			out[k][i] = math.NaN()
			if i < len(series.Values) && series.Values[i] != nil {
				out[k][i] = *series.Values[i]
			}
		}
	}
	return out
}

func (p chartProps) total() float64 {
	sum := 0.0
	for _, v := range p.values()[0] {
		if v > 0 {
			sum += v
		}
	}
	return sum
}

func (p chartProps) format(v float64) string {
	if math.IsNaN(v) {
		return "—"
	}
	return p.withUnit(groupDigits(strconv.FormatFloat(v, 'f', -1, 64)))
}

func (p chartProps) withUnit(number string) string {
	switch {
	case p.Unit == "":
		return number
	case p.Unit == "%":
		return number + p.Unit
	}
	return number + " " + p.Unit
}

func groupDigits(number string) string {
	whole, frac, _ := strings.Cut(number, ".")
	sign := ""
	if strings.HasPrefix(whole, "-") {
		sign, whole = "-", whole[1:]
	}
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if frac != "" {
		whole += "." + frac
	}
	return sign + whole
}

func (p chartProps) describe(i int) string {
	parts := make([]string, len(p.Series))
	for k, values := range p.values() {
		parts[k] = p.format(values[i])
		if name := p.Series[k].Name; name != "" {
			parts[k] = name + " " + parts[k]
		}
	}
	return p.Labels[i] + ": " + strings.Join(parts, ", ")
}

func (p chartProps) label(alt string) string {
	names := make([]string, 0, len(p.Series))
	for _, series := range p.Series {
		if series.Name != "" {
			names = append(names, series.Name)
		}
	}
	return cmp.Or(alt, strings.Join(names, ", "), locales.GenuiChart())
}

func viewChart(c Context, p chartProps) {
	if p.Kind == "pie" {
		viewPie(c, p)
		return
	}
	viewPlot(c, p)
}

func viewSwatch(color style.Color) {
	ui.Box().Style(style.Width(theme.Space2), style.Height(theme.Space2), style.Radius(theme.Radius2XS), style.Background(color), style.NoShrink(true))
}

func viewLegend(p chartProps) {
	ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space3), style.Wrap(true)).Children(func() {
		for k, series := range p.Series {
			if series.Name == "" {
				continue
			}
			ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.MaxWidth(style.Fill)).Children(func() {
				viewSwatch(chartColor(k))
				ui.Text(series.Name).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.MinWidth(0))
			})
		}
	})
}
