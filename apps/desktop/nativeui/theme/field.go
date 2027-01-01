package theme

import s "github.com/egoist/mygo/style"

var (
	FieldBg     = s.LightDark(SurfaceCard, White.Alpha(0.05))
	FieldBorder = s.LightDark(s.Palette.Border, White.Alpha(0.14))
	FieldHover  = s.LightDark(s.Palette.Text.Alpha(0.175), White.Alpha(0.22))
)

func Field() s.Attr {
	return s.Of(
		s.Background(FieldBg),
		s.BorderColor(FieldBorder),
		s.Hover(s.Background(FieldBg), s.BorderColor(FieldHover)),
		s.Focused(s.BorderColor(s.Palette.Accent)),
		s.Invalid(s.BorderColor(s.Palette.Danger)),
	)
}
