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
		if err != nil || strings.TrimSpace(dir) == "" {
			return
		}
		if w.hub.Client != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = w.hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/authorize-workspace", map[string]string{"path": dir}, nil)
			cancel()
		}
		w.runUI(func() {
			w.sidebar.AddWorkspace(dir)
			w.hub.OpenDraftSession(dir)
			w.sidebar.Rebuild(w.hub)
		})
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
	next := session.WithToggledPinnedProject(w.hub.Prefs, cwd)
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
		OpenSettings:        func() { w.settings.OpenPage(w.hub) },
		OpenProjectSettings: w.openProjectSettings,
		TogglePinnedProject: w.togglePinnedProject,
		Reconnect:           w.Start,
		SetTheme: func(val string, override int) {
			w.hub.ThemeOverride = override
			w.hub.Prefs.Theme = val
			w.syncThemePrefs()
			w.settings.PatchPreferences(w.hub, map[string]any{"theme": val})
		},
		DeleteSession: w.deleteSession,
		ExportSession: w.exportSession,
		Update:        w.sidebarUpdate,
		ApplyUpdate:   w.applyUpdate,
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
		Updater:       w.updater,
		Update:        w.updateInfo,
		ShowMetrics:   w.showMetrics,
		OpenExternal:  w.openExternal,
		OnThemePref:   w.syncThemePrefs,
		OnSidebarPref: func() { w.sidebar.BumpIcons(); w.sidebar.Rebuild(w.hub) },
		PickDirectory: func() {
			if w.pickDirectory != nil {
				w.pickAndAddWorkspace()
			}
		},
		PickImageFile: w.pickImageFile,
		ListProjects:  func() []session.ProjectItem { return session.KnownProjects(w.hub, w.sidebar.Workspaces) },
		CopyText:      func(text string) { mygo.Clipboard.WriteText(text) },
		DeleteProject: w.deleteProject,
	}
}

func (w *Workbench) exportSession(id, format string) {
	w.hub.ExportSession(id, format, w.saveFile)
}

func lineageStateGlyph(state string) (string, style.Color) {
	switch state {
	case "waiting":
		return "message-circle-question", theme.WarningSolid
	case "running":
		return "circle-dashed", theme.Cyan
	case "unread":
		return "circle-check", style.Palette.Success
	case "error":
		return "circle-alert", theme.DangerSolid
	case "draft":
		return "pen", theme.WarningSolid
	default:
		return "", style.Palette.TextMuted
	}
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

func (w *Workbench) viewHeader(slotW func() float32) {
	c := ui.Current()
	bar := c.TitleBar()

	ui.Row().Style(
		style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
		style.Padding(func() style.Edges {
			b := bar.Get()
			toggleRight := w.toggleLeft(b) + w.sidebar.ToggleWidth.Get()
			leftPad := max(float32(12), toggleRight+8-(framePad+slotW()+panelBorder))
			rightPad := float32(8)
			if !w.workspace.Open.Get() {
				rightPad = b.Right + 8
			}
			return style.Pad(0, rightPad, 0, leftPad)
		}),
		style.Gap(8),
		style.Align(style.Center),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(0, 0, 1, 0),
	).DragWindow().Children(func() {
		ui.Row().Style(style.Gap(7), style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
			ui.Show(func() bool { return w.activeSessionID.Get() != "" && w.headerCwd.Get() != "" }, func() {
				ui.Row().Style(style.Gap(6), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					ui.Dynamic(func() {
						w.sidebar.IconsRev.Get()
						cwd := w.headerCwdPath.Get()
						sz := max(13, w.themeState.UISize.Get()+1)
						theme.ProjectIcon(headerProjectIconSpec(w.hub, cwd), false, sz)
					})
					ui.Text(w.headerCwd).Style(
						style.FontSize(w.themeState.UISize),
						style.FontWeight(500),
						style.TextColor(style.Palette.Text),
						style.MaxLines(1),
						style.MaxWidth(180),
						style.NoShrink(true),
					)
				})
				ui.Text("/").Style(
					style.FontSize(w.themeState.UISize),
					style.TextColor(style.Palette.TextMuted.Alpha(0.65)),
					style.NoShrink(true),
				)
			})
			ui.Text(w.headerTitle).Style(
				style.FontSize(w.themeState.UISize),
				style.FontWeight(600),
				style.MaxLines(1),
				style.MinWidth(0),
				style.Grow(1),
			)
		})

		w.viewHeaderLineage()

		ui.Show(func() bool { return w.phase.Get() == "turn" }, func() {
			ui.Row().Style(
				style.Padding(3, 8),
				style.Gap(6),
				style.Radius(999),
				style.Background(theme.CyanSubtle),
				style.Align(style.Center),
			).Children(func() {
				ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(theme.Cyan))
				ui.Text(locales.HeaderGenerating()).Style(style.FontSize(11.5), style.TextColor(theme.Cyan), style.FontWeight(500))
			})
		})

		ui.Show(func() bool { return w.showMetrics.Get() && w.metricsText.Get() != "" && !w.workspace.Open.Get() }, func() {
			ui.Text(w.metricsText).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.MaxLines(1), style.NoShrink(true))
		})

		w.viewHeaderWorkspaceTriggers()

		ui.Show(func() bool { return !w.workspace.Open.Get() }, func() {
			ui.Show(func() bool { return w.headerCwdPath.Get() != "" && w.ownControls }, func() {
				ui.Box().Style(style.Width(1), style.Height(16), style.Background(style.Palette.Border), style.NoShrink(true))
			})
			theme.WindowControls(w.window)
		})
	})
}

func (w *Workbench) viewHeaderLineage() {
	ui.Show(func() bool { return len(w.headerFamily.Get().Members) > 1 }, func() {
		pillLabel := func() string {
			fam := w.headerFamily.Get()
			if fam.Parent != nil {
				return locales.HeaderForkedFrom(fam.Parent.Title, len(fam.Members))
			}
			return locales.HeaderBranchCount(len(fam.Members))
		}
		btn := ui.ButtonBase().Key("header-lineage").Label(pillLabel).Style(
			style.Padding(3, 9),
			style.Gap(5),
			style.Radius(999),
			style.Align(style.Center),
			style.Cursor(style.CursorPointer),
			style.Background(theme.SelectedBg),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.NoShrink(true),
		).OnClick(func() {
			w.lineageMenuOpen.Set(!w.lineageMenuOpen.Peek())
		})
		btn.Children(func() {
			theme.StaticIcon("git-fork", 12, style.Palette.Accent)
			ui.Text(pillLabel).Style(
				style.FontSize(11.5),
				style.FontWeight(500),
				style.TextColor(style.Palette.Accent),
				style.MaxLines(1),
				style.MaxWidth(240),
			)
			theme.StaticIcon("chevron-down", 12, style.Palette.Accent)
		})
		ui.Popover(btn, w.lineageMenuOpen, func(panel ui.Element) {
			panel.Style(style.Radius(12))
			w.viewLineagePopover()
		})
	})
}

func (w *Workbench) viewLineagePopover() {
	ui.Column().Style(style.Width(300), style.MaxHeight(340), style.Gap(4)).Children(func() {
		ui.Text(locales.HeaderLineageTitle()).Style(
			style.FontSize(11.5),
			style.FontWeight(600),
			style.TextColor(style.Palette.TextMuted),
			style.Padding(2, 6),
		)
		ui.ScrollView().Style(style.MaxHeight(290), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					fam := w.headerFamily.Get()
					activeCwd := w.hub.ActiveCwd()
					for _, m := range fam.Members {
						member := m
						indent := float32(min(member.Depth, 3) * 14)
						row := ui.Row().Key("fam:"+member.Session.ID).Style(
							style.Width(style.Fill),
							style.Padding(6, 8, 6, 8+indent),
							style.Radius(8),
							style.Gap(6),
							style.Align(style.Center),
							style.Cursor(style.CursorPointer),
							style.Hover(style.Background(theme.HoverBg)),
							style.Background(func() style.Color {
								if member.IsCurrent {
									return theme.SelectedBg
								}
								return style.Transparent
							}),
						).OnClick(func() {
							w.lineageMenuOpen.Set(false)
							if member.Archived {
								w.sidebar.SettledExpanded.Set(true)
							}
							w.hub.SelectSession(member.Session.ID)
						})
						row.Children(func() {
							if ic, col := lineageStateGlyph(member.State); ic != "" {
								theme.StaticIcon(ic, 12.5, col)
							} else if member.Depth > 0 {
								theme.StaticIcon("git-fork", 12, style.Palette.TextMuted)
							}
							titleColor := style.Palette.Text
							if member.Archived && !member.IsCurrent {
								titleColor = style.Palette.TextMuted
							}
							weight := style.Regular
							if member.IsCurrent {
								weight = style.Semibold
							}
							ui.Text(member.Title).Style(
								style.FontSize(12.5),
								style.FontWeight(weight),
								style.TextColor(titleColor),
								style.MaxLines(1),
								style.Grow(1),
							)
							if member.Session.Cwd != "" && member.Session.Cwd != activeCwd {
								ui.Text(member.Project).Style(style.FontSize(10.5), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
							}
							if member.Archived {
								ui.Text(locales.SidebarSettled()).Style(style.FontSize(10.5), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
							}
						})
					}
				})
			})
		})
	})
}

func (w *Workbench) viewBanners() {
	ui.Show(func() bool { return w.connError.Get() != "" }, func() {
		ui.Row().Style(
			style.Padding(8, 16),
			style.Gap(8),
			style.Align(style.Center),
			style.Background(theme.DangerSubtle),
			style.BorderColor(style.Palette.Border),
			style.BorderWidth(0, 0, 1, 0),
		).Children(func() {
			ui.Text(w.connError).Style(style.FontSize(12.5), style.TextColor(theme.DangerSolid), style.Grow(1))
			theme.IconButton("rotate-cw", locales.CommonRetry()).Key("banner-retry").OnClick(func() {
				w.Start()
			})
		})
	})

	ui.Show(func() bool { return w.noticeText.Get() != "" }, func() {
		isErr := func() bool { return w.noticeKind.Get() == "error" }
		ui.Row().Style(
			style.Padding(6, 16),
			style.Gap(8),
			style.Align(style.Center),
			style.BorderColor(style.Palette.Border),
			style.BorderWidth(0, 0, 1, 0),
			style.Background(func() style.Color {
				if isErr() {
					return theme.DangerSubtle
				}
				return theme.StatusBarBg
			}),
		).Children(func() {
			ui.Text(w.noticeText).Style(
				style.FontSize(12.5),
				style.Grow(1),
				style.TextColor(func() style.Color {
					if isErr() {
						return theme.DangerSolid
					}
					return style.Palette.Text
				}),
			)
			theme.IconButton("x", locales.CommonClose()).Key("banner-close").OnClick(func() {
				w.noticeText.Set("")
			})
		})
	})
}

func (w *Workbench) viewCloseConfirm() {
	ui.AlertDialog(
		w.closeConfirmOpen,
		locales.QuitTitle(),
		func() string {
			if w.closeGuarded.Get() {
				return locales.QuitRunningMessage()
			}
			return locales.QuitMessage()
		},
		ui.AlertButton{Label: locales.CommonCancel()},
		ui.AlertButton{
			Label:       locales.CommonClose(),
			Destructive: true,
			OnClick: func() {
				if w.forceClose != nil {
					w.forceClose()
					return
				}
				if w.win != nil {
					w.win.Close()
				}
			},
		},
	)
}
