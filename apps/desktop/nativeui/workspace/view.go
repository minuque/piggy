package workspace

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func Header(ts *theme.ThemeState, st *State, hub *session.Hub) {
	viewTreeToggle(st)
	ui.Show(func() bool { return st.ActiveTab.Get() == TabGit }, func() {
		viewScopeButton(ts, st, hub)
	}, func() {
		ui.Text(locales.WorkspaceFiles()).Style(
			style.FontSize(ts.UISize),
			style.FontWeight(theme.WeightSemibold),
			style.TextColor(style.Palette.Text),
			style.NoShrink(true),
		)
	})
}

func Body(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	ui.Column().Key("workspace-panel").Label(func() string {
		if st.ActiveTab.Get() == TabGit {
			return locales.WorkspaceGit()
		}
		return locales.WorkspaceFiles()
	}).Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.MinHeight(0),
		actions.enter(),
	).Children(func() {
		ui.Show(func() bool {
			return st.Cwd.Get() == "" && !(st.ActiveTab.Get() == TabFiles && st.File.IsOutside.Get())
		}, func() {
			var pick *kit.EmptyAction
			if actions.PickDirectory != nil {
				pick = &kit.EmptyAction{
					Label:   locales.OnboardingPickFolder(),
					Key:     "ws-empty-pick-dir",
					OnClick: actions.PickDirectory,
				}
			}
			kit.EmptyState(kit.EmptyStateSpec{
				Key:         "ws-no-workspace",
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Figure:      hairline.Riffle,
				Title:       locales.WorkspaceNoWorkspace(),
				Description: locales.EmptyWorkspaceNoFolderDesc(),
				Primary:     pick,
			})
		}, func() {
			ui.Show(func() bool { return st.ActiveTab.Get() == TabGit }, func() {
				paneColumn(actions, func() { viewGitPane(ts, st, hub, actions) })
			}, func() {
				paneColumn(actions, func() { viewFilesPane(ts, st, hub, actions) })
			})
		})
	})
}

func paneColumn(actions Actions, children func()) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		actions.enter(),
	).Children(children)
}

func (st *State) toggleTree() {
	next := !st.TreeOpen.Peek()
	st.treeAutoHidden = false
	st.treePinnedNarrow = next && st.paneWidth > 0 && st.paneWidth < treeAutoFoldW
	st.TreeOpen.Set(next)
}

func (st *State) syncTreeAutoFold(width float32, canFold bool) {
	if width <= 0 {
		return
	}
	st.paneWidth = width
	if width < treeAutoFoldW && canFold {
		if st.TreeOpen.Peek() && !st.treePinnedNarrow {
			st.TreeOpen.Set(false)
			st.treeAutoHidden = true
		}
		return
	}
	if width >= treeAutoExpandW || !canFold {
		st.treePinnedNarrow = false
		if st.treeAutoHidden {
			st.treeAutoHidden = false
			if !st.TreeOpen.Peek() {
				st.TreeOpen.Set(true)
			}
		}
	}
}

func viewTreeToggle(st *State) {
	label := func() string {
		if st.TreeOpen.Get() {
			return locales.SidebarCollapse()
		}
		return locales.SidebarExpand()
	}
	btn := kit.SquareButton(label, theme.ControlMD).Key("ws-tree-toggle").OnClick(st.toggleTree)
	btn.Children(func() {
		theme.MutedGlyphFor(btn, "sidebar", theme.IconXL)
	})
}

func viewPaneSplit(st *State, actions Actions, rail, main func()) {
	split := ui.Row().Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		style.Align(style.Stretch),
	)
	splitSize := split.Size()
	paneWidth := actions.PaneWidth
	if paneWidth == nil {
		paneWidth = func() float32 { return splitSize.Get().Width }
	}
	canFold := func() bool { return st.ActiveTab.Get() == TabGit || st.FileSelectedPath.Get() != "" }
	type treeFoldInput struct {
		width   float32
		canFold bool
	}
	ui.Watch(func() treeFoldInput {
		return treeFoldInput{width: paneWidth(), canFold: canFold()}
	}, func(cur, _ treeFoldInput) {
		st.syncTreeAutoFold(cur.width, cur.canFold)
	})
	settledSlot := func() float32 {
		if st.TreeOpen.Get() {
			return st.TreeWidth.Get()
		}
		return 0
	}
	slotAnim := ui.AnimateTo(settledSlot, kit.SlotAnim)
	slotW := slotAnim.Get
	split.Children(func() {
		ui.Show(func() bool { return slotW() > 0.5 }, func() {
			ui.Box().Key("ws-tree-slot").Style(
				style.Width(func() style.Length { return style.Px(slotW()) }),
				style.NoShrink(true),
				style.Height(style.Fill),
				style.Overflow(style.Clip),
				style.BorderColor(style.Palette.Border),
				style.BorderWidth(0, 1, 0, 0),
			).Children(func() {
				ui.Box().Style(
					style.Width(func() style.Length { return style.Px(st.TreeWidth.Get()) }),
					style.Height(style.Fill),
				).Children(rail)
			})
		})
		ui.Show(st.TreeOpen, func() {
			var dragging bool
			var lastX float32
			ui.Box().Key("ws-tree-resize").Label(locales.SidebarResize()).Style(
				style.Position(style.Absolute),
				style.Left(func() float32 { return slotW() - 3 }),
				style.Top(0),
				style.Bottom(0),
				style.Width(6),
				style.ZIndex(5),
				style.Cursor(style.CursorResizeEW),
			).OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Clicks == 2 {
						st.ResetTreeWidth()
						return
					}
					dragging = true
					lastX = ev.Window.X
				case ui.PointerMove:
					if dragging {
						dx := ev.Window.X - lastX
						lastX = ev.Window.X
						st.ResizeTreeBy(dx)
						if st.TreeOpen.Peek() {
							slotAnim.Jump(st.TreeWidth.Peek())
						} else {
							dragging = false
						}
					}
				case ui.PointerRelease, ui.PointerCancel:
					if dragging {
						dragging = false
						if st.TreeResizing.Peek() {
							st.EndResizeTree()
						}
					}
				}
			})
		})
		ui.Box().Style(
			style.Grow(1),
			style.MinWidth(0),
			style.MinHeight(0),
			style.Height(style.Fill),
			style.Overflow(style.Clip),
		).Children(func() {
			ui.Column().Style(
				kit.SettledWidth(
					func() bool { return !slotAnim.Settled() },
					func() float32 { return paneWidth() - settledSlot() },
				),
				style.Height(style.Fill),
				style.MinHeight(0),
			).Children(main)
		})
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
	ui.Watch(st.ScopeMenuOpen.Get, func(open, _ bool) {
		if !open {
			st.ScopeMenuQuery.Set("")
		}
	})
	btn := ui.ButtonBase().Key("ws-scope-btn").Label(func() string { return scopeLabel(st) }).Style(
		style.Height(theme.ControlMD),
		style.Padding(0, theme.Space2),
		style.Radius(theme.RadiusSM),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(theme.HoverBg)),
		style.MaxWidth(260),
	).OnClick(func() {
		st.ScopeMenuOpen.Set(!st.ScopeMenuOpen.Peek())
	})
	btn.Children(func() {
		kit.CutTip(ui.Text(func() string { return scopeLabel(st) }).Style(
			style.Font(ts.MonoFont),
			theme.Text(theme.TextSM),
			style.TextColor(style.Palette.Text),
			style.MaxLines(1),
			style.MinWidth(0),
		))
		theme.StaticIcon("chevron-down", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
	})
	ui.PopoverBase(btn, st.ScopeMenuOpen, func(panel ui.Element) {
		panel.Key("ws-scope-popover").Style(
			style.Width(280),
			style.MaxHeight(360),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
			style.Overflow(style.Clip),
		)
		viewScopePopover(ts, st, hub)
	}, ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 6})
}

func viewScopePopover(ts *theme.ThemeState, st *State, hub *session.Hub) {
	currentRef := func() string {
		ref := st.GitBase.Get()
		if ref == "" {
			if d := st.GitDiff.Get(); d != nil && d.Base != nil && *d.Base != "" {
				ref = *d.Base
			} else {
				ref = "HEAD"
			}
		}
		return ref
	}
	ui.Column().Style(style.Width(style.Fill)).Children(func() {
		kit.PopoverSearch(st.ScopeMenuQuery, locales.WorkspaceSearchRefs(), locales.WorkspaceCompareAgainst(), "ws-scope-search")
		kit.PopoverList(238, func() {
			ui.Text(locales.WorkspaceCompareAgainst()).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.Padding(theme.SpaceHalf, theme.Space2),
			)
			viewScopeRow(ts, "scope-all", locales.WorkspaceAllChanges(), false, func() string {
				return locales.WorkspaceVsRef(currentRef())
			}, func() bool { return st.GitCommit.Get() == "" }, func() {
				st.SelectGitCommit(hub, "")
			})
			q := strings.ToLower(strings.TrimSpace(st.ScopeMenuQuery.Get()))
			refs := st.GitRefs.Get()
			if len(refs) == 0 {
				refs = []string{"HEAD"}
			}
			curBase := st.GitBase.Get()
			curCommit := st.GitCommit.Get()
			shown := 0
			for _, ref := range refs {
				r := ref
				if q != "" && !strings.Contains(strings.ToLower(r), q) {
					continue
				}
				shown++
				active := curCommit == "" && curBase == r
				viewScopeRow(ts, "ref:"+r, r, true, func() string { return "" }, func() bool { return active }, func() {
					st.SelectGitBase(hub, r)
				})
			}
			if shown == 0 {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyMenu,
					Kind:  kit.EmptyNoResults,
					Title: locales.EmptyGitRefNoMatch(strings.TrimSpace(st.ScopeMenuQuery.Get())),
				})
			}
		})
		ui.Column().Style(
			style.Width(style.Fill),
			style.Padding(theme.Space1),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(style.Palette.Border),
			style.NoShrink(true),
		).Children(func() {
			row := ui.ButtonBase().Key("scope-commits").Label(locales.WorkspaceCommits()).Style(
				kit.PopoverRow(),
				style.Height(theme.ControlLG),
				style.Padding(0, theme.Space2),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(theme.HoverBg)),
			).OnClick(func() {
				st.ScopeMenuOpen.Set(false)
				st.CommitsOpen.Set(true)
			})
			row.Children(func() {
				ui.Text(locales.WorkspaceCommits()).Style(
					theme.Text(theme.TextMD),
					style.TextColor(style.Palette.Text),
					style.MaxLines(1),
					style.Grow(1),
					style.MinWidth(0),
				)
				ui.Text(func() string { return strconv.Itoa(st.GitCommitsTotal.Get()) }).Style(
					style.Font(ts.MonoFont),
					theme.Text(theme.TextXS),
					style.TextColor(style.Palette.TextMuted),
					style.NoShrink(true),
				)
				theme.StaticIcon("chevron-right", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
			})
		})
	})
}

func GitHeaderActions(st *State, hub *session.Hub) {
	ui.Toolbar(func() {
		theme.SmallIconButtonFunc(func() string { return "search" }, locales.WorkspaceSearch, st.gitSearchShown).Key("ws-git-search-toggle").OnClick(st.toggleGitSearch)
		theme.SmallIconButtonFunc(func() string { return "columns-2" }, locales.WorkspaceSplitDiff, st.GitDiffSplit.Get).Key("ws-split-diff").OnClick(func() {
			st.GitDiffSplit.Set(!st.GitDiffSplit.Peek())
		})
		theme.SmallIconButtonFunc(func() string {
			if st.allGitFilesExpanded() {
				return "chevrons-down-up"
			}
			return "chevrons-up-down"
		}, func() string {
			if st.allGitFilesExpanded() {
				return locales.WorkspaceCollapseAll()
			}
			return locales.WorkspaceExpandAll()
		}, nil).Key("ws-toggle-expand-all").OnClick(func() {
			st.ToggleAllGitFiles(hub)
		})
		theme.SmallIconButton("rotate-cw", locales.CommonRefresh()).Key("ws-refresh-git").OnClick(func() {
			st.RefreshGit(hub)
		})
	}).Label(locales.WorkspaceGit()).Style(style.Gap(theme.SpaceHalf), style.Padding(0), style.NoShrink(true))
}

func viewFilesRefresh(st *State, hub *session.Hub) {
	theme.SmallIconButton("rotate-cw", locales.CommonRefresh()).Key("ws-refresh-files").OnClick(func() {
		st.mu.Lock()
		clear(st.dirNodes)
		clear(st.dirLoading)
		st.mu.Unlock()
		st.FileTreeRev.Set(st.FileTreeRev.Peek() + 1)
		st.EnsureDirLoaded(hub, ".")
		st.RefreshGitSummary(hub)
		if cur := st.FileSelectedPath.Peek(); cur != "" {
			st.OpenFile(hub, cur, st.File.TargetLine.Peek())
		}
	})
}

func viewScopeRow(ts *theme.ThemeState, key, label string, mono bool, detailFn func() string, checkedFn func() bool, onClick func()) {
	row := ui.ButtonBase().Key(key).Label(label).Style(
		kit.PopoverRow(),
		style.Height(theme.ControlLG),
		style.Padding(0, theme.Space2),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(onClick)
	row.Children(func() {
		textStyle := []style.Attr{
			style.TextColor(style.Palette.Text),
			style.MaxLines(1),
			style.Grow(1),
			style.MinWidth(0),
		}
		if mono {
			textStyle = append(textStyle, style.Font(ts.MonoFont), theme.Text(theme.TextMD))
		} else {
			textStyle = append(textStyle, theme.Text(theme.TextMD))
		}
		kit.CutTip(ui.Text(label).Style(textStyle...))
		ui.Show(func() bool { return detailFn() != "" }, func() {
			ui.Text(detailFn).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
		})
		ui.Box().Style(style.Width(theme.IconMD), style.Height(theme.IconMD), style.NoShrink(true)).Children(func() {
			ui.Show(checkedFn, func() {
				theme.StaticIcon("check", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
			})
		})
	})
}
