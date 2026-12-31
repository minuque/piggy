package boardpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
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

func (st *State) HasActions() bool {
	selected, editing := st.Selected.Get(), st.Editing.Get()
	return st.Count.Get() > 0 || selected > 0 || editing
}

func HeaderActions(st *State) {
	ui.Row().Key("board-actions").Style(
		s.Gap(theme.SpaceHalf),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		ui.DynamicOn(st.Selected.Get, func(count int) {
			if count > 0 {
				kit.CiteActions(kit.CiteSpec{
					ChatKey:   "board-cite",
					SideKey:   "board-cite-side",
					ChatLabel: locales.BoardCite(count),
					Side:      st.Actions.Side,
					Cite:      st.CiteSelection,
					Drags:     st.Actions.Drags,
					Drag: func() *kit.CiteDrag {
						return &kit.CiteDrag{Icon: "palette", Hint: locales.ComposerDropBoard(), Cite: st.CiteSelection}
					},
				})
			}
		})
		ui.Show(func() bool { return st.Count.Get() > 0 || st.Editing.Get() }, func() {
			theme.SmallIconButtonFunc(func() string {
				if st.Editing.Get() {
					return "lock-open"
				}
				return "lock"
			}, func() string {
				if st.Editing.Get() {
					return locales.LightboxAnnotateDone()
				}
				return locales.CommonEdit()
			}, st.Editing.Get).Key("board-lock").OnClick(st.ToggleEditing)
		})
		ui.Show(func() bool { return st.Count.Get() > 0 }, func() {
			theme.SmallIconButton("pencil", locales.LightboxAnnotate()).Key("board-annotate").
				Disabled(func() bool { return st.Actions.CanAttach == nil || !st.Actions.CanAttach() }).
				OnClick(st.Annotate)
			theme.SmallIconButton("download", locales.CommonExport()).Key("board-export").Menu(func(m *ui.Menu) {
				kit.StyleMenu(m)
				kit.MenuItem(m, locales.BoardExportPng(), "image", st.ExportPNG)
				kit.MenuItem(m, locales.BoardExportFile(), "download", st.ExportFile)
			})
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

type screen int

const (
	screenLoading screen = iota
	screenNoSession
	screenFailed
	screenBlank
	screenBoard
)

func (st *State) screen() screen {
	switch editing, phase, count := st.Editing.Get(), st.Phase.Get(), st.Count.Get(); {
	case st.Session.Get() == "":
		return screenNoSession
	case phase == Failed:
		return screenFailed
	case st.Drawing.Get() == nil:
		return screenLoading
	case count == 0 && !editing:
		return screenBlank
	}
	return screenBoard
}

func viewCanvas(st *State) {
	ui.DynamicOn(st.screen, func(shown screen) {
		switch shown {
		case screenNoSession:
			kit.EmptyState(kit.EmptyStateSpec{
				Key:         "board-empty",
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Figure:      hairline.Phosphor,
				Title:       locales.BoardNoSession(),
				Description: locales.BoardNoSessionDesc(),
			})
		case screenFailed:
			kit.EmptyState(kit.EmptyStateSpec{
				Key:     "board-failed",
				Size:    kit.EmptyPage,
				Kind:    kit.EmptyFailed,
				Figure:  hairline.Phosphor,
				Title:   locales.BoardLoadFailed(),
				Detail:  st.ErrText.Get(),
				Primary: &kit.EmptyAction{Label: locales.CommonRetry(), Key: "board-retry", Retry: true, OnClick: st.present},
			})
		case screenLoading:
			viewLoading()
		case screenBlank:
			kit.EmptyState(kit.EmptyStateSpec{
				Key:     "board-blank",
				Size:    kit.EmptyPage,
				Kind:    kit.EmptyFirstUse,
				Figure:  hairline.Phosphor,
				Title:   locales.BoardNoSession(),
				Primary: &kit.EmptyAction{Label: locales.CommonEdit(), Key: "board-edit", OnClick: st.Edit},
			})
		case screenBoard:
			viewDrawing(st)
		}
	})
}
