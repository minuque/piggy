package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	SidebarBg     = s.LightDark(s.Hex("#F7F8FA"), s.Hex("#15161B"))
	SurfaceCard   = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#191A20"))
	SelectedBg    = s.LightDark(s.Hex("#EDEFF9"), s.Hex("#1A2143"))
	HoverBg       = s.LightDark(s.Hex("#F0F2F7"), s.Hex("#1D202B"))
	Cyan          = s.LightDark(s.Hex("#0891B2"), s.Hex("#22D3EE"))
	CyanSubtle    = s.LightDark(s.RGBA(8, 145, 178, 0.11), s.RGBA(34, 211, 238, 0.14))
	SuccessSubtle = s.LightDark(s.RGBA(22, 163, 74, 0.11), s.RGBA(34, 197, 94, 0.15))
	WarningSolid  = s.LightDark(s.Hex("#B45309"), s.Hex("#F59E0B"))
	DangerSolid   = s.LightDark(s.Hex("#DC2626"), s.Hex("#DC2626"))
	DangerSubtle  = s.LightDark(s.RGBA(220, 38, 38, 0.10), s.RGBA(220, 38, 38, 0.14))
	BorderSubtle  = s.LightDark(s.Hex("#ECEEF2"), s.Hex("#22252E"))
	UserBubbleBg  = s.LightDark(s.Hex("#F3F4F8"), s.Hex("#1E2028"))
	CodeSurfaceBg = s.LightDark(s.Hex("#F6F7F9"), s.Hex("#16171C"))
	StatusBarBg   = s.LightDark(s.Hex("#F4F5F8"), s.Hex("#171920"))
	FrameBg       = s.LightDark(s.Hex("#E9EBEF"), s.Hex("#0B0B0E"))
	TooltipBg     = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1B1C22"))
	TooltipBorder = s.LightDark(s.Hex("#E2E4EB"), s.Hex("#2F323E"))
	TooltipShadow = s.LightDark(s.RGBA(0, 0, 0, 0.08), s.RGBA(0, 0, 0, 0.30))

	BtnSecondaryTop         = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#262A34"))
	BtnSecondaryBottom      = s.LightDark(s.Hex("#F4F5F7"), s.Hex("#1E2129"))
	BtnSecondaryHoverBottom = s.LightDark(s.Hex("#FAFBFC"), s.Hex("#2C313D"))
	BtnSecondaryBorder      = s.LightDark(s.RGBA(15, 23, 42, 0.14), s.RGBA(255, 255, 255, 0.12))
	BtnTertiaryTop          = s.LightDark(s.Hex("#F3F4F6"), s.Hex("#20232C"))
	BtnTertiaryBottom       = s.LightDark(s.Hex("#E7E9EC"), s.Hex("#171A20"))
	BtnTertiaryHoverTop     = s.LightDark(s.Hex("#FAFBFC"), s.Hex("#272C36"))
	BtnTertiaryHoverBottom  = s.LightDark(s.Hex("#EEF0F3"), s.Hex("#1D212A"))
	BtnTertiaryBorder       = s.LightDark(s.RGBA(15, 23, 42, 0.10), s.RGBA(255, 255, 255, 0.08))
	BtnGhostHover           = s.LightDark(s.RGBA(15, 23, 42, 0.05), s.RGBA(255, 255, 255, 0.06))
	BtnGhostPressed         = s.LightDark(s.RGBA(15, 23, 42, 0.09), s.RGBA(255, 255, 255, 0.10))
	BtnKeyHighlight         = s.LightDark(s.RGBA(255, 255, 255, 0.35), s.RGBA(255, 255, 255, 0.16))
	BtnShadowContact        = s.LightDark(s.RGBA(0, 0, 0, 0.10), s.RGBA(0, 0, 0, 0.20))
	BtnShadowMid            = s.LightDark(s.RGBA(0, 0, 0, 0.05), s.RGBA(0, 0, 0, 0.20))
	BtnShadowLift           = s.LightDark(s.Transparent, s.RGBA(0, 0, 0, 0.24))
	BtnPrimaryBorder        = s.LightDark(s.RGBA(0, 0, 0, 0.20), s.RGBA(0, 0, 0, 0.35))
	BtnTextLabel            = s.LightDark(s.Hex("#3F4756"), s.Hex("#C6CAD4"))
	BtnKeyPressInset        = s.LightDark(s.RGBA(0, 0, 0, 0.14), s.RGBA(0, 0, 0, 0.34))
	BtnKeyPressLine         = s.LightDark(s.RGBA(255, 255, 255, 0.90), s.RGBA(255, 255, 255, 0.10))
	BtnGhostPressInset      = s.LightDark(s.RGBA(0, 0, 0, 0.12), s.RGBA(0, 0, 0, 0.35))
	BtnDangerTop            = s.Hex("#EF4444")
	BtnDangerBottom         = s.Hex("#DC2626")
	BtnDangerHoverTop       = s.Hex("#F87171")
	BtnDangerHoverBottom    = s.Hex("#EF4444")
	BtnDangerBorder         = s.Hex("#B91C1C")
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
		base.Font = fp.UIFont
		base.FontSize = uiSize
		scrollbars(base)
		return base
	}
	base := ui.LightTheme().WithAccent(s.Hex("#5E6AD2"))
	base.Background = s.Hex("#FCFCFD")
	base.Surface = s.Hex("#F6F7F9")
	base.SurfaceHover = s.Hex("#ECEEF2")
	base.SurfacePressed = s.Hex("#E3E6EC")
	base.Border = s.Hex("#E4E6EC")
	base.Text = s.Hex("#18181B")
	base.TextMuted = s.Hex("#6B7280")
	base.Inverse = s.Hex("#18181B")
	base.InverseText = s.Hex("#FCFCFD")
	base.Radius = 8
	base.Spacing = 4
	base.Font = fp.UIFont
	base.FontSize = uiSize
	scrollbars(base)
	return base
}
