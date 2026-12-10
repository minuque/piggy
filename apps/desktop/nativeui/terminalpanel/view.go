package terminalpanel

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func View(ts *theme.ThemeState, st *State, sessionID, cwd func() string) {
	ui.Column().Key("terminal-panel").Label(locales.TerminalToggle).Style(
		s.Width(s.Fill),
		s.Height(func() s.Length { return s.Px(st.Height.Get()) }),
		s.NoShrink(true),
		s.Background(theme.CodeSurfaceBg),
		s.BorderColor(s.Palette.Border),
		s.BorderWidth(1, 0, 0, 0),
		s.Overflow(s.Clip),
	).Children(func() {
		viewResizeBar(st)
		viewTabBar(ts, st, sessionID, cwd)
		viewBody(ts, st)
	})
}

func viewResizeBar(st *State) {
	var dragging bool
	var lastY float32
	ui.Box().Key("terminal-resize").Style(
		s.Width(s.Fill),
		s.Height(5),
		s.NoShrink(true),
		s.Cursor(s.CursorResizeNS),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.25))),
	).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Clicks == 2 {
				st.Height.Set(DefaultHeight)
				st.SavePersisted()
				return
			}
			dragging = true
			lastY = ev.Window.Y
		case ui.PointerMove:
			if dragging {
				dy := ev.Window.Y - lastY
				lastY = ev.Window.Y
				st.ResizeBy(dy)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if dragging {
				dragging = false
				st.SavePersisted()
			}
		}
	})
}

func viewTabBar(ts *theme.ThemeState, st *State, sessionID, cwd func() string) {
	ui.Row().Key("terminal-tabs").Style(
		s.Width(s.Fill),
		s.Height(34),
		s.NoShrink(true),
		s.Padding(0, 8),
		s.Gap(4),
		s.Align(s.Center),
		s.Background(theme.StatusBarBg),
		s.BorderColor(s.Palette.Border),
		s.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		ui.Dynamic(func() {
			panes := st.ActivePanes()
			activeID := st.ActivePaneID.Get()
			for _, p := range panes {
				pane := p
				isActive := pane.ID == activeID
				viewTabItem(ts, st, pane, isActive)
			}
		})

		addBtn := theme.SmallIconButton("plus", locales.TerminalNew()).Key("term-new").OnClick(func() {
			_, _ = st.OpenTab(sessionID(), cwd(), "", "", false, true)
		})
		_ = addBtn

		ui.Box().Style(s.Grow(1))

		ui.Dynamic(func() {
			pane := st.ActivePane()
			if pane == nil || len(pane.Ports) == 0 {
				return
			}
			for _, port := range pane.Ports {
				p := port
				label := ":" + strconv.Itoa(p)
				ui.ButtonBase().Key("term-port:"+label).Label(locales.TerminalOpenPort(label)).Style(
					s.Height(22),
					s.Padding(0, 7),
					s.Radius(6),
					s.Align(s.Center),
					s.Gap(4),
					s.Cursor(s.CursorPointer),
					s.Background(theme.CyanSubtle),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() {
					if st.Actions.OnOpenURL != nil {
						st.Actions.OnOpenURL(fmt.Sprintf("http://localhost:%d", p))
					}
				}).Children(func() {
					theme.StaticIcon("external-link", 11, theme.Cyan)
					ui.Text(label).Style(
						s.Font(ts.MonoFont),
						s.FontSize(11.5),
						s.FontWeight(500),
						s.TextColor(theme.Cyan),
					)
				})
			}
		})

		ui.ButtonBase().Key("term-cite").Label(locales.TerminalCite()).Tooltip(locales.TerminalCite()).Style(
			s.Height(24),
			s.Padding(0, 8),
			s.Radius(6),
			s.Gap(5),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			st.CiteActive()
		}).Children(func() {
			theme.StaticIcon("message-square", 12, s.Palette.TextMuted)
			ui.Text(locales.TerminalCite).Style(
				s.FontSize(11.5),
				s.FontWeight(500),
				s.TextColor(s.Palette.TextMuted),
			)
		})

		theme.SmallIconButton("x", locales.CommonClose()).Key("term-close-panel").OnClick(func() {
			st.Open.Set(false)
		})
	})
}

func viewTabItem(ts *theme.ThemeState, st *State, pane *Pane, active bool) {
	row := ui.Row().Key("term-tab:"+pane.ID).Style(
		s.Height(24),
		s.Padding(0, 6, 0, 8),
		s.Radius(6),
		s.Gap(5),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(func() s.Color {
			if active {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(func() {
		st.SelectTab(pane.SessionID, pane.ID)
	})
	row.Children(func() {
		dotCol := theme.Cyan
		if pane.Status == "exited" {
			if pane.ExitCode != nil && *pane.ExitCode != 0 {
				dotCol = theme.DangerSolid
			} else {
				dotCol = s.Palette.TextMuted
			}
		}
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(999), s.Background(dotCol), s.NoShrink(true))
		if pane.ByAgent {
			theme.StaticIcon("sparkles", 11, s.Palette.Accent)
		}
		ui.Text(pane.Title).Style(
			s.Font(ts.MonoFont),
			s.FontSize(12),
			s.FontWeight(func() s.Weight {
				if active {
					return s.Medium
				}
				return s.Regular
			}),
			s.TextColor(func() s.Color {
				if active {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}),
			s.MaxLines(1),
			s.MaxWidth(150),
		)
		closeBtn := ui.ButtonBase().Key("term-tab-close:"+pane.ID).Label(locales.CommonClose()).Style(
			s.Width(16),
			s.Height(16),
			s.Radius(4),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			st.CloseTab(pane.SessionID, pane.ID)
		})
		closeBtn.Children(func() {
			theme.StaticIcon("x", 10, s.Palette.TextMuted)
		})
	})
}

func viewBody(ts *theme.ThemeState, st *State) {
	ui.Box().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			pane := st.ActivePane()
			if pane == nil || pane.Term == nil {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					ui.Text(locales.TerminalEmpty).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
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
