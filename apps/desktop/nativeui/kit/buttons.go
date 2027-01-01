package kit

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ButtonVariant int

const (
	ButtonPrimary ButtonVariant = iota
	ButtonSecondary
	ButtonDanger
)

type ButtonSize int

const (
	ButtonMedium ButtonSize = iota
	ButtonSmall
)

type buttonMetrics struct {
	height, padX, radius, gap, font float32
}

func (size ButtonSize) metrics() buttonMetrics {
	if size == ButtonSmall {
		return buttonMetrics{height: theme.ControlSM, padX: theme.Space2, radius: theme.RadiusMD, gap: theme.Space1, font: theme.TextSM}
	}
	return buttonMetrics{height: theme.ControlLG, padX: theme.Space3, radius: theme.RadiusLG, gap: theme.Space2, font: theme.TextMD}
}

var buttonTransition = &ui.Transition{
	Animation: ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut},
	Colors:    true,
}

func buttonMaterial(c *ui.Context, variant ButtonVariant, size ButtonSize) []s.Attr {
	th := c.Theme()
	w := theme.ScalePx(th.FontSize, 1)
	m := size.metrics()

	rest, label, edge := theme.FieldBg, s.Palette.Text, theme.FieldBorder
	switch variant {
	case ButtonDanger:
		rest, label, edge = theme.DangerSolid, theme.White, s.Transparent
	case ButtonPrimary:
		rest, label, edge = th.Resolve(s.Palette.Accent), s.Palette.AccentText, s.Transparent
	}
	hover, pressed := rest.Mix(theme.Black, 0.10), rest.Mix(theme.Black, 0.16)
	if variant == ButtonSecondary {
		hover, pressed = s.Palette.Surface, s.Palette.SurfaceHover
	}

	attrs := []s.Attr{
		s.Height(m.height * w),
		s.Padding(0, m.padX*w),
		s.Radius(m.radius * w),
		s.Gap(m.gap * w),
		s.FontSize(m.font * w),
		s.FontWeight(theme.WeightMedium),
		s.Cursor(s.CursorPointer),
		s.Background(rest),
		s.TextColor(label),
		s.BorderWidth(1 * w),
		s.BorderColor(edge),
		s.Hover(s.Background(hover)),
		s.Pressed(s.Background(pressed)),
		ui.Animate(buttonTransition),
	}
	return attrs
}

var keyIcons = map[string]string{"Enter": "corner-down-left", "↑↓": "arrow-up-down"}

func KeyCap(label string) ui.Element {
	return keyCap(label, s.Palette.TextMuted).Style(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Transparent))
}

func AccentKeyCap(label string) ui.Element {
	return keyCap(label, s.Palette.AccentText).Style(s.BorderColor(s.Palette.AccentText.Alpha(0.3)))
}

func OutlineKeyCap(label string) ui.Element {
	return keyCap(label, s.Palette.Text).Style(s.MinWidth(theme.Space6), s.MinHeight(theme.Space6), s.Padding(0, theme.Space2), s.Background(theme.FieldBg), s.BorderColor(s.Palette.Border))
}

func keyCap(label string, color s.Color) ui.Element {
	return ui.Box().Label(label).Style(
		s.MinWidth(theme.Space5),
		s.MinHeight(theme.Space5),
		s.Padding(0, theme.Space1),
		s.Radius(theme.RadiusSM),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	).Children(func() {
		if icon, ok := keyIcons[label]; ok {
			theme.StaticIcon(icon, theme.IconSM, color).Style(theme.TextIcon(theme.TextXS))
			return
		}
		ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(color), s.SingleLine(true))
	})
}

func labelButton(label string) ui.Element {
	button := ui.Button("").Label(label)
	if label == "" {
		return button
	}
	return CutTip(button).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}

func Button(variant ButtonVariant, label string) ui.Element {
	c := ui.Current()
	return labelButton(label).Style(buttonMaterial(c, variant, ButtonMedium)...)
}

func SmallButton(variant ButtonVariant, label string) ui.Element {
	c := ui.Current()
	return labelButton(label).Style(buttonMaterial(c, variant, ButtonSmall)...)
}

func PrimaryButton(label string) ui.Element   { return Button(ButtonPrimary, label) }
func SecondaryButton(label string) ui.Element { return Button(ButtonSecondary, label) }
func DangerButton(label string) ui.Element    { return Button(ButtonDanger, label) }

func StopHover() s.Attr { return s.Hover(s.TextColor(s.Palette.Danger)) }

func StopButton(label string) ui.Element {
	return Button(ButtonSecondary, label).Style(StopHover())
}

func ghostMaterial(c *ui.Context, size ButtonSize) []s.Attr {
	w := theme.ScalePx(c.Theme().FontSize, 1)
	m := size.metrics()
	padX := float32(theme.Space3)
	if size == ButtonSmall {
		padX = theme.Space2
	}
	return []s.Attr{
		s.Height(m.height * w),
		s.Padding(0, padX*w),
		s.Radius(m.radius * w),
		s.Gap(m.gap * w),
		s.FontSize(m.font * w),
		s.FontWeight(theme.WeightMedium),
		s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(s.Palette.TextMuted),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
		ui.Animate(buttonTransition),
	}
}

func GhostButton(label string) ui.Element {
	return labelButton(label).Style(ghostMaterial(ui.Current(), ButtonMedium)...)
}

func SmallGhostButton(label string) ui.Element {
	return labelButton(label).Style(ghostMaterial(ui.Current(), ButtonSmall)...)
}

func SpinningReload(size float32, col s.Color, busy func() bool) ui.Element {
	return spinningReloadGlyph(size, col, busy)
}

func spinningReloadGlyph(size float32, col s.Color, busy func() bool) ui.Element {
	svg := theme.GlyphSVG("rotate-cw")
	box := ui.Box().Role(ui.RoleNone).Style(
		s.Width(size),
		s.Height(size),
		s.NoShrink(true),
	)
	if busy != nil {
		ui.Effect(func() { busy(); box.Repaint() })
	}
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		active := busy != nil && busy()
		if !active || p.ReduceMotion() {
			p.Icon(svg, r, col)
			return
		}
		const period = 900.0
		ms := float64(p.Now().UnixMilli() % int64(period))
		deg := float32((ms / period) * 360)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		p.Transform(ui.Rotation(deg).Around(cx, cy), func() {
			p.Icon(svg, r, col)
		})
		p.RepaintAfter(33 * time.Millisecond)
	})
}

func RetryButton(label string, busy func() bool, onClick func()) ui.Element {
	c := ui.Current()
	btn := ui.ButtonBase().Label(label).Disabled(func() bool {
		return busy != nil && busy()
	}).Style(append(buttonMaterial(c, ButtonSecondary, ButtonMedium), s.Align(s.Center))...).OnClick(onClick)
	return btn.Children(func() {
		spinningReloadGlyph(theme.IconMD, s.Palette.Text, busy).Style(theme.TextIcon(theme.TextMD))
		ui.Text(label).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text), s.SingleLine(true))
	})
}

func GhostRetryButton(label string, busy func() bool, onClick func()) ui.Element {
	btn := ui.ButtonBase().Label(label).Disabled(func() bool {
		return busy != nil && busy()
	}).Style(append(ghostMaterial(ui.Current(), ButtonSmall), s.Align(s.Center))...).OnClick(onClick)
	return btn.Children(func() {
		spinningReloadGlyph(theme.IconMD, s.Palette.TextMuted, busy).Style(theme.TextIcon(theme.TextSM))
		ui.Text(label).Style(s.SingleLine(true))
	})
}
