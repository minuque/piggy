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
	DangerSolid   = s.LightDark(s.Hex("#DC2626"), s.Hex("#DC2626"))
	DangerSubtle  = s.LightDark(s.RGBA(220, 38, 38, 0.10), s.RGBA(220, 38, 38, 0.14))
	BorderSubtle  = s.LightDark(s.Hex("#ECEEF2"), s.Hex("#22252E"))
	UserBubbleBg  = s.LightDark(s.Hex("#F3F4F8"), s.Hex("#1E2028"))
	CodeSurfaceBg = s.LightDark(s.Hex("#F6F7F9"), s.Hex("#16171C"))
	StatusBarBg   = s.LightDark(s.Hex("#F4F5F8"), s.Hex("#171920"))
	FrameBg       = s.LightDark(s.Hex("#E9EBEF"), s.Hex("#0B0B0E"))
)

type FontPrefs struct {
	UIFont   string
	UISize   int
	CodeFont string
	CodeSize int
}

type ThemeState struct {
	ThemeOverride *ui.Signal[int]
	UIFont        *ui.Signal[string]
	UISize        *ui.Signal[float32]
	CodeFont      *ui.Signal[string]
	CodeSize      *ui.Signal[float32]
	ChatWidth     *ui.Signal[float32]
}

func NewThemeState() *ThemeState {
	return &ThemeState{
		ThemeOverride: ui.NewSignal(0),
		UIFont:        ui.NewSignal(""),
		UISize:        ui.NewSignal(float32(14)),
		CodeFont:      ui.NewSignal(""),
		CodeSize:      ui.NewSignal(float32(13)),
		ChatWidth:     ui.NewSignal(float32(820)),
	}
}

func (ts *ThemeState) Sync(override int, fp FontPrefs, chatWidth float32) {
	uiSize := float32(fp.UISize)
	if uiSize < 12 || uiSize > 16 {
		uiSize = 14
	}
	codeSize := float32(fp.CodeSize)
	if codeSize < 10 || codeSize > 16 {
		codeSize = 13
	}
	ts.ThemeOverride.Set(override)
	ts.UIFont.Set(fp.UIFont)
	ts.UISize.Set(uiSize)
	ts.CodeFont.Set(fp.CodeFont)
	ts.CodeSize.Set(codeSize)
	if chatWidth > 0 {
		ts.ChatWidth.Set(chatWidth)
	}
}

func (ts *ThemeState) MonoFont() string {
	if f := ts.CodeFont.Get(); f != "" {
		return f
	}
	return "monospace"
}

func (ts *ThemeState) FontPx(base float32) float32 {
	sz := ts.UISize.Get()
	if sz <= 0 {
		return base
	}
	return base * (sz / 14.0)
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
}

func scrollbars(t *ui.Theme) {
	t.ScrollbarWidth = 4
	t.Scrollbar = t.TextMuted.Alpha(0.28)
	t.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth: 10,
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
