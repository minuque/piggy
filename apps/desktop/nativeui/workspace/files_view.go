package workspace

import (
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewFilesPane(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	ui.Watch(st.FileFilter.Get, func(val, _ string) {
		st.ScheduleFileQuery(hub, val)
	})
	ui.Effect(func() {
		keys := st.FileTreeExpanded.Get().Keys()
		for _, k := range keys {
			st.EnsureDirLoaded(hub, k)
		}
	})

	ui.Show(func() bool {
		return len(st.OpenFiles.Get()) == 0 && st.FileSelectedPath.Get() == ""
	}, func() {
		viewFilesLeftRail(ts, st, hub, actions)
	}, func() {
		viewPaneSplit(st, actions, func() { viewFilesLeftRail(ts, st, hub, actions) }, func() { viewFileReader(ts, st, hub, actions) })
	})
}

func viewFilesLeftRail(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	roots := func() []*FileTreeNode {
		st.FileTreeRev.Get()
		return st.nodesIn(".")
	}
	deco := ui.NewMemoFunc(func() gitDecoration {
		if st.GitCommit.Get() != "" {
			return gitDecoration{}
		}
		return decorationOf(st.GitDiff.Get())
	}, nil)
	type shownFiles struct {
		query    string
		root     dirState
		expanded *ui.Set[string]
	}

	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
	).Children(func() {
		ui.Show(st.fileSearchShown, func() {
			viewRailSearch(st.FileFilter, locales.WorkspaceFileFilterPlaceholder(), "ws-file-filter", st.closeFileSearch)
		})

		ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.DynamicOn(func() shownFiles {
				if q := strings.TrimSpace(st.FileFilter.Get()); q != "" {
					return shownFiles{query: q}
				}
				st.FileTreeRev.Get()
				return shownFiles{root: st.dirStateOf("."), expanded: st.FileTreeExpanded.Get()}
			}, func(shown shownFiles) {
				q := shown.query
				switch {
				case strings.HasPrefix(q, "?"):
					ui.Dynamic(func() {
						viewContentSearchResults(ts, st, hub, actions, strings.TrimSpace(strings.TrimPrefix(q, "?")))
					})
				case q != "":
					ui.Dynamic(func() { viewFilteredFileResults(ts, st, hub, actions) })
				default:
					switch shown.root {
					case dirPending:
						kit.Skeleton(kit.SkeletonList)
						return
					case dirEmpty:
						kit.EmptyState(kit.EmptyStateSpec{
							Size:  kit.EmptyRow,
							Kind:  kit.EmptyFirstUse,
							Title: locales.EmptyDirEmpty(),
						})
						return
					case dirFailed:
						kit.EmptyState(kit.EmptyStateSpec{
							Size:  kit.EmptyRow,
							Kind:  kit.EmptyFailed,
							Title: locales.EmptyDirFailed(),
							Primary: &kit.EmptyAction{
								Label: locales.CommonRetry(),
								Key:   "ws-dir-retry",
								Retry: true,
								OnClick: func() {
									st.loadDir(hub, ".", true)
								},
							},
						})
						return
					}
					tree := ui.TreeBase(
						roots,
						func(n *FileTreeNode) string { return n.Path },
						func(n *FileTreeNode) []*FileTreeNode {
							if !n.IsDir {
								return nil
							}
							return st.fileTreeChildren(n.Path)
						},
						func(n *FileTreeNode, r ui.TreeRow) {
							if dirPath, ok := failedDirOf(n); ok {
								viewFailedDirRow(ts, st, hub, dirPath, r)
								return
							}
							node := n
							viewTreeRow(ts, actions, node.Path, node.IsDir, node.Ignored, r, func() {
								if node.IsDir {
									st.FileTreeChosen.Set(node.Path)
									st.EnsureDirLoaded(hub, node.Path)
									r.Toggle()
									return
								}
								st.OpenFile(hub, node.Path, 0)
							}, func() {
								viewFileTreeLabel(ts, node, deco.Get)
							})
						},
					)
					tree.Expanded(shown.expanded)
					styleTree(tree, st.FileTreeChosen)
					tree.OnActivate(func(n *FileTreeNode) {
						if dirPath, ok := failedDirOf(n); ok {
							st.loadDir(hub, dirPath, true)
							return
						}
						if !n.IsDir {
							st.OpenFile(hub, n.Path, 0)
						}
					})
				}
			})
		})
	})
}

func viewFileTreeLabel(ts *theme.ThemeState, node *FileTreeNode, deco func() gitDecoration) {
	status := func() gitStatus {
		if node.IsDir {
			return deco().dirs[node.Path]
		}
		return deco().files[node.Path]
	}
	nameColor := func() style.Color {
		if !node.IsDir {
			if s := status(); s != gitClean {
				return s.color()
			}
		}
		if node.Ignored {
			return theme.TextDim
		}
		return style.Palette.Text
	}
	kit.MiddleText(node.Name, kit.FileTail(node.Name), func() style.Attr { return style.FontSize(ts.FontPx(theme.TextMD)) }, style.TextColor(nameColor))
	ui.Show(func() bool { return status() != gitClean }, func() {
		if node.IsDir {
			ui.Box().Key("ws-git-dot:"+node.Path).Style(
				style.Width(gitDotSize),
				style.Height(gitDotSize),
				style.Radius(theme.RadiusFull),
				style.NoShrink(true),
				style.Background(func() style.Color { return status().color() }),
			)
			return
		}
		ui.Text(func() string { return status().letter() }).Key("ws-git-status:"+node.Path).Style(
			style.Font(ts.MonoFont),
			theme.Text(theme.TextXS),
			style.FontWeight(theme.WeightSemibold),
			style.TextColor(func() style.Color { return status().color() }),
			style.NoShrink(true),
		)
	})
}

func viewRailSearch(query *ui.Signal[string], placeholder, key string, onClose func()) {
	viewRailHead(func() {
		field := kit.SmallSearchField(query, placeholder, key).
			Label(locales.WorkspaceSearch()).
			AutoFocus()
		field.Style(style.Grow(1), style.MinWidth(0))
		field.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEscape || k.Mods != 0 || query.Peek() != "" {
				return false
			}
			onClose()
			return true
		})
	})
}

func viewRailHead(field func()) {
	ui.Row().Style(
		style.Width(style.Fill),
		style.Height(paneHeadH),
		style.Padding(0, theme.Space2),
		style.Gap(theme.Space1),
		style.Align(style.Center),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(0, 0, 1, 0),
		style.NoShrink(true),
	).Children(func() {
		field()
	})
}

func drawTreeGuides(ts *theme.ThemeState, r ui.TreeRow) func(*ui.Painter, ui.Rect) {
	return func(p *ui.Painter, rc ui.Rect) {
		size := ts.UISize.Peek()
		indent, lead := theme.ScalePx(size, treeIndentPx), theme.ScalePx(size, theme.IconSM)/2
		for i := range r.Depth() {
			x := rc.X + lead + float32(i)*indent
			p.Line(x, rc.Y, x, rc.Y+rc.H, 1, theme.BorderSubtle)
		}
	}
}

func viewFailedDirRow(ts *theme.ThemeState, st *State, hub *session.Hub, dirPath string, r ui.TreeRow) {
	ui.Row().Key("ws-dir-failed:"+dirPath).Style(
		style.Width(style.Fill),
		style.Height(func() style.Length { return style.Px(ts.FontPx(theme.ControlSM)) }),
		style.Overflow(style.Clip),
		ui.Animate(kit.RowFadeTx),
		style.Enter(style.Opacity(0)),
	).Draw(drawTreeGuides(ts, r)).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Gap(func() float32 { return ts.FontPx(theme.Space1) }),
			style.Align(style.Center),
			style.PaddingLeft(func() float32 { return float32(r.Depth()) * ts.FontPx(treeIndentPx) }),
		).Children(func() {
			ui.Text(locales.EmptyDirFailed()).Role(ui.RoleStatus).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.Danger),
				style.Grow(1),
				style.MinWidth(0),
				style.MaxLines(1),
			)
			kit.GhostRetryButton(locales.CommonRetry(), nil, func() {
				st.loadDir(hub, dirPath, true)
			}).Key("ws-dir-retry:" + dirPath).Style(style.NoShrink(true))
		})
	})
}

func viewTreeRow(ts *theme.ThemeState, actions Actions, p string, isDir, dim bool, r ui.TreeRow, onClick func(), content func()) {
	rowAttrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(func() style.Length { return style.Px(ts.FontPx(theme.ControlSM)) }),
		style.Cursor(style.CursorPointer),
		style.Overflow(style.Clip),
		ui.Animate(kit.RowFadeTx),
		style.Enter(style.Opacity(0)),
	}
	actions.dragFile(ui.Row().Style(rowAttrs...), p, isDir).Draw(drawTreeGuides(ts, r)).OnClick(onClick).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Gap(func() float32 { return ts.FontPx(theme.Space1) }),
			style.Align(style.Center),
			style.PaddingLeft(func() float32 { return float32(r.Depth()) * ts.FontPx(treeIndentPx) }),
		).Children(func() {
			ui.DynamicOn(ts.UISize.Get, func(size float32) {
				icon := theme.InlineIconSize(theme.ScalePx(size, theme.TextMD))
				chevron := theme.ScalePx(size, theme.IconSM)
				var glyph ui.Element
				if isDir {
					kit.DimChevron(r.Expanded, chevron)
					glyph = theme.FolderIcon(r.Expanded, icon)
				} else {
					ui.Box().Style(style.Width(chevron), style.NoShrink(true))
					glyph = theme.FileIcon(p, false, icon)
				}
				if dim {
					glyph.Style(style.Opacity(ignoredIconOpacity))
				}
			})
			content()
		})
	})
}

const (
	treeIndentPx       = theme.Space4
	gitDotSize         = 6
	ignoredIconOpacity = 0.65
)

func styleTree[T any](tree *ui.TreeElement[T, string], chosen *ui.Signal[string]) {
	tree.RowStyle(style.Of(style.Padding(0, theme.Space2), style.Radius(theme.RadiusSM), style.Hover(style.Background(theme.HoverBg))))
	tree.Select(chosen)
	tree.SelectionColor(theme.SelectedBg)
	tree.Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.Space1), style.Gap(0), style.Overflow(style.Scroll))
}

func viewFilteredFileResults(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	if st.SearchLoading.Get() && len(st.FileFilterEntries.Get()) == 0 {
		kit.Skeleton(kit.SkeletonList)
		return
	}
	entries := st.FileFilterEntries.Get()
	if len(entries) == 0 {
		q := strings.TrimSpace(st.FileFilter.Get())
		kit.EmptyState(kit.EmptyStateSpec{
			Key:   "ws-file-filter-empty",
			Size:  kit.EmptyRow,
			Kind:  kit.EmptyNoResults,
			Title: locales.EmptyFileFilterNoMatch(q),
		})
		return
	}
	list := ui.List(
		st.FileFilterEntries,
		func(e gateway.FileSearchEntry) string { return e.Path },
		func(e gateway.FileSearchEntry, _ ui.ListRow) {
			entry := e
			isDir := entry.Kind == "directory"
			dir, base := splitDirBase(strings.TrimSuffix(entry.Path, "/"))
			actions.dragFile(ui.Row().Key("ff:"+entry.Path), entry.Path, isDir).Style(
				style.Width(style.Fill),
				style.Padding(theme.Space1, theme.Space2),
				style.Radius(theme.RadiusSM),
				style.Gap(theme.Space2),
				style.Align(style.Center),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(theme.HoverBg)),
				style.Background(func() style.Color {
					if !isDir && st.FileSelectedPath.Get() == entry.Path {
						return theme.SelectedBg
					}
					return style.Transparent
				}),
			).OnClick(func() {
				if isDir {
					return
				}
				st.OpenFile(hub, entry.Path, 0)
			}).Children(func() {
				theme.FileIcon(entry.Path, isDir, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.SpaceHalf)).Children(func() {
					kit.CutTip(ui.Text(base).Style(
						style.Font(ts.MonoFont),
						theme.Text(theme.TextSM),
						style.TextColor(style.Palette.Text),
						style.MaxLines(1),
					))
					if dir != "" {
						kit.MiddleText(dir, kit.PathTail(dir), func() style.Attr { return style.Of(style.Font(ts.MonoFont()), theme.TextNow(theme.TextXS)) }, style.TextColor(style.Palette.TextMuted))
					}
				})
			})
		},
	)
	list.Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.Space1), style.Gap(theme.SpaceHalf))
}

func viewContentSearchResults(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions, term string) {
	if term == "" {
		kit.EmptyState(kit.EmptyStateSpec{
			Size:  kit.EmptyRow,
			Kind:  kit.EmptyFirstUse,
			Title: locales.WorkspaceSearchPrompt(),
		})
		return
	}
	if st.SearchLoading.Get() && len(st.SearchMatches.Get()) == 0 {
		kit.Skeleton(kit.SkeletonList)
		return
	}
	matches := st.SearchMatches.Get()
	if len(matches) == 0 {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:   "ws-content-search-empty",
			Size:  kit.EmptyRow,
			Kind:  kit.EmptyNoResults,
			Title: locales.EmptyContentSearchNoMatch(term),
		})
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Show(st.SearchTruncated, func() {
			ui.Text(locales.WorkspaceSearchTruncated()).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.Warning),
				style.Padding(theme.Space1, theme.Space2),
			)
		})
		list := ui.List(
			st.SearchMatches,
			func(m gateway.ContentSearchMatch) string { return m.Path + ":" + strconv.Itoa(m.Line) },
			func(m gateway.ContentSearchMatch, _ ui.ListRow) {
				match := m
				_, base := splitDirBase(match.Path)
				actions.dragFile(ui.Column().Key("sm:"+match.Path+":"+strconv.Itoa(match.Line)), match.Path, false).Style(
					style.Width(style.Fill),
					style.Padding(theme.Space1, theme.Space2),
					style.Radius(theme.RadiusSM),
					style.Gap(theme.SpaceHalf),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
				).OnClick(func() {
					st.OpenFile(hub, match.Path, match.Line)
				}).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space1), style.Align(style.Center)).Children(func() {
						theme.FileIcon(match.Path, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
						kit.CutTip(ui.Text(base).Style(
							style.Font(ts.MonoFont),
							theme.Text(theme.TextSM),
							style.FontWeight(theme.WeightMedium),
							style.TextColor(style.Palette.Text),
							style.MaxLines(1),
							style.Grow(1),
							style.MinWidth(0),
						))
						ui.Text("L"+strconv.Itoa(match.Line)).Style(
							style.Font(ts.MonoFont),
							theme.Text(theme.TextXS),
							style.TextColor(theme.AccentInk),
							style.NoShrink(true),
						)
					})
					kit.CutTip(ui.Text(strings.TrimSpace(match.Text)).Style(
						style.Font(ts.MonoFont),
						theme.Text(theme.TextSM),
						style.TextColor(style.Palette.TextMuted),
						style.MaxLines(1),
					))
				})
			},
		)
		list.Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(theme.Space1), style.Gap(theme.SpaceHalf))
	})
}

func FileHeaderActions(st *State, hub *session.Hub, actions Actions) {
	ui.Toolbar(func() {
		ui.Dynamic(func() {
			relPath := st.FileSelectedPath.Get()
			if relPath == "" {
				return
			}
			isOutside := st.File.IsOutside.Get()
			if isOutside {
				kit.Tag(locales.WorkspaceFileOutsideReadonly(), style.Palette.Warning, theme.WarningSubtle).Key("ws-outside-tag")
			}
			if isPreviewablePath(relPath) {
				icon, label := "code", locales.WorkspaceFileSource()
				if st.File.SourceMode.Get() {
					icon, label = "eye", locales.WorkspaceFilePreview()
				}
				theme.SmallIconButton(icon, label).Key("ws-md-toggle").OnClick(func() {
					st.File.SourceMode.Set(!st.File.SourceMode.Peek())
				})
			}
			if actions.CopyText != nil {
				theme.SmallCopyIconButton(func() {
					actions.CopyText(relPath)
				}).Key("ws-copy-path")
			}
			if !isOutside && actions.CiteFile != nil {
				theme.SmallIconButton("at-sign", locales.WorkspaceFileCite()).Key("ws-cite-file").OnClick(func() {
					actions.CiteFile(relPath, false)
				})
			}
		})
		theme.SmallIconButtonFunc(func() string { return "search" }, locales.WorkspaceSearch, st.fileSearchShown).Key("ws-file-search-toggle").OnClick(st.toggleFileSearch)
		viewFilesRefresh(st, hub)
	}).Label(locales.WorkspaceFiles()).Style(style.Gap(theme.SpaceHalf), style.Padding(0), style.NoShrink(true))
}

func viewFileReaderHead(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	ui.Row().Style(
		style.Width(style.Fill),
		style.Height(paneHeadH),
		style.NoShrink(true),
		style.Padding(0, theme.Space2, 0, theme.Space3),
		style.Gap(theme.SpaceHalf),
		style.Align(style.Center),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		kit.PanelTabs(kit.PanelTabsSpec[string]{
			Key:      "ws-file-tab",
			Label:    locales.WorkspaceFiles(),
			Items:    st.OpenFiles.Get,
			ID:       func(p string) string { return p },
			Title:    func(p string) string { return p },
			Active:   st.FileSelectedPath.Get,
			OnSelect: func(p string) { st.SelectFileTab(hub, p) },
			OnClose:  func(p string) { st.CloseFileTab(hub, p) },
			OnMove:   st.MoveFileTab,
			Drags:    actions.Drags,
			Cite:     func(p string) *kit.CiteDrag { return actions.fileDrag(p, false) },
			Menu: func(p string, m *ui.Menu) {
				if actions.CopyText != nil {
					kit.MenuItem(m, locales.CommonCopyPath(), "copy", func() { actions.CopyText(p) })
				}
				if actions.CiteFile != nil {
					kit.MenuItem(m, locales.WorkspaceFileCite(), "at-sign", func() { actions.CiteFile(p, false) })
				}
			},
			Content: func(p string, active bool) {
				theme.FileIcon(p, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				kit.PanelTabFileTitle(fileTabTitle(p, st.OpenFiles.Peek()), active, 160, func() style.Attr { return style.Font(ts.MonoFont()) })
			},
		})
	})
}

func viewFileReader(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
	).Children(func() {
		viewFileReaderHead(ts, st, hub, actions)
		ui.Dynamic(func() {
			relPath := st.FileSelectedPath.Get()
			if relPath == "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "ws-files-empty",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Figure:      hairline.Riffle,
					Title:       locales.WorkspaceFilesEmptyTitle(),
					Description: locales.WorkspaceFilesEmptyDesc(),
				})
				return
			}
			ViewFileViewer(ts, st.File, FileViewerOptions{
				KeyPrefix:    "ws",
				CiteCode:     actions.CiteCode,
				Side:         actions.Side,
				CopyText:     actions.CopyText,
				OpenPath:     actions.OpenPath,
				RevealPath:   actions.RevealPath,
				Comments:     &st.commentStore,
				CommentScope: fileCommentScope(st.Cwd.Peek(), relPath),
				OnClose:      func() { st.CloseFileTab(hub, relPath) },
				OnRetry:      func() { st.OpenFile(hub, relPath, st.File.TargetLine.Peek()) },
				ResolveDiskPath: func(p string) string {
					if st.Cwd.Peek() == "" {
						return ""
					}
					return filepath.Join(st.Cwd.Peek(), filepath.FromSlash(p))
				},
			})
		})
	})
}

func fileTabTitle(p string, open []string) string {
	base := path.Base(p)
	for _, o := range open {
		if o != p && path.Base(o) == base {
			return path.Join(path.Base(path.Dir(p)), base)
		}
	}
	return base
}
