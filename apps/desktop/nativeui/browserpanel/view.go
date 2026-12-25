package browserpanel

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func View(ts *theme.ThemeState, st *State, sessionID func() string) {
	ui.Column().Key("browser-panel").Label(locales.BrowserToggle).Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Background(s.Palette.Background),
	).Children(func() {
		viewTabBar(ts, st, sessionID)
		viewNavBar(ts, st)
		viewWebBody(st, sessionID)
		viewCloseConfirm(st)
	})
}

func ViewStaged(st *State) {
	ui.Dynamic(func() {
		staged := st.StagedTabs()
		for _, t := range staged {
			tab := t
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(-2000),
				s.Top(0),
				s.Width(960),
				s.Height(640),
			).Children(func() {
				ui.WebView(tab.View).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		}
	})
}

func viewTabBar(ts *theme.ThemeState, st *State, sessionID func() string) {
	ui.Row().Key("browser-tabs").Style(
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
		kit.PanelTabs(kit.PanelTabsSpec[*Tab]{
			Key:      "browser-tab",
			Label:    locales.BrowserToggle(),
			Items:    st.ActiveTabs,
			ID:       func(t *Tab) string { return t.ID },
			Title:    func(t *Tab) string { return t.Title },
			Active:   st.ActiveTabID.Get,
			OnSelect: func(t *Tab) { st.SelectTab(t.SessionID, t.ID) },
			OnClose:  func(t *Tab) { st.CloseTab(t.SessionID, t.ID) },
			OnMove:   func(from, to int) { st.MoveTab(st.ActiveSession.Peek(), from, to) },
			Content:  func(t *Tab, active bool) { viewTabContent(ts, t, active) },
		})

		theme.SmallIconButton("plus", locales.BrowserNew()).Key("browser-new").OnClick(func() {
			_, _, _ = st.OpenTab(sessionID(), BlankURL, false, true)
		})

		ui.Dynamic(func() {
			tab := st.ActiveTab()
			if tab == nil || !tab.ByAgent {
				return
			}
			human := tab.HumanControl
			label := locales.BrowserTakeControl()
			fg := s.Palette.Accent
			bg := theme.SelectedBg
			if human {
				label = locales.BrowserReleaseControl()
				fg = s.Palette.Warning
				bg = theme.HoverBg
			}
			ui.ButtonBase().Key("browser-control").Label(label).Style(
				s.Height(theme.ControlSM),
				s.Padding(0, theme.Space2),
				s.Radius(theme.RadiusSM),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Background(bg),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				if human {
					st.ReleaseControl(tab.SessionID, tab.ID)
				} else {
					st.TakeControl(tab.SessionID, tab.ID)
				}
			}).Children(func() {
				ui.Text(label).Style(theme.Text(theme.TextSM), s.FontWeight(500), s.TextColor(fg))
			})
		})

		theme.SmallCloseButton(locales.CommonClose()).Key("browser-close-panel").OnClick(func() {
			st.CloseConfirm.Set(true)
		})
	})
}

func viewCloseConfirm(st *State) {
	kit.DangerConfirm(
		st.CloseConfirm,
		locales.BrowserCloseTitle(),
		locales.BrowserCloseMessage(),
		locales.CommonCancel(), nil,
		locales.CommonClose(),
		func() {
			for _, t := range st.ActiveTabs() {
				st.CloseTab(t.SessionID, t.ID)
			}
			st.Open.Set(false)
		},
	)
}

func viewTabContent(ts *theme.ThemeState, tab *Tab, active bool) {
	if tab.ByAgent {
		col := s.Palette.Accent
		if tab.HumanControl {
			col = s.Palette.Warning
		}
		theme.StaticIcon("sparkles", theme.IconMD, col).Style(theme.TextIcon(theme.TextSM))
	}
	kit.PanelTabTitle(tab.Title, active, 130)
	if tab.ErrorCount > 0 {
		ui.Text(strconv.Itoa(tab.ErrorCount)).Style(
			s.Font(ts.MonoFont),
			theme.Text(theme.TextXS),
			s.FontWeight(600),
			s.TextColor(s.Palette.Danger),
		)
	}
}

func viewNavBar(ts *theme.ThemeState, st *State) {
	ui.Row().Key("browser-nav").Style(
		s.Width(s.Fill),
		s.Height(theme.ControlXL),
		s.NoShrink(true),
		s.Padding(0, theme.Space2),
		s.Gap(theme.Space1),
		s.Align(s.Center),
		s.Background(s.Palette.Background),
		s.BorderColor(s.Palette.Border),
		s.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		theme.SmallIconButton("chevron-left", locales.BrowserBack()).Key("browser-back").OnClick(func() {
			if tab := st.ActiveTab(); tab != nil && tab.View != nil && tab.View.Page().CanGoBack() {
				tab.View.Page().GoBack()
			}
		})
		theme.SmallIconButton("chevron-right", locales.BrowserForward()).Key("browser-forward").OnClick(func() {
			if tab := st.ActiveTab(); tab != nil && tab.View != nil && tab.View.Page().CanGoForward() {
				tab.View.Page().GoForward()
			}
		})
		theme.SmallIconButton("rotate-cw", locales.BrowserReload()).Key("browser-reload").OnClick(func() {
			if tab := st.ActiveTab(); tab != nil && tab.View != nil {
				tab.View.Page().Reload()
			}
		})

		ui.TextInput(st.AddressDraft).
			Placeholder(locales.BrowserAddressPlaceholder()).
			OnSubmit(func() {
				if tab := st.ActiveTab(); tab != nil {
					st.NavigateTab(tab, st.AddressDraft.Peek())
				}
			}).
			Key("browser-address").
			Label(locales.BrowserAddress()).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Height(theme.ControlMD),
				s.Padding(0, theme.Space2),
				s.Radius(theme.RadiusSM),
				s.Font(ts.MonoFont),
				theme.Text(theme.TextSM),
				s.Background(theme.CodeSurfaceBg),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			)

		pickBtn := ui.ButtonBase().Key("browser-pick").Label(locales.BrowserPick()).Tooltip(locales.BrowserPick()).Style(
			s.Height(theme.ControlSM),
			s.Padding(0, theme.Space2),
			s.Radius(theme.RadiusSM),
			s.Gap(theme.Space1),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Background(func() s.Color {
				if st.Picking.Get() {
					return theme.SelectedBg
				}
				return s.Transparent
			}),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			st.StartPick()
		})
		pickBtn.Children(func() {
			ui.Dynamic(func() {
				col := s.Palette.TextMuted
				if st.Picking.Get() {
					col = s.Palette.Accent
				}
				theme.StaticIcon("crosshair", theme.IconMD, col)
			})
		})

		theme.SmallIconButton("code", locales.BrowserDevTools()).Key("browser-devtools").OnClick(func() {
			if tab := st.ActiveTab(); tab != nil && tab.View != nil {
				tab.View.Page().ToggleDevTools()
			}
		})

		extBtn := ui.ButtonBase().Key("browser-external").Label(locales.BrowserOpenExternal()).Tooltip(locales.BrowserOpenExternal()).Style(
			s.Width(theme.ControlSM),
			s.Height(theme.ControlSM),
			s.Radius(theme.RadiusSM),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			if tab := st.ActiveTab(); tab != nil && tab.URL != "" && tab.URL != BlankURL && st.Actions.OnOpenExternal != nil {
				st.Actions.OnOpenExternal(tab.URL)
			}
		})
		extBtn.Children(func() {
			theme.StaticIcon("external-link", theme.IconMD, s.Palette.TextMuted)
		})
	})
}

func viewWebBody(st *State, sessionID func() string) {
	ui.Box().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			tab := st.ActiveTab()
			if tab == nil || tab.View == nil {
				wf := theme.WireframeBrowser
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "browser-empty",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Wireframe:   &wf,
					Title:       locales.BrowserEmpty(),
					Description: locales.EmptyBrowserDesc(),
					Primary: &kit.EmptyAction{
						Label: locales.BrowserNew(),
						Key:   "browser-empty-new",
						OnClick: func() {
							_, _, _ = st.OpenTab(sessionID(), BlankURL, false, true)
						},
					},
				})
				return
			}
			ui.WebView(tab.View).Key("browser-webview:"+tab.ID).Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
			)
		})
	})
}
