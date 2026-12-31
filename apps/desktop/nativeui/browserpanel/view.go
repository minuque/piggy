package browserpanel

import (
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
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
		viewNavBar(ts, st)
		viewWebBody(st, sessionID)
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

func HeaderTabs(ts *theme.ThemeState, st *State, sessionID func() string) {
	ui.Row().Key("browser-tabs").Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(s.Fill),
		s.Gap(theme.Space1),
		s.Align(s.Center),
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
			Drags:    st.Actions.Drags,
			Cite:     st.pageDrag,
			Menu: func(t *Tab, m *ui.Menu) {
				if st.pageDrag(t) != nil {
					kit.MenuItem(m, locales.TerminalCite(), "message-square", func() { st.citePage(t) })
				}
			},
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
			fg := theme.AccentInk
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
				ui.Text(label).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(fg))
			})
		})

	})
}

func viewTabContent(ts *theme.ThemeState, tab *Tab, active bool) {
	if tab.ByAgent {
		col := theme.AccentInk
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
			s.FontWeight(theme.WeightSemibold),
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
		navGroup(func() {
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
		})

		kit.TextInput(st.AddressDraft).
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
				s.Background(theme.SubtleBg),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			)

		navGroup(func() {
			theme.SmallIconButton("pencil", locales.LightboxAnnotate()).Key("browser-annotate").
				Disabled(func() bool { return !st.canAnnotate() }).
				OnClick(st.annotatePage)
			theme.SmallIconButton("crosshair", locales.BrowserPick()).Key("browser-pick").Style(s.Background(func() s.Color {
				if st.Picking.Get() {
					return theme.SelectedBg
				}
				return s.Transparent
			})).OnClick(func() {
				st.StartPick(kit.CiteDest{})
			})
			kit.SideCiteIconButton("browser-pick-side", locales.BrowserPickSide(), st.Actions.Side, func(target string) {
				st.StartPick(kit.CiteDest{Side: true, Target: target})
			})
			theme.SmallIconButton("code", locales.BrowserDevTools()).Key("browser-devtools").OnClick(func() {
				if tab := st.ActiveTab(); tab != nil && tab.View != nil {
					tab.View.Page().ToggleDevTools()
				}
			})
			theme.SmallIconButton("external-link", locales.BrowserOpenExternal()).Key("browser-external").OnClick(func() {
				if tab := st.ActiveTab(); tab != nil && tab.URL != "" && tab.URL != BlankURL && st.Actions.OnOpenExternal != nil {
					st.Actions.OnOpenExternal(tab.URL)
				}
			})
		})
	})
}

func navGroup(buttons func()) {
	ui.Row().Style(s.Gap(theme.SpaceHalf), s.Align(s.Center), s.NoShrink(true)).Children(buttons)
}

func viewWebBody(st *State, sessionID func() string) {
	ui.Box().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	).Children(func() {
		type shownTab struct {
			tab  *Tab
			view *mygo.WebView
		}
		ui.DynamicOn(func() shownTab {
			tab := st.ActiveTab()
			if tab == nil {
				return shownTab{}
			}
			return shownTab{tab, tab.View}
		}, func(shown shownTab) {
			if shown.view == nil {
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "browser-empty",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Figure:      hairline.Laptop,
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
			ui.WebView(shown.view).Key("browser-webview:"+shown.tab.ID).Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
			)
			ui.Show(func() bool { return st.covered(shown.tab) }, func() {
				ui.Box().Key("browser-cover").Style(
					s.Position(s.Absolute),
					s.Left(0),
					s.Right(0),
					s.Top(0),
					s.Bottom(0),
					s.Background(s.Palette.Background),
				)
			})
		})
	})
}
