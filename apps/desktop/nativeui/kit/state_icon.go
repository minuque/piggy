package kit

import (
	"github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func StateIcon(state string) (string, style.Color) {
	switch state {
	case "waiting":
		return "message-circle-question", style.Palette.Warning
	case "running":
		return "circle-dashed", theme.Cyan
	case "unread":
		return "circle-check", style.Palette.Success
	case "error":
		return "circle-alert", style.Palette.Danger
	case "draft":
		return "pen", style.Palette.Warning
	default:
		return "", style.Palette.TextMuted
	}
}
