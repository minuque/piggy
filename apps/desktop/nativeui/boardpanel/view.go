package boardpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func View(st *State) {
	ui.Column().Key("board-panel").Label(locales.BoardTitle).Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Background(s.Palette.Background),
	).Children(func() {
		viewToolbar(st)
		ui.Box().Style(
			s.Grow(1),
			s.Width(s.Fill),
			s.MinHeight(0),
			s.Overflow(s.Clip),
		).Children(func() { viewCanvas(st) })
		kit.DangerConfirm(
			st.ClearConfirm,
			locales.BoardClearTitle(),
			locales.BoardClearMessage(),
			locales.CommonCancel(), nil,
			locales.BoardClearConfirm(),
			st.Clear,
		)
	})
}

func viewToolbar(st *State) {
	drawn := func() bool { return st.Count.Get() > 0 }
	ui.Row().Key("board-toolbar").Style(
		s.Width(s.Fill),
		s.Height(theme.ControlLG),
		s.NoShrink(true),
		s.Padding(0, theme.Space2),
		s.Gap(theme.Space1),
		s.Align(s.Center),
		s.Background(theme.SubtleBg),
		s.BorderColor(s.Palette.Border),
		s.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		ui.DynamicOn(st.Selected.Get, func(count int) {
			if count > 0 {
				kit.CiteActions(kit.CiteSpec{
					ChatKey:   "board-cite",
					SideKey:   "board-cite-side",
					ChatLabel: locales.BoardCite(count),
					Side:      st.Actions.Side,
					Cite:      st.CiteSelection,
				})
			}
		})
		ui.Spacer()
		ui.Show(drawn, func() {
			theme.SmallIconButton("image", locales.BoardExportPng()).Key("board-export-png").OnClick(st.ExportPNG)
			theme.SmallIconButton("download", locales.BoardExportFile()).Key("board-export-file").OnClick(st.ExportFile)
			theme.SmallIconButton("trash", locales.BoardClear()).Key("board-clear").OnClick(func() { st.ClearConfirm.Set(true) })
		})
	})
}

func viewLoading() {
	ui.Column().Key("board-loading").Role(ui.RoleStatus).Label(locales.BoardLoading()).Style(
		s.Position(s.Absolute),
		s.Left(0),
		s.Right(0),
		s.Top(0),
		s.Bottom(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Palette.Background),
	).Children(func() {
		kit.ShimmerRow(func() bool { return true }, func() {
			ui.Text(locales.BoardLoading()).Style(theme.Text(theme.TextMD))
		}, s.TextColor(s.Palette.TextMuted))
	})
}

func viewCanvas(st *State) {
	ui.Dynamic(func() {
		if st.Session.Get() == "" {
			kit.EmptyState(kit.EmptyStateSpec{
				Key:         "board-empty",
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Glyph:       "palette",
				Title:       locales.BoardNoSession(),
				Description: locales.BoardNoSessionDesc(),
			})
			return
		}
		if st.Phase.Get() == Failed {
			kit.EmptyState(kit.EmptyStateSpec{
				Key:     "board-failed",
				Size:    kit.EmptyPage,
				Kind:    kit.EmptyFailed,
				Icon:    "circle-alert",
				Title:   locales.BoardLoadFailed(),
				Detail:  st.ErrText.Get(),
				Primary: &kit.EmptyAction{Label: locales.CommonRetry(), Key: "board-retry", Retry: true, OnClick: st.present},
			})
			return
		}
		if p := st.shown.Get(); p != nil && p.native != nil {
			ui.WebView(p.native).Key("board-webview").Style(s.Width(s.Fill), s.Height(s.Fill))
		}
		if st.Phase.Get() == Loading {
			viewLoading()
		}
	})
}
