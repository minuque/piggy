package workspace

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func codeEditorTheme(t *ui.Theme) *editor.Theme {
	ct := editor.DefaultTheme(t)
	ct.Background = t.Resolve(theme.CodeSurfaceBg)
	return ct
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	c := ui.Current()
	bar := c.TitleBar()

	ui.Column().Key("workspace-panel").Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
		style.Radius(12),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Overflow(style.Clip),
	).Children(func() {
		viewHeader(ts, st, hub, actions, bar)
		ui.Show(func() bool { return st.Cwd.Get() == "" }, func() {
			viewCenteredEmpty("folder", locales.WorkspaceNoWorkspace(), "")
		}, func() {
			ui.Show(func() bool { return st.ActiveTab.Get() == TabGit }, func() {
				viewGitPane(ts, st, hub, actions)
			}, func() {
				viewFilesPane(ts, st, hub, actions)
			})
		})
	})
}

func viewHeader(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions, bar ui.Reader[ui.TitleBar]) {
	ui.Row().Style(
		style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
		style.Padding(func() style.Edges {
			b := bar.Get()
			return style.Pad(0, b.Right+8, 0, 8)
		}),
		style.Gap(6),
		style.Align(style.Center),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(0, 0, 1, 0),
	).DragWindow().Children(func() {
		viewHeaderIconBtn("ws-tree-toggle", "list-tree", locales.WorkspaceToggleTree, st.TreeOpen.Get, func() {
			st.TreeOpen.Set(!st.TreeOpen.Peek())
		})

		ui.Show(func() bool { return st.ActiveTab.Get() == TabGit }, func() {
			viewScopeButton(ts, st, hub)
		}, func() {
			ui.Text(locales.WorkspaceFiles()).Style(
				style.FontSize(ts.UISize),
				style.FontWeight(style.Semibold),
				style.TextColor(style.Palette.Text),
				style.NoShrink(true),
			)
		})

		ui.Box().Style(style.Grow(1), style.MinWidth(0))

		viewTabSwitchButton(ts, st, hub)

		viewHeaderIconBtn("ws-search-toggle", "search", locales.WorkspaceSearch, func() bool {
			if st.ActiveTab.Get() == TabGit {
				return st.GitSearchOpen.Get()
			}
			return st.FileFilter.Get() != ""
		}, func() {
			if st.ActiveTab.Peek() == TabGit {
				next := !st.GitSearchOpen.Peek()
				st.GitSearchOpen.Set(next)
				if !next {
					st.GitSearchQuery.Set("")
				} else {
					st.SearchFocusRev.Set(st.SearchFocusRev.Peek() + 1)
				}
				return
			}
			st.TreeOpen.Set(true)
			st.SearchFocusRev.Set(st.SearchFocusRev.Peek() + 1)
		})

		viewMoreButton(ts, st, hub)

		viewHeaderIconBtn("ws-fullscreen-toggle", "maximize-2", func() string {
			if st.Fullscreen.Get() {
				return locales.WorkspaceExitFullscreen()
			}
			return locales.WorkspaceFullscreen()
		}, st.Fullscreen.Get, func() {
			st.Fullscreen.Set(!st.Fullscreen.Peek())
		})

		viewHeaderIconBtn("ws-close", "x", locales.CommonClose, func() bool { return false }, func() {
			st.Close()
		})

		if actions.Window != nil {
			ui.Box().Style(
				style.Width(1),
				style.Height(16),
				style.Background(style.Palette.Border),
				style.NoShrink(true),
			)
			theme.WindowControls(actions.Window)
		}
	})
}

func viewHeaderIconBtn(key, icon string, labelFn func() string, activeFn func() bool, onClick func()) ui.Element {
	btn := ui.ButtonBase().Key(key).Label(labelFn).Tooltip(labelFn).Style(
		style.Width(28),
		style.Height(28),
		style.Radius(7),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			if activeFn() {
				return style.Palette.Border
			}
			return style.Transparent
		}),
		style.Background(func() style.Color {
			if activeFn() {
				return theme.SelectedBg
			}
			return style.Transparent
		}),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(onClick)
	btn.Children(func() {
		ui.Dynamic(func() {
			col := style.Palette.TextMuted
			if activeFn() {
				col = style.Palette.Accent
			}
			ic := icon
			if key == "ws-fullscreen-toggle" && activeFn() {
				ic = "minimize-2"
			}
			theme.StaticIcon(ic, 14, col)
		})
	})
	return btn
}

func viewTabSwitchButton(ts *theme.ThemeState, st *State, hub *session.Hub) {
	labelFn := func() string {
		if st.ActiveTab.Get() == TabGit {
			return locales.WorkspaceSwitchToFiles()
		}
		return locales.WorkspaceSwitchToGit()
	}
	ui.ButtonBase().Key("ws-switch-tab").Label(labelFn).Style(
		style.Height(26),
		style.Padding(0, 8),
		style.Radius(7),
		style.Gap(5),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Background(theme.SurfaceCard),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(func() {
		if st.ActiveTab.Peek() == TabGit {
			st.SwitchTab(hub, TabFiles)
		} else {
			st.SwitchTab(hub, TabGit)
		}
	}).Children(func() {
		ui.Dynamic(func() {
			if st.ActiveTab.Get() == TabGit {
				theme.StaticIcon("folder", 12.5, style.Palette.TextMuted)
			} else {
				theme.StaticIcon("git-compare", 12.5, style.Palette.TextMuted)
			}
		})
		ui.Text(labelFn).Style(
			style.FontSize(ts.FontPx(12)),
			style.FontWeight(style.Medium),
			style.TextColor(style.Palette.TextMuted),
			style.NoShrink(true),
		)
	})
}

func scopeLabel(st *State) string {
	if commit := st.GitCommit.Get(); commit != "" {
		short := commit
		if len(short) > 7 {
			short = short[:7]
		}
		for _, c := range st.GitCommits.Get() {
			if c.Hash == commit {
				return c.ShortHash + " · " + c.Subject
			}
		}
		return short
	}
	ref := st.GitBase.Get()
	if ref == "" {
		if d := st.GitDiff.Get(); d != nil && d.Base != nil && *d.Base != "" {
			ref = *d.Base
		} else {
			ref = "HEAD"
		}
	}
	return locales.WorkspaceWorkingTree(ref)
}

func viewScopeButton(ts *theme.ThemeState, st *State, hub *session.Hub) {
	btn := ui.ButtonBase().Key("ws-scope-btn").Label(func() string { return scopeLabel(st) }).Style(
		style.Height(28),
		style.Padding(0, 9),
		style.Radius(7),
		style.Gap(6),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(theme.HoverBg)),
		style.MaxWidth(260),
	).OnClick(func() {
		st.MoreMenuOpen.Set(false)
		st.ScopeMenuOpen.Set(!st.ScopeMenuOpen.Peek())
	})
	btn.Children(func() {
		ui.Text(func() string { return scopeLabel(st) }).Style(
			style.Font(ts.MonoFont),
			style.FontSize(ts.FontPx(12)),
			style.TextColor(style.Palette.Text),
			style.MaxLines(1),
			style.MinWidth(0),
		)
		theme.StaticIcon("chevron-down", 12, style.Palette.TextMuted)
	})
	ui.Popover(btn, st.ScopeMenuOpen, func(panel ui.Element) {
		panel.Style(style.Radius(12), style.Padding(4))
		viewScopePopover(ts, st, hub)
	})
}

func viewScopePopover(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Column().Style(style.Width(280), style.MaxHeight(340), style.Gap(2)).Children(func() {
		allActive := func() bool { return st.GitCommit.Get() == "" }
		viewPopoverRow("scope-all", locales.WorkspaceAllChanges(), func() string {
			ref := st.GitBase.Get()
			if ref == "" {
				if d := st.GitDiff.Get(); d != nil && d.Base != nil && *d.Base != "" {
					ref = *d.Base
				} else {
					ref = "HEAD"
				}
			}
			return locales.WorkspaceVsRef(ref)
		}, allActive, func() {
			st.SelectGitCommit(hub, "")
		})

		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle), style.Margin(3, 6))
		ui.Text(locales.WorkspaceCompareAgainst()).Style(
			style.FontSize(11.5),
			style.FontWeight(style.Semibold),
			style.TextColor(style.Palette.TextMuted),
			style.Padding(4, 8, 2, 8),
		)

		ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(180)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					refs := st.GitRefs.Get()
					if len(refs) == 0 {
						refs = []string{"HEAD"}
					}
					curBase := st.GitBase.Get()
					curCommit := st.GitCommit.Get()
					for _, ref := range refs {
						r := ref
						active := curCommit == "" && curBase == r
						viewPopoverRow("ref:"+r, r, func() string { return "" }, func() bool { return active }, func() {
							st.SelectGitBase(hub, r)
						})
					}
				})
			})
		})

		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle), style.Margin(3, 6))
		viewPopoverRow("scope-commits", locales.WorkspaceCommits(), func() string {
			return strconv.Itoa(st.GitCommitsTotal.Get())
		}, func() bool { return false }, func() {
			st.ScopeMenuOpen.Set(false)
			st.TreeOpen.Set(true)
			st.CommitsOpen.Set(true)
		})
	})
}

func viewMoreButton(ts *theme.ThemeState, st *State, hub *session.Hub) {
	btn := viewHeaderIconBtn("ws-more-btn", "ellipsis-vertical", locales.WorkspaceMore, st.MoreMenuOpen.Get, func() {
		st.ScopeMenuOpen.Set(false)
		st.MoreMenuOpen.Set(!st.MoreMenuOpen.Peek())
	})
	ui.Popover(btn, st.MoreMenuOpen, func(panel ui.Element) {
		panel.Style(style.Radius(12), style.Padding(4))
		ui.Column().Style(style.Width(204), style.Gap(2)).Children(func() {
			ui.Show(func() bool { return st.ActiveTab.Get() == TabGit }, func() {
				viewPopoverRow("more-split", locales.WorkspaceSplitDiff(), func() string {
					if st.GitDiffSplit.Get() {
						return locales.CommonEnabled()
					}
					return locales.CommonDisabled()
				}, st.GitDiffSplit.Get, func() {
					st.GitDiffSplit.Set(!st.GitDiffSplit.Peek())
					st.MoreMenuOpen.Set(false)
				})
				viewPopoverRow("more-expand", locales.WorkspaceExpandAll(), func() string { return "" }, func() bool { return false }, func() {
					st.MoreMenuOpen.Set(false)
					st.ExpandAllGitFiles(hub)
				})
				viewPopoverRow("more-collapse", locales.WorkspaceCollapseAll(), func() string { return "" }, func() bool { return false }, func() {
					st.MoreMenuOpen.Set(false)
					st.CollapseAllGitFiles()
				})
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle), style.Margin(3, 6))
				viewPopoverRow("more-refresh", locales.CommonRefresh(), func() string { return "" }, func() bool { return false }, func() {
					st.MoreMenuOpen.Set(false)
					st.RefreshGit(hub)
				})
			}, func() {
				viewPopoverRow("more-refresh-files", locales.CommonRefresh(), func() string { return "" }, func() bool { return false }, func() {
					st.MoreMenuOpen.Set(false)
					st.mu.Lock()
					clear(st.dirCache)
					clear(st.dirLoading)
					st.mu.Unlock()
					st.FileTreeRev.Set(st.FileTreeRev.Peek() + 1)
					st.EnsureDirLoaded(hub, ".")
					if cur := st.FileSelectedPath.Peek(); cur != "" {
						st.OpenFile(hub, cur, st.FileHighlightLine.Peek())
					}
				})
			})
		})
	})
}

func viewPopoverRow(key, label string, detailFn func() string, checkedFn func() bool, onClick func()) {
	ui.Row().Key(key).Style(
		style.Width(style.Fill),
		style.Padding(6, 8),
		style.Radius(8),
		style.Gap(6),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(onClick).Children(func() {
		ui.Show(checkedFn, func() {
			theme.StaticIcon("check", 12, style.Palette.Accent)
		})
		ui.Text(label).Style(
			style.FontSize(12.5),
			style.TextColor(style.Palette.Text),
			style.MaxLines(1),
			style.Grow(1),
			style.MinWidth(0),
		)
		ui.Show(func() bool { return detailFn() != "" }, func() {
			ui.Text(detailFn).Style(
				style.FontSize(11.5),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
		})
	})
}

func viewCenteredEmpty(icon, title, desc string) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Gap(8),
		style.Padding(24),
	).Children(func() {
		theme.StaticIcon(icon, 26, style.Palette.TextMuted)
		ui.Text(title).Style(
			style.FontSize(13.5),
			style.FontWeight(style.Medium),
			style.TextColor(style.Palette.Text),
		)
		if desc != "" {
			ui.Text(desc).Style(
				style.FontSize(12),
				style.TextColor(style.Palette.TextMuted),
				style.MaxWidth(280),
			)
		}
	})
}
