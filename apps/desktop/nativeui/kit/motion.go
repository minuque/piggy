package kit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	ChatEase = ui.CubicBezier(0.1991947, 0.0106445, 0.2792094, 0.9102539)

	SlotAnim = ui.Animation{Duration: theme.MotionBase, Ease: ChatEase}

	DockAnim = ui.Animation{Duration: theme.MotionSlow, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}

	CollapseTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionBase, Ease: ChatEase},
		Opacity:   true,
	}
	HeightTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionBase, Ease: ChatEase},
		Height:    true,
	}
	ChevronTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut},
		Pose:      true,
	}
	FadeTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut},
		Opacity:   true,
	}
	ImageRevealTx = &ui.Transition{
		Animation:    ui.Animation{Duration: theme.MotionSlow, Ease: ChatEase},
		ExitDuration: theme.MotionBase,
		ExitEase:     ui.EaseOut,
		Opacity:      true,
		Pose:         true,
		Colors:       true,
	}
	PopoverTx = &ui.Transition{
		Animation:    ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut},
		ExitDuration: theme.MotionFast,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
	}
	DialogBackdropTx = &ui.Transition{
		Animation:    ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut},
		ExitDuration: theme.MotionFast,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
	}
	DialogPanelTx = &ui.Transition{
		Animation:    ui.Animation{Duration: theme.MotionBase, Ease: ChatEase},
		ExitDuration: theme.MotionFast,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
	}
	DockRevealTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionBase, Ease: ChatEase},
		Opacity:   true,
		Pose:      true,
	}
	ViewSwitchTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionFast, Ease: ChatEase},
		Opacity:   true,
		Pose:      true,
	}
	RowFadeTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionFast, Ease: ChatEase},
		Opacity:   true,
	}
	RowEnterTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionBase, Ease: ChatEase},
		Opacity:   true,
		Pose:      true,
	}
	LineSwapTx = &ui.Transition{
		Animation:    ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut},
		ExitDuration: theme.MotionFast,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
		AfterExits:   true,
	}
)

func reduceMotion() bool {
	if c := ui.Current(); c != nil {
		return ui.Untrack(func() bool { return c.Preferences().ReduceMotion })
	}
	return false
}

func CollapseMotion() style.Attr {
	if reduceMotion() {
		return style.Of(
			style.Overflow(style.Clip),
			ui.Animate(RowFadeTx),
			style.Enter(style.Opacity(0)),
			style.Exit(style.Opacity(0)),
		)
	}
	return style.Of(
		style.Overflow(style.Clip),
		ui.Animate(CollapseTx),
		style.Enter(style.Collapse(true), style.Opacity(0)),
		style.Exit(style.Collapse(true), style.Opacity(0)),
	)
}

const lineSwapRise = 8

func LineSwapMotion(entering bool) style.Attr {
	enter, exit := []style.Attr{style.Opacity(0)}, []style.Attr{style.Opacity(0)}
	if !reduceMotion() {
		enter, exit = append(enter, style.Y(lineSwapRise)), append(exit, style.Y(-lineSwapRise))
	}
	attrs := []style.Attr{ui.Animate(LineSwapTx), style.Exit(exit...)}
	if entering {
		attrs = append(attrs, style.Enter(enter...))
	}
	return style.Of(attrs...)
}

func DockRevealMotion() style.Attr {
	if reduceMotion() {
		return style.Of(
			ui.Animate(RowFadeTx),
			style.Enter(style.Opacity(0)),
		)
	}
	return style.Of(
		ui.Animate(DockRevealTx),
		style.Enter(style.Opacity(0), style.Y(8)),
	)
}

func PopoverMotion(side ui.Side) style.Attr {
	if reduceMotion() {
		return style.Of(
			ui.Animate(PopoverTx),
			style.Enter(style.Opacity(0)),
			style.Exit(style.Opacity(0)),
		)
	}
	switch side {
	case ui.SideTop:
		return style.Of(
			style.Origin(0.5, 1),
			ui.Animate(PopoverTx),
			style.Enter(style.Opacity(0), style.Y(4), style.ScaleX(0.98), style.ScaleY(0.96)),
			style.Exit(style.Opacity(0), style.Y(2), style.Scale(0.98)),
		)
	case ui.SideRight:
		return style.Of(
			style.Origin(0, 0.5),
			ui.Animate(PopoverTx),
			style.Enter(style.Opacity(0), style.X(-4), style.ScaleX(0.96), style.ScaleY(0.98)),
			style.Exit(style.Opacity(0), style.X(-2), style.Scale(0.98)),
		)
	case ui.SideLeft:
		return style.Of(
			style.Origin(1, 0.5),
			ui.Animate(PopoverTx),
			style.Enter(style.Opacity(0), style.X(4), style.ScaleX(0.96), style.ScaleY(0.98)),
			style.Exit(style.Opacity(0), style.X(2), style.Scale(0.98)),
		)
	default:
		return style.Of(
			style.Origin(0.5, 0),
			ui.Animate(PopoverTx),
			style.Enter(style.Opacity(0), style.Y(-4), style.ScaleX(0.98), style.ScaleY(0.96)),
			style.Exit(style.Opacity(0), style.Y(-2), style.Scale(0.98)),
		)
	}
}

func DialogBackdropMotion() style.Attr {
	tx := DialogBackdropTx
	if reduceMotion() {
		tx = RowFadeTx
	}
	return style.Of(
		ui.Animate(tx),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	)
}

func DialogPanelMotion() style.Attr {
	if reduceMotion() {
		return style.Of(
			ui.Animate(DialogPanelTx),
			style.Enter(style.Opacity(0)),
			style.Exit(style.Opacity(0)),
		)
	}
	return style.Of(
		ui.Animate(DialogPanelTx),
		style.Enter(style.Opacity(0), style.Scale(0.97)),
		style.Exit(style.Opacity(0), style.Scale(0.98)),
	)
}

func lightboxOriginPoint(origin ui.Rect, win ui.Size) (float32, float32, bool) {
	if origin.W <= 0 || origin.H <= 0 || win.Width <= 0 || win.Height <= 0 {
		return 0.5, 0.5, false
	}
	ox := (origin.X + origin.W/2) / win.Width
	oy := (origin.Y + origin.H/2) / win.Height
	return min(float32(0.92), max(float32(0.08), ox)), min(float32(0.92), max(float32(0.08), oy)), true
}

func LightboxStageMotion(origin ui.Rect, win ui.Size) style.Attr {
	if reduceMotion() {
		return style.Of(
			ui.Animate(RowFadeTx),
			style.Enter(style.Opacity(0)),
			style.Exit(style.Opacity(0)),
		)
	}
	ox, oy, anchored := lightboxOriginPoint(origin, win)
	enterScale, exitScale := float32(0.95), float32(0.97)
	if anchored {
		enterScale, exitScale = 0.86, 0.90
	}
	return style.Of(
		style.Origin(ox, oy),
		ui.Animate(DialogPanelTx),
		style.Enter(style.Opacity(0), style.Scale(enterScale)),
		style.Exit(style.Opacity(0), style.Scale(exitScale)),
	)
}

func ViewSwitchMotion() style.Attr {
	if reduceMotion() {
		return style.Of(
			ui.Animate(RowFadeTx),
			style.Enter(style.Opacity(0)),
		)
	}
	return style.Of(
		ui.Animate(ViewSwitchTx),
		style.Enter(style.Opacity(0), style.Y(4)),
	)
}

func DimChevron(open func() bool, size float32) ui.Element {
	return turnOnOpen(theme.StaticIcon("chevron-right", size, theme.TextDim), open)
}

func DisclosureChevron(trigger ui.Element, open func() bool, size float32) ui.Element {
	var el ui.Element
	if trigger.Valid() {
		el = theme.StaticIconFor(trigger, "chevron-right", size, style.Palette.TextMuted, style.Palette.Text)
	} else {
		el = theme.StaticIcon("chevron-right", size, style.Palette.TextMuted)
	}
	return turnOnOpen(el, open)
}

func turnOnOpen(el ui.Element, open func() bool) ui.Element {
	return el.Style(
		ui.Animate(ChevronTx),
		style.Dynamic(func() style.Attr {
			if open() {
				return style.Rotate(90)
			}
			return style.Rotate(0)
		}),
	)
}
