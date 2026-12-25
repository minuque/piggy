package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func piVersionText(v string) string {
	v = TrimPiVersion(v)
	if v == "" {
		return "—"
	}
	return "v" + v
}

func piBadgeSpec(info PiUpdateInfo) (string, s.Color, s.Color) {
	accentBg := s.Palette.Accent.Alpha(0.14)
	switch info.Status {
	case PiStatusAvailable:
		return "arrow-up", accentBg, s.Palette.Accent
	case PiStatusUpdating:
		return "rotate-cw", theme.CyanSubtle, theme.Cyan
	case PiStatusChecking:
		return "rotate-cw", theme.CyanSubtle, theme.Cyan
	case PiStatusPendingRestart:
		return "rotate-ccw", theme.WarningSubtle, s.Palette.Warning
	case PiStatusLatest:
		return "", s.Transparent, s.Transparent
	case PiStatusError:
		return "circle-alert", theme.DangerSubtle, s.Palette.Danger
	case PiStatusCustom:
		return "lock", s.Palette.Surface, s.Palette.TextMuted
	default:
		return "info", s.Transparent, s.Palette.TextMuted
	}
}

func PiNavDot(info PiUpdateInfo) (s.Color, bool) {
	switch info.Status {
	case PiStatusAvailable, PiStatusPendingRestart:
		return s.Palette.Accent, true
	case PiStatusUpdating, PiStatusChecking:
		return theme.Cyan, true
	case PiStatusError:
		return s.Palette.Danger, true
	}
	return s.Transparent, false
}

func piRowDesc(info PiUpdateInfo) string {
	current := TrimPiVersion(info.CurrentVersion)
	latest := TrimPiVersion(info.LatestVersion)
	pending := TrimPiVersion(info.PendingVersion)
	if pending == "" {
		pending = latest
	}
	curLabel := current
	if curLabel == "" {
		curLabel = "—"
	}
	switch info.Status {
	case PiStatusAvailable:
		return locales.PiRowAvailable(curLabel, latest)
	case PiStatusUpdating:
		if latest != "" {
			return locales.PiRowUpdating(latest)
		}
		return locales.PiUpdating()
	case PiStatusPendingRestart:
		return locales.PiRowPending(pending)
	case PiStatusLatest:
		if current == "" {
			return locales.PiTitleLatest()
		}
		return locales.PiRowLatest(current)
	case PiStatusError:
		if current == "" {
			return locales.PiTitleFailed()
		}
		return locales.PiRowFailed(current)
	case PiStatusChecking:
		if current == "" {
			return locales.PiChecking()
		}
		return locales.PiRowChecking(current)
	case PiStatusCustom:
		if current == "" {
			return locales.PiTitleCustom()
		}
		return locales.PiRowCustom(current)
	default:
		return piVersionText(current)
	}
}

func piStatusTitle(info PiUpdateInfo) string {
	switch info.Status {
	case PiStatusAvailable, PiStatusUpdating:
		return locales.PiTitleAvailable()
	case PiStatusPendingRestart:
		return locales.PiTitlePending()
	case PiStatusLatest:
		return locales.PiTitleLatest()
	case PiStatusError:
		return locales.PiTitleFailed()
	case PiStatusCustom:
		return locales.PiTitleCustom()
	case PiStatusChecking:
		return locales.PiTitleChecking()
	default:
		return locales.PiTitleIdle()
	}
}

func piStatusSub(info PiUpdateInfo) string {
	switch info.Status {
	case PiStatusAvailable:
		return locales.PiSubAvailable()
	case PiStatusUpdating:
		return locales.PiSubUpdating()
	case PiStatusPendingRestart:
		return locales.PiSubPending()
	case PiStatusLatest:
		return locales.PiSubLatest()
	case PiStatusError:
		return locales.PiSubFailed()
	case PiStatusCustom:
		if info.Source == "workspace" {
			return locales.PiSubCustomWorkspace()
		}
		return locales.PiSubCustomEnv()
	case PiStatusChecking:
		return locales.PiSubChecking()
	default:
		return locales.PiSubIdle()
	}
}

func piStageText(info PiUpdateInfo) string {
	switch info.Stage {
	case PiStageVerifying:
		return locales.PiStageVerifying()
	case PiStageRestarting:
		return locales.PiStageRestartingCore()
	default:
		return locales.PiStageRunningUpdate()
	}
}

func piDeltaText(info PiUpdateInfo) string {
	switch info.Status {
	case PiStatusAvailable, PiStatusUpdating:
		return piVersionText(info.CurrentVersion) + " → " + piVersionText(info.LatestVersion)
	case PiStatusPendingRestart:
		v := TrimPiVersion(info.PendingVersion)
		if v == "" {
			v = TrimPiVersion(info.LatestVersion)
		}
		return locales.PiReadyDelta(v)
	default:
		return piVersionText(info.CurrentVersion)
	}
}

func viewPiCoreGroup(ts *theme.ThemeState, st *State, act Actions) {
	shared.Group(locales.PiRuntimeGroup(), nil, []func(){
		func() {
			viewPiCoreRow(ts, st, act)
		},
	}, "")
}

func viewPiCoreRow(ts *theme.ThemeState, st *State, act Actions) {
	ui.Row().Key("row-pi-core").Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
		theme.VendorLogo("pi", theme.ControlXL).Tooltip(func() string {
			root := act.PiUpdateState().Root
			if root == "" {
				return "—"
			}
			return root
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			kit.CutTip(ui.Text(locales.PiCoreTitle()).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.MaxLines(1)))
			ui.Dynamic(func() {
				ui.Text(piRowDesc(act.PiUpdateState())).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			})
		})
		viewPiCoreTrigger(ts, st, act)
	})
}

func viewPiCoreTrigger(ts *theme.ThemeState, st *State, act Actions) {
	trigger := ui.ButtonBase().Key("pi-core-trigger").Label(locales.PiCoreTitle()).Tooltip(locales.PiCoreTitle()).Style(
		s.Padding(theme.Space1, theme.Space2),
		s.Radius(theme.RadiusMD),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if st.PiPopOpen.Get() {
				return theme.HoverBg
			}
			return s.Transparent
		}),
	).OnClick(func() {
		st.PiPopOpen.Set(!st.PiPopOpen.Peek())
	})
	trigger.Children(func() {
		ui.Dynamic(func() {
			info := act.PiUpdateState()
			icon, bg, fg := piBadgeSpec(info)
			ui.Text(piVersionText(info.CurrentVersion)).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			if icon != "" {
				ui.Box().Style(
					s.Width(theme.ControlSM), s.Height(theme.ControlSM), s.Radius(theme.RadiusSM), s.NoShrink(true),
					s.Background(bg), s.Justify(s.Center), s.Align(s.Center),
				).Children(func() {
					theme.StaticIcon(icon, theme.IconMD, fg)
				})
			}
			theme.StaticIcon("chevron-down", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
		})
	})
	ui.PopoverBase(trigger, st.PiPopOpen, func(panel ui.Element) {
		panel.Style(
			s.Width(318),
			s.Padding(theme.Space3, theme.Space4),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
			s.Overflow(s.Clip),
		)
		ui.Dynamic(func() {
			viewPiUpdatePopover(ts, st, act, act.PiUpdateState())
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 8})
}

func viewPiUpdatePopover(ts *theme.ThemeState, st *State, act Actions, info PiUpdateInfo) {
	ui.Column().Key("pi-update-popover").Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.CutTip(ui.Text(piStatusTitle(info)).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.Grow(1), s.MaxLines(1)))
			capsuleBg, capsuleFg := s.Palette.Surface, s.Palette.TextMuted
			if info.Status == PiStatusAvailable || info.Status == PiStatusUpdating {
				capsuleBg, capsuleFg = s.Palette.Accent.Alpha(0.14), s.Palette.Text
			}
			if info.Status == PiStatusPendingRestart {
				capsuleBg, capsuleFg = theme.WarningSubtle, s.Palette.Warning
			}
			ui.Box().Style(
				s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusSM), s.NoShrink(true),
				s.Background(capsuleBg), s.BorderWidth(1), s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				kit.CutTip(ui.Text(piDeltaText(info)).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(capsuleFg), s.MaxLines(1)))
			})
		})
		ui.Text(piStatusSub(info)).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
		viewPiUpdateCTA(act, info)
		switch {
		case info.Status == PiStatusUpdating:
			ui.Text(piStageText(info)).Style(theme.Text(theme.TextMD), s.TextColor(theme.Cyan))
		case info.Status == PiStatusPendingRestart:
			ui.Text(locales.PiRestartWarn()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Warning))
		case info.Error != "":
			ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space2), s.Radius(theme.RadiusMD), s.Background(theme.DangerSubtle)).Children(func() {
				ui.Text(info.Error).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger))
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
			ui.Text(locales.PiOrManualCommand()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
		})
		cmd := info.ManualCommand()
		ui.Row().Style(
			s.Width(s.Fill), s.Padding(theme.Space2, theme.Space2, theme.Space2, theme.Space3), s.Gap(theme.Space2), s.Align(s.Center),
			s.Radius(theme.RadiusMD), s.Background(theme.CodeSurfaceBg), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			kit.CutTip(ui.Text(cmd).Style(s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.TextColor(s.Palette.Text), s.MaxLines(1), s.MinWidth(0), s.Grow(1)))
			theme.SmallCopyIconButton(func() {
				if act.CopyText != nil {
					act.CopyText(cmd)
				}
				st.Toast("pi-update-copy", "success", locales.PiCommandCopied(), cmd)
			})
		})
	})
}

func viewPiUpdateCTA(act Actions, info PiUpdateInfo) {
	update := func() {
		if act.PiUpdater != nil {
			act.PiUpdater.Update()
		}
	}
	check := func() {
		if act.PiUpdater != nil {
			act.PiUpdater.Check()
		}
	}
	restart := func() {
		if act.PiUpdater != nil {
			act.PiUpdater.Restart()
		}
	}
	fullWidth := s.Width(s.Fill)
	switch info.Status {
	case PiStatusAvailable:
		kit.PrimaryButton(locales.PiUpdateNow(TrimPiVersion(info.LatestVersion))).Key("pi-update-now").Style(fullWidth, s.Height(theme.ControlXL)).OnClick(update)
	case PiStatusError:
		switch info.FailedAction {
		case "check":
			kit.PrimaryButton(locales.AboutCheck()).Key("pi-check-retry").Style(fullWidth, s.Height(theme.ControlXL)).OnClick(check)
		case "restart":
			kit.PrimaryButton(locales.PiRestartToApply()).Key("pi-restart-retry").Style(fullWidth, s.Height(theme.ControlXL)).OnClick(restart)
		default:
			kit.PrimaryButton(locales.PiUpdateRetry()).Key("pi-update-retry").Style(fullWidth, s.Height(theme.ControlXL)).OnClick(update)
		}
	case PiStatusPendingRestart:
		kit.PrimaryButton(locales.PiRestartToApply()).Key("pi-restart").Style(fullWidth, s.Height(theme.ControlXL)).OnClick(restart)
	case PiStatusUpdating:
		btn := ui.ButtonBase().Key("pi-updating").Label(locales.PiUpdating()).Disabled(true).Style(
			fullWidth, s.Padding(theme.Space2, theme.Space3), s.Radius(theme.RadiusMD), s.Justify(s.Center), s.Align(s.Center),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		)
		btn.Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("rotate-cw", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextLG))
				ui.Text(locales.PiUpdating()).Style(theme.Text(theme.TextLG), s.TextColor(s.Palette.TextMuted))
			})
		})
	case PiStatusChecking:
		kit.SecondaryButton(locales.PiChecking()).Key("pi-checking").Disabled(true).Style(fullWidth, s.Height(theme.ControlXL))
	case PiStatusCustom:
		btn := ui.ButtonBase().Key("pi-custom").Label(locales.PiCustomManaged()).Disabled(true).Style(
			fullWidth, s.Padding(theme.Space2, theme.Space3), s.Radius(theme.RadiusMD), s.Justify(s.Center), s.Align(s.Center),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		)
		btn.Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("lock", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				ui.Text(locales.PiCustomManaged()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
			})
		})
	default:
		kit.PrimaryButton(locales.AboutCheck()).Key("pi-check").Style(fullWidth, s.Height(theme.ControlXL)).OnClick(check)
	}
}
