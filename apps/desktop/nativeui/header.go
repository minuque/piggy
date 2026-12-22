package nativeui

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (w *Workbench) pickAndAddWorkspace() {
	if w.pickDirectory == nil {
		w.hub.OpenDraftSession("")
		return
	}
	go func() {
		dir, err := w.pickDirectory()
		if err != nil {
			return
		}
		w.openProject(dir, "")
	}()
}

func (w *Workbench) openProjectSettings(cwd string) {
	if w.hub.Client != nil && strings.TrimSpace(cwd) != "" {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = w.hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/authorize-workspace", map[string]string{"path": cwd}, nil)
			w.runUI(func() {
				w.settings.OpenProjectPage(w.hub, cwd)
			})
		}()
		return
	}
	w.settings.OpenProjectPage(w.hub, cwd)
}

func (w *Workbench) togglePinnedProject(cwd string) {
	w.setPinnedProjects(session.WithToggledPinnedProject(w.hub.Prefs, cwd))
}

func (w *Workbench) setPinnedProjects(next []string) {
	w.hub.Prefs.PinnedProjects = next
	w.settings.SyncPrefs(w.hub.Prefs)
	w.sidebar.BumpIcons()
	w.sidebar.Rebuild(w.hub)
	w.settings.PatchPreferences(w.hub, map[string]any{"pinnedProjects": next})
}

func (w *Workbench) sidebarActions() sidebar.Actions {
	return sidebar.Actions{
		HasPickDirectory:    w.pickDirectory != nil,
		PickAndCreate:       w.pickAndAddWorkspace,
		Reconnect:           w.hub.Reconnect,
		OpenSettings:        func() { w.settings.OpenPage(w.hub) },
		OpenProjectSettings: w.openProjectSettings,
		TogglePinnedProject: w.togglePinnedProject,
		SetPinnedProjects:   w.setPinnedProjects,
		DeleteSession:       w.deleteSession,
		ExportSession:       w.exportSession,
		Update:              w.sidebarUpdate,
		ApplyUpdate:         w.applyUpdate,
		OpenChild:           w.openSessionChild,
		CloseChild:          w.closeSessionChild,
		ShowChat:            func() { w.activatePanelView(panelChat) },
		DropSession:         w.dropSessionReference,
	}
}

func (w *Workbench) deleteProject(cwd string) {
	key := session.CanonicalProjectKey(cwd)
	if key == "" {
		return
	}
	name := session.ProjectName(cwd)
	w.hub.DeleteProjectSessions(cwd, func(deletedIDs []string, failed int) {
		for _, id := range deletedIDs {
			w.sidebar.RemovePinned(id)
		}
		if failed > 0 {
			w.sidebar.Rebuild(w.hub)
			w.settings.NotifyProjectChanged(locales.ProjectDeletePartialError(strconv.Itoa(failed)), true)
			return
		}
		w.sidebar.ClearProjectState(cwd)
		patch := make(map[string]any)
		if _, hasIcon := session.ProjectIconFor(w.hub.Prefs, cwd); hasIcon {
			nextIcons := session.WithProjectIcon(w.hub.Prefs, cwd, nil)
			w.hub.Prefs.ProjectIcons = nextIcons
			patch["projectIcons"] = nextIcons
		}
		if session.IsPinnedProject(w.hub.Prefs, cwd) {
			nextPinned := session.WithoutPinnedProject(w.hub.Prefs, cwd)
			w.hub.Prefs.PinnedProjects = nextPinned
			patch["pinnedProjects"] = nextPinned
		}
		if session.InProjectFilter(w.hub.Prefs, cwd) {
			nextFilter := session.WithoutProjectFilter(w.hub.Prefs, cwd)
			w.hub.Prefs.SidebarProjectFilter = nextFilter
			patch["sidebarProjectFilter"] = nextFilter
		}
		if len(patch) > 0 {
			w.settings.SyncPrefs(w.hub.Prefs)
			w.settings.PatchPreferences(w.hub, patch)
		}
		if session.CanonicalProjectKey(w.settings.ScopeCwd.Peek()) == key {
			w.settings.SelectScope(w.hub, "")
		}
		w.sidebar.BumpIcons()
		w.sidebar.Rebuild(w.hub)
		if w.hub.ActiveSessionID == "" && len(w.sidebar.Filtered) > 0 {
			w.hub.SelectSession(w.sidebar.Filtered[0].ID)
		}
		w.settings.NotifyProjectChanged(locales.ProjectDeleted(name), false)
	})
}

func (w *Workbench) settingsActions() settings.Actions {
	return settings.Actions{
		Updater:              w.updater,
		Update:               w.updateInfo,
		PiUpdater:            w.piUpdater,
		PiUpdate:             w.piUpdateInfo,
		Keybindings:          w.keybindingsSig,
		ShowMetrics:          w.showMetrics,
		OpenExternal:         w.openExternal,
		OpenPath:             w.openPath,
		Toast:                w.showToast,
		SendTestNotification: w.sendTestNotification,
		OpenChangelog:        func() { w.openChangelog(w.updateInfo.Peek().Version) },
		OpenGuide:            w.openGuide,
		OnThemePref:          w.syncThemePrefs,
		OnSidebarPref:        func() { w.sidebar.BumpIcons(); w.sidebar.Rebuild(w.hub) },
		PickDirectory: func() {
			if w.pickDirectory != nil {
				w.pickAndAddWorkspace()
			}
		},
		PickImageFile: w.pickImageFile,
		ListProjects:  func() []session.ProjectItem { return session.KnownProjects(w.hub, w.sidebar.Workspaces) },
		CopyText:      func(text string) { mygo.Clipboard.WriteText(text) },
		DeleteProject: w.deleteProject,
		ModelPicker: func(b settings.ModelPickerBinding) {
			composer.ModelPicker(w.themeState, w.hub, composer.ModelPickerSpec(b))
		},
	}
}

func (w *Workbench) exportSession(id, format string) {
	w.hub.ExportSession(id, format)
}

func headerProjectIconSpec(hub *session.Hub, cwd string) theme.ProjectIconSpec {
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

const headerCwdFoldWidth = 320

func (w *Workbench) viewHeader(slotW func() float32) {
	c := ui.Current()
	bar := c.TitleBar()

	ui.Row().Style(
		style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
		style.Padding(func() style.Edges {
			b := bar.Get()
			toggleRight := w.toggleLeft(b) + w.sidebar.ToggleWidth.Get()
			leftPad := max(float32(12), toggleRight+8-(framePad+slotW()+panelBorder))
			return style.Pad(0, b.Right+8, 0, leftPad)
		}),
		style.Gap(8),
		style.Align(style.Center),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(0, 0, 1, 0),
	).DragWindow().Children(func() {
		crumb := ui.Row().Style(style.Gap(7), style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Overflow(style.Clip))
		crumbW := crumb.Size()
		cwdFolded := func() bool { return crumbW.Get().Width < headerCwdFoldWidth }
		crumb.Children(func() {
			ui.Show(func() bool { return w.activeSessionID.Get() != "" && w.headerCwd.Get() != "" }, func() {
				dir := ui.ButtonBase().Key("header-dir").Label(func() string { return w.headerCwd.Get() }).
					Group().
					Style(
						style.Gap(6),
						style.Padding(0),
						style.Background(style.Transparent),
						style.BorderWidth(0),
						style.Align(style.Center),
						style.NoShrink(true),
						style.Cursor(style.CursorPointer),
					).
					Tooltip(func() string {
						if cwdFolded() {
							return w.headerCwd.Get()
						}
						return ""
					}).
					OnClick(func() {
						if cwd := w.headerCwdPath.Peek(); cwd != "" {
							w.hub.OpenDraftSession(cwd)
						}
					})
				dir.Children(func() {
					ui.Dynamic(func() {
						w.sidebar.IconsRev.Get()
						cwd := w.headerCwdPath.Get()
						sz := max(13, w.themeState.UISize.Get()+1)
						theme.ProjectIcon(headerProjectIconSpec(w.hub, cwd), false, sz)
					})
					ui.Show(func() bool { return !cwdFolded() }, func() {
						kit.CutTip(ui.Text(w.headerCwd).Style(
							style.FontSize(w.themeState.UISize),
							style.FontWeight(500),
							style.TextColor(style.Palette.TextMuted),
							style.GroupHover(style.TextColor(style.Palette.Text)),
							style.MaxLines(1),
							style.MaxWidth(180),
							style.NoShrink(true),
						))
					})
				})
				ui.Text("/").Style(
					style.FontSize(w.themeState.UISize),
					style.TextColor(style.Palette.TextMuted.Alpha(0.65)),
					style.NoShrink(true),
				)
			})
			kit.CutTip(ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX))).Children(func() {
				kit.RollText(w.headerTitle, w.headerFlash,
					style.FontSize(w.themeState.UISize),
					style.FontWeight(600),
					style.SingleLine(true),
					style.MinWidth(0),
				)
			})
		})

		ui.Show(func() bool { return w.showMetrics.Get() && w.metricsText.Get() != "" }, func() {
			ui.Text(w.metricsText).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.MaxLines(1), style.NoShrink(true))
		})

		kit.WindowControlsWith(w.window, w.viewSwitch)
	})
}

const headerTitleFlash = 3 * time.Second

func (w *Workbench) syncHeaderTitle(title string) {
	metaName := ""
	if s, ok := w.hub.SessionByID(w.hub.ActiveSessionID); ok {
		metaName = strings.TrimSpace(s.SessionName)
	}
	sameSession := w.hub.ActiveSessionID != "" && w.headerSession == w.hub.ActiveSessionID
	if sameSession && w.headerName != metaName && w.headerTitle.Peek() != title {
		w.flashHeaderTitle()
	}
	w.headerSession = w.hub.ActiveSessionID
	w.headerName = metaName
	w.headerTitle.Set(title)
}

func (w *Workbench) flashHeaderTitle() {
	if w.headerTimer != nil {
		w.headerTimer.Stop()
	}
	w.headerFlash.Set(true)
	w.headerTimer = time.AfterFunc(headerTitleFlash, func() {
		w.runUI(func() { w.headerFlash.Set(false) })
	})
}

func (w *Workbench) viewCloseConfirm() {
	kit.DangerChoice(
		w.closeConfirmOpen,
		locales.QuitTitle(),
		locales.QuitRunningMessage(),
		locales.CommonCancel(), nil,
		kit.ConfirmAction{Variant: kit.ButtonDanger, Label: locales.QuitInterrupt(), Run: w.interruptClose},
		kit.ConfirmAction{Variant: kit.ButtonPrimary, Label: locales.QuitBackground(), Run: w.forceClose},
	)
}

func (w *Workbench) viewGatewayOutdated() {
	ui.Watch(w.outdatedOpen.Get, func(open, _ bool) {
		if !open && w.gatewayOutdated {
			w.outdatedOpen.Set(true)
		}
	})
	kit.DangerChoice(
		w.outdatedOpen,
		locales.GatewayOutdatedTitle(),
		locales.GatewayOutdatedMessage(),
		locales.GatewayOutdatedQuit(), w.forceClose,
		kit.ConfirmAction{Variant: kit.ButtonDanger, Label: locales.GatewayOutdatedInterrupt(), Run: func() { go w.stopGateway() }},
	)
}

func (w *Workbench) SetGatewayOutdated(waiting bool) {
	w.runUI(func() {
		w.gatewayOutdated = waiting
		w.outdatedOpen.Set(waiting)
	})
}
