package header

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Switch struct {
	Key     string
	Binding string
	Icon    string
	Static  bool
	Label   func() string
	Active  func() bool
	OnClick func()
	Badge   func()
	Extra   func()
}

func SwitchButton(ts *theme.ThemeState, hub *session.Hub, sw Switch) {
	padX := float32(theme.Space1)
	if sw.Extra != nil {
		padX = theme.Space2
	}
	btn := ui.ButtonBase().Key(sw.Key).Label(sw.Label).Style(
		style.MinWidth(30),
		style.Height(theme.ControlSM),
		style.Padding(0, padX),
		style.Radius(theme.RadiusSM),
		style.Gap(theme.Space1),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Background(func() style.Color {
			if sw.Active() {
				return theme.RaisedBg
			}
			return style.Transparent
		}),
		theme.RaisedHover(sw.Active),
		theme.RaisedLift(sw.Active),
	).OnClick(sw.OnClick)
	theme.ShortcutTooltip(ts, btn, sw.Label, kit.KeybindingHint(hub.KeyFor, sw.Binding))
	btn.Children(func() {
		ui.Box().Style(style.Width(16), style.Height(16), style.NoShrink(true)).Children(func() {
			color := func() style.Color {
				if sw.Active() {
					return style.Palette.Accent
				}
				return style.Palette.TextMuted
			}
			if sw.Static {
				theme.StaticIconFunc(sw.Icon, theme.IconLG, color)
			} else {
				theme.GlyphForFunc(btn, func() string { return sw.Icon }, theme.IconLG, color)
			}
			if sw.Badge != nil {
				sw.Badge()
			}
		})
		if sw.Extra != nil {
			sw.Extra()
		}
	})
}

func SwitchDot() {
	ui.Box().Style(
		style.Position(style.Absolute),
		style.Top(-3),
		style.Right(-3),
		style.Width(8),
		style.Height(8),
		style.Radius(theme.RadiusFull),
		style.Background(theme.Cyan),
		style.BorderWidth(2),
		style.BorderColor(style.Palette.Background),
		style.NoShrink(true),
	)
}
