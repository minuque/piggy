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

func buttonMaterial(c *ui.Context, variant ButtonVariant) []s.Attr {
	th := c.Theme()
	w := theme.ScalePx(th.FontSize, 1)
	dark := th.Dark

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
		s.Height(30 * w),
		s.Padding(0, 14*w),
		s.Radius(8 * w),
		s.Gap(8 * w),
		s.FontSize(13 * w),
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
	return ui.Button(label).Style(buttonMaterial(c, variant)...)
}

func PrimaryButton(label string) ui.Element   { return Button(ButtonPrimary, label) }
func SecondaryButton(label string) ui.Element { return Button(ButtonSecondary, label) }
func DangerButton(label string) ui.Element    { return Button(ButtonDanger, label) }
