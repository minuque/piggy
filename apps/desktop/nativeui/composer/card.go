package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewCard(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, multiline bool) {
	dragOver := ui.NewSignal(false)
	dropping := dropActive(st, act, dragOver)
	card := ui.Column().Key("composer-card").Style(
		s.MaxWidth(ts.ChatWidthLength),
		s.Width(s.Fill),
		s.Radius(theme.RadiusComposer),
		s.Overflow(s.Clip),
		s.Background(theme.SurfaceCard),
		dropBorder(dropping),
		ui.Animate(composerCardTx),
	).OnFileDragOver(dragOver.Set).OnFileDrop(func(files []string) {
		if !st.DisabledSig.Peek() && len(files) > 0 {
			hub.StageFilePaths(files)
		}
	})

	inputH := ui.NewSignal(float32(theme.ControlLG + theme.Space4))
	card.Children(func() {
		viewTray(act, inputH.Get)
		if multiline {
			viewEditingQueuedBanner(st, hub)
			box := ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip))
			boxSize := box.Size()
			ui.Effect(func() {
				if h := boxSize.Get().Height; h > 0 {
					inputH.Set(h + theme.ControlLG + theme.Space3)
				}
			})
			box.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4, theme.Space1, theme.Space4), s.Gap(theme.Space2)).Children(func() {
					viewAttachmentStrip(ts, st, hub, act)
					buildComposerInput(ts, st, hub, true)
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space2, theme.Space2, theme.Space2), s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				viewLeadControl(ts, st, act)
				ui.Spacer()
				viewActionButtons(ts, st, hub)
			})
		} else {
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
		viewDropVeil(act, dropping, theme.RadiusComposer, func() bool {
			return multiline || act.HasTray != nil && act.HasTray()
		})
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
