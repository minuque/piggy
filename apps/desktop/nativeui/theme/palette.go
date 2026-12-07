package theme

import "github.com/egoist/mygo/ui"

type FontPrefs struct {
	UIFont   string
	UISize   int
	CodeFont string
	CodeSize int
}

type Palette struct {
	Theme         *ui.Theme
	UIFont        string
	UISize        float32
	CodeFont      string
	CodeSize      float32
	SidebarBg     ui.Color
	SurfaceCard   ui.Color
	SelectedBg    ui.Color
	HoverBg       ui.Color
	Cyan          ui.Color
	CyanSubtle    ui.Color
	DangerSolid   ui.Color
	DangerSubtle  ui.Color
	BorderSubtle  ui.Color
	UserBubbleBg  ui.Color
	CodeSurfaceBg ui.Color
	StatusBarBg   ui.Color
	FrameBg       ui.Color
}

func (p Palette) MonoFont() string {
	if p.CodeFont != "" {
		return p.CodeFont
	}
	return "monospace"
}

func (p Palette) FontPx(base float32) float32 {
	if p.UISize <= 0 {
		return base
	}
	return base * (p.UISize / 14.0)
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

func BuildPalette(dark bool, prefs ...FontPrefs) Palette {
	var fp FontPrefs
	if len(prefs) > 0 {
		fp = prefs[0]
	}
	uiSize := float32(fp.UISize)
	if uiSize < 12 || uiSize > 16 {
		uiSize = 14
	}
	codeSize := float32(fp.CodeSize)
	if codeSize < 10 || codeSize > 16 {
		codeSize = 13
	}

	var base *ui.Theme
	if dark {
		base = ui.DarkTheme().WithAccent(ui.Hex("#5E6AD2"))
		base.Background = ui.Hex("#121216")
		base.Surface = ui.Hex("#18191E")
		base.SurfaceHover = ui.Hex("#20222A")
		base.SurfacePressed = ui.Hex("#272A34")
		base.Border = ui.Hex("#2A2D37")
		base.Text = ui.Hex("#F3F4F6")
		base.TextMuted = ui.Hex("#9CA3AF")
		base.Inverse = ui.Hex("#F3F4F6")
		base.InverseText = ui.Hex("#121216")
		base.Radius = 8
		base.Spacing = 4
		base.Font = fp.UIFont
		base.FontSize = uiSize
		scrollbars(base)
		return Palette{
			Theme:         base,
			UIFont:        fp.UIFont,
			UISize:        uiSize,
			CodeFont:      fp.CodeFont,
			CodeSize:      codeSize,
			SidebarBg:     ui.Hex("#15161B"),
			SurfaceCard:   ui.Hex("#191A20"),
			SelectedBg:    ui.Hex("#1A2143"),
			HoverBg:       ui.Hex("#1D202B"),
			Cyan:          ui.Hex("#22D3EE"),
			CyanSubtle:    ui.RGBA(34, 211, 238, 0.14),
			DangerSolid:   ui.Hex("#DC2626"),
			DangerSubtle:  ui.RGBA(220, 38, 38, 0.14),
			BorderSubtle:  ui.Hex("#22252E"),
			UserBubbleBg:  ui.Hex("#1E2028"),
			CodeSurfaceBg: ui.Hex("#16171C"),
			StatusBarBg:   ui.Hex("#171920"),
			FrameBg:       ui.Hex("#0B0B0E"),
		}
	}

	base = ui.LightTheme().WithAccent(ui.Hex("#5E6AD2"))
	base.Background = ui.Hex("#FCFCFD")
	base.Surface = ui.Hex("#F6F7F9")
	base.SurfaceHover = ui.Hex("#ECEEF2")
	base.SurfacePressed = ui.Hex("#E3E6EC")
	base.Border = ui.Hex("#E4E6EC")
	base.Text = ui.Hex("#18181B")
	base.TextMuted = ui.Hex("#6B7280")
	base.Inverse = ui.Hex("#18181B")
	base.InverseText = ui.Hex("#FCFCFD")
	base.Radius = 8
	base.Spacing = 4
	base.Font = fp.UIFont
	base.FontSize = uiSize
	scrollbars(base)
	return Palette{
		Theme:         base,
		UIFont:        fp.UIFont,
		UISize:        uiSize,
		CodeFont:      fp.CodeFont,
		CodeSize:      codeSize,
		SidebarBg:     ui.Hex("#F7F8FA"),
		SurfaceCard:   ui.Hex("#FFFFFF"),
		SelectedBg:    ui.Hex("#EDEFF9"),
		HoverBg:       ui.Hex("#F0F2F7"),
		Cyan:          ui.Hex("#0891B2"),
		CyanSubtle:    ui.RGBA(8, 145, 178, 0.11),
		DangerSolid:   ui.Hex("#DC2626"),
		DangerSubtle:  ui.RGBA(220, 38, 38, 0.10),
		BorderSubtle:  ui.Hex("#ECEEF2"),
		UserBubbleBg:  ui.Hex("#F3F4F8"),
		CodeSurfaceBg: ui.Hex("#F6F7F9"),
		StatusBarBg:   ui.Hex("#F4F5F8"),
		FrameBg:       ui.Hex("#E9EBEF"),
	}
}
