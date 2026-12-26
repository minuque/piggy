package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const dragStartDistance float32 = 6

var (
	RaisedBg          = Raised(tint(s.Palette.Text, 0.12, 0.12))
	glassRaisedBg     = Raised(GlassSelectedBg)
	raisedShadowColor = s.LightDark(Black.Alpha(0.12), s.Transparent)
	raisedLift        = []s.BoxShadow{{Y: 1, Blur: 2, Color: raisedShadowColor}}
	raisedPaneEdge    = []s.BoxShadow{
		{Spread: 0.5, Color: s.LightDark(Black.Alpha(0.05), s.Transparent)},
		{Y: 1, Blur: 2, Color: raisedShadowColor},
	}
	raisedPaneBorder = s.LightDark(s.Transparent, s.Palette.Border)
)

func Raised(dark s.Color) s.Color {
	if _, d, ok := dark.Pair(); ok {
		dark = d
	}
	return s.LightDark(s.Palette.Background, dark)
}

func SidebarRaisedBg(material bool) s.Color {
	if material {
		return glassRaisedBg
	}
	return RaisedBg
}

func RaisedLift(active func() bool) s.Attr {
	return s.Shadow(func() []s.BoxShadow {
		if active() {
			return raisedLift
		}
		return nil
	})
}

var RaisedTrack = s.LightDark(s.Palette.Surface, s.Transparent)

func RaisedHover(active func() bool) s.Attr {
	return s.Dynamic(func() s.Attr {
		if active() {
			return s.Attr{}
		}
		return s.Hover(s.Background(HoverBg))
	})
}

func DragLift(el ui.Element, radius float32) ui.Element {
	return el.DragStartDistance(dragStartDistance).DragLook(
		s.Opacity(1),
		s.Background(s.Palette.Surface),
		s.Radius(radius),
		s.Shadow(ShadowTooltip),
	)
}
