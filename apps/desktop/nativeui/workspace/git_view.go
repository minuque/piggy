package workspace

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewGitPane(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	viewPaneSplit(st, func() { viewGitLeftRail(ts, st, hub) }, func() { viewGitRightFeed(ts, st, hub, actions) })
}

func viewGitLeftRail(ts *theme.ThemeState, st *State, hub *session.Hub) {
	roots := func() []*GitTreeNode {
		diff := st.GitDiff.Get()
		if diff == nil {
			return nil
		}
		return buildGitTree(diff.Files, st.GitSearchQuery.Get())
	}

	rail := ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(theme.SidebarBg),
	)
	railSize := rail.Size()
	railH := func() float32 { return railSize.Get().Height }
	rail.Children(func() {
		viewRailHead(func() {
			ui.SearchField(st.GitSearchQuery).
				Placeholder(locales.WorkspaceDiffSearchPlaceholder()).
				Label(locales.WorkspaceSearch()).
				Key("ws-git-search").
				Style(
					style.Grow(1),
					style.MinWidth(0),
					style.FontSize(func() float32 { return ts.FontPx(12.5) }),
				)
		})
		ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
			tree := ui.TreeBase(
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
					viewTreeRow(ts, hub, &st.gitTreeAnim, node.Path, node.IsDir, false, r, func() {
						if node.IsDir {
							r.Toggle()
							return
						}
						st.FocusAndExpandGitFile(hub, node.Path)
					}, func() {
						ui.Text(node.Name).Style(
							style.FontSize(func() float32 { return ts.FontPx(13) }),
							style.TextColor(style.Palette.Text),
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
			styleTree(tree, st.GitTreeChosen)
			tree.OnActivate(func(n *GitTreeNode) {
				if !n.IsDir {
					st.FocusAndExpandGitFile(hub, n.Path)
				}
			})
		})

		viewCommitsDrawer(ts, st, hub, railH)
	})
}

const commitTipDelay = 600 * time.Millisecond

var (
	commitsPanelTx   = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}
	diffBodyTx       = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Height: true}
	commitsChevronTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}
)

func viewCommitsDrawer(ts *theme.ThemeState, st *State, hub *session.Hub, railH func() float32) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(1, 0, 0, 0),
		style.NoShrink(true),
	).Children(func() {
		ui.Show(st.CommitsOpen, func() {
			viewCommitsResizeHandle(st, railH)
		})
		header := ui.Row().Key("ws-commits-header").Style(
			style.Width(style.Fill),
			style.Height(32),
			style.Padding(0, 10),
			style.Gap(6),
			style.Align(style.Center),
			style.Background(theme.StatusBarBg),
			style.Cursor(style.CursorPointer),
		).OnClick(func() {
			st.CommitsOpen.Set(!st.CommitsOpen.Peek())
		})
		header.Children(func() {
			theme.StaticIconFor(header, "chevron-right", 12, style.Palette.TextMuted, style.Palette.Text).Style(
				ui.Animate(commitsChevronTx),
				style.Dynamic(func() style.Attr {
					if st.CommitsOpen.Get() {
						return style.Rotate(90)
					}
					return style.Rotate(0)
				}),
			)
			ui.Text(locales.WorkspaceCommits()).Style(
				style.FontSize(func() float32 { return ts.FontPx(12.5) }),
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
			ui.Column().Style(
				style.Width(style.Fill),
				style.Height(func() style.Length {
					h := st.CommitsHeight.Get()
					if total := railH(); total > 0 {
						h = min(h, max(minCommitsH, total-minRailTreeH))
					}
					return style.Px(h)
				}),
				style.Padding(4),
				style.Gap(2),
				style.Overflow(style.Clip),
				ui.Animate(commitsPanelTx),
				style.Enter(style.Collapse(true), style.Opacity(0)),
				style.Exit(style.Collapse(true), style.Opacity(0)),
			).Children(func() {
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
						style.FontSize(func() float32 { return ts.FontPx(12.5) }),
						style.FontWeight(style.Medium),
						style.TextColor(style.Palette.Text),
					)
				})

				tipHash := ui.NewSignal("")
				var tipWant string
				var tipTimer *time.Timer
				hoverTip := func(hash string, in bool) {
					if tipTimer != nil {
						tipTimer.Stop()
					}
					if !in || hub == nil {
						if tipWant == hash || hash == "" {
							tipWant = ""
							tipHash.Set("")
						}
						return
					}
					tipWant = hash
					tipTimer = time.AfterFunc(commitTipDelay, func() {
						hub.RunUI(func() {
							if tipWant == hash {
								tipHash.Set(hash)
							}
						})
					})
				}
				ui.OnCleanup(func() { hoverTip("", false) })
				list := ui.List(
					st.GitCommits,
					func(c gateway.GitCommit) string { return c.Hash },
					func(c gateway.GitCommit, _ ui.ListRow) {
						commit := c
						row := ui.Column().Key("c:"+commit.Hash).Style(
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
							hoverTip("", false)
							st.SelectGitCommit(hub, commit.Hash)
						}).OnHover(func(in bool) { hoverTip(commit.Hash, in) })
						row.Children(func() {
							ui.Show(func() bool { return tipHash.Get() == commit.Hash }, func() {
								ui.AttachTo(row, ui.Placement{Side: ui.SideRight, Offset: 8}, func(tip ui.Element) {
									viewCommitTip(ts, commit, tip)
								})
							})
							ui.Text(commit.Subject).Style(
								style.FontSize(func() float32 { return ts.FontPx(12.5) }),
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
				list.Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
			})
		})
	})
}

func viewCommitTip(ts *theme.ThemeState, commit gateway.GitCommit, tip ui.Element) {
	tip.Style(
		style.Width(320),
		style.Padding(8, 10),
		style.Gap(6),
		style.Radius(8),
		style.Background(theme.TooltipBg),
		style.BorderWidth(1),
		style.BorderColor(theme.TooltipBorder),
		style.Shadow(style.BoxShadow{Y: 4, Blur: 12, Color: theme.TooltipShadow}),
	)
	ui.Text(commit.Subject).Style(
		style.FontSize(func() float32 { return ts.FontPx(13) }),
		style.FontWeight(style.Semibold),
		style.TextColor(style.Palette.Text),
	)
	if commit.Body != "" {
		ui.Text(commit.Body).Style(
			style.FontSize(func() float32 { return ts.FontPx(12.5) }),
			style.TextColor(style.Palette.Text),
			style.MaxLines(14),
		)
	}
	meta := commit.ShortHash
	if commit.Author != "" {
		meta += " · " + commit.Author
	}
	if commit.TimestampMs > 0 {
		meta += " · " + time.UnixMilli(commit.TimestampMs).Format("2006-01-02 15:04")
	}
	ui.Text(meta).Style(
		style.Font(ts.MonoFont),
		style.FontSize(11.5),
		style.TextColor(style.Palette.TextMuted),
		style.MaxLines(1),
	)
}

func viewCommitsResizeHandle(st *State, railH func() float32) {
	var dragging bool
	var lastY float32
	ui.Box().Key("ws-commits-resize").Style(
		style.Position(style.Absolute),
		style.Left(0),
		style.Right(0),
		style.Top(-3),
		style.Height(6),
		style.ZIndex(5),
		style.Cursor(style.CursorResizeNS),
	).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Clicks == 2 {
				st.CommitsHeight.Set(DefaultCommitsH)
				st.SavePersisted()
				return
			}
			dragging = true
			lastY = ev.Window.Y
		case ui.PointerMove:
			if !dragging {
				return
			}
			dy := lastY - ev.Window.Y
			lastY = ev.Window.Y
			maxH := max(minCommitsH, railH()-minRailTreeH)
			st.CommitsHeight.Set(min(maxH, max(minCommitsH, st.CommitsHeight.Peek()+dy)))
		case ui.PointerRelease, ui.PointerCancel:
			if dragging {
				dragging = false
				st.SavePersisted()
			}
		}
	})
}

func viewGitRightFeed(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
	).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Height(paneHeadH),
			style.Padding(0, 6, 0, 12),
			style.Align(style.Center),
			style.BorderColor(theme.BorderSubtle),
			style.BorderWidth(0, 0, 1, 0),
			style.NoShrink(true),
		).Children(func() {
			ui.Box().Style(style.Grow(1))
			ui.Toolbar(func() {
				viewGitActions(st, hub)
			}).Label(locales.WorkspaceGit()).Style(style.Gap(2), style.Padding(0), style.NoShrink(true))
		})
		viewGitFeed(ts, st, hub, actions)
	})
}

func viewGitFeed(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	c := ui.Current()
	files := func() []gateway.GitDiffFile {
		diff := st.GitDiff.Get()
		if diff == nil {
			return nil
		}
		return filterGitFiles(diff.Files, st.GitSearchQuery.Get())
	}
	diffState := func(entry *gitFileEntry, path string) *editor.DiffState {
		font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
		return st.diffStateFor(entry, path, st.GitDiffSplit.Get(), st.GitDiffIgnoreWS.Get(), font, codeEditorTheme(c.Theme()), c.Theme().Dark)
	}
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Dynamic(func() {
			diff := st.GitDiff.Get()
			switch {
			case st.GitLoading.Get() && diff == nil:
				viewCenteredEmpty("git-compare", locales.WorkspaceDiffLoading(), "")
			case diff == nil:
				viewCenteredEmpty("git-compare", locales.WorkspaceDiffNotGit(), "")
			case len(files()) == 0:
				viewCenteredEmpty("git-compare", locales.WorkspaceDiffEmpty(), "")
			}
		})
		ui.Watch(func() *gateway.GitDiff {
			if len(files()) > largeDiffThreshold {
				return st.GitDiff.Get()
			}
			return nil
		}, func(diff, _ *gateway.GitDiff) {
			if diff == nil {
				return
			}
			scope := st.gitFileCacheKey(st.Cwd.Peek(), st.GitBase.Peek(), st.GitCommit.Peek(), "")
			if scope == st.largeDiffToasted {
				return
			}
			st.largeDiffToasted = scope
			text := locales.WorkspaceDiffCollapsedHint()
			c.AddToast(ui.Toast{ID: "ws-large-diff", Type: "info", Title: text, Timeout: kit.ToastTimeout(3*time.Second, text, "")})
		})
		feed := ui.List(files, func(f gateway.GitDiffFile) string { return f.Path }, func(f gateway.GitDiffFile, _ ui.ListRow) {
			viewGitDiffCard(ts, st, hub, actions, f, diffState)
		}).Overscan(2)
		st.gitFeedEl = feed
		ui.OnCleanup(func() {
			if st.gitFeedEl == feed {
				st.gitFeedEl = nil
			}
		})
		feed.Key("ws-git-feed").Style(
			style.Width(style.Fill),
			style.Grow(1),
			style.MinHeight(0),
			style.Padding(8, 8, 16, 8),
			style.Gap(6),
		)
	})
}

func viewGitDiffCard(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions, f gateway.GitDiffFile, diffState func(*gitFileEntry, string) *editor.DiffState) {
	isOpen := func() bool { return st.GitExpanded.Get().Has(f.Path) }
	dir, base := splitDirBase(f.Path)
	ui.Column().Key("diffcard:"+f.Path).Style(
		style.Width(style.Fill),
		style.Radius(8),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			if st.GitSelectedPath.Get() == f.Path {
				return style.Palette.Accent
			}
			return theme.BorderSubtle
		}),
		style.Background(theme.SurfaceCard),
		style.Overflow(style.Clip),
	).Children(func() {
		head := ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(6, 10, 6, 6),
			style.Gap(6),
			style.Align(style.Center),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
		).OnClick(func() {
			st.ToggleGitFile(hub, f.Path)
		})
		head.Children(func() {
			theme.StaticIconFor(head, "chevron-right", 12, style.Palette.TextMuted, style.Palette.Text).Style(
				ui.Animate(commitsChevronTx),
				style.Dynamic(func() style.Attr {
					if isOpen() {
						return style.Rotate(90)
					}
					return style.Rotate(0)
				}),
			)
			theme.FileIcon(f.Path, false, 14)
			ui.Text(base).Style(
				style.Font(ts.MonoFont),
				style.FontSize(func() float32 { return ts.FontPx(12.5) }),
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
			ui.Show(isOpen, func() {
				ui.Toolbar(func() {
					theme.SmallIconButton("file-code", locales.WorkspaceFileOpenInTree()).Key("open:" + f.Path).OnClick(func() {
						st.OpenFile(hub, f.Path, 0)
					})
					if actions.CiteFile != nil {
						theme.SmallIconButton("at-sign", locales.WorkspaceFileCite()).Key("cite:" + f.Path).OnClick(func() {
							actions.CiteFile(f.Path)
						})
					}
				}).Label(base).Style(style.Gap(2), style.Padding(0), style.NoShrink(true))
			})
		})

		ui.Show(isOpen, func() {
			ui.Column().Style(
				style.Width(style.Fill),
				style.Overflow(style.Clip),
				ui.Animate(diffBodyTx),
				style.Enter(style.Collapse(true), style.Opacity(0)),
				style.Exit(style.Collapse(true), style.Opacity(0)),
			).Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
				view := ui.NewMemo(func() gitEntryView {
					st.GitFileCacheRev.Get()
					e := st.cachedGitDiffEntry(f.Path)
					if e == nil {
						return gitEntryView{}
					}
					return gitEntryView{entry: e, loading: e.loading, errText: e.errText, resp: e.resp}
				})
				ui.Dynamic(func() {
					viewGitDiffBody(view.Get().entry, f.Path, diffState)
				})
			})
		})
	})
}

type gitEntryView struct {
	entry   *gitFileEntry
	loading bool
	errText string
	resp    *gateway.GitFileDiffResponse
}

func viewGitDiffBody(entry *gitFileEntry, path string, diffState func(*gitFileEntry, string) *editor.DiffState) {
	note := func(text string, col style.Color) {
		ui.Text(text).Style(style.FontSize(12), style.TextColor(col), style.Padding(10, 12))
	}
	switch {
	case entry == nil || entry.loading:
		note(locales.WorkspaceDiffLoading(), style.Palette.TextMuted)
	case entry.errText != "":
		note(entry.errText, theme.DangerSolid)
	case entry.resp != nil && entry.resp.Binary:
		note(locales.WorkspaceDiffBinary(), style.Palette.TextMuted)
	case entry.resp != nil && entry.resp.TooLarge:
		note(locales.WorkspaceDiffTooLarge(), style.Palette.TextMuted)
	default:
		if d := diffState(entry, path); d != nil {
			editor.DiffView(d).Key("dv:" + path).Style(style.Width(style.Fill))
		}
	}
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
