package browserpanel

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func View(ts *theme.ThemeState, st *State, sessionID func() string) {
	ui.Row().Key("browser-panel").Label(locales.BrowserToggle).Style(
		s.Width(func() s.Length { return s.Px(st.Width.Get()) }),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Background(s.Palette.Background),
		s.Radius(12),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		viewResizeBar(st)
		ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
			viewTabBar(ts, st, sessionID)
			viewNavBar(ts, st)
			viewWebBody(st)
		})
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

func viewResizeBar(st *State) {
	var dragging bool
	var lastX float32
	ui.Box().Key("browser-resize").Style(
		s.Width(5),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Cursor(s.CursorResizeEW),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.25))),
	).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Clicks == 2 {
				st.Width.Set(DefaultWidth)
				st.SavePersisted()
				return
			}
			dragging = true
			lastX = ev.Window.X
		case ui.PointerMove:
			if dragging {
				dx := ev.Window.X - lastX
				lastX = ev.Window.X
				st.ResizeBy(dx)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if dragging {
				dragging = false
				st.SavePersisted()
			}
		}
	})
}

func viewTabBar(ts *theme.ThemeState, st *State, sessionID func() string) {
	ui.Row().Key("browser-tabs").Style(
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
			tabs := st.ActiveTabs()
			activeID := st.ActiveTabID.Get()
			for _, t := range tabs {
				tab := t
				viewTabItem(ts, st, tab, tab.ID == activeID)
			}
		})

		theme.SmallIconButton("plus", locales.BrowserNew()).Key("browser-new").OnClick(func() {
			_, _, _ = st.OpenTab(sessionID(), BlankURL, false, true)
		})

		ui.Box().Style(s.Grow(1))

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
				fg = theme.WarningSolid
				bg = theme.HoverBg
			}
			ui.ButtonBase().Key("browser-control").Label(label).Style(
				s.Height(22),
				s.Padding(0, 8),
				s.Radius(6),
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
				ui.Text(label).Style(s.FontSize(11.5), s.FontWeight(500), s.TextColor(fg))
			})
		})

		theme.SmallIconButton("x", locales.CommonClose()).Key("browser-close-panel").OnClick(func() {
			st.Open.Set(false)
		})
	})
}

func viewTabItem(ts *theme.ThemeState, st *State, tab *Tab, active bool) {
	row := ui.Row().Key("browser-tab:"+tab.ID).Style(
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
		st.SelectTab(tab.SessionID, tab.ID)
	})
	row.Children(func() {
		if tab.ByAgent {
			col := s.Palette.Accent
			if tab.HumanControl {
				col = theme.WarningSolid
			}
			theme.StaticIcon("sparkles", 11, col)
		}
		ui.Text(tab.Title).Style(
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
			s.MaxWidth(130),
		)
		if tab.ErrorCount > 0 {
			ui.Text(strconv.Itoa(tab.ErrorCount)).Style(
				s.Font(ts.MonoFont),
				s.FontSize(10.5),
				s.FontWeight(600),
				s.TextColor(theme.DangerSolid),
			)
		}
		closeBtn := ui.ButtonBase().Key("browser-tab-close:"+tab.ID).Label(locales.CommonClose()).Style(
			s.Width(16),
			s.Height(16),
			s.Radius(4),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			st.CloseTab(tab.SessionID, tab.ID)
		})
		closeBtn.Children(func() {
			theme.StaticIcon("x", 10, s.Palette.TextMuted)
		})
	})
}

func viewNavBar(ts *theme.ThemeState, st *State) {
	ui.Row().Key("browser-nav").Style(
		s.Width(s.Fill),
		s.Height(36),
		s.NoShrink(true),
		s.Padding(0, 8),
		s.Gap(4),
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
				s.Height(26),
				s.Padding(0, 8),
				s.Radius(6),
				s.Font(ts.MonoFont),
				s.FontSize(12),
				s.Background(theme.CodeSurfaceBg),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			)

		pickBtn := ui.ButtonBase().Key("browser-pick").Label(locales.BrowserPick()).Tooltip(locales.BrowserPick()).Style(
			s.Height(24),
			s.Padding(0, 7),
			s.Radius(6),
			s.Gap(4),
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
				theme.StaticIcon("crosshair", 13, col)
			})
		})

		theme.SmallIconButton("code", locales.BrowserDevTools()).Key("browser-devtools").OnClick(func() {
			if tab := st.ActiveTab(); tab != nil && tab.View != nil {
				tab.View.Page().ToggleDevTools()
			}
		})

		extBtn := ui.ButtonBase().Key("browser-external").Label(locales.BrowserOpenExternal()).Tooltip(locales.BrowserOpenExternal()).Style(
			s.Width(24),
			s.Height(24),
			s.Radius(6),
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
			theme.StaticIcon("external-link", 13, s.Palette.TextMuted)
		})
	})
}

func viewWebBody(st *State) {
	ui.Box().Style(
		s.Grow(1),
		s.Width(s.Fill),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			tab := st.ActiveTab()
			if tab == nil || tab.View == nil {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(6),
				).Children(func() {
					theme.StaticIcon("globe", 24, s.Palette.TextMuted)
					ui.Text(locales.BrowserEmpty).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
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
