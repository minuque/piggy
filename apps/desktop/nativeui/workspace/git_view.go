package workspace

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewGitPane(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Show(st.GitSearchOpen, func() {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Padding(6, 10),
				style.Gap(8),
				style.Align(style.Center),
				style.Background(theme.StatusBarBg),
				style.BorderColor(style.Palette.Border),
				style.BorderWidth(0, 0, 1, 0),
			).Children(func() {
				field := ui.SearchField(st.GitSearchQuery).
					Placeholder(locales.WorkspaceDiffSearchPlaceholder()).
					Label(locales.WorkspaceSearch()).
					Key("ws-git-search").
					Style(
						style.Grow(1),
						style.MinWidth(0),
						style.FontSize(ts.FontPx(12.5)),
					)
				field.Focus()
				ui.Watch(st.SearchFocusRev.Get, func(v, _ uint64) {
					if v > 0 && st.ActiveTab.Peek() == TabGit {
						field.Focus()
					}
				})
			})
		})

		ui.Show(st.TreeOpen, func() {
			ui.Split(
				st.TreeWidth,
				func() { viewGitLeftRail(ts, st, hub) },
				func() { viewGitRightFeed(ts, st, hub, actions) },
			).Limits(ui.SplitLimits{
				FirstMin:  170,
				FirstMax:  380,
				SecondMin: 220,
			}).Reset(DefaultTreeWidth).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
		}, func() {
			viewGitRightFeed(ts, st, hub, actions)
		})
	})
}

func viewGitLeftRail(ts *theme.ThemeState, st *State, hub *session.Hub) {
	roots := func() []*GitTreeNode {
		diff := st.GitDiff.Get()
		if diff == nil {
			return nil
		}
		return buildGitTree(diff.Files, st.GitSearchQuery.Get())
	}

	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(theme.SidebarBg),
	).Children(func() {
		ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
			tree := ui.Tree(
				roots,
				func(n *GitTreeNode) string { return n.Key },
				func(n *GitTreeNode) []*GitTreeNode {
					if !n.IsDir {
						return nil
					}
					return n.Children
				},
				func(n *GitTreeNode, r ui.TreeRow) {
					node := n
					ui.Row().Style(
						style.Width(style.Fill),
						style.Gap(5),
						style.Align(style.Center),
						style.Cursor(style.CursorPointer),
					).OnClick(func() {
						if node.IsDir {
							r.Toggle()
							return
						}
						st.FocusAndExpandGitFile(hub, node.Path)
					}).Children(func() {
						if !node.IsDir {
							theme.FileIcon(node.Path, false, 13)
						}
						ui.Text(node.Name).Style(
							style.FontSize(ts.FontPx(12.5)),
							style.TextColor(func() style.Color {
								if !node.IsDir && st.GitSelectedPath.Get() == node.Path {
									return style.Palette.Text
								}
								if node.IsDir {
									return style.Palette.TextMuted
								}
								return style.Palette.Text
							}),
							style.MaxLines(1),
							style.Grow(1),
							style.MinWidth(0),
						)
						if node.File != nil {
							viewDiffCounts(ts, *node.File)
						}
					})
				},
			)
			tree.Expanded(st.GitTreeExpanded.Peek())
			tree.Indent(12)
			tree.Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(4))
		})

		viewCommitsDrawer(ts, st, hub)
	})
}

func viewCommitsDrawer(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(1, 0, 0, 0),
		style.NoShrink(true),
	).Children(func() {
		ui.Row().Key("ws-commits-header").Style(
			style.Width(style.Fill),
			style.Height(32),
			style.Padding(0, 10),
			style.Gap(6),
			style.Align(style.Center),
			style.Background(theme.StatusBarBg),
			style.Cursor(style.CursorPointer),
		).OnClick(func() {
			st.CommitsOpen.Set(!st.CommitsOpen.Peek())
		}).Children(func() {
			ui.Dynamic(func() {
				if st.CommitsOpen.Get() {
					theme.StaticIcon("chevron-down", 12, style.Palette.TextMuted)
				} else {
					theme.StaticIcon("chevron-right", 12, style.Palette.TextMuted)
				}
			})
			ui.Text(locales.WorkspaceCommits()).Style(
				style.FontSize(ts.FontPx(12.5)),
				style.FontWeight(style.Medium),
				style.TextColor(style.Palette.TextMuted),
				style.Grow(1),
			)
			ui.Text(func() string { return strconv.Itoa(st.GitCommitsTotal.Get()) }).Style(
				style.Font(ts.MonoFont),
				style.FontSize(11.5),
				style.TextColor(style.Palette.TextMuted),
			)
		})

		ui.Show(st.CommitsOpen, func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxHeight(210), style.Padding(4), style.Gap(2)).Children(func() {
				ui.Row().Key("commit-all").Style(
					style.Width(style.Fill),
					style.Padding(5, 8),
					style.Radius(6),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
					style.Background(func() style.Color {
						if st.GitCommit.Get() == "" {
							return theme.SelectedBg
						}
						return style.Transparent
					}),
				).OnClick(func() {
					st.SelectGitCommit(hub, "")
				}).Children(func() {
					ui.Text(locales.WorkspaceAllChanges()).Style(
						style.FontSize(ts.FontPx(12.5)),
						style.FontWeight(style.Medium),
						style.TextColor(style.Palette.Text),
					)
				})

				list := ui.List(
					st.GitCommits,
					func(c gateway.GitCommit) string { return c.Hash },
					func(c gateway.GitCommit, _ ui.ListRow) {
						commit := c
						ui.Column().Key("c:"+commit.Hash).Style(
							style.Width(style.Fill),
							style.Padding(5, 8),
							style.Radius(6),
							style.Gap(1),
							style.Cursor(style.CursorPointer),
							style.Hover(style.Background(theme.HoverBg)),
							style.Background(func() style.Color {
								if st.GitCommit.Get() == commit.Hash {
									return theme.SelectedBg
								}
								return style.Transparent
							}),
						).OnClick(func() {
							st.SelectGitCommit(hub, commit.Hash)
						}).Children(func() {
							ui.Text(commit.Subject).Style(
								style.FontSize(ts.FontPx(12.5)),
								style.TextColor(style.Palette.Text),
								style.MaxLines(1),
							)
							meta := commit.ShortHash
							if commit.Author != "" {
								meta += " · " + commit.Author
							}
							if age := compactCommitAge(commit.TimestampMs); age != "" {
								meta += " · " + age
							}
							ui.Text(meta).Style(
								style.Font(ts.MonoFont),
								style.FontSize(11),
								style.TextColor(style.Palette.TextMuted),
								style.MaxLines(1),
							)
						})
					},
				)
				list.Style(style.Width(style.Fill), style.Height(164))
			})
		})
	})
}

func viewGitRightFeed(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	c := ui.Current()
	ui.ScrollView().Key("ws-git-feed").Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
	).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(8, 10, 16, 10), style.Gap(6)).Children(func() {
			ui.Dynamic(func() {
				st.GitFileCacheRev.Get()
				diff := st.GitDiff.Get()
				if st.GitLoading.Get() && diff == nil {
					viewCenteredEmpty("git-compare", locales.WorkspaceDiffLoading(), "")
					return
				}
				if diff == nil {
					viewCenteredEmpty("git-compare", locales.WorkspaceDiffNotGit(), "")
					return
				}
				files := filterGitFiles(diff.Files, st.GitSearchQuery.Get())
				if len(files) == 0 {
					viewCenteredEmpty("git-compare", locales.WorkspaceDiffEmpty(), "")
					return
				}
				if len(files) > largeDiffThreshold {
					ui.Text(locales.WorkspaceDiffCollapsedHint()).Style(
						style.FontSize(12),
						style.TextColor(style.Palette.TextMuted),
						style.Padding(0, 4, 4, 4),
					)
				}
				exp := st.GitExpanded.Get()
				selected := st.GitSelectedPath.Get()
				split := st.GitDiffSplit.Get()
				font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
				edTheme := codeEditorTheme(c.Theme())
				dark := c.Theme().Dark

				for _, file := range files {
					f := file
					isOpen := exp.Has(f.Path)
					isSelected := selected == f.Path
					dir, base := splitDirBase(f.Path)

					ui.Column().Key("diffcard:"+f.Path).Style(
						style.Width(style.Fill),
						style.Radius(8),
						style.BorderWidth(1),
						style.BorderColor(func() style.Color {
							if isSelected {
								return style.Palette.Accent
							}
							return theme.BorderSubtle
						}),
						style.Background(theme.SurfaceCard),
						style.Overflow(style.Clip),
					).Children(func() {
						ui.Row().Style(
							style.Width(style.Fill),
							style.Padding(6, 10),
							style.Gap(7),
							style.Align(style.Center),
							style.Cursor(style.CursorPointer),
							style.Hover(style.Background(theme.HoverBg)),
						).OnClick(func() {
							st.ToggleGitFile(hub, f.Path)
						}).Children(func() {
							if isOpen {
								theme.StaticIcon("chevron-down", 12, style.Palette.TextMuted)
							} else {
								theme.StaticIcon("chevron-right", 12, style.Palette.TextMuted)
							}
							theme.FileIcon(f.Path, false, 14)
							ui.Text(base).Style(
								style.Font(ts.MonoFont),
								style.FontSize(ts.FontPx(12.5)),
								style.FontWeight(style.Semibold),
								style.TextColor(style.Palette.Text),
								style.NoShrink(true),
							)
							if dir != "" {
								ui.Text(dir).Style(
									style.Font(ts.MonoFont),
									style.FontSize(11.5),
									style.TextColor(style.Palette.TextMuted),
									style.MaxLines(1),
									style.Grow(1),
									style.MinWidth(0),
								)
							} else {
								ui.Box().Style(style.Grow(1))
							}
							viewDiffCounts(ts, f)
							if isOpen {
								viewSmallActionPill("open:"+f.Path, locales.WorkspaceFileOpenInTree(), false, func() {
									st.OpenFile(hub, f.Path, 0)
								})
								if actions.CiteFile != nil {
									viewSmallActionPill("cite:"+f.Path, locales.WorkspaceFileCite(), true, func() {
										actions.CiteFile(f.Path)
									})
								}
							}
						})

						if isOpen {
							ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
							entry := st.cachedGitDiffEntry(f.Path)
							switch {
							case entry == nil || entry.loading:
								ui.Text(locales.WorkspaceDiffLoading()).Style(
									style.FontSize(12),
									style.TextColor(style.Palette.TextMuted),
									style.Padding(10, 12),
								)
							case entry.errText != "":
								ui.Text(entry.errText).Style(
									style.FontSize(12),
									style.TextColor(theme.DangerSolid),
									style.Padding(10, 12),
								)
							case entry.resp != nil && entry.resp.Binary:
								ui.Text(locales.WorkspaceDiffBinary()).Style(
									style.FontSize(12),
									style.TextColor(style.Palette.TextMuted),
									style.Padding(10, 12),
								)
							case entry.resp != nil && entry.resp.TooLarge:
								ui.Text(locales.WorkspaceDiffTooLarge()).Style(
									style.FontSize(12),
									style.TextColor(style.Palette.TextMuted),
									style.Padding(10, 12),
								)
							default:
								if d := st.diffStateFor(entry, f.Path, split, font, edTheme, dark); d != nil {
									editor.DiffView(d).Key("dv:"+f.Path).Style(style.Width(style.Fill))
								}
							}
						}
					})
				}
			})
		})
	})
}

func viewDiffCounts(ts *theme.ThemeState, f gateway.GitDiffFile) {
	if f.Untracked {
		ui.Text("U").Style(
			style.Font(ts.MonoFont),
			style.FontSize(11.5),
			style.FontWeight(style.Semibold),
			style.TextColor(style.Palette.Success),
			style.NoShrink(true),
		)
		return
	}
	ui.Row().Style(style.Gap(5), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		if f.Added != nil {
			ui.Text("+"+strconv.Itoa(*f.Added)).Style(
				style.Font(ts.MonoFont),
				style.FontSize(11.5),
				style.TextColor(style.Palette.Success),
			)
		}
		if f.Deleted != nil {
			ui.Text("-"+strconv.Itoa(*f.Deleted)).Style(
				style.Font(ts.MonoFont),
				style.FontSize(11.5),
				style.TextColor(theme.DangerSolid),
			)
		}
	})
}

func viewSmallActionPill(key, label string, accent bool, onClick func()) {
	ui.ButtonBase().Key(key).Label(label).Style(
		style.Padding(2, 7),
		style.Radius(6),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			if accent {
				return style.Palette.Accent
			}
			return style.Palette.Border
		}),
		style.Background(func() style.Color {
			if accent {
				return theme.SelectedBg
			}
			return style.Palette.Background
		}),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(onClick).Children(func() {
		ui.Text(label).Style(
			style.FontSize(11.5),
			style.TextColor(style.Palette.Text),
		)
	})
}

func compactCommitAge(tsMs int64) string {
	if tsMs <= 0 {
		return ""
	}
	d := time.Since(time.UnixMilli(tsMs))
	switch {
	case d < time.Minute:
		return locales.AgeNow()
	case d < time.Hour:
		return locales.AgeMinutes(int(d.Minutes()))
	case d < 24*time.Hour:
		return locales.AgeHours(int(d.Hours()))
	case d < 7*24*time.Hour:
		return locales.AgeDays(int(d.Hours() / 24))
	case d < 365*24*time.Hour:
		return locales.AgeWeeks(int(d.Hours() / (24 * 7)))
	default:
		return locales.AgeYears(int(d.Hours() / (24 * 365)))
	}
}
