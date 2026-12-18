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
		return buttonMetrics{height: 24, padX: 10, radius: 6, gap: 6, font: 12}
	}
	return buttonMetrics{height: 30, padX: 14, radius: 8, gap: 8, font: 13}
}

var buttonTransition = &ui.Transition{
	Animation: ui.Animation{Duration: 90 * time.Millisecond, Ease: ui.EaseOut},
	Colors:    true,
}

var litEdgeGradient = ui.LinearGradient{
	Angle: 180,
	From:  s.Palette.Text.Alpha(0.18),
	To:    s.Palette.Text.Alpha(0.06),
}

func faceShadows(w float32, dark bool) []s.BoxShadow {
	if dark {
		return []s.BoxShadow{
			{Y: 1 * w, Blur: 1 * w, Color: s.RGBA(0, 0, 0, 0.20)},
			{Y: 2 * w, Blur: 2 * w, Spread: -1 * w, Color: s.RGBA(0, 0, 0, 0.20)},
			{Y: 4 * w, Blur: 6 * w, Spread: -3 * w, Color: s.RGBA(0, 0, 0, 0.24)},
		}
	}
	return []s.BoxShadow{
		{Y: 0.5 * w, Blur: 1.5 * w, Color: s.RGBA(0, 0, 0, 0.13)},
		{Spread: 0.5 * w, Color: s.RGBA(0, 0, 0, 0.05)},
	}
}

func buttonMaterial(c *ui.Context, variant ButtonVariant, size ButtonSize) []s.Attr {
	th := c.Theme()
	w := theme.ScalePx(th.FontSize, 1)
	dark := th.Dark
	m := size.metrics()

	var rest, hover, pressed, label s.Color
	switch variant {
	case ButtonDanger:
		rest, hover, pressed = theme.DangerSolid, theme.BtnDangerHover, theme.BtnDangerPressed
		label = s.Hex("#FFFFFF")
	default:
		rest, hover, pressed, label = theme.BtnControl, theme.BtnControlHover, theme.BtnControlPressed, s.Palette.Text
		if variant == ButtonPrimary {
			accent := th.Resolve(s.Palette.Accent)
			rest = s.Palette.Accent
			hover = accent.Mix(s.Hex("#FFFFFF"), 0.08)
			pressed = accent.Mix(s.Hex("#000000"), 0.08)
			label = s.Palette.AccentText
		}
	}

	attrs := []s.Attr{
		s.Height(m.height * w),
		s.Padding(0, m.padX*w),
		s.Radius(m.radius * w),
		s.Gap(m.gap * w),
		s.FontSize(m.font * w),
		s.FontWeight(500),
		s.Cursor(s.CursorPointer),
		s.Background(rest),
		s.TextColor(label),
		s.Shadow(faceShadows(w, dark)),
		s.Hover(s.Background(hover)),
		s.Pressed(s.Background(pressed)),
		ui.Animate(buttonTransition),
	}
	if dark {
		attrs = append(attrs,
			s.BorderWidth(1*w),
			s.BorderColor(s.Palette.Text.Alpha(0.12)),
			ui.BorderGradient(litEdgeGradient),
		)
	} else {
		attrs = append(attrs, s.BorderWidth(0))
	}
	return attrs
}

func Button(variant ButtonVariant, label string) ui.Element {
	c := ui.Current()
	return ui.Button(label).Style(buttonMaterial(c, variant, ButtonMedium)...)
}

func SmallButton(variant ButtonVariant, label string) ui.Element {
	c := ui.Current()
	return ui.Button(label).Style(buttonMaterial(c, variant, ButtonSmall)...)
}

func PrimaryButton(label string) ui.Element   { return Button(ButtonPrimary, label) }
func SecondaryButton(label string) ui.Element { return Button(ButtonSecondary, label) }
func DangerButton(label string) ui.Element    { return Button(ButtonDanger, label) }
