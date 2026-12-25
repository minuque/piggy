package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	TextXS      = 11
	TextSM      = 12
	TextMD      = 13
	TextLG      = 14
	TextXL      = 16
	TextDisplay = 24
	TextHero    = 32
)

const (
	WeightRegular  s.Weight = 400
	WeightMedium   s.Weight = 500
	WeightSemibold s.Weight = 600
)

const (
	SpaceHalf = 2
	Space1    = 4
	Space2    = 8
	Space3    = 12
	Space4    = 16
	Space5    = 20
	Space6    = 24
	Space7    = 28
	Space8    = 32
	Space9    = 36
	Space10   = 40
)

const (
	Radius2XS      = 2
	RadiusXS       = 4
	RadiusSM       = 6
	RadiusMD       = 8
	RadiusLG       = 10
	RadiusXL       = 12
	Radius2XL      = 14
	RadiusComposer = 18
	RadiusCard     = 24
	RadiusFull     = 999
)

const (
	PopoverInset     = Space1
	RadiusPopover    = RadiusXL
	RadiusPopoverRow = RadiusPopover - PopoverInset
)

const (
	ControlSM = 24
	ControlMD = 28
	ControlLG = 32
	ControlXL = 36
)

const (
	IconSM  = 10
	IconMD  = 14
	IconLG  = 16
	IconXL  = 18
	Icon2XL = 24
)

const (
	MotionFast = 120 * time.Millisecond
	MotionBase = 200 * time.Millisecond
	MotionSlow = 300 * time.Millisecond
)

var (
	Scrim = Black.Alpha(0.5)

	ShadowTooltip = []s.BoxShadow{{Y: 4, Blur: 12, Color: s.LightDark(Black.Alpha(0.08), Black.Alpha(0.30))}}
	ShadowPopover = []s.BoxShadow{{Y: 10, Blur: 28, Color: s.LightDark(Black.Alpha(0.12), Black.Alpha(0.32))}}
	ShadowDialog  = []s.BoxShadow{{Y: 20, Blur: 48, Color: s.LightDark(Black.Alpha(0.18), Black.Alpha(0.40))}}
)

func Text(size float32) s.Attr {
	c := ui.Current()
	return s.FontSize(func() float32 { return ScalePx(c.Theme().FontSize, size) })
}

func TextNow(size float32) s.Attr {
	return s.FontSize(ScalePx(ui.Current().Theme().FontSize, size))
}

func TooltipSurface() s.Attr {
	return s.Of(
		s.Radius(RadiusMD),
		s.Background(TooltipBg),
		s.BorderWidth(1),
		s.BorderColor(TooltipBorder),
		s.Shadow(ShadowTooltip),
	)
}

func PopoverSurface() s.Attr {
	return s.Of(
		s.Radius(RadiusPopover),
		s.Background(SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(ShadowPopover),
	)
}

func DialogSurface() s.Attr {
	return s.Of(
		s.Radius(Radius2XL),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(ShadowDialog),
		s.Overflow(s.Clip),
	)
}

func ButtonShadow(w float32, dark bool) []s.BoxShadow {
	if dark {
		return []s.BoxShadow{
			{Y: 1 * w, Blur: 1 * w, Color: Black.Alpha(0.20)},
			{Y: 2 * w, Blur: 2 * w, Spread: -1 * w, Color: Black.Alpha(0.20)},
			{Y: 4 * w, Blur: 6 * w, Spread: -3 * w, Color: Black.Alpha(0.24)},
		}
	}
	return []s.BoxShadow{
		{Y: 0.5 * w, Blur: 1.5 * w, Color: Black.Alpha(0.13)},
		{Spread: 0.5 * w, Color: Black.Alpha(0.05)},
	}
}
