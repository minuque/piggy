package theme

import s "github.com/egoist/mygo/style"

type BoardGrid struct{ Line, Text, Plate s.Color }

var (
	BoardGridLight = BoardGrid{Line: s.RGBA(60, 72, 110, 0.16), Text: s.Hex("#4A5270"), Plate: s.RGBA(255, 255, 255, 0.82)}
	BoardGridDark  = BoardGrid{Line: s.RGBA(190, 200, 235, 0.18), Text: s.Hex("#B9C1DC"), Plate: s.RGBA(18, 18, 18, 0.82)}
)

func ContentColor(r, g, b uint8, alpha float32) s.Color { return s.RGBA(r, g, b, alpha) }
