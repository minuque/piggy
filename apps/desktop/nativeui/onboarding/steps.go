package onboarding

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func welcomeStep(st *State) {
	theme.AppLogo(68)
	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text(locales.OnboardingWelcomeTitle()).Style(s.FontSize(26), s.FontWeight(700))
		sketchUnderline(st, 178)
	})
	if st.existing() {
		scan := st.scan.Get()
		text := locales.OnboardingScan(scan.providers, scan.sessions)
		if scan.piVersion != "" {
			text = locales.OnboardingScanWithVersion(scan.piVersion, scan.providers, scan.sessions)
		}
		ui.Row().Key("ob-scan").Style(
			s.Padding(6, 11),
			s.Gap(8),
			s.Radius(8),
			s.Background(theme.SuccessSubtle),
			s.Align(s.Center),
		).Children(func() {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(s.Palette.Success))
			ui.Text(text).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.Success))
		})
	}
	cta := locales.OnboardingStart()
	if st.existing() {
		cta = locales.OnboardingContinue()
	}
	ui.Row().Style(s.Margin(8, 0, 0, 0)).Children(func() {
		theme.PrimaryButton(cta).Key("ob-start").OnClick(func() { st.goStep(1) })
	})
}

func runtimeStep(st *State, act Actions) {
	rt := st.Status.Get()
	stepTitle(st, locales.OnboardingRuntimeTitle(), 152)

	ui.Column().Key("ob-checks").Style(
		s.Width(s.Fill),
		s.Radius(10),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		for i, chk := range rt.Checks {
			runtimeCheckRow(rt, chk, i > 0)
		}
	})

	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Segmented(st.MirrorIdx, locales.OnboardingMirrorOfficial(), locales.OnboardingMirrorChina()).Key("setup-mirror")
		if len(manualCommands(rt)) > 0 {
			label := locales.OnboardingManualShow()
			if st.manualOpen.Get() {
				label = locales.OnboardingManualHide()
			}
			ghostButton("setup-manual", label, func() { st.manualOpen.Set(!st.manualOpen.Peek()) })
		}
		ui.Spacer()
		ghostIconButton("setup-recheck", "rotate-ccw", locales.OnboardingRecheck(), func() { recheckRuntime(act) }).
			Disabled(rt.Installing)
	})

	if st.manualOpen.Get() {
		for _, cmd := range manualCommands(rt) {
			text := cmd
			ui.Row().Key("setup-cmd:"+text).Style(
				s.Width(s.Fill),
				s.Padding(6, 10),
				s.Gap(8),
				s.Radius(8),
				s.Background(theme.CodeSurfaceBg),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
				s.Align(s.Center),
			).Children(func() {
				ui.Text(text).Selectable().Style(s.Font(monoFont(act)), s.FontSize(11.5), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				theme.SmallCopyIconButton(func() {
					if act.CopyText != nil {
						act.CopyText(text)
					}
				})
			})
		}
	}

	if rt.Error != "" {
		errorText(rt.Error)
	}
	if msg := st.LaunchErr.Get(); msg != "" {
		errorText(msg)
	}

	stepFooter(st, func() {
		switch {
		case rt.Installing:
			theme.SecondaryButton(locales.OnboardingCancelInstall()).Key("setup-cancel").OnClick(func() {
				if act.Port != nil {
					act.Port.Cancel()
				}
			})
		case rt.OK:
			theme.PrimaryButton(locales.OnboardingContinue()).Key("setup-launch").Disabled(st.launching.Get()).OnClick(func() {
				continueFromRuntime(st, act)
			})
		default:
			label := locales.OnboardingUpgradePi()
			if !rt.PiOutdated {
				missing := 0
				for _, c := range rt.Checks {
					if !c.OK {
						missing++
					}
				}
				label = locales.OnboardingInstallCount(missing)
			}
			theme.PrimaryButton(label).Key("setup-install").OnClick(func() {
				installRuntime(st, act)
			})
		}
	})
}

func runtimeCheckRow(rt RuntimeStatus, item RuntimeCheck, divider bool) {
	active := rt.Installing && rt.ActiveTarget == item.ID
	dot := theme.DangerSolid
	badge := locales.OnboardingMissing()
	if item.ID == "pi-version" {
		badge = locales.OnboardingOutdated()
	}
	if item.OK {
		dot = s.Palette.Success
		badge = locales.OnboardingReady()
	} else if active {
		dot = theme.Cyan
		badge = fmt.Sprintf("%d%%", rt.Progress)
	}
	attrs := []s.Attr{s.Width(s.Fill), s.Padding(10, 12), s.Gap(10), s.Align(s.Start)}
	if divider {
		attrs = append(attrs, s.BorderColor(theme.BorderSubtle), s.BorderWidth(1, 0, 0, 0))
	}
	ui.Row().Key("chk:" + item.ID).Style(attrs...).Children(func() {
		if active {
			ui.Box().Style(s.Margin(3, 0, 0, 0), s.NoShrink(true)).Children(func() { ringSpinner(13, theme.Cyan) })
		} else {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Margin(5, 0, 0, 0), s.Background(dot), s.NoShrink(true))
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(item.Summary).Style(s.FontSize(13.5), s.FontWeight(600))
				ui.Spacer()
				ui.Text(badge).Style(s.FontSize(12), s.TextColor(dot), s.FontWeight(500))
			})
			if item.Detail != "" {
				ui.Text(item.Detail).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			}
			if active {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(3),
					s.Margin(5, 0, 0, 0),
					s.Radius(2),
					s.Background(theme.BorderSubtle),
					s.Overflow(s.Clip),
				).Children(func() {
					ui.Box().Style(s.Width(s.Percent(float32(rt.Progress))), s.Height(s.Fill), s.Background(theme.Cyan))
				})
			}
		})
	})
}

func manualCommands(rt RuntimeStatus) []string {
	var out []string
	for _, c := range rt.Checks {
		if cmd := strings.TrimSpace(rt.Commands[c.ID]); !c.OK && cmd != "" {
			out = append(out, cmd)
		}
	}
	return out
}

func monoFont(act Actions) func() string {
	if act.ThemeState != nil {
		return act.ThemeState.MonoFont
	}
	return func() string { return "" }
}

func recheckRuntime(act Actions) {
	if act.Port == nil {
		return
	}
	go func() {
		next := act.Port.Check()
		if act.UpdateStatus != nil {
			act.UpdateStatus(next)
		}
	}()
}

func installRuntime(st *State, act Actions) {
	if act.Port == nil {
		return
	}
	mirror := "official"
	if st.MirrorIdx.Peek() == 1 {
		mirror = "cn"
	}
	go func() {
		next := act.Port.Install(nil, mirror)
		if act.UpdateStatus != nil {
			act.UpdateStatus(next)
		}
	}()
}

func continueFromRuntime(st *State, act Actions) {
	ensureLaunched(st, act, func() {
		if st.reopened {
			st.Exit()
			return
		}
		st.goStep(st.stepIdx.Peek() + 1)
	})
}

func ensureLaunched(st *State, act Actions, then func()) {
	if st.launching.Peek() {
		return
	}
	hub := act.Hub
	if act.Port == nil || (!st.reopened && hub != nil && hub.Client != nil) {
		then()
		return
	}
	st.launching.Set(true)
	st.LaunchErr.Set("")
	go func() {
		err := act.Port.Launch()
		act.runUI(func() {
			st.launching.Set(false)
			if err != nil {
				st.LaunchErr.Set(locales.OnboardingLaunchFailed(err.Error()))
				return
			}
			then()
		})
	}()
}

func finish(st *State, act Actions, cwd, sessionID string) {
	ensureLaunched(st, act, func() {
		st.dismissed = true
		if hub := act.Hub; hub != nil && hub.Client != nil && !hub.Prefs.Onboarded {
			hub.Prefs.Onboarded = true
			hub.PatchPreferences(map[string]any{"onboarded": true}, nil)
		}
		cancelLogin(st, act)
		st.Exit()
		if cwd != "" && act.OpenProject != nil {
			act.OpenProject(cwd, sessionID)
		}
	})
}

func appearanceStep(st *State, act Actions) {
	stepTitle(st, locales.OnboardingAppearanceTitle(), 110)
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(locales.OnboardingTheme()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			cur := st.themeIdx.Get()
			for i, label := range []string{locales.ThemeSystem(), locales.ThemeLight(), locales.ThemeDark()} {
				idx := i
				choiceCard(fmt.Sprintf("ob-theme-%d", idx), label, cur == idx, func() { applyTheme(st, act, idx) })
			}
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(locales.SidebarLabel()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			cur := st.sidebarIdx.Get()
			for i, label := range []string{locales.SidebarModeFolders(), locales.SidebarModeInbox()} {
				idx := i
				choiceCard(fmt.Sprintf("ob-sb-%d", idx), label, cur == idx, func() { applySidebarMode(st, act, idx) })
			}
		})
	})
	stepFooter(st, func() {
		theme.PrimaryButton(locales.OnboardingContinue()).Key("ob-appear-next").OnClick(func() {
			st.goStep(st.stepIdx.Peek() + 1)
		})
	})
}

func applyTheme(st *State, act Actions, idx int) {
	st.themeIdx.Set(idx)
	hub := act.Hub
	if hub == nil {
		return
	}
	next := themeValues[idx]
	hub.Prefs.Theme = next
	hub.ThemeOverride = session.ThemeOverrideFor(next)
	if act.OnThemePref != nil {
		act.OnThemePref()
	}
	hub.PatchPreferences(map[string]any{"theme": next}, nil)
}

func applySidebarMode(st *State, act Actions, idx int) {
	st.sidebarIdx.Set(idx)
	st.bumpSketch()
	hub := act.Hub
	if hub == nil {
		return
	}
	next := sidebarValues[idx]
	hub.Prefs.SidebarMode = next
	if act.OnSidebarPref != nil {
		act.OnSidebarPref()
	}
	hub.PatchPreferences(map[string]any{"sidebarMode": next}, nil)
}

func pickFolder(st *State, act Actions) {
	if act.PickDirectory == nil {
		finish(st, act, "", "")
		return
	}
	go func() {
		dir, err := act.PickDirectory()
		if err != nil || strings.TrimSpace(dir) == "" {
			return
		}
		act.runUI(func() { finish(st, act, dir, "") })
	}()
}

func projectStep(st *State, act Actions) {
	if !st.existing() {
		stepTitle(st, locales.OnboardingProjectTitle(), 146)
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(10, 12),
			s.Gap(8),
			s.Radius(9),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(theme.BorderSubtle),
			s.Align(s.Center),
		).Children(func() {
			theme.StaticIcon("lock", 14, s.Palette.TextMuted)
			ui.Text(locales.OnboardingLocalHint()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
		})
		if msg := st.LaunchErr.Get(); msg != "" {
			errorText(msg)
		}
		stepFooter(st, func() {
			ghostButton("ob-skip-project", locales.OnboardingSkipForNow(), func() { finish(st, act, "", "") })
			theme.PrimaryButton(locales.OnboardingPickFolder()).Key("ob-pick-folder").
				OnHover(func(in bool) { st.hoverFolder.Set(in) }).
				OnClick(func() { pickFolder(st, act) })
		})
		return
	}

	stepTitle(st, locales.OnboardingEnterTitle(), 110)
	rows := st.projects.Get()
	selected := st.selectedProject.Get()
	ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
		for _, row := range rows[:min(len(rows), 5)] {
			projectRowButton(st, act, row, row.cwd == selected)
		}
	})
	stepFooter(st, func() {
		theme.SecondaryButton(locales.OnboardingOpenOther()).Key("ob-open-other").OnClick(func() { pickFolder(st, act) })
		theme.PrimaryButton(locales.OnboardingEnter()).Key("ob-enter").OnClick(func() {
			cwd := st.selectedProject.Peek()
			sessionID := ""
			for _, r := range st.projects.Peek() {
				if r.cwd == cwd {
					sessionID = r.latestID
				}
			}
			finish(st, act, cwd, sessionID)
		})
	})
}

func projectRowButton(st *State, act Actions, row projectRow, active bool) {
	bg := theme.SurfaceCard
	border := theme.BorderSubtle
	if active {
		bg = theme.SelectedBg
		border = s.Palette.Accent
	}
	ui.ButtonBase().Key("ob-proj:"+row.cwd).Label(row.name).Style(
		s.Width(s.Fill),
		s.Padding(9, 12),
		s.Gap(10),
		s.Radius(9),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(func() { st.selectedProject.Set(row.cwd) }).Children(func() {
		theme.StaticIcon("folder", 15, s.Palette.TextMuted)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(row.name).Style(s.FontSize(13), s.FontWeight(600), s.SingleLine(true))
			ui.Text(row.cwd).Style(s.Font(monoFont(act)), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		if row.sessions > 0 {
			ui.Text(locales.OnboardingSessionCount(row.sessions)).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
	})
}
