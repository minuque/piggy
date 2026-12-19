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

func GhostButton(label string) ui.Element {
	c := ui.Current()
	w := theme.ScalePx(c.Theme().FontSize, 1)
	m := ButtonMedium.metrics()
	return ui.Button(label).Style(
		s.Height(m.height*w),
		s.Padding(0, 10*w),
		s.Radius(m.radius*w),
		s.Gap(6*w),
		s.FontSize(m.font*w),
		s.FontWeight(500),
		s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(s.Palette.TextMuted),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
		ui.Animate(buttonTransition),
	)
}

func SmallGhostButton(label string) ui.Element {
	c := ui.Current()
	w := theme.ScalePx(c.Theme().FontSize, 1)
	m := ButtonSmall.metrics()
	return ui.Button(label).Style(
		s.Height(m.height*w),
		s.Padding(0, 8*w),
		s.Radius(m.radius*w),
		s.Gap(5*w),
		s.FontSize(m.font*w),
		s.FontWeight(500),
		s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(s.Palette.TextMuted),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
		ui.Animate(buttonTransition),
	)
}

func spinningReloadGlyph(size float32, col s.Color, busy func() bool) ui.Element {
	svg := theme.GlyphSVG("rotate-cw")
	return ui.Box().Role(ui.RoleNone).Style(
		s.Width(size),
		s.Height(size),
		s.NoShrink(true),
	).Draw(func(p *ui.Painter, r ui.Rect) {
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
		spinningReloadGlyph(14, s.Palette.Text, busy)
		ui.Text(label).Style(s.FontSize(theme.ScalePx(c.Theme().FontSize, 13)), s.FontWeight(500), s.TextColor(s.Palette.Text))
	})
}

func GhostRetryButton(label string, busy func() bool, onClick func()) ui.Element {
	c := ui.Current()
	w := theme.ScalePx(c.Theme().FontSize, 1)
	m := ButtonSmall.metrics()
	btn := ui.ButtonBase().Label(label).Disabled(func() bool {
		return busy != nil && busy()
	}).Style(
		s.Height(m.height*w),
		s.Padding(0, 8*w),
		s.Radius(m.radius*w),
		s.Gap(5*w),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(s.Palette.TextMuted),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
		ui.Animate(buttonTransition),
	).OnClick(onClick)
	return btn.Children(func() {
		spinningReloadGlyph(12, s.Palette.TextMuted, busy)
		ui.Text(label).Style(s.FontSize(m.font*w), s.FontWeight(500))
	})
}
