package terminalpanel

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func View(ts *theme.ThemeState, st *State, sessionID, cwd func() string) {
	ui.Column().Key("terminal-panel").Label(locales.TerminalToggle).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Background(theme.CodeSurfaceBg),
		s.Overflow(s.Clip),
	).Children(func() {
		viewTabBar(ts, st, sessionID, cwd)
		viewBody(ts, st, sessionID, cwd)
		viewCloseConfirm(st)
	})
}

func viewTabBar(ts *theme.ThemeState, st *State, sessionID, cwd func() string) {
	ui.Row().Key("terminal-tabs").Style(
		s.Width(s.Fill),
		s.Height(theme.ControlLG),
		s.NoShrink(true),
		s.Padding(0, theme.Space2),
		s.Gap(theme.Space1),
		s.Align(s.Center),
		s.Background(theme.StatusBarBg),
		s.BorderColor(s.Palette.Border),
		s.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		kit.PanelTabs(kit.PanelTabsSpec[*Pane]{
			Key:      "term-tab",
			Label:    locales.TerminalToggle(),
			Items:    st.ActivePanes,
			ID:       func(p *Pane) string { return p.ID },
			Title:    func(p *Pane) string { return p.Title },
			Active:   st.ActivePaneID.Get,
			OnSelect: func(p *Pane) { st.SelectTab(p.SessionID, p.ID) },
			OnClose:  func(p *Pane) { st.CloseTab(p.SessionID, p.ID) },
			OnMove:   func(from, to int) { st.MoveTab(st.ActiveSession.Peek(), from, to) },
			Content:  func(p *Pane, active bool) { viewTabContent(ts, p, active) },
		})

		addBtn := theme.SmallIconButton("plus", locales.TerminalNew()).Key("term-new").OnClick(func() {
			_, _ = st.OpenTab(sessionID(), cwd(), "", "", false, true)
		})
		_ = addBtn

		ui.Dynamic(func() {
			pane := st.ActivePane()
			if pane == nil || len(pane.Ports) == 0 {
				return
			}
			for _, port := range pane.Ports {
				p := port
				label := ":" + strconv.Itoa(p)
				ui.ButtonBase().Key("term-port:"+label).Label(locales.TerminalOpenPort(label)).Style(
					s.Height(theme.ControlSM),
					s.Padding(0, theme.Space2),
					s.Radius(theme.RadiusSM),
					s.Align(s.Center),
					s.Gap(theme.Space1),
					s.Cursor(s.CursorPointer),
					s.Background(theme.CyanSubtle),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() {
					if st.Actions.OnOpenURL != nil {
						st.Actions.OnOpenURL(fmt.Sprintf("http://localhost:%d", p))
					}
				}).Children(func() {
					theme.StaticIcon("external-link", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextSM))
					ui.Text(label).Style(
						s.Font(ts.MonoFont),
						theme.Text(theme.TextSM),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Cyan),
					)
				})
			}
		})

		ui.ButtonBase().Key("term-cite").Label(locales.TerminalCite()).Tooltip(locales.TerminalCite()).Style(
			s.Height(theme.ControlSM),
			s.Padding(0, theme.Space2),
			s.Radius(theme.RadiusSM),
			s.Gap(theme.Space1),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			st.CiteActive()
		}).Children(func() {
			theme.StaticIcon("message-square", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
			ui.Text(locales.TerminalCite).Style(
				theme.Text(theme.TextSM),
				s.FontWeight(theme.WeightMedium),
				s.TextColor(s.Palette.TextMuted),
			)
		})

		theme.SmallCloseButton(locales.CommonClose()).Key("term-close-panel").OnClick(func() {
			st.CloseConfirm.Set(true)
		})
	})
}

func viewCloseConfirm(st *State) {
	kit.DangerConfirm(
		st.CloseConfirm,
		locales.TerminalCloseTitle(),
		locales.TerminalCloseMessage(),
		locales.CommonCancel(), nil,
		locales.CommonClose(),
		func() {
			for _, p := range st.ActivePanes() {
				st.CloseTab(p.SessionID, p.ID)
			}
			st.Open.Set(false)
		},
	)
}

func viewTabContent(ts *theme.ThemeState, pane *Pane, active bool) {
	dotCol := theme.Cyan
	if pane.Status == "exited" {
		if pane.ExitCode != nil && *pane.ExitCode != 0 {
			dotCol = s.Palette.Danger
		} else {
			dotCol = s.Palette.TextMuted
		}
	}
	ui.Box().Style(s.Width(6), s.Height(6), s.Radius(theme.RadiusFull), s.Background(dotCol), s.NoShrink(true))
	if pane.ByAgent {
		theme.StaticIcon("sparkles", theme.IconMD, s.Palette.Accent).Style(theme.TextIcon(theme.TextSM))
	}
	kit.PanelTabTitle(pane.Title, active, 150, s.Font(ts.MonoFont))
}

func viewBody(ts *theme.ThemeState, st *State, sessionID, cwd func() string) {
	ui.Box().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			pane := st.ActivePane()
			if pane == nil || pane.Term == nil {
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "terminal-empty",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Icon:        "terminal",
					Title:       locales.TerminalEmpty(),
					Description: locales.EmptyTerminalDesc(),
					Primary: &kit.EmptyAction{
						Label: locales.TerminalNew(),
						Key:   "term-empty-new",
						OnClick: func() {
							_, _ = st.OpenTab(sessionID(), cwd(), "", "", false, true)
						},
					},
				})
				return
			}
			ui.Effect(func() {
				pane.Term.SetFont(fontFor(ts))
			})
			el := terminal.View(pane.Term).Key("term-view:"+pane.ID).Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
			)
			if pane.WantFocus {
				pane.WantFocus = false
				el.Focus()
			}
		})
	})
}
