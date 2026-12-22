package theme

type DiagramPalette struct {
	Bg         string
	Fg         string
	Muted      string
	Line       string
	Surface    string
	SurfaceAlt string
	Border     string
	Accent     string
	Critical   string
}

var (
	DiagramLight = DiagramPalette{
		Bg:         BackgroundHex.Light,
		Fg:         TextHex.Light,
		Muted:      TextMutedHex.Light,
		Line:       TextMutedHex.Light,
		Surface:    CodeSurfaceHex.Light,
		SurfaceAlt: SurfaceHex.Light,
		Border:     BorderHex.Light,
		Accent:     AccentHex,
		Critical:   DangerHex.Light,
	}
	DiagramDark = DiagramPalette{
		Bg:         SurfaceCardHex.Dark,
		Fg:         TextHex.Dark,
		Muted:      TextMutedHex.Dark,
		Line:       TextMutedHex.Dark,
		Surface:    SurfaceHoverHex.Dark,
		SurfaceAlt: SurfacePressedHex.Dark,
		Border:     "#373B49",
		Accent:     AccentHex,
		Critical:   DangerHex.Dark,
	}
)
