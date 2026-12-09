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

func (w *Workbench) workspaceActions(slotW func() float32) workspace.Actions {
	return workspace.Actions{
		Window: w.window,
		HeaderLeftPad: func(b ui.TitleBar) float32 {
			if !w.workspace.Fullscreen.Get() {
				return 8
			}
			toggleRight := w.toggleLeft(b) + w.sidebar.ToggleWidth.Get()
			return max(float32(8), toggleRight+8-(framePad+slotW()+panelBorder))
		},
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

		ui.Row().Style(style.Gap(2), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			gitBtn := ui.ButtonBase().Key("header-workspace-git").Label(locales.WorkspaceGit()).Tooltip(locales.WorkspaceGit()).Style(
				style.MinWidth(28),
				style.Height(28),
				style.Padding(5, 6),
				style.Radius(7),
				style.Gap(5),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Cursor(style.CursorPointer),
				style.NoShrink(true),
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
					theme.StaticIcon("git-compare", 18, col)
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
								style.FontSize(11.5),
								style.TextColor(style.Palette.Success),
							)
						}
						if delTotal > 0 {
							ui.Text("-"+strconv.Itoa(delTotal)).Style(
								style.Font(w.themeState.MonoFont),
								style.FontSize(11.5),
								style.TextColor(theme.DangerSolid),
							)
						}
					} else {
						ui.Text(strconv.Itoa(len(diff.Files))).Style(
							style.Font(w.themeState.MonoFont),
							style.FontSize(11.5),
							style.TextColor(style.Palette.TextMuted),
						)
					}
				})
			})

			filesBtn := ui.ButtonBase().Key("header-workspace-files").Label(locales.WorkspaceFiles()).Tooltip(locales.WorkspaceFiles()).Style(
				style.Width(28),
				style.Height(28),
				style.Padding(5),
				style.Radius(7),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Cursor(style.CursorPointer),
				style.NoShrink(true),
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
					theme.StaticIcon("folder", 18, col)
				})
			})
		})
	})
}

func (w *Workbench) viewMainWithWorkspace(slotW func() float32) {
	actions := w.workspaceActions(slotW)
	ui.Show(func() bool { return w.workspace.Open.Get() && w.workspace.Fullscreen.Get() }, func() {
		ui.Box().Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0)).Children(func() {
			workspace.View(w.themeState, w.workspace, w.hub, actions)
		})
	}, func() {
		ui.Show(w.workspace.Open, func() {
			row := ui.Row().Style(
				style.Grow(1),
				style.Height(style.Fill),
				style.MinWidth(0),
				style.Align(style.Stretch),
			)
			rowSize := row.Size()
			row.Children(func() {
				w.viewMain(slotW)

				var dragging bool
				var lastX float32
				ui.Box().Key("workspace-resize").Label(locales.WorkspaceResize()).Style(
					style.Width(framePad),
					style.Height(style.Fill),
					style.NoShrink(true),
					style.Cursor(style.CursorResizeEW),
				).OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Clicks == 2 {
							w.workspace.Width.Set(workspace.DefaultDrawerWidth)
							return
						}
						dragging = true
						lastX = ev.Window.X
					case ui.PointerMove:
						if dragging {
							dx := lastX - ev.Window.X
							lastX = ev.Window.X
							maxW := workspace.MaxDrawerWidth
							if cw := rowSize.Peek().Width; cw > 0 {
								maxW = min(maxW, max(workspace.MinDrawerWidth, cw-320-framePad))
							}
							next := min(maxW, max(workspace.MinDrawerWidth, w.workspace.Width.Peek()+dx))
							w.workspace.Width.Set(next)
						}
					case ui.PointerRelease, ui.PointerCancel:
						dragging = false
					}
				})

				ui.Box().Style(
					style.Width(func() style.Length {
						cur := w.workspace.Width.Get()
						if cw := rowSize.Get().Width; cw > 0 {
							limit := max(workspace.MinDrawerWidth, cw-320-framePad)
							cur = min(cur, limit)
						}
						return style.Px(cur)
					}),
					style.Height(style.Fill),
					style.NoShrink(true),
					style.Overflow(style.Clip),
				).Children(func() {
					workspace.View(w.themeState, w.workspace, w.hub, actions)
				})
			})
		}, func() {
			w.viewMain(slotW)
		})
	})
}
