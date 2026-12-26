package theme

import s "github.com/egoist/mygo/style"

var (
	FieldBg     = s.LightDark(White, White.Alpha(0.05))
	FieldBorder = s.LightDark(s.Hex(BorderHex.Light), White.Alpha(0.14))
	FieldHover  = s.LightDark(s.Hex("#D4D4D4"), White.Alpha(0.22))
)

func Field() s.Attr {
	return s.Of(
		s.Background(FieldBg),
		s.BorderColor(FieldBorder),
		s.Hover(s.Background(FieldBg), s.BorderColor(FieldHover)),
		s.Focused(s.BorderColor(s.Palette.Accent)),
	)
}
