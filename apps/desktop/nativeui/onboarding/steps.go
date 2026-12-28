package onboarding

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func runtimeTitle(rt RuntimeStatus) string {
	switch {
	case rt.OK:
		return locales.OnboardingRuntimeReady()
	case rt.PiOutdated:
		return locales.OnboardingRuntimeUpgrade()
	}
	return locales.OnboardingRuntimeTitle()
}

func runtimeStep(st *State, act Actions) {
	rt := st.Status.Get()
	ui.Column().Key("ob-checks").Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		for _, chk := range rt.Checks {
			runtimeCheckRow(act, rt, chk)
		}
	})

	if !rt.OK && !rt.Installing {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space1), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Segmented(st.MirrorIdx, locales.OnboardingMirrorOfficial(), locales.OnboardingMirrorChina()).Key("setup-mirror")
			ui.Spacer()
			if len(manualCommands(rt)) > 0 {
				label := locales.OnboardingManualShow()
				if st.manualOpen.Get() {
					label = locales.OnboardingManualHide()
				}
				kit.GhostButton(label).Key("setup-manual").OnClick(func() { st.manualOpen.Set(!st.manualOpen.Peek()) })
			}
		})
	}

	if st.manualOpen.Get() && !rt.OK && !rt.Installing {
		for _, cmd := range manualCommands(rt) {
			text := cmd
			ui.Row().Key("setup-cmd:"+text).Style(
				s.Width(s.Fill),
				s.Padding(theme.Space2, theme.Space3),
				s.Gap(theme.Space2),
				s.Radius(theme.RadiusMD),
				s.Background(theme.SubtleBg),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
				s.Align(s.Center),
			).Children(func() {
				ui.Text(text).Selectable().Style(s.Font(monoFont(act)), theme.Text(theme.TextSM), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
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

	stepFooter(func() {
		if !rt.Installing {
			kit.GhostButton(locales.OnboardingRecheck()).Key("setup-recheck").OnClick(func() { recheckRuntime(act) })
			ui.Spacer()
		}
		switch {
		case rt.Installing:
			kit.StopButton(locales.OnboardingCancelInstall()).Key("setup-cancel").OnClick(func() {
				if act.Port != nil {
					act.Port.Cancel()
				}
			})
		case rt.OK:
			kit.PrimaryButton(locales.OnboardingContinue()).Key("setup-launch").Disabled(st.launching.Get()).OnClick(func() {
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
			kit.PrimaryButton(label).Key("setup-install").OnClick(func() {
				installRuntime(st, act)
			})
		}
	})
}

func runtimeCheckRow(act Actions, rt RuntimeStatus, item RuntimeCheck) {
	active := rt.Installing && rt.ActiveTarget == item.ID
	badge, col := locales.OnboardingMissing(), s.Palette.TextMuted
	switch {
	case item.OK:
		badge, col = locales.OnboardingReady(), s.Palette.Success
	case active:
		badge, col = fmt.Sprintf("%d%%", rt.Progress), theme.Cyan
	case item.ID == "pi-version":
		badge = locales.OnboardingOutdated()
	}
	detail := item.Detail
	if line := lastLog(rt, item.ID); active && line != "" {
		detail = line
	}
	ui.Row().Key("chk:"+item.ID).Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Start)).Children(func() {
		ui.Box().Style(s.Margin(theme.SpaceHalf, 0, 0, 0), s.NoShrink(true)).Children(func() {
			switch {
			case active:
				ringSpinner(theme.IconLG, theme.Cyan).Style(theme.TextIcon(theme.TextLG))
			case item.OK:
				theme.StaticIcon("check", theme.IconMD, s.Palette.Success).Style(theme.TextIcon(theme.TextLG))
			default:
				theme.StaticIcon("download", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextLG))
			}
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				ui.Text(item.Summary).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.Grow(1), s.MinWidth(0))
				ui.Text(badge).Style(theme.Text(theme.TextSM), s.TextColor(col), s.FontWeight(theme.WeightMedium), s.NoShrink(true))
			})
			if detail != "" {
				text := ui.Text(detail).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				if active {
					text.Style(s.Font(monoFont(act)), s.SingleLine(true))
				}
			}
			if active {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(3),
					s.Margin(theme.Space1, 0, 0, 0),
					s.Radius(theme.Radius2XS),
					s.Background(theme.BorderSubtle),
					s.Overflow(s.Clip),
				).Children(func() {
					ui.Box().Style(s.Width(s.Percent(float32(rt.Progress))), s.Height(s.Fill), s.Background(theme.Cyan))
				})
			}
		})
	})
}

func lastLog(rt RuntimeStatus, target string) string {
	for i := len(rt.Logs) - 1; i >= 0; i-- {
		if rt.Logs[i].Target == target {
			return strings.TrimSpace(rt.Logs[i].Text)
		}
	}
	return ""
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
		st.goStep(st.stepIdx.Peek() + 1)
	})
}

func ensureLaunched(st *State, act Actions, then func()) {
	if st.launching.Peek() {
		return
	}
	hub := act.Hub
	if act.Port == nil || (hub != nil && hub.Client != nil) {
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
		if st.leaving.Peek() {
			return
		}
		st.dismissed = true
		if hub := act.Hub; hub != nil && hub.Client != nil && !hub.Prefs.Onboarded {
			hub.Prefs.Onboarded = true
			hub.PatchPreferences(map[string]any{"onboarded": true}, nil)
		}
		cancelLogin(st, act)
		st.leaving.Set(true)
		time.AfterFunc(leaveDelay, func() {
			act.runUI(func() {
				if !st.leaving.Peek() {
					return
				}
				st.Exit()
				if cwd != "" && act.OpenProject != nil {
					act.OpenProject(cwd, sessionID)
				}
			})
		})
	})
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

func dropFolder(st *State, act Actions, files []string) {
	st.folderOver.Set(false)
	for _, path := range files {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			finish(st, act, path, "")
			return
		}
	}
}

func projectChoices(st *State) []projectRow {
	rows := st.projects.Get()
	if !st.existing() && !slices.ContainsFunc(rows, func(r projectRow) bool { return r.sessions > 0 }) {
		return nil
	}
	return rows
}

func projectTitle(st *State) string {
	if st.existing() && st.scan.Get().providers > 0 {
		return locales.OnboardingExistingTitle()
	}
	return locales.OnboardingProjectTitle()
}

func projectStep(st *State, act Actions) {
	if scan := st.scan.Get(); st.existing() && scan.providers > 0 {
		text := locales.OnboardingScan(scan.providers, scan.sessions)
		if scan.piVersion != "" {
			text = locales.OnboardingScanWithVersion(scan.piVersion, scan.providers, scan.sessions)
		}
		ui.Row().Key("ob-scan").Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("check", theme.IconMD, s.Palette.Success).Style(theme.TextIcon(theme.TextMD))
			ui.Text(text).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MinWidth(0))
		})
	}

	rows := projectChoices(st)
	if len(rows) == 0 {
		folderDropZone(st, act)
	} else {
		selected := st.selectedProject.Get()
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceHalf)).Children(func() {
			for _, row := range rows[:min(len(rows), 5)] {
				projectRowButton(st, act, row, row.cwd == selected)
			}
		})
	}
	if msg := st.LaunchErr.Get(); msg != "" {
		errorText(msg)
	}
	stepFooter(func() {
		if len(rows) == 0 {
			kit.SecondaryButton(locales.HomeNoProject()).Key("ob-enter").OnClick(func() { finish(st, act, "", "") })
			return
		}
		kit.SecondaryButton(locales.OnboardingOpenOther()).Key("ob-open-other").OnClick(func() { pickFolder(st, act) })
		kit.PrimaryButton(locales.OnboardingEnter()).Key("ob-enter").OnClick(func() {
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

func folderDropZone(st *State, act Actions) {
	over := st.folderOver.Get()
	zone := ui.ButtonBase().Key("ob-pick-folder").Label(locales.OnboardingDropFolder()).Style(
		s.Width(s.Fill),
		s.Height(136),
		s.Direction(s.Vertical),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusXL),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	)
	if over {
		zone.Style(s.Background(theme.SelectedBg))
	}
	zone.Draw(func(p *ui.Painter, r ui.Rect) {
		col := s.Palette.Border
		if over || p.Hovered() {
			col = s.Palette.Accent
		}
		p.StrokeDashed(r, col, theme.RadiusXL, 1.5)
	})
	zone.OnClick(func() { pickFolder(st, act) }).Children(func() {
		theme.StaticIcon("folder-open", theme.Icon2XL, s.Palette.TextMuted)
		ui.Text(locales.OnboardingDropFolder()).Style(theme.Text(theme.TextLG), s.TextColor(s.Palette.TextMuted))
	})
}

func projectRowButton(st *State, act Actions, row projectRow, active bool) {
	bg := s.Transparent
	if active {
		bg = theme.SelectedBg
	}
	ui.ButtonBase().Key("ob-proj:"+row.cwd).Label(row.name).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusMD),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(func() { st.selectedProject.Set(row.cwd) }).Children(func() {
		theme.StaticIcon("folder", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
			ui.Text(row.name).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.SingleLine(true))
			ui.Text(row.cwd).Style(s.Font(monoFont(act)), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		if row.sessions > 0 {
			ui.Text(locales.OnboardingSessionCount(row.sessions)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
	})
}

func ringSpinner(size float32, col s.Color) ui.Element {
	return ui.Box().Label(locales.OnboardingInstallingLabel()).Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx := r.X + r.W/2
		cy := r.Y + r.H/2
		rad := min(r.W, r.H)/2 - 1.5
		if rad <= 1 {
			return
		}
		p.StrokePath((&ui.Path{}).Circle(cx, cy, rad), 1.8, col.Alpha(0.22))
		const period = 900.0
		start := -math.Pi / 2
		if !p.ReduceMotion() {
			start += float64(p.Now().UnixMilli()%int64(period)) / period * math.Pi * 2
			p.RepaintAfter(33 * time.Millisecond)
		}
		arc := &ui.Path{}
		for i := range 15 {
			a := start + math.Pi*0.72*float64(i)/14
			x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
			if i == 0 {
				arc.MoveTo(x, y)
			} else {
				arc.LineTo(x, y)
			}
		}
		p.StrokePath(arc.Cap(ui.RoundCap), 1.8, col)
	})
}
