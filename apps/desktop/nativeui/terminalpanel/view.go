package terminalpanel

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func View(ts *theme.ThemeState, st *State, sessionID, cwd func() string) {
	ui.Column().Key("terminal-panel").Label(locales.TerminalToggle).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Background(theme.TerminalBg),
		s.Overflow(s.Clip),
	).Children(func() {
		viewBody(ts, st, sessionID, cwd)
	})
}

func HeaderTabs(ts *theme.ThemeState, st *State, sessionID, cwd func() string) {
	ui.Row().Key("terminal-tabs").Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(s.Fill),
		s.Gap(theme.SpaceHalf),
		s.Align(s.Center),
	).Children(func() {
		kit.PanelTabs(kit.PanelTabsSpec[*Pane]{
			Key:      "term-tab",
			Label:    locales.TerminalToggle(),
			Items:    st.tabItems,
			ID:       func(p *Pane) string { return p.ID },
			Title:    func(p *Pane) string { return p.Title },
			Tip:      func(p *Pane) string { return p.ProgramPath },
			Active:   st.ActivePaneID.Get,
			OnSelect: func(p *Pane) { st.SelectTab(p.SessionID, p.ID) },
			OnClose:  func(p *Pane) { st.CloseTab(p.SessionID, p.ID) },
			OnMove:   func(from, to int) { st.MoveTab(st.ActiveSession.Peek(), from, to) },
			Content:  func(p *Pane, active bool) { viewTabContent(ts, st, p, active) },
			Drags:    st.Actions.Drags,
			FadeBg:   theme.TerminalBg,
			Cite: func(p *Pane) *kit.CiteDrag {
				return &kit.CiteDrag{Icon: "terminal", Hint: locales.ComposerDropTerminal(), Cite: func(dest kit.CiteDest) { st.citePane(p, dest) }}
			},
			Menu: func(p *Pane, m *ui.Menu) {
				kit.MenuItem(m, locales.CommonRename(), "pencil", func() { st.startRename(p) })
			},
		})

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

		theme.SmallIconButton("plus", locales.TerminalNew()).Key("term-new").OnClick(func() {
			_, _ = st.OpenTab(sessionID(), cwd(), "", "", false, true)
		})
		theme.SmallIconButton("message-square-plus", locales.TerminalCite()).Key("term-cite").OnClick(func() {
			st.CiteActive(kit.CiteDest{})
		})
		kit.SideCiteIconButton("term-cite-side", locales.TerminalCiteSide(), st.Actions.Side, func(target string) {
			st.CiteActive(kit.CiteDest{Side: true, Target: target})
		})
	})
}

func viewTabContent(ts *theme.ThemeState, st *State, pane *Pane, active bool) {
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
		theme.StaticIcon("sparkles", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextSM))
	}
	if st.renamingID.Get() == pane.ID {
		viewRenameInput(ts, st, pane)
		return
	}
	kit.PanelTabTitle(pane.Title, active, tabTitleWidth, s.Font(ts.MonoFont))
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
					Figure:      hairline.Terminal,
					Plate:       theme.TerminalBg,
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
