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

var AccentHex = HexPair{"#4A61B8", "#566FC9"}

var (
	BackgroundHex     = HexPair{"#FFFFFF", "#0F0F0F"}
	SurfaceHex        = HexPair{"#F5F5F5", "#1F1F1F"}
	SurfaceHoverHex   = HexPair{"#EBEBEB", "#292929"}
	SurfacePressedHex = HexPair{"#E5E5E5", "#333333"}
	BorderHex         = HexPair{"#E5E5E5", "#2A2A2A"}
	TextHex           = HexPair{"#0A0A0A", "#FAFAFA"}
	TextStrongHex     = HexPair{"#0A0A0A", "#FFFFFF"}
	LinkHex           = HexPair{"#0969DA", "#4493F8"}
	TextMutedHex      = HexPair{"#666666", "#A1A1A1"}
	SurfaceCardHex    = HexPair{"#FFFFFF", "#181818"}
	CodeSurfaceHex    = HexPair{"#FAFAFA", "#161616"}
	CyanHex           = HexPair{"#0E7490", "#22D3EE"}
	SuccessHex        = HexPair{"#007A55", "#00D492"}
	WarningHex        = HexPair{"#BB4D00", "#FFB900"}
	DangerHex         = HexPair{"#C10007", "#FF6467"}
)

var (
	SidebarBg     = BackgroundHex.Color()
	SurfaceCard   = SurfaceCardHex.Color()
	SelectedBg    = s.LightDark(s.Hex("#F0F0F0"), s.Hex("#2A2A2A"))
	HoverBg       = s.LightDark(s.Hex("#F5F5F5"), s.Hex("#222222"))
	InboxCardLine = s.LightDark(s.Palette.Accent, s.Transparent)
	TextStrong    = TextStrongHex.Color()
	Link          = LinkHex.Color()
	Cyan          = CyanHex.Color()
	CyanSubtle    = subtle(CyanHex)
	SuccessSubtle = subtle(SuccessHex)
	WarningSubtle = subtle(WarningHex)
	DangerSubtle  = subtle(DangerHex)
	DangerSolid   = s.Hex("#FB2C36")
	BorderSubtle  = s.LightDark(s.Hex("#EFEFEF"), s.Hex("#222222"))
	TreeGuide     = s.LightDark(s.Hex("#E5E5E5"), s.Hex("#2E2E2E"))
	MinimapMarker = s.LightDark(s.Hex("#D4D4D4"), s.Hex("#404040"))
	RowFlash      = subtle(AccentHex)
	UserBubbleBg  = s.LightDark(s.Hex("#F5F5F5"), s.Hex("#212121"))
	CodeSurfaceBg = CodeSurfaceHex.Color()
	StatusBarBg   = s.LightDark(s.Hex("#FAFAFA"), s.Hex("#181818"))
	FrameBg       = s.LightDark(s.Hex("#F5F5F5"), s.Hex("#080808"))
	TooltipBg     = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1C1C1C"))
	TooltipBorder = s.LightDark(s.Hex("#E5E5E5"), s.Hex("#303030"))

	ContextPrompt   = s.LightDark(s.Hex("#7C3AED"), s.Hex("#8B5CF6"))
	ContextTools    = s.LightDark(s.Hex("#DB2777"), s.Hex("#EC4899"))
	ContextMemory   = s.LightDark(s.Hex("#CA8A04"), s.Hex("#EAB308"))
	ContextMcp      = s.LightDark(s.Hex("#059669"), s.Hex("#10B981"))
	ContextSkills   = s.LightDark(s.Hex("#EA580C"), s.Hex("#F97316"))
	ContextMessages = s.LightDark(s.Hex("#2563EB"), s.Hex("#3B82F6"))
	ContextFree     = s.LightDark(s.Hex("#E5E5E5"), s.Hex("#2E2E2E"))
	ContextReserved = s.LightDark(s.Hex("#C4C4C4"), s.Hex("#4A4A4A"))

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

	EmptyAccent  = s.LightDark(s.Hex("#7A7A7A"), s.Hex("#9E9E9E"))
	EmptyNeutral = s.LightDark(s.Hex("#737373"), s.Hex("#8A8A8A"))
	EmptyAlert   = s.LightDark(s.Hex("#B45353"), s.Hex("#D97A7A"))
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
	UIFont             string
	UISize             int
	MarkdownFont       string
	MarkdownSize       int
	MarkdownLineHeight float64
	CodeFont           string
	CodeSize           int
}

type ThemeState struct {
	ThemeOverride      *ui.Signal[int]
	savedOverride      int
	UIFont             *ui.Signal[string]
	UISize             *ui.Signal[float32]
	MarkdownFont       *ui.Signal[string]
	MarkdownSize       *ui.Signal[float32]
	MarkdownLineHeight *ui.Signal[float32]
	CodeFont           *ui.Signal[string]
	CodeSize           *ui.Signal[float32]
	ChatMaxWidth       *ui.Signal[float32]
	Glass              *ui.Signal[bool]
}

func NewThemeState() *ThemeState {
	return &ThemeState{
		ThemeOverride:      ui.NewSignal(0),
		UIFont:             ui.NewSignal(""),
		UISize:             ui.NewSignal(float32(14)),
		MarkdownFont:       ui.NewSignal(""),
		MarkdownSize:       ui.NewSignal(float32(14)),
		MarkdownLineHeight: ui.NewSignal(float32(1.5)),
		CodeFont:           ui.NewSignal(""),
		CodeSize:           ui.NewSignal(float32(13)),
		ChatMaxWidth:       ui.NewSignal(float32(768)),
		Glass:              ui.NewSignal(true),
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
	mdLH := float32(fp.MarkdownLineHeight)
	if mdLH < 1.2 || mdLH > 2.0 {
		mdLH = 1.5
	}
	codeSize := float32(fp.CodeSize)
	if codeSize < 10 || codeSize > 16 {
		codeSize = 13
	}
	if override != ts.savedOverride {
		ts.savedOverride = override
		saveOverride(override)
	}
	ts.ThemeOverride.Set(override)
	ts.UIFont.Set(fp.UIFont)
	ts.UISize.Set(uiSize)
	ts.MarkdownFont.Set(fp.MarkdownFont)
	ts.MarkdownSize.Set(mdSize)
	ts.MarkdownLineHeight.Set(mdLH)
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
	light := BuildTheme(false, fp)
	dark := BuildTheme(true, fp)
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
		TrackWidth: ScrollTrack,
		ThumbWidth: 4,
		MinLength:  28,
		Thumb:      t.TextMuted.Alpha(0.26),
		Hover:      t.TextMuted.Alpha(0.52),
		Active:     t.TextMuted.Alpha(0.76),
	}
}

const tooltipDelay = 400 * time.Millisecond

func BuildTheme(dark bool, prefs ...FontPrefs) *ui.Theme {
	var fp FontPrefs
	if len(prefs) > 0 {
		fp = prefs[0]
	}
	uiSize := float32(fp.UISize)
	if uiSize < 12 || uiSize > 16 {
		uiSize = 14
	}
	base, pick := ui.LightTheme(), func(p HexPair) s.Color { return s.Hex(p.Light) }
	if dark {
		base, pick = ui.DarkTheme(), func(p HexPair) s.Color { return s.Hex(p.Dark) }
	}
	base = base.WithAccent(pick(AccentHex))
	base.Background = pick(BackgroundHex)
	base.Surface = pick(SurfaceHex)
	base.SurfaceHover = pick(SurfaceHoverHex)
	base.SurfacePressed = pick(SurfacePressedHex)
	base.Border = pick(BorderHex)
	base.Text = pick(TextHex)
	base.TextMuted = pick(TextMutedHex)
	base.Success = pick(SuccessHex)
	base.Warning = pick(WarningHex)
	base.Danger = pick(DangerHex)
	base.Inverse = pick(TextHex)
	base.InverseText = pick(BackgroundHex)
	base.Radius = RadiusMD
	base.Focus = pick(AccentHex).Alpha(0.35)
	base.FocusRingWidth = 3
	base.FocusRingOffset = 0
	base.Spacing = Space1
	base.TooltipDelay = tooltipDelay
	base.Font = fp.UIFont
	base.FontSize = uiSize
	scrollbars(base)
	return base
}
