package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type HexPair struct {
	Light string
	Dark  string
}

func (p HexPair) Color() s.Color { return s.LightDark(s.Hex(p.Light), s.Hex(p.Dark)) }

func subtle(p HexPair) s.Color {
	return s.LightDark(s.Hex(p.Light).Alpha(0.08), s.Hex(p.Dark).Alpha(0.16))
}

const lineAlpha = 0.4

func Line(c s.Color) s.Color { return c.Alpha(lineAlpha) }

const (
	piggyLightText = "#0A0A0A"
	piggyDarkText  = "#FAFAFA"
)

var (
	CodeSurfaceHex = HexPair{"#FAFAFA", "#161616"}
	CyanHex        = HexPair{"#0E7490", "#22D3EE"}
)

func tint(c s.Color, light, dark float32) s.Color {
	return s.LightDark(c.Alpha(light), c.Alpha(dark))
}

var (
	SurfaceCard   = s.Palette.InverseText
	AccentInk     = s.Palette.Inverse
	SelectedBg    = tint(s.Palette.Text, 0.061, 0.08)
	HoverBg       = tint(s.Palette.Text, 0.04, 0.055)
	TextDim       = s.Palette.TextMuted.Alpha(0.6)
	TextFaint     = s.Palette.TextMuted.Alpha(0.4)
	AccentSubtle  = tint(s.Palette.Accent, 0.08, 0.16)
	Cyan          = CyanHex.Color()
	CyanSubtle    = subtle(CyanHex)
	SuccessSubtle = tint(s.Palette.Success, 0.08, 0.16)
	WarningSubtle = tint(s.Palette.Warning, 0.08, 0.16)
	DangerSubtle  = tint(s.Palette.Danger, 0.08, 0.16)
	DangerSolid   = s.Hex("#FB2C36")
	BorderSubtle  = s.Palette.Text.Alpha(0.065)
	CodeSurfaceBg = CodeSurfaceHex.Color()
	CodeText      = s.LightDark(s.Hex(piggyLightText), s.Hex(piggyDarkText))
	Marker        = s.Palette.Text.Alpha(0.245)

	DropFocusBorder = s.Palette.TextMuted.Alpha(0.24)

	Series1 = s.LightDark(s.Hex("#2563EB"), s.Hex("#3B82F6"))
	Series2 = s.LightDark(s.Hex("#EA580C"), s.Hex("#F97316"))
	Series3 = s.LightDark(s.Hex("#059669"), s.Hex("#10B981"))
	Series4 = s.LightDark(s.Hex("#7C3AED"), s.Hex("#8B5CF6"))
	Series5 = s.LightDark(s.Hex("#DB2777"), s.Hex("#EC4899"))
	Series6 = s.LightDark(s.Hex("#CA8A04"), s.Hex("#EAB308"))

	BrandSkyTop    = s.LightDark(s.Hex("#5C74CB"), s.Hex("#35457F"))
	BrandSkyBottom = s.LightDark(s.Hex("#4A61B8"), s.Hex("#273465"))
	PigSkin        = s.Hex("#FCE3B4")
	PigSnout       = s.Hex("#FDA88E")
	PigInk         = s.Hex("#002E47")

	MediaScrim      = s.RGBA(8, 9, 12, 0.86)
	MediaPanel      = s.RGBA(18, 20, 26, 0.84)
	MediaPanelHover = s.RGBA(34, 38, 48, 0.88)
	MediaText       = White.Alpha(0.92)
	MediaTextMuted  = White.Alpha(0.68)
	MediaLine       = White.Alpha(0.14)
	MediaHover      = White.Alpha(0.12)
	MediaCheckerA   = s.Hex("#1B1D24")
	MediaCheckerB   = s.Hex("#232630")
	AnnotateRed     = s.Hex("#EF4444")
	AnnotateAmber   = s.Hex("#F59E0B")
	AnnotateGreen   = s.Hex("#22C55E")
)

func tooltipStyle(fontSize float32) s.Attr {
	return s.Of(
		s.Padding(Space1, Space3),
		TooltipSurface(),
		s.FontSize(fontSize),
		s.TextColor(s.Palette.Text),
	)
}

type FontPrefs struct {
	UIFont       string
	UISize       int
	MarkdownFont string
	MarkdownSize int
	CodeFont     string
	CodeSize     int
}

type ThemeState struct {
	ThemeOverride *ui.Signal[int]
	LightScheme   *ui.Signal[string]
	DarkScheme    *ui.Signal[string]
	saved         overrideCache
	UIFont        *ui.Signal[string]
	UISize        *ui.Signal[float32]
	MarkdownFont  *ui.Signal[string]
	MarkdownSize  *ui.Signal[float32]
	CodeFont      *ui.Signal[string]
	CodeSize      *ui.Signal[float32]
	ChatMaxWidth  *ui.Signal[float32]
	Glass         *ui.Signal[bool]
}

func NewThemeState() *ThemeState {
	return &ThemeState{
		saved:         overrideCache{Light: DefaultLightScheme, Dark: DefaultDarkScheme},
		ThemeOverride: ui.NewSignal(0),
		LightScheme:   ui.NewSignal(DefaultLightScheme),
		DarkScheme:    ui.NewSignal(DefaultDarkScheme),
		UIFont:        ui.NewSignal(""),
		UISize:        ui.NewSignal(float32(14)),
		MarkdownFont:  ui.NewSignal(""),
		MarkdownSize:  ui.NewSignal(float32(14)),
		CodeFont:      ui.NewSignal(""),
		CodeSize:      ui.NewSignal(float32(13)),
		ChatMaxWidth:  ui.NewSignal(float32(800)),
		Glass:         ui.NewSignal(true),
	}
}

func (ts *ThemeState) Sync(override int, fp FontPrefs, chatMaxWidth float32) {
	uiSize := float32(fp.UISize)
	if uiSize < 12 || uiSize > 16 {
		uiSize = 14
	}
	mdSize := float32(fp.MarkdownSize)
	if mdSize < 12 || mdSize > 20 {
		mdSize = 14
	}
	codeSize := float32(fp.CodeSize)
	if codeSize < 10 || codeSize > 16 {
		codeSize = 13
	}
	ts.ThemeOverride.Set(override)
	ts.persist()
	ts.UIFont.Set(fp.UIFont)
	ts.UISize.Set(uiSize)
	ts.MarkdownFont.Set(fp.MarkdownFont)
	ts.MarkdownSize.Set(mdSize)
	ts.CodeFont.Set(fp.CodeFont)
	ts.CodeSize.Set(codeSize)
	ts.ChatMaxWidth.Set(chatMaxWidth)
}

func (ts *ThemeState) ChatWidthLength() s.Length {
	if w := ts.ChatMaxWidth.Get(); w > 0 {
		return s.Px(w)
	}
	return s.Percent(100)
}

func (ts *ThemeState) PreviewDialogWidth() s.Length {
	if w := ts.ChatMaxWidth.Get(); w > 0 {
		return s.Px(w + 2*Space6)
	}
	return s.Px(1200)
}

func (ts *ThemeState) BodyFont() string {
	if f := ts.MarkdownFont.Get(); f != "" {
		return f
	}
	return ts.UIFont.Get()
}

func (ts *ThemeState) MonoFont() string {
	if f := ts.CodeFont.Get(); f != "" {
		return f
	}
	return "monospace"
}

func (ts *ThemeState) ProcessSize() float32 {
	return max(10, ts.MarkdownSize.Get()-1)
}

func (ts *ThemeState) BodyLineHeight() float32 {
	if ts.ChatMaxWidth.Get() == 0 {
		return LineBodyWide
	}
	return LineBody
}

func (ts *ThemeState) FontPx(base float32) float32 {
	return ScalePx(ts.UISize.Get(), base)
}

func ScalePx(uiSize, base float32) float32 {
	if uiSize <= 0 {
		return base
	}
	return base * (uiSize / 14.0)
}

func (ts *ThemeState) Apply(c *ui.Context) {
	ov := ts.ThemeOverride.Get()
	fp := FontPrefs{
		UIFont:   ts.UIFont.Get(),
		UISize:   int(ts.UISize.Get()),
		CodeFont: ts.CodeFont.Get(),
		CodeSize: int(ts.CodeSize.Get()),
	}
	ids := ts.SchemeIDs()
	activeSchemes.Set(ids)
	light := BuildTheme(SchemeFor(false, ids.Light), fp)
	dark := BuildTheme(SchemeFor(true, ids.Dark), fp)
	switch ov {
	case 1:
		c.SetTheme(light)
	case 2:
		c.SetTheme(dark)
	default:
		c.SetThemes(light, dark)
	}
	c.SetTooltipStyle(tooltipStyle(ts.FontPx(12)))
}

func BrandTheme(base *ui.Theme) *ui.Theme {
	t := *base
	t.Text = White
	t.TextMuted = White
	t.SurfaceHover = MediaHover
	return &t
}

const ScrollTrack = 10

func scrollbars(t *ui.Theme) {
	t.ScrollbarWidth = 4
	t.Scrollbar = t.TextMuted.Alpha(0.28)
	t.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth:     ScrollTrack,
		ThumbWidth:     4,
		MinLength:      28,
		MaxLengthRatio: 0.5,
		Thumb:          t.TextMuted.Alpha(0.26),
		Hover:          t.TextMuted.Alpha(0.52),
		Active:         t.TextMuted.Alpha(0.76),
	}
}

const (
	tooltipDelay = 400 * time.Millisecond
	tooltipWarm  = 400 * time.Millisecond
)

func BuildTheme(scheme Scheme, prefs ...FontPrefs) *ui.Theme {
	var fp FontPrefs
	if len(prefs) > 0 {
		fp = prefs[0]
	}
	uiSize := float32(fp.UISize)
	if uiSize < 12 || uiSize > 16 {
		uiSize = 14
	}
	base := ui.LightTheme()
	if scheme.Dark {
		base = ui.DarkTheme()
	}
	base = base.WithAccent(scheme.Accent)
	base.Background = scheme.Background
	base.Surface = scheme.Surface
	base.SurfaceHover = scheme.SurfaceHover
	base.SurfacePressed = scheme.SurfacePressed
	base.Border = scheme.Border
	base.Text = scheme.Text
	base.TextMuted = scheme.TextMuted
	base.Success = scheme.Success
	base.Warning = scheme.Warning
	base.Danger = scheme.Danger
	base.Inverse = scheme.AccentInk
	base.InverseText = scheme.Popup
	base.MenuHighlight = menuSelectedBg(scheme)
	base.MenuHighlightText = scheme.Text
	if scheme.Selection.IsSet() {
		base.Selection = scheme.Selection
	}
	base.Radius = RadiusMD
	base.Focus = scheme.Accent.Alpha(0.35)
	base.FocusRingWidth = 3
	base.FocusRingOffset = 0
	base.Spacing = Space1
	base.TooltipDelay = tooltipDelay
	base.TooltipWarm = tooltipWarm
	base.Font = fp.UIFont
	base.FontSize = uiSize
	scrollbars(base)
	return base
}
