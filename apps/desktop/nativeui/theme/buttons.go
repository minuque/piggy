package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant is a tactile button's material level, strongest first:
// a filled key, then softer keys, then no face at all.
type ButtonVariant int

const (
	ButtonPrimary ButtonVariant = iota
	ButtonSecondary
	ButtonTertiary
	ButtonGhost
	ButtonText
	ButtonDanger
)

// ButtonSize is a tactile button's size step. Every length scales with
// the label: the step's label size over 14, times the UI font size over
// 14, so md at the default UI size is the base the spec's millimetres
// are written in.
type ButtonSize int

const (
	ButtonSizeSM ButtonSize = iota
	ButtonSizeMD
	ButtonSizeLG
)

type buttonMetrics struct {
	u      float32
	label  float32
	height float32
	padX   float32
	radius float32
	gap    float32
}

func buttonMetricsFor(size ButtonSize, uiScale float32) buttonMetrics {
	m := buttonMetrics{u: uiScale, label: 12.5, height: 28, padX: 12, radius: 7, gap: 5}
	switch size {
	case ButtonSizeMD:
		m = buttonMetrics{u: uiScale, label: 14, height: 36, padX: 16, radius: 8, gap: 6}
	case ButtonSizeLG:
		m = buttonMetrics{u: uiScale, label: 16, height: 41, padX: 18, radius: 9.5, gap: 7}
	}
	w := uiScale
	return buttonMetrics{
		u:      m.label * w / 14,
		label:  m.label * w,
		height: m.height * w,
		padX:   m.padX * w,
		radius: m.radius * w,
		gap:    m.gap * w,
	}
}

var buttonTransition = &ui.Transition{
	Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
	Colors:    true,
	Shadow:    true,
	Pose:      true,
}

var arrowTransition = &ui.Transition{
	Animation: ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut},
	Pose:      true,
}

var (
	gradPrimaryRest    = ui.LinearGradient{Angle: 180, From: s.Palette.Accent, To: s.Palette.AccentPressed}
	gradPrimaryHover   = ui.LinearGradient{Angle: 180, From: s.Palette.Accent, To: s.Palette.AccentHover}
	gradPrimaryPressed = ui.LinearGradient{Angle: 180, From: s.Palette.AccentPressed, To: s.Palette.Accent}

	gradSecondaryRest    = ui.LinearGradient{Angle: 180, From: BtnSecondaryTop, To: BtnSecondaryBottom}
	gradSecondaryHover   = ui.LinearGradient{Angle: 180, From: BtnSecondaryTop, To: BtnSecondaryHoverBottom}
	gradSecondaryPressed = ui.LinearGradient{Angle: 180, From: BtnSecondaryBottom, To: BtnSecondaryTop}

	gradTertiaryRest    = ui.LinearGradient{Angle: 180, From: BtnTertiaryTop, To: BtnTertiaryBottom}
	gradTertiaryHover   = ui.LinearGradient{Angle: 180, From: BtnTertiaryHoverTop, To: BtnTertiaryHoverBottom}
	gradTertiaryPressed = ui.LinearGradient{Angle: 180, From: BtnTertiaryBottom, To: BtnTertiaryTop}

	gradDangerRest    = ui.LinearGradient{Angle: 180, From: BtnDangerTop, To: BtnDangerBottom}
	gradDangerHover   = ui.LinearGradient{Angle: 180, From: BtnDangerHoverTop, To: BtnDangerHoverBottom}
	gradDangerPressed = ui.LinearGradient{Angle: 180, From: BtnDangerBottom, To: BtnDangerTop}
)

type buttonShadowSet struct {
	rest, hover, pressed []s.BoxShadow
}

func transparentShadows() []s.BoxShadow {
	return []s.BoxShadow{
		{Inset: true, Color: s.Transparent},
		{Inset: true, Color: s.Transparent},
		{Color: s.Transparent},
		{Color: s.Transparent},
	}
}

// tactileShadows lays out the five material layers: a top highlight and
// a bottom shade inside the face, then a tight contact shadow and a
// soft lift under it. Pressed keeps the same four slots: the highlight
// becomes an inner shadow, the shade a white line (or padding on strong
// faces), and the lift collapses to the contact shadow.
func tactileShadows(u float32, strong bool) buttonShadowSet {
	hi := s.RGBA(255, 255, 255, 0.18)
	shade := s.RGBA(0, 0, 0, 0.16)
	contactA := float32(0.07)
	liftA := float32(0.09)
	pressInset := s.RGBA(0, 0, 0, 0.40)
	pressLine := s.Transparent
	if !strong {
		hi = BtnKeyHighlight
		shade = s.RGBA(0, 0, 0, 0.04)
		contactA = 0.035
		liftA = 0.045
		pressInset = BtnKeyPressInset
		pressLine = BtnKeyPressLine
	}
	contact := s.BoxShadow{Y: 1 * u, Blur: 2 * u, Color: s.RGBA(0, 0, 0, contactA)}
	lift := s.BoxShadow{Y: 3 * u, Blur: 8 * u, Spread: -2 * u, Color: s.RGBA(0, 0, 0, liftA)}
	liftHover := s.BoxShadow{Y: 6 * u, Blur: 12 * u, Spread: -4 * u, Color: s.RGBA(0, 0, 0, liftA)}
	topHi := s.BoxShadow{Y: 1 * u, Color: hi, Inset: true}
	botShade := s.BoxShadow{Y: -1 * u, Color: shade, Inset: true}
	return buttonShadowSet{
		rest: []s.BoxShadow{topHi, botShade, contact, lift},
		hover: []s.BoxShadow{
			topHi, botShade, contact, liftHover,
		},
		pressed: []s.BoxShadow{
			{Y: 1 * u, Blur: 2 * u, Color: pressInset, Inset: true},
			{Y: -1 * u, Color: pressLine, Inset: true},
			{Y: 1 * u, Blur: 1 * u, Color: s.RGBA(0, 0, 0, contactA)},
			{Color: s.Transparent},
		},
	}
}

func ghostShadows(u float32) buttonShadowSet {
	pressed := transparentShadows()
	pressed[0] = s.BoxShadow{Y: 1 * u, Blur: 2 * u, Color: BtnGhostPressInset, Inset: true}
	return buttonShadowSet{
		rest:    transparentShadows(),
		hover:   transparentShadows(),
		pressed: pressed,
	}
}

type buttonFace struct {
	gradients  [3]ui.Gradient
	border     s.Color
	label      s.Color
	shadowText bool
	shadows    buttonShadowSet
}

func buttonFaceFor(variant ButtonVariant, m buttonMetrics) (buttonFace, bool) {
	switch variant {
	case ButtonPrimary:
		return buttonFace{
			gradients:  [3]ui.Gradient{gradPrimaryRest, gradPrimaryHover, gradPrimaryPressed},
			border:     BtnPrimaryBorder,
			label:      s.Palette.AccentText,
			shadowText: true,
			shadows:    tactileShadows(m.u, true),
		}, true
	case ButtonDanger:
		return buttonFace{
			gradients:  [3]ui.Gradient{gradDangerRest, gradDangerHover, gradDangerPressed},
			border:     BtnDangerBorder,
			label:      s.Hex("#FFFFFF"),
			shadowText: true,
			shadows:    tactileShadows(m.u, true),
		}, true
	case ButtonSecondary:
		return buttonFace{
			gradients: [3]ui.Gradient{gradSecondaryRest, gradSecondaryHover, gradSecondaryPressed},
			border:    BtnSecondaryBorder,
			label:     s.Palette.Text,
			shadows:   tactileShadows(m.u, false),
		}, true
	case ButtonTertiary:
		return buttonFace{
			gradients: [3]ui.Gradient{gradTertiaryRest, gradTertiaryHover, gradTertiaryPressed},
			border:    BtnTertiaryBorder,
			label:     s.Palette.Text,
			shadows:   tactileShadows(m.u, false),
		}, true
	}
	return buttonFace{}, false
}

func buttonMaterial(variant ButtonVariant, m buttonMetrics) []s.Attr {
	weight := 600
	if variant == ButtonGhost || variant == ButtonText {
		weight = 500
	}
	common := []s.Attr{
		s.Height(m.height),
		s.Radius(m.radius),
		s.FontSize(m.label),
		s.FontWeight(weight),
		s.Gap(m.gap),
		s.Cursor(s.CursorPointer),
		ui.Animate(buttonTransition),
	}
	padX := m.padX
	if variant == ButtonText {
		padX = m.padX * 0.6
	}
	common = append(common, s.Padding(0, padX))

	if face, filled := buttonFaceFor(variant, m); filled {
		common = append(common,
			ui.GradientFill(face.gradients[0]),
			s.BorderWidth(m.u),
			s.BorderColor(face.border),
			s.TextColor(face.label),
			s.Shadow(face.shadows.rest),
			s.Hover(
				ui.GradientFill(face.gradients[1]),
				s.Shadow(face.shadows.hover),
			),
			s.Pressed(
				s.Y(1*m.u),
				ui.GradientFill(face.gradients[2]),
				s.Shadow(face.shadows.pressed),
			),
		)
		if face.shadowText {
			common = append(common, ui.TextShadow(0, -1*m.u, 0, s.RGBA(0, 0, 0, 0.25)))
		}
		return common
	}

	switch variant {
	case ButtonGhost:
		sh := ghostShadows(m.u)
		return append(common,
			s.Background(s.Transparent),
			s.BorderWidth(m.u),
			s.BorderColor(s.Transparent),
			s.TextColor(BtnTextLabel),
			s.Shadow(sh.rest),
			s.Hover(
				s.Background(BtnGhostHover),
				s.TextColor(s.Palette.Text),
				s.Shadow(sh.hover),
			),
			s.Pressed(
				s.Background(BtnGhostPressed),
				s.Shadow(sh.pressed),
			),
		)
	case ButtonText:
		return append(common,
			s.Background(s.Transparent),
			s.BorderWidth(m.u),
			s.BorderColor(s.Transparent),
			s.TextColor(BtnTextLabel),
			s.Underline(true),
			s.DecorationColor(BtnTextLabel),
			s.DecorationThickness(1*m.u),
			s.UnderlineOffset(3*m.u),
			s.Gap(8*m.u),
			s.Shadow(transparentShadows()),
			s.Hover(
				s.Background(s.Transparent),
				s.TextColor(s.Palette.Text),
			),
			s.Pressed(
				s.Background(s.Transparent),
			),
		)
	}
	return common
}

// Button returns a tactile button of the given variant and size with a
// text label: mygo's Button behavior (focus ring, disabled dimming,
// keyboard activation) under the material layers of palette.go. The
// caller may still override with Style; an override of the face should
// set its own GradientFill, since a background color alone paints under
// the gradient.
func Button(variant ButtonVariant, size ButtonSize, label string) ui.Element {
	c := ui.Current()
	uiScale := ui.Untrack(func() float32 { return ScalePx(c.Theme().FontSize, 1) })
	m := buttonMetricsFor(size, uiScale)
	el := ui.Button(label).Style(buttonMaterial(variant, m)...)
	if variant == ButtonText {
		el.Group()
		el.Children(func() {
			ui.Box().Style(
				s.GroupHover(s.X(2*m.u)),
				ui.Animate(arrowTransition),
			).Children(func() {
				StaticIcon("arrow-right", m.label*1.3, BtnTextLabel)
			})
		})
	}
	return el
}

func PrimaryButton(label string) ui.Element   { return Button(ButtonPrimary, ButtonSizeMD, label) }
func SecondaryButton(label string) ui.Element { return Button(ButtonSecondary, ButtonSizeMD, label) }
func TertiaryButton(label string) ui.Element  { return Button(ButtonTertiary, ButtonSizeMD, label) }
func GhostButton(label string) ui.Element     { return Button(ButtonGhost, ButtonSizeMD, label) }
func TextButton(label string) ui.Element      { return Button(ButtonText, ButtonSizeMD, label) }
func DangerButton(label string) ui.Element    { return Button(ButtonDanger, ButtonSizeMD, label) }
