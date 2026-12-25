package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewCard(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, anchor ui.Element) {
	dragOver := ui.NewSignal(false)
	dropping := dropActive(st, act, dragOver)
	stacked := func() bool { return st.Multiline.Get() || act.HasTray != nil && act.HasTray() }
	radius := func() float32 {
		if stacked() {
			return theme.RadiusComposer
		}
		return theme.RadiusCard
	}
	card := ui.Column().Key("composer-card").Style(
		s.MaxWidth(ts.ChatWidthLength),
		s.Width(s.Fill),
		s.Radius(radius),
		s.Overflow(s.Clip),
		s.Background(theme.SurfaceCard),
		dropBorder(dropping),
	).OnFileDragOver(dragOver.Set).OnFileDrop(func(files []string) {
		if !st.DisabledSig.Peek() && len(files) > 0 {
			hub.StageFilePaths(files)
		}
	})
	card.Children(func() {
		inputH := ui.NewSignal(float32(theme.ControlLG + theme.Space4))
		viewTray(act, inputH.Get)
		input := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.NoShrink(true), ui.Animate(kit.HeightTx))
		inputSize := input.Size()
		ui.Watch(func() float32 { return inputSize.Get().Height }, func(h, _ float32) {
			if h > 0 {
				inputH.Set(h)
			}
		})
		input.Children(func() {
			ui.Show(st.Multiline, func() {
				viewMultilineInput(ts, st, hub, act, anchor)
			}, func() {
				viewSingleLineInput(ts, st, hub, act)
			})
		})
		viewDropVeil(act, dropping, radius, stacked)
	})
}

func viewMultilineInput(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, anchor ui.Element) {
	viewEditingQueuedBanner(st, hub)
	ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4, theme.Space1, theme.Space4), s.Gap(theme.Space2)).Children(func() {
			viewAttachmentStrip(ts, st, hub, act)
			buildComposerInput(ts, st, hub, true)
		})
	})
	bar := ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space2, theme.Space2, theme.Space2), s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true))
	narrow := foldsLabels(bar)
	bar.Children(func() {
		viewLeadControl(ts, st, act)
		ui.Spacer()
		ui.Show(func() bool { return st.HomeMode.Get() && !st.ShellMode() }, func() {
			ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				viewStashFooterButton(ts, st, hub, anchor)
				viewModelPicker(ts, st, hub, act.OpenProviders, act.QuotaWarning, narrow)
			})
		})
		viewActionButtons(ts, st, hub)
	})
}

func viewSingleLineInput(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Spacer()
	ui.Row().Style(s.Width(s.Fill), s.Height(theme.ControlLG+theme.Space4), s.Padding(theme.Space2), s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		viewLeadControl(ts, st, act)
		area := buildComposerInput(ts, st, hub, false)
		areaSize := area.Size()
		ui.Effect(func() {
			if w := areaSize.Get().Width; w > 80 {
				st.SingleLineWidth = w
			}
		})
		viewActionButtons(ts, st, hub)
	})
}

func viewTray(act Actions, inputH func() float32) {
	if act.HasTray == nil {
		return
	}
	ui.Show(act.HasTray, func() {
		ui.ScrollView().Key("composer-tray").Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(theme.BorderSubtle),
			s.MaxHeight(func() s.Length {
				if act.TrayMaxHeight == nil {
					return s.Auto
				}
				h := act.TrayMaxHeight()
				if h <= 0 {
					return s.Auto
				}
				return s.Px(max(float32(96), h-inputH()))
			}),
		).Children(act.Tray)
	})
}
