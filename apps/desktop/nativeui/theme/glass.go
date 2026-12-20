package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const glassGroundAlpha = 0.84

var (
	white = s.Hex("#FFFFFF")
	black = s.Hex("#000000")

	GlassSelectedBg        = s.Palette.Accent.Alpha(0.18)
	GlassHoverBg           = s.LightDark(white.Alpha(0.55), white.Alpha(0.07))
	glassSessionSelectedBg = s.LightDark(s.Palette.Background, GlassSelectedBg)
	sessionSelectedBg      = s.LightDark(s.Palette.Background, selectedDark())
	sessionLift            = []s.BoxShadow{{Y: 1, Blur: 2, Color: s.LightDark(black.Alpha(0.12), s.Transparent)}}
	glassPaneEdge          = []s.BoxShadow{
		{Spread: 1, Color: s.LightDark(black.Alpha(0.12), black.Alpha(0.4))},
		{Spread: 1, Color: s.LightDark(s.Transparent, white.Alpha(0.04)), Inset: true},
		{Y: 1, Color: s.LightDark(white.Alpha(0.45), white.Alpha(0.1)), Inset: true},
		{Y: -1, Color: s.LightDark(white.Alpha(0.45), white.Alpha(0.14)), Inset: true},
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
			return FrameBg.Alpha(glassGroundAlpha)
		}
		return FrameBg
	}
}

func GlassPane(material func() bool) s.Attr {
	return s.Of(
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if material() {
				return s.Transparent
			}
			return s.Palette.Border
		}),
		s.Shadow(func() []s.BoxShadow {
			if material() {
				return glassPaneEdge
			}
			return nil
		}),
	)
}

func SidebarSelectedBg(material bool) s.Color {
	if material {
		return GlassSelectedBg
	}
	return SelectedBg
}

func SessionSelectedBg(material bool) s.Color {
	if material {
		return glassSessionSelectedBg
	}
	return sessionSelectedBg
}

func SessionSelectedLift(active func() bool) s.Attr {
	return s.Shadow(func() []s.BoxShadow {
		if active() {
			return sessionLift
		}
		return nil
	})
}

func SidebarHoverBg(material bool) s.Color {
	if material {
		return GlassHoverBg
	}
	return HoverBg
}

func SidebarHover(material func() bool) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Hover(s.Background(SidebarHoverBg(material())))
	})
}

func selectedDark() s.Color {
	_, dark, _ := SelectedBg.Pair()
	return dark
}
