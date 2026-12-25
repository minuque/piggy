package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func SquareButton[V ui.StringValue](label V, side float32) ui.Element {
	return ui.ButtonBase().Label(label).Tooltip(label).Style(
		s.Width(side),
		s.Height(side),
		s.Radius(theme.RadiusSM),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg)),
	)
}
