package genui

import (
	"errors"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	svgUnchecked = "skipped"
	svgRough     = "failed"
)

type svgProps struct {
	SVG   string `json:"svg"`
	Alt   string `json:"alt"`
	Check string `json:"check"`
}

func (p svgProps) check() error {
	if p.SVG == "" {
		return errors.New("svg has no source")
	}
	return nil
}

func (p svgProps) caption() string {
	switch p.Check {
	case svgUnchecked:
		return locales.GenuiSvgUnchecked()
	case svgRough:
		return locales.GenuiSvgRough()
	}
	return ""
}

func onlyDrawings(s *gateway.GenuiSurface) bool {
	return s.Question == "" && !slices.ContainsFunc(s.Elements, func(e gateway.GenuiElement) bool { return e.Type != "svg" })
}

type svgPicture struct {
	key string
	svg *ui.SVG
	err error
}

func viewSVG(c Context, p svgProps) {
	showSource := Local(c, "source", func() *ui.Signal[bool] { return ui.NewSignal(false) })
	cached := Local(c, "picture", func() *svgPicture { return &svgPicture{} })
	holdOnChange(c, showSource.Get)
	ui.Dynamic(func() {
		font := c.Theme.BodyFont()
		if key := theme.SchemeKey() + "\x00" + font; cached.key != key {
			cached.key = key
			cached.svg, cached.err = themedSVG(p.SVG, font)
		}
		if cached.err != nil {
			viewNotice("image", locales.GenuiUnsupported("svg"), p.Alt)
			return
		}
		ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
			kit.ViewDiagram(kit.Diagram{
				Key:        c.Key("svg"),
				Label:      p.Alt,
				SVG:        cached.svg,
				Source:     func() string { return p.SVG },
				ShowSource: showSource,
				ViewSource: func() { c.Markdown(c.Key("code"), "~~~~xml\n"+p.SVG+"\n~~~~") },
				Open:       func(origin ui.Rect) { c.OpenDiagram(cached.svg, p.Alt, origin) },
			})
			if caption := p.caption(); caption != "" {
				ui.Text(caption).Style(style.AlignSelf(style.Center), theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
			}
		})
	})
}
