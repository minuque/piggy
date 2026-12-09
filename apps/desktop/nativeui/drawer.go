package nativeui

import (
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

func (w *Workbench) workspaceActions() workspace.Actions {
	return workspace.Actions{
		Window: w.window,
		CiteFile: func(relPath string) {
			w.composer.AppendReference(w.hub, relPath)
		},
		CopyText: func(text string) {
			mygo.Clipboard.WriteText(text)
		},
		OpenExternal: w.openExternal,
	}
}

func (w *Workbench) syncWorkspaceState(cwd, prevPhase, nextPhase string) {
	if w.workspace == nil {
		return
	}
	w.workspace.SyncWorkspace(w.hub, cwd)
	if prevPhase == "turn" && nextPhase != "turn" {
		w.workspace.RefreshGitSummary(w.hub)
	}
}

func (w *Workbench) viewHeaderWorkspaceTriggers() {
	if w.workspace == nil {
		return
	}
	ui.Show(func() bool { return w.headerCwdPath.Get() != "" }, func() {
		gitActive := func() bool {
			return w.workspace.Open.Get() && w.workspace.ActiveTab.Get() == workspace.TabGit
		}
		filesActive := func() bool {
			return w.workspace.Open.Get() && w.workspace.ActiveTab.Get() == workspace.TabFiles
		}

		ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			gitBtn := ui.ButtonBase().Key("header-workspace-git").Label(locales.WorkspaceGit()).Tooltip(locales.WorkspaceGit()).Style(
				style.Height(28),
				style.Padding(0, 7),
				style.Radius(7),
				style.Gap(5),
				style.Align(style.Center),
				style.Cursor(style.CursorPointer),
				style.NoShrink(true),
				style.BorderWidth(1),
				style.BorderColor(func() style.Color {
					if gitActive() {
						return style.Palette.Border
					}
					return style.Transparent
				}),
				style.Background(func() style.Color {
					if gitActive() {
						return theme.SelectedBg
					}
					return style.Transparent
				}),
				style.Hover(style.Background(theme.HoverBg)),
			).OnClick(func() {
				w.workspace.OpenGit(w.hub)
			})
			gitBtn.Children(func() {
				ui.Dynamic(func() {
					col := style.Palette.TextMuted
					if gitActive() {
						col = style.Palette.Accent
					}
					theme.StaticIcon("git-compare", 14, col)
					diff := w.workspace.GitDiff.Get()
					if diff == nil || len(diff.Files) == 0 {
						return
					}
					addTotal, delTotal := 0, 0
					for _, f := range diff.Files {
						if f.Added != nil {
							addTotal += *f.Added
						}
						if f.Deleted != nil {
							delTotal += *f.Deleted
						}
					}
					if addTotal > 0 || delTotal > 0 {
						if addTotal > 0 {
							ui.Text("+"+strconv.Itoa(addTotal)).Style(
								style.Font(w.themeState.MonoFont),
								style.FontSize(11),
								style.TextColor(style.Palette.Success),
							)
						}
						if delTotal > 0 {
							ui.Text("-"+strconv.Itoa(delTotal)).Style(
								style.Font(w.themeState.MonoFont),
								style.FontSize(11),
								style.TextColor(theme.DangerSolid),
							)
						}
					} else {
						ui.Text(strconv.Itoa(len(diff.Files))).Style(
							style.Font(w.themeState.MonoFont),
							style.FontSize(11),
							style.TextColor(style.Palette.TextMuted),
						)
					}
				})
			})

			filesBtn := ui.ButtonBase().Key("header-workspace-files").Label(locales.WorkspaceFiles()).Tooltip(locales.WorkspaceFiles()).Style(
				style.Width(28),
				style.Height(28),
				style.Radius(7),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Cursor(style.CursorPointer),
				style.NoShrink(true),
				style.BorderWidth(1),
				style.BorderColor(func() style.Color {
					if filesActive() {
						return style.Palette.Border
					}
					return style.Transparent
				}),
				style.Background(func() style.Color {
					if filesActive() {
						return theme.SelectedBg
					}
					return style.Transparent
				}),
				style.Hover(style.Background(theme.HoverBg)),
			).OnClick(func() {
				w.workspace.OpenFiles(w.hub)
			})
			filesBtn.Children(func() {
				ui.Dynamic(func() {
					col := style.Palette.TextMuted
					if filesActive() {
						col = style.Palette.Accent
					}
					theme.StaticIcon("folder", 14, col)
				})
			})
		})
	})
}

func (w *Workbench) viewMainWithWorkspace(slotW func() float32) {
	ui.Show(func() bool { return w.workspace.Open.Get() && w.workspace.Fullscreen.Get() }, func() {
		ui.Box().Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0)).Children(func() {
			workspace.View(w.themeState, w.workspace, w.hub, w.workspaceActions())
		})
	}, func() {
		ui.Show(w.workspace.Open, func() {
			ui.Split(
				w.workspace.Width,
				func() { w.viewMain(slotW) },
				func() { workspace.View(w.themeState, w.workspace, w.hub, w.workspaceActions()) },
			).Second().Gap(framePad).Limits(ui.SplitLimits{
				FirstMin:  320,
				SecondMin: workspace.MinDrawerWidth,
				SecondMax: workspace.MaxDrawerWidth,
			}).Reset(workspace.DefaultDrawerWidth).Style(
				style.Grow(1),
				style.Height(style.Fill),
				style.MinWidth(0),
			)
		}, func() {
			w.viewMain(slotW)
		})
	})
}
