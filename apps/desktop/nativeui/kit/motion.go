package kit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type sendFlight struct{}

var (
	ChatEase = ui.CubicBezier(0.1991947, 0.0106445, 0.2792094, 0.9102539)

	SlotAnim = ui.Animation{Duration: theme.MotionBase, Ease: ChatEase}

	SendFlightTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionSlow, Ease: ChatEase},
		Match:     sendFlight{},
	}
	SendLandTx = &ui.Transition{
		Animation: SendFlightTx.Animation,
		Match:     sendFlight{},
		Fly:       true,
	}
	SendLandedTx = &ui.Transition{Animation: SendFlightTx.Animation}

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
)

func reduceMotion() bool {
	if c := ui.Current(); c != nil {
		return ui.Untrack(func() bool { return c.Preferences().ReduceMotion })
	}
	return false
}

func CollapseMotion() style.Attr {
	return style.Of(
		style.Overflow(style.Clip),
		ui.Animate(CollapseTx),
		style.Enter(style.Collapse(true), style.Opacity(0)),
		style.Exit(style.Collapse(true), style.Opacity(0)),
	)
}

func SendLandMotion() style.Attr {
	landed := ui.NewSignal(false)
	ui.AfterFrame(func() { landed.Set(true) })
	return style.Dynamic(func() style.Attr {
		if landed.Get() {
			return ui.Animate(SendLandedTx)
		}
		return ui.Animate(SendLandTx)
	})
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
	dy := float32(-5)
	if side == ui.SideTop {
		dy = 5
	}
	return style.Of(
		ui.Animate(PopoverTx),
		style.Enter(style.Opacity(0), style.Y(dy), style.Scale(0.99)),
		style.Exit(style.Opacity(0), style.Y(dy/2)),
	)
}

func DialogBackdropMotion() style.Attr {
	return style.Of(
		ui.Animate(DialogBackdropTx),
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

func DisclosureChevron(trigger ui.Element, open func() bool, size float32) ui.Element {
	var el ui.Element
	if trigger.Valid() {
		el = theme.StaticIconFor(trigger, "chevron-right", size, style.Palette.TextMuted, style.Palette.Text)
	} else {
		el = theme.StaticIcon("chevron-right", size, style.Palette.TextMuted)
	}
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
