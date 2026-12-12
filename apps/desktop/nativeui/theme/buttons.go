package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant is a button's level: the theme accent's primary, the
// plain control face, or the danger face. Parameters follow kero's
// button: a solid face, tight edge shadows, hover shifts the fill,
// pressed deepens it, and the label is 13px at weight 500.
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

// faceShadows is the face's drop shadow for the appearance the button
// is built in: in the light a tight contact shadow and a hairline ring;
// in the dark three tight layers under a lit edge. The same in every
// state, as kero's face.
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
	w := ScalePx(th.FontSize, 1)
	dark := th.Dark

	var rest, hover, pressed, label s.Color
	switch variant {
	case ButtonDanger:
		rest, hover, pressed = DangerSolid, BtnDangerHover, BtnDangerPressed
		label = s.Hex("#FFFFFF")
	default:
		rest, hover, pressed, label = BtnControl, BtnControlHover, BtnControlPressed, s.Palette.Text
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

// Button returns a kero-parameter button of the given variant with a
// text label: mygo's Button behavior (focus ring, disabled dimming,
// keyboard activation) under kero's face. The caller may still override
// with Style.
func Button(variant ButtonVariant, label string) ui.Element {
	c := ui.Current()
	return ui.Button(label).Style(buttonMaterial(c, variant)...)
}

func PrimaryButton(label string) ui.Element   { return Button(ButtonPrimary, label) }
func SecondaryButton(label string) ui.Element { return Button(ButtonSecondary, label) }
func DangerButton(label string) ui.Element    { return Button(ButtonDanger, label) }
