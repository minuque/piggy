package theme

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const glassGroundAlpha = 0.84

var (
	White = s.Hex("#FFFFFF")
	Black = s.Hex("#000000")

	SidebarSolidSelectedBg = tint(s.Palette.Text, 0.03, 0.14)
	SidebarSolidHoverBg    = tint(s.Palette.Text, 0.015, 0.105)

	GlassSelectedBg = s.LightDark(Black.Alpha(0.07), White.Alpha(0.12))
	GlassHoverBg    = s.LightDark(White.Alpha(0.55), White.Alpha(0.07))
	glassPaneEdge   = []s.BoxShadow{
		{Spread: 1, Color: s.LightDark(s.Transparent, Black.Alpha(0.4))},
		{Spread: 0.5, Color: s.LightDark(Black.Alpha(0.05), s.Transparent)},
		{Y: 1, Blur: 2, Color: raisedShadowColor},
	}
	glassPaneRim = []s.BoxShadow{
		{Spread: 1, Color: s.LightDark(s.Transparent, White.Alpha(0.04)), Inset: true},
		{Y: 1, Color: s.LightDark(White.Alpha(0.45), White.Alpha(0.1)), Inset: true},
		{Y: -1, Color: s.LightDark(White.Alpha(0.45), White.Alpha(0.14)), Inset: true},
	}
)

func ClearRootForMaterial() {
	c := ui.Current()
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	}))
}

func GlassMaterial(ts *ThemeState) func() bool {
	vibrant := ui.Current().Vibrancy()
	return func() bool { return ts.Glass.Get() && vibrant.Get() }
}

func GlassShowing(ts *ThemeState) func() bool {
	material := GlassMaterial(ts)
	active := ui.Current().WindowActive()
	return func() bool { return material() && active.Get() }
}

func GroundColor(showing func() bool) func() s.Color {
	return func() s.Color {
		if showing() {
			return FrameBg().Alpha(glassGroundAlpha)
		}
		return FrameBg()
	}
}

const PaneBorder = 1

func GlassPane(pane ui.Element, radius float32, material func() bool) ui.Element {
	ui.Watch(material, func(_, _ bool) { pane.Repaint() })
	return pane.Style(
		s.Radius(radius),
		s.Background(s.Palette.Background),
		s.BorderWidth(PaneBorder),
		s.BorderColor(func() s.Color {
			if material() {
				return s.Transparent
			}
			return raisedPaneBorder
		}),
		s.Shadow(func() []s.BoxShadow {
			if material() {
				return glassPaneEdge
			}
			return raisedPaneEdge
		}),
	).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !material() {
			return
		}
		px := float64(PaneBorder * p.Scale())
		rimEnd := float32(math.Round(px)+math.Ceil(px)) / p.Scale()
		p.Border(r, s.Palette.Background, rimEnd, radius)
		radii := [4]float32{radius, radius, radius, radius}
		for _, rim := range glassPaneRim {
			p.InsetShadowRadii(r, radii, PaneBorder, rim.X, rim.Y, rim.Blur, rim.Spread, rim.Color)
		}
	})
}

func SidebarSelectedBg(material bool) s.Color {
	if material {
		return GlassSelectedBg
	}
	return SidebarSolidSelectedBg
}

func SidebarHoverBg(material bool) s.Color {
	if material {
		return GlassHoverBg
	}
	return SidebarSolidHoverBg
}

func SidebarHover(material func() bool) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Hover(s.Background(SidebarHoverBg(material())))
	})
}
