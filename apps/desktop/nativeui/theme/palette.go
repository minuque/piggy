package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	SidebarBg     = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#121216"))
	SurfaceCard   = s.LightDark(s.Hex("#F7F8FA"), s.Hex("#191A20"))
	SelectedBg    = s.LightDark(s.Hex("#EDEFF9"), s.Hex("#1A2143"))
	HoverBg       = s.LightDark(s.Hex("#F0F2F7"), s.Hex("#1D202B"))
	InboxCardLine = s.LightDark(s.Palette.Accent, s.Transparent)
	Cyan          = s.LightDark(s.Hex("#0E7490"), s.Hex("#22D3EE"))
	CyanSubtle    = s.LightDark(s.RGBA(14, 116, 144, 0.11), s.RGBA(34, 211, 238, 0.14))
	SuccessSubtle = s.LightDark(s.RGBA(22, 163, 74, 0.11), s.RGBA(34, 197, 94, 0.15))
	WarningSolid  = s.LightDark(s.Hex("#A16207"), s.Hex("#F59E0B"))
	DangerSolid   = s.LightDark(s.Hex("#DC2626"), s.Hex("#DC2626"))
	DangerSubtle  = s.LightDark(s.RGBA(220, 38, 38, 0.10), s.RGBA(220, 38, 38, 0.14))
	BorderSubtle  = s.LightDark(s.Hex("#ECEEF2"), s.Hex("#22252E"))
	TreeGuide     = s.LightDark(s.Hex("#E2E5EB"), s.Hex("#2A2E38"))
	MinimapMarker = s.LightDark(s.Hex("#CDD1DA"), s.Hex("#3A3E4A"))
	RowFlash      = s.LightDark(s.RGBA(37, 99, 235, 0.08), s.RGBA(96, 165, 250, 0.12))
	UserBubbleBg  = s.LightDark(s.Hex("#F3F4F8"), s.Hex("#1E2028"))
	CodeSurfaceBg = s.LightDark(s.Hex("#F6F7F9"), s.Hex("#16171C"))
	StatusBarBg   = s.LightDark(s.Hex("#F4F5F8"), s.Hex("#171920"))
	FrameBg       = s.LightDark(s.Hex("#E9EBEF"), s.Hex("#0B0B0E"))
	TooltipBg     = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1B1C22"))
	TooltipBorder = s.LightDark(s.Hex("#E2E4EB"), s.Hex("#2F323E"))
	TooltipShadow = s.LightDark(s.RGBA(0, 0, 0, 0.08), s.RGBA(0, 0, 0, 0.30))

	ContextPrompt   = s.LightDark(s.Hex("#7C3AED"), s.Hex("#8B5CF6"))
	ContextTools    = s.LightDark(s.Hex("#DB2777"), s.Hex("#EC4899"))
	ContextMemory   = s.LightDark(s.Hex("#CA8A04"), s.Hex("#EAB308"))
	ContextMcp      = s.LightDark(s.Hex("#059669"), s.Hex("#10B981"))
	ContextSkills   = s.LightDark(s.Hex("#EA580C"), s.Hex("#F97316"))
	ContextMessages = s.LightDark(s.Hex("#2563EB"), s.Hex("#3B82F6"))
	ContextFree     = s.LightDark(s.Hex("#E6E8EE"), s.Hex("#2E2F36"))
	ContextReserved = s.LightDark(s.Hex("#BFC4CF"), s.Hex("#4A4C55"))

	BtnControl        = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#404047"))
	BtnControlHover   = s.LightDark(s.Hex("#F7F7F9"), s.Hex("#4A4A52"))
	BtnControlPressed = BtnControl.Mix(s.Hex("#000000"), 0.08)
	BtnDangerHover    = DangerSolid.Mix(s.Hex("#FFFFFF"), 0.08)
	BtnDangerPressed  = DangerSolid.Mix(s.Hex("#000000"), 0.08)

	EmptyAccent  = s.LightDark(s.Hex("#7A869D"), s.Hex("#9AA4B8"))
	EmptyNeutral = s.LightDark(s.Hex("#6B7280"), s.Hex("#8A909E"))
	EmptyAlert   = s.LightDark(s.Hex("#B45353"), s.Hex("#D97A7A"))
)

func tooltipStyle(fontSize float32) s.Attr {
	return s.Of(
		s.Padding(5, 10),
		s.Radius(8),
		s.FontSize(fontSize),
		s.Background(TooltipBg),
		s.TextColor(s.Palette.Text),
		s.BorderWidth(1),
		s.BorderColor(TooltipBorder),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: TooltipShadow}),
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
		ChatMaxWidth:       ui.NewSignal(float32(832)),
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
	if dark {
		base := ui.DarkTheme().WithAccent(s.Hex("#5E6AD2"))
		base.Background = s.Hex("#121216")
		base.Surface = s.Hex("#18191E")
		base.SurfaceHover = s.Hex("#20222A")
		base.SurfacePressed = s.Hex("#272A34")
		base.Border = s.Hex("#2A2D37")
		base.Text = s.Hex("#F3F4F6")
		base.TextMuted = s.Hex("#9CA3AF")
		base.Inverse = s.Hex("#F3F4F6")
		base.InverseText = s.Hex("#121216")
		base.Radius = 8
		base.Spacing = 4
		base.TooltipDelay = tooltipDelay
		base.Font = fp.UIFont
		base.FontSize = uiSize
		scrollbars(base)
		return base
	}
	base := ui.LightTheme().WithAccent(s.Hex("#5E6AD2"))
	base.Background = s.Hex("#FFFFFF")
	base.Surface = s.Hex("#ECEEF2")
	base.SurfaceHover = s.Hex("#E3E6EC")
	base.SurfacePressed = s.Hex("#DADEE6")
	base.Border = s.Hex("#D6DAE3")
	base.Text = s.Hex("#18181B")
	base.TextMuted = s.Hex("#4B5563")
	base.Inverse = s.Hex("#18181B")
	base.InverseText = s.Hex("#FFFFFF")
	base.Radius = 8
	base.Spacing = 4
	base.TooltipDelay = tooltipDelay
	base.Font = fp.UIFont
	base.FontSize = uiSize
	scrollbars(base)
	return base
}
