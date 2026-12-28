package kit

import "github.com/egoist/mygo/style"

func SettledWidth(moving func() bool, settled func() float32) style.Attr {
	return style.Width(func() style.Length {
		if moving() {
			if w := settled(); w > 0 {
				return style.Px(w)
			}
		}
		return style.Fill
	})
}
