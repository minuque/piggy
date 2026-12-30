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
	TrackHero    float32 = -0.03
	TrackDisplay float32 = -0.025
	TrackCaps    float32 = 0.08
)

const (
	LineTight    float32 = 1.2
	LineCompact  float32 = 1.4
	LineBody     float32 = 1.6
	LineBodyWide float32 = 1.65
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
	Icon3XL = 48
)

const (
	FigureSM     = 160
	FigureMD     = 180
	FigureStroke = 0.9
	FigureEdge   = 0.46
	FigureMid    = 0.31
	FigureLow    = 0.14
	FigureFade   = 0.7
)

const (
	MotionFast = 120 * time.Millisecond
	MotionBase = 200 * time.Millisecond
	MotionSlow = 300 * time.Millisecond
)

var (
	Scrim = Black.Alpha(0.5)

	ShadowTooltip = []s.BoxShadow{{Y: 4, Blur: 12, Color: s.LightDark(Black.Alpha(0.08), Black.Alpha(0.30))}}
	ShadowPopover = []s.BoxShadow{{Y: 4, Blur: 6, Spread: -1, Color: s.LightDark(Black.Alpha(0.10), Black.Alpha(0.40))}, {Y: 2, Blur: 4, Spread: -2, Color: Black.Alpha(0.10)}}
	ShadowDialog  = []s.BoxShadow{{Y: 10, Blur: 15, Spread: -3, Color: s.LightDark(Black.Alpha(0.10), Black.Alpha(0.40))}, {Y: 4, Blur: 6, Spread: -4, Color: Black.Alpha(0.10)}}
)

func Text(size float32) s.Attr {
	c := ui.Current()
	return s.FontSize(func() float32 { return ScalePx(c.Theme().FontSize, size) })
}

func TextNow(size float32) s.Attr {
	return s.FontSize(ScalePx(ui.Current().Theme().FontSize, size))
}

func TextTrack(size, em float32) s.Attr {
	c := ui.Current()
	return s.Of(
		s.FontSize(func() float32 { return ScalePx(c.Theme().FontSize, size) }),
		s.LetterSpacing(func() float32 { return ScalePx(c.Theme().FontSize, size) * em }),
	)
}

func DisplayText() s.Attr {
	return s.Of(TextTrack(TextDisplay, TrackDisplay), s.LineHeight(LineTight))
}

func HeroText() s.Attr {
	return s.Of(TextTrack(TextHero, TrackHero), s.LineHeight(LineTight))
}

func OpticalTrim() s.Attr {
	return s.Of(s.TextBoxTrim(s.TrimBoth), s.TextBoxEdge(s.EdgeCap, s.EdgeAlphabetic))
}

func FormatUnit(value, unit string) string {
	return value + "\u00A0" + unit
}

func TooltipSurface() s.Attr {
	return s.Of(
		s.Radius(RadiusMD),
		s.Background(SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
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

func PageDialogSurface() s.Attr {
	return s.Of(
		s.Width(1200),
		s.Height(800),
		s.MaxWidth(s.Percent(94)),
		s.MaxHeight(s.Percent(90)),
		DialogSurface(),
	)
}

func DialogSurface() s.Attr {
	return s.Of(
		s.Radius(Radius2XL),
		s.Background(SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(ShadowDialog),
		s.Overflow(s.Clip),
	)
}
