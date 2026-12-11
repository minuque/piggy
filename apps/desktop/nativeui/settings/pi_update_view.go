package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (act Actions) piUpdate() PiUpdateInfo {
	if act.PiUpdate != nil {
		return act.PiUpdate.Get()
	}
	if act.PiUpdater != nil {
		return act.PiUpdater.State()
	}
	return PiUpdateInfo{}
}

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
		return "rotate-ccw", theme.WarningSolid.Alpha(0.14), theme.WarningSolid
	case PiStatusLatest:
		return "check", theme.SuccessSubtle, s.Palette.Success
	case PiStatusError:
		return "circle-alert", theme.DangerSubtle, theme.DangerSolid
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
		return theme.DangerSolid, true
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
	group(locales.PiRuntimeGroup(), nil, []func(){
		func() {
			viewPiCoreRow(ts, st, act)
		},
	}, "")
}

func viewPiCoreRow(ts *theme.ThemeState, st *State, act Actions) {
	ui.Row().Key("row-pi-core").Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(14), s.Align(s.Center)).Children(func() {
		ui.Box().Style(
			s.Width(32), s.Height(32), s.Radius(8), s.NoShrink(true),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(theme.BorderSubtle),
			s.Justify(s.Center), s.Align(s.Center),
		).Children(func() {
			theme.VendorLogo("pi", 18)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(locales.PiCoreTitle()).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
			ui.Dynamic(func() {
				ui.Text(piRowDesc(act.piUpdate())).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			})
		})
		viewPiCoreTrigger(ts, st, act)
	})
}

func viewPiCoreTrigger(ts *theme.ThemeState, st *State, act Actions) {
	trigger := ui.ButtonBase().Key("pi-core-trigger").Label(locales.PiCoreTitle()).Tooltip(locales.PiCoreTitle()).Style(
		s.Padding(5, 8),
		s.Radius(8),
		s.Gap(7),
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
			info := act.piUpdate()
			icon, bg, fg := piBadgeSpec(info)
			ui.Text(piVersionText(info.CurrentVersion)).Style(s.Font(ts.MonoFont), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			ui.Box().Style(
				s.Width(22), s.Height(22), s.Radius(6), s.NoShrink(true),
				s.Background(bg), s.Justify(s.Center), s.Align(s.Center),
			).Children(func() {
				theme.StaticIcon(icon, 13, fg)
			})
			theme.StaticIcon("chevron-down", 12, s.Palette.TextMuted)
		})
	})
	ui.PopoverBase(trigger, st.PiPopOpen, func(panel ui.Element) {
		panel.Style(
			s.Width(318),
			s.Padding(14, 16),
			s.Radius(12),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 28, Spread: 0, Color: s.RGBA(0, 0, 0, 0.28)}),
			s.Overflow(s.Clip),
		)
		ui.Dynamic(func() {
			viewPiUpdatePopover(ts, st, act, act.piUpdate())
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 8})
}

func viewPiUpdatePopover(ts *theme.ThemeState, st *State, act Actions, info PiUpdateInfo) {
	ui.Column().Key("pi-update-popover").Style(s.Width(s.Fill), s.Gap(11)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(piStatusTitle(info)).Style(s.FontSize(15), s.FontWeight(600), s.Grow(1), s.MaxLines(1))
			capsuleBg, capsuleFg := s.Palette.Surface, s.Palette.TextMuted
			if info.Status == PiStatusAvailable || info.Status == PiStatusUpdating {
				capsuleBg, capsuleFg = s.Palette.Accent.Alpha(0.14), s.Palette.Text
			}
			if info.Status == PiStatusPendingRestart {
				capsuleBg, capsuleFg = theme.WarningSolid.Alpha(0.14), theme.WarningSolid
			}
			ui.Box().Style(
				s.Padding(2, 7), s.Radius(6), s.NoShrink(true),
				s.Background(capsuleBg), s.BorderWidth(1), s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Text(piDeltaText(info)).Style(s.Font(ts.MonoFont), s.FontSize(11.5), s.TextColor(capsuleFg), s.MaxLines(1))
			})
		})
		ui.Text(piStatusSub(info)).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
		viewPiUpdateCTA(act, info)
		switch {
		case info.Status == PiStatusUpdating:
			ui.Text(piStageText(info)).Style(s.FontSize(12.5), s.TextColor(theme.Cyan))
		case info.Status == PiStatusPendingRestart:
			ui.Text(locales.PiRestartWarn()).Style(s.FontSize(12.5), s.TextColor(theme.WarningSolid))
		case info.Error != "":
			ui.Box().Style(s.Width(s.Fill), s.Padding(7, 9), s.Radius(8), s.Background(theme.DangerSubtle)).Children(func() {
				ui.Text(info.Error).Style(s.FontSize(12), s.TextColor(theme.DangerSolid))
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
			ui.Text(locales.PiOrManualCommand()).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
		})
		cmd := info.ManualCommand()
		ui.Row().Style(
			s.Width(s.Fill), s.Padding(7, 8, 7, 11), s.Gap(8), s.Align(s.Center),
			s.Radius(8), s.Background(theme.CodeSurfaceBg), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(cmd).Style(s.Font(ts.MonoFont), s.FontSize(12.5), s.TextColor(s.Palette.Text), s.MaxLines(1), s.MinWidth(0), s.Grow(1))
			theme.SmallCopyIconButton(func() {
				if act.CopyText != nil {
					act.CopyText(cmd)
				}
				st.Toast("pi-update-copy", "success", locales.PiCommandCopied(), cmd)
			})
		})
		source := info.Source
		if source == "" {
			source = "—"
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(locales.PiSourceLabel(source)).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			ui.Spacer()
			root := info.Root
			if root == "" {
				root = "—"
			}
			ui.Text(root).Style(s.Font(ts.MonoFont), s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.MinWidth(0))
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
		ui.PrimaryButton(locales.PiUpdateNow(TrimPiVersion(info.LatestVersion))).Key("pi-update-now").Style(fullWidth, s.Height(36)).OnClick(update)
	case PiStatusError:
		switch info.FailedAction {
		case "check":
			ui.Button(locales.AboutCheck()).Key("pi-check-retry").Style(fullWidth, s.Height(36)).OnClick(check)
		case "restart":
			ui.PrimaryButton(locales.PiRestartToApply()).Key("pi-restart-retry").Style(fullWidth, s.Height(36)).OnClick(restart)
		default:
			ui.PrimaryButton(locales.PiUpdateRetry()).Key("pi-update-retry").Style(fullWidth, s.Height(36)).OnClick(update)
		}
	case PiStatusPendingRestart:
		ui.PrimaryButton(locales.PiRestartToApply()).Key("pi-restart").Style(fullWidth, s.Height(36)).OnClick(restart)
	case PiStatusUpdating:
		btn := ui.ButtonBase().Key("pi-updating").Label(locales.PiUpdating()).Disabled(true).Style(
			fullWidth, s.Padding(8, 12), s.Radius(8), s.Justify(s.Center), s.Align(s.Center),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		)
		btn.Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("rotate-cw", 14, theme.Cyan)
				ui.Text(locales.PiUpdating()).Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
			})
		})
	case PiStatusChecking:
		ui.Button(locales.PiChecking()).Key("pi-checking").Disabled(true).Style(fullWidth, s.Height(36))
	case PiStatusCustom:
		btn := ui.ButtonBase().Key("pi-custom").Label(locales.PiCustomManaged()).Disabled(true).Style(
			fullWidth, s.Padding(8, 12), s.Radius(8), s.Justify(s.Center), s.Align(s.Center),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		)
		btn.Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("lock", 13, s.Palette.TextMuted)
				ui.Text(locales.PiCustomManaged()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			})
		})
	default:
		ui.Button(locales.AboutCheck()).Key("pi-check").Style(fullWidth, s.Height(36)).OnClick(check)
	}
}
