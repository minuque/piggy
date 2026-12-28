package nativeui

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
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

func (w *Workbench) switchHomeProject(cwd string) {
	w.homeProjectPopOpen.Set(false)
	w.homeProjectQuery.Set("")
	if cwd == "" || session.IsDraftSessionID(w.hub.ActiveSessionID) {
		draft := w.composer.Draft()
		w.hub.SetHomeCwd(cwd)
		w.hub.OpenProjectDraft(cwd)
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
					theme.DisplayText(),
					style.FontWeight(theme.WeightMedium),
					style.TextColor(style.Palette.Text),
					style.TextAlign(style.Center),
				)
				w.viewHomeNoProjectTrigger()
				return
			}

			prefix, suffix, ok := strings.Cut(line, homeProjectSentinel)
			prefix, suffix = strings.TrimSpace(prefix), strings.TrimSpace(suffix)
			ui.Row().Style(
				style.Align(style.Baseline),
				style.Justify(style.Center),
				style.Wrap(true),
				style.GapY(theme.Space1),
				style.MaxWidth(w.themeState.ChatWidthLength),
			).Children(func() {
				if ok && prefix != "" {
					ui.Text(prefix).Style(
						theme.DisplayText(),
						style.FontWeight(theme.WeightMedium),
						style.TextColor(style.Palette.Text),
					)
				}
				w.viewHomeProjectTrigger(name, cwd)
				if ok && suffix != "" {
					ui.Text(suffix).Style(
						theme.DisplayText(),
						style.FontWeight(theme.WeightMedium),
						style.TextColor(style.Palette.Text),
					)
				}
			})
			homeQuietButton("home-no-project", locales.HomeNoProject(), func() {
				theme.StaticIcon("message-square-dashed", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				ui.Text(locales.HomeNoProject()).Style(theme.Text(theme.TextMD))
			}).OnClick(func() { w.switchHomeProject("") })
		})
	})
}

func homeQuietButton(key, label string, children func()) ui.Element {
	btn := ui.ButtonBase().Key(key).Label(label).Style(
		style.Padding(theme.Space1, theme.Space2),
		style.Gap(theme.Space1),
		style.Align(style.Center),
		style.Radius(theme.RadiusSM),
		style.Cursor(style.CursorPointer),
		style.TextColor(style.Palette.TextMuted),
		style.Hover(style.TextColor(style.Palette.Text), style.Background(theme.HoverBg)),
	)
	btn.Children(children)
	return btn
}

func (w *Workbench) toggleHomeProjects() {
	next := !w.homeProjectPopOpen.Peek()
	w.homeProjectQuery.Set("")
	w.homeProjectPopOpen.Set(next)
}

func (w *Workbench) viewHomeNoProjectTrigger() {
	trigger := homeQuietButton("home-project-picker", locales.HomeSwitchProject(), func() {
		theme.StaticIcon("message-square-dashed", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		ui.Text(session.ProjectName("")).Style(theme.Text(theme.TextMD))
		theme.StaticIcon("chevron-down", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
	}).OnClick(w.toggleHomeProjects)
	w.viewHomeProjectPopover(trigger, "")
}

func (w *Workbench) viewHomeProjectTrigger(name, activeCwd string) {
	trigger := ui.ButtonBase().Key("home-project-picker").Label(locales.HomeSwitchProject()).Tooltip(locales.HomeSwitchProject()).Style(
		style.Padding(0, theme.Space1),
		style.MinWidth(0),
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
	).OnClick(w.toggleHomeProjects)
	trigger.Children(func() {
		ui.Box().Style(
			style.Padding(0, 0, theme.SpaceHalf, 0),
			style.BorderWidth(0, 0, 1, 0),
			style.BorderColor(theme.TextFaint),
			style.MinWidth(0),
		).Children(func() {
			kit.CutTip(ui.Text(name).Style(
				theme.DisplayText(),
				style.FontWeight(theme.WeightMedium),
				style.TextColor(style.Palette.Text),
				style.SingleLine(true),
				style.MinWidth(0),
				style.MaxWidth(320),
			))
		})
	})

	w.viewHomeProjectPopover(trigger, activeCwd)
}

func (w *Workbench) viewHomeProjectPopover(trigger ui.Element, activeCwd string) {
	ui.PopoverBase(trigger, w.homeProjectPopOpen, func(panel ui.Element) {
		panel.Key("home-project-popover").Style(
			style.Width(260),
			style.MaxHeight(340),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
			style.Overflow(style.Clip),
		)
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			kit.PopoverSearch(w.homeProjectQuery, locales.SidebarSearchProjects(), locales.HomeSwitchProject(), "home-project-search")

			kit.PopoverList(240, func() {
				w.sidebar.IconsRev.Get()
				query := strings.ToLower(strings.TrimSpace(w.homeProjectQuery.Get()))
				projects := append([]session.ProjectItem{{Name: session.ProjectName("")}}, session.KnownProjects(w.hub, w.sidebar.Workspaces)...)
				activeKey := session.CanonicalProjectKey(activeCwd)
				shown := 0
				for _, p := range projects {
					if query != "" && !strings.Contains(strings.ToLower(p.Name), query) && !strings.Contains(strings.ToLower(p.Cwd), query) {
						continue
					}
					shown++
					proj := p
					selected := session.CanonicalProjectKey(proj.Cwd) == activeKey
					row := ui.ButtonBase().Key("home-proj:"+proj.Cwd).Label(proj.Name).Style(
						kit.PopoverRow(),
						style.Height(theme.ControlLG),
						style.Padding(0, theme.Space2),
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
						theme.ProjectIcon(sidebar.ProjectIconSpec(w.hub, proj.Cwd), false, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
						kit.CutTip(ui.Text(proj.Name).Style(
							theme.Text(theme.TextMD),
							style.TextColor(style.Palette.Text),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						))
						if selected {
							theme.StaticIcon("check", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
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

			if w.pickDirectory != nil {
				ui.Divider()
				kit.PopoverSection(func() {
					add := ui.ButtonBase().Key("home-proj-add").Label(locales.HomePickProject()).Style(
						kit.PopoverRow(),
						style.Height(theme.ControlLG),
						style.Padding(0, theme.Space2),
						style.Cursor(style.CursorPointer),
						style.TextColor(style.Palette.TextMuted),
						style.Hover(style.Background(theme.HoverBg), style.TextColor(style.Palette.Text)),
					).OnClick(func() {
						w.homeProjectPopOpen.Set(false)
						w.pickAndAddWorkspace()
					})
					add.Children(func() {
						theme.StaticIcon("folder-plus", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
						ui.Text(locales.HomePickProject()).Style(theme.Text(theme.TextMD))
					})
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: 8})
}
