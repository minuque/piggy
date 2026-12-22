package nativeui

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const homeProjectSentinel = "\x00"

var homeGreetingExitTx = &ui.Transition{
	Animation:    ui.Animation{Duration: theme.MotionBase, Ease: kit.ChatEase},
	ExitDuration: theme.MotionFast,
	ExitEase:     ui.EaseOut,
	Opacity:      true,
	Pose:         true,
}

func homeGreetingLine(now time.Time, seed int, hasProject bool) string {
	idx := seed
	if idx < 0 {
		idx = -idx
	}
	idx %= 2
	hour := now.Hour()
	switch {
	case hour >= 5 && hour < 12:
		if hasProject {
			if idx == 0 {
				return locales.HomeGreetMorning1(homeProjectSentinel)
			}
			return locales.HomeGreetMorning2(homeProjectSentinel)
		}
		if idx == 0 {
			return locales.HomeGreetMorningEmpty1()
		}
		return locales.HomeGreetMorningEmpty2()
	case hour >= 12 && hour < 18:
		if hasProject {
			if idx == 0 {
				return locales.HomeGreetAfternoon1(homeProjectSentinel)
			}
			return locales.HomeGreetAfternoon2(homeProjectSentinel)
		}
		if idx == 0 {
			return locales.HomeGreetAfternoonEmpty1()
		}
		return locales.HomeGreetAfternoonEmpty2()
	case hour >= 18 && hour < 23:
		if hasProject {
			if idx == 0 {
				return locales.HomeGreetEvening1(homeProjectSentinel)
			}
			return locales.HomeGreetEvening2(homeProjectSentinel)
		}
		if idx == 0 {
			return locales.HomeGreetEveningEmpty1()
		}
		return locales.HomeGreetEveningEmpty2()
	default:
		if hasProject {
			if idx == 0 {
				return locales.HomeGreetNight1(homeProjectSentinel)
			}
			return locales.HomeGreetNight2(homeProjectSentinel)
		}
		if idx == 0 {
			return locales.HomeGreetNightEmpty1()
		}
		return locales.HomeGreetNightEmpty2()
	}
}

func homeProjectIconSpec(hub *session.Hub, cwd string) theme.ProjectIconSpec {
	if hub == nil {
		return theme.ProjectIconSpec{}
	}
	ic, ok := session.ProjectIconFor(hub.Prefs, cwd)
	if !ok {
		return theme.ProjectIconSpec{}
	}
	return theme.ProjectIconSpec{
		Kind:    ic.Kind,
		Glyph:   ic.Glyph,
		Color:   ic.Color,
		Emoji:   ic.Emoji,
		DataURL: ic.DataURL,
	}
}

func (w *Workbench) switchHomeProject(cwd string) {
	w.homeProjectPopOpen.Set(false)
	w.homeProjectQuery.Set("")
	if strings.TrimSpace(cwd) == "" {
		return
	}
	if session.IsDraftSessionID(w.hub.ActiveSessionID) {
		draft := w.composer.Draft()
		w.hub.SetHomeCwd(cwd)
		w.hub.OpenDraftSession(cwd)
		if draft != "" {
			w.hub.Draft = draft
			w.composer.Reset(draft)
			w.hub.SaveActiveToBucket()
		}
		return
	}
	w.hub.SetHomeCwd(cwd)
}

func (w *Workbench) viewHomeGreeting(bottom func() float32) {
	ui.Column().Key("home-greeting").Style(
		style.Position(style.Absolute),
		style.Left(theme.Space6),
		style.Right(theme.Space6),
		style.Bottom(func() style.Length { return style.Px(bottom()) }),
		style.Align(style.Center),
		style.Gap(theme.Space2),
		ui.Animate(homeGreetingExitTx),
		style.Enter(style.Opacity(0), style.Y(6)),
		style.Exit(style.Opacity(0), style.Y(-10)),
	).Children(func() {
		ui.Dynamic(func() {
			cwd := w.header.CwdPath.Get()
			name := w.header.Cwd.Get()
			seed := w.homeGreetingSeed.Get()
			hasProject := cwd != "" && name != ""
			line := homeGreetingLine(w.now(), seed, hasProject)

			if !hasProject {
				ui.Text(line).Style(
					theme.Text(theme.TextDisplay),
					style.FontWeight(style.Medium),
					style.TextColor(style.Palette.Text),
					style.TextAlign(style.Center),
				)
				if w.pickDirectory != nil {
					btn := ui.ButtonBase().Key("home-pick-folder").Label(locales.HomePickProject()).Style(
						style.Padding(theme.Space1, theme.Space2),
						style.Radius(theme.RadiusSM),
						style.Cursor(style.CursorPointer),
						style.TextColor(style.Palette.TextMuted),
						style.Hover(style.TextColor(style.Palette.Text), style.Background(theme.HoverBg)),
					).OnClick(w.pickAndAddWorkspace)
					btn.Children(func() {
						ui.Text(locales.HomePickProject()).Style(theme.Text(theme.TextMD))
					})
				}
				return
			}

			prefix, suffix, ok := strings.Cut(line, homeProjectSentinel)
			ui.Row().Style(
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Wrap(true),
				style.MaxWidth(w.themeState.ChatWidthLength),
			).Children(func() {
				if ok && prefix != "" {
					ui.Text(prefix).Style(
						theme.Text(theme.TextDisplay),
						style.FontWeight(style.Medium),
						style.TextColor(style.Palette.Text),
					)
				}
				w.viewHomeProjectTrigger(name, cwd)
				if ok && suffix != "" {
					ui.Text(suffix).Style(
						theme.Text(theme.TextDisplay),
						style.FontWeight(style.Medium),
						style.TextColor(style.Palette.Text),
					)
				}
			})
		})
	})
}

func (w *Workbench) viewHomeProjectTrigger(name, activeCwd string) {
	trigger := ui.ButtonBase().Key("home-project-picker").Label(locales.HomeSwitchProject()).Tooltip(locales.HomeSwitchProject()).Style(
		style.Padding(0, theme.Space1),
		style.Margin(0, theme.SpaceHalf),
		style.Radius(theme.RadiusSM),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(theme.HoverBg)),
		style.Dynamic(func() style.Attr {
			if w.homeProjectPopOpen.Get() {
				return style.Background(theme.HoverBg)
			}
			return style.Background(style.Transparent)
		}),
	).OnClick(func() {
		next := !w.homeProjectPopOpen.Peek()
		w.homeProjectQuery.Set("")
		w.homeProjectPopOpen.Set(next)
	})
	trigger.Children(func() {
		ui.Box().Style(
			style.Padding(0, 0, theme.SpaceHalf, 0),
			style.BorderWidth(0, 0, 1, 0),
			style.BorderColor(style.Palette.TextMuted.Alpha(0.32)),
		).Children(func() {
			ui.Text(name).Style(
				theme.Text(theme.TextDisplay),
				style.FontWeight(style.Medium),
				style.TextColor(style.Palette.Text),
			)
		})
	})

	ui.PopoverBase(trigger, w.homeProjectPopOpen, func(panel ui.Element) {
		panel.Key("home-project-popover").Style(
			style.Width(260),
			style.MaxHeight(340),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
			style.Overflow(style.Clip),
		)
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			ui.SearchField(w.homeProjectQuery).
				Placeholder(locales.SidebarSearchProjects()).
				Label(locales.HomeSwitchProject()).
				Key("home-project-search").
				Style(
					style.Width(style.Fill),
					style.MinHeight(theme.ControlXL),
					style.Padding(theme.Space2, theme.Space7, theme.Space2, theme.Space8),
					style.Radius(0),
					style.Background(style.Transparent),
					style.BorderWidth(0, 0, 1, 0),
					style.BorderColor(style.Palette.Border),
					style.Hover(style.BorderColor(style.Palette.Border)),
					style.Focused(style.BorderColor(style.Palette.Border)),
					theme.Text(theme.TextMD),
				).AutoFocus()

			ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(240)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.Space1), style.Gap(theme.SpaceHalf)).Children(func() {
					ui.Dynamic(func() {
						w.sidebar.IconsRev.Get()
						query := strings.ToLower(strings.TrimSpace(w.homeProjectQuery.Get()))
						projects := session.KnownProjects(w.hub, w.sidebar.Workspaces)
						activeKey := session.CanonicalProjectKey(activeCwd)
						shown := 0
						for _, p := range projects {
							if query != "" && !strings.Contains(strings.ToLower(p.Name), query) && !strings.Contains(strings.ToLower(p.Cwd), query) {
								continue
							}
							shown++
							proj := p
							selected := session.CanonicalProjectKey(proj.Cwd) == activeKey
							row := ui.ButtonBase().Key("home-proj:" + proj.Cwd).Label(proj.Name).Style(
								style.Width(style.Fill),
								style.Height(theme.ControlLG),
								style.Padding(0, theme.Space2),
								style.Radius(theme.RadiusSM),
								style.Gap(theme.Space2),
								style.Align(style.Center),
								style.Cursor(style.CursorPointer),
								style.Hover(style.Background(theme.HoverBg)),
								style.Dynamic(func() style.Attr {
									if selected {
										return style.Background(theme.SelectedBg)
									}
									return style.Background(style.Transparent)
								}),
							).OnClick(func() {
								w.switchHomeProject(proj.Cwd)
							})
							row.Children(func() {
								theme.ProjectIcon(homeProjectIconSpec(w.hub, proj.Cwd), false, 15)
								kit.CutTip(ui.Text(proj.Name).Style(
									theme.Text(theme.TextMD),
									style.TextColor(style.Palette.Text),
									style.SingleLine(true),
									style.Grow(1),
									style.MinWidth(0),
								))
								if selected {
									theme.StaticIcon("check", 14, style.Palette.Accent)
								}
							})
						}
						if shown == 0 {
							kit.EmptyState(kit.EmptyStateSpec{
								Size:  kit.EmptyMenu,
								Kind:  kit.EmptyNoResults,
								Title: locales.EmptyProjectNoMatchQuery(strings.TrimSpace(w.homeProjectQuery.Get())),
							})
						}
					})
				})
			})

			if w.pickDirectory != nil {
				ui.Divider()
				ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space1)).Children(func() {
					add := ui.ButtonBase().Key("home-proj-add").Label(locales.HomePickProject()).Style(
						style.Width(style.Fill),
						style.Height(theme.ControlLG),
						style.Padding(0, theme.Space2),
						style.Radius(theme.RadiusSM),
						style.Gap(theme.Space2),
						style.Align(style.Center),
						style.Cursor(style.CursorPointer),
						style.TextColor(style.Palette.TextMuted),
						style.Hover(style.Background(theme.HoverBg), style.TextColor(style.Palette.Text)),
					).OnClick(func() {
						w.homeProjectPopOpen.Set(false)
						w.pickAndAddWorkspace()
					})
					add.Children(func() {
						theme.StaticIcon("folder-plus", 14, style.Palette.TextMuted)
						ui.Text(locales.HomePickProject()).Style(theme.Text(theme.TextMD))
					})
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: 8})
}
