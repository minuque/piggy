package workspace

import (
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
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

	viewPaneSplit(st, func() { viewFilesLeftRail(ts, st, hub) }, func() { viewFileReader(ts, st, hub, actions) })
}

func viewFilesLeftRail(ts *theme.ThemeState, st *State, hub *session.Hub) {
	roots := func() []*FileTreeNode {
		st.FileTreeRev.Get()
		return st.buildFileTreeRoots()
	}

	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(theme.SidebarBg),
	).Children(func() {
		viewRailHead(func() {
			ui.SearchField(st.FileFilter).
				Placeholder(locales.WorkspaceFileFilterPlaceholder()).
				Label(locales.WorkspaceSearch()).
				Key("ws-file-filter").
				Style(
					style.Grow(1),
					style.MinWidth(0),
					style.FontSize(func() float32 { return ts.FontPx(12.5) }),
				)
		})

		ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				q := strings.TrimSpace(st.FileFilter.Get())
				switch {
				case strings.HasPrefix(q, "?"):
					viewContentSearchResults(ts, st, hub, strings.TrimSpace(strings.TrimPrefix(q, "?")))
				case q != "":
					viewFilteredFileResults(ts, st, hub)
				default:
					if len(roots()) == 0 {
						kit.EmptyState(kit.EmptyStateSpec{
							Size:  kit.EmptyRow,
							Kind:  kit.EmptyFirstUse,
							Title: locales.EmptyDirEmpty(),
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
							return n.Children
						},
						func(n *FileTreeNode, r ui.TreeRow) {
							node := n
							viewTreeRow(ts, hub, &st.fileTreeAnim, node.Path, node.IsDir, node.Ignored, r, func() {
								if node.IsDir {
									st.FileTreeChosen.Set(node.Path)
									st.EnsureDirLoaded(hub, node.Path)
									r.Toggle()
									return
								}
								st.OpenFile(hub, node.Path, 0)
							}, func() {
								kit.MiddleText(node.Name, kit.FileTail(node.Name), func() style.Attr { return style.FontSize(ts.FontPx(13)) }, style.TextColor(style.Palette.Text))
							})
						},
					)
					tree.Expanded(st.FileTreeExpanded.Peek())
					styleTree(tree, st.FileTreeChosen)
					tree.OnActivate(func(n *FileTreeNode) {
						if !n.IsDir {
							st.OpenFile(hub, n.Path, 0)
						}
					})
				}
			})
		})
	})
}

func viewRailHead(field func()) {
	ui.Row().Style(
		style.Width(style.Fill),
		style.Height(paneHeadH),
		style.Padding(0, 6),
		style.Gap(4),
		style.Align(style.Center),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(0, 0, 1, 0),
		style.NoShrink(true),
	).Children(func() {
		field()
	})
}

type treeAnim struct {
	dir string
	at  time.Time
}

func (a *treeAnim) mark(dir string) {
	a.dir, a.at = dir, time.Now()
}

func (a *treeAnim) revealed(p string) bool {
	return a.dir != "" && path.Dir(p) == a.dir && time.Since(a.at) < 400*time.Millisecond
}

var treeRowTx = &ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}}

var treeChevronTx = &ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}

func viewTreeRow(ts *theme.ThemeState, hub *session.Hub, anim *treeAnim, p string, isDir, dim bool, r ui.TreeRow, onClick func(), content func()) {
	inner := func(attrs ...style.Attr) {
		if dim {
			attrs = append(attrs, style.Opacity(0.5))
		}
		ui.Row().Style(append([]style.Attr{
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Gap(func() float32 { return ts.FontPx(treeGapPx) }),
			style.Align(style.Center),
		}, attrs...)...).Children(func() {
			ui.DynamicOn(ts.UISize.Get, func(size float32) {
				arrow := theme.IconTier(theme.ScalePx(size, 12))
				ui.Box().Style(style.Width(float32(r.Depth())*theme.ScalePx(size, treeIndentPx)), style.NoShrink(true))
				if isDir {
					theme.StaticIcon("chevron-right", arrow, style.Palette.TextMuted).Style(
						ui.Animate(treeChevronTx),
						style.Dynamic(func() style.Attr {
							if r.Expanded() {
								return style.Rotate(90)
							}
							return style.Rotate(0)
						}),
					)
					theme.FolderIcon(r.Expanded, theme.ScalePx(size, 16))
					return
				}
				ui.Box().Style(style.Width(arrow), style.NoShrink(true))
				theme.FileIcon(p, false, theme.ScalePx(size, 16))
			})
			content()
		})
	}
	ui.Row().Style(
		style.Width(style.Fill),
		style.Height(func() style.Length { return style.Px(ts.FontPx(26)) }),
		style.Cursor(style.CursorPointer),
	).Draw(func(p *ui.Painter, rc ui.Rect) {
		size := ts.UISize.Peek()
		indent, lead := theme.ScalePx(size, treeIndentPx), ts.FontPx(treeGapPx)+theme.ScalePx(size, 6)
		for i := range r.Depth() {
			x := rc.X + lead + float32(i)*indent
			p.Line(x, rc.Y, x, rc.Y+rc.H, 1, theme.TreeGuide)
		}
	}).OnClick(func() {
		if isDir && !r.Expanded() {
			anim.mark(p)
		}
		onClick()
	}).Children(func() {
		if !anim.revealed(p) || hub == nil {
			inner()
			return
		}
		shown := ui.NewSignal(false)
		hub.RunUI(func() { shown.Set(true) })
		ui.Show(shown, func() {
			inner(ui.Animate(treeRowTx), style.Enter(style.Opacity(0), style.Y(-6)))
		})
	})
}

const (
	treeGapPx    = 6
	treeIndentPx = 14
)

func styleTree[T any](tree *ui.TreeElement[T, string], chosen *ui.Signal[string]) {
	tree.RowStyle(style.Of(style.Padding(0, 6, 0, 0), style.Radius(6), style.Hover(style.Background(theme.HoverBg))))
	tree.Select(chosen)
	tree.SelectionColor(theme.SelectedBg)
	tree.Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(4), style.Overflow(style.Scroll))
}

func viewFilteredFileResults(ts *theme.ThemeState, st *State, hub *session.Hub) {
	if st.SearchLoading.Get() && len(st.FileFilterEntries.Get()) == 0 {
		kit.Skeleton(kit.SkeletonList)
		return
	}
	entries := st.FileFilterEntries.Get()
	if len(entries) == 0 {
		q := strings.TrimSpace(st.FileFilter.Get())
		ui.Box().Style(style.Width(style.Fill), style.Padding(10, 8)).Children(func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Key:          "ws-file-filter-empty",
				Size:         kit.EmptyCard,
				Kind:         kit.EmptyNoResults,
				Icon:         "search",
				Title:        locales.EmptyFileFilterNoMatch(q),
				LiveAnnounce: true,
				Primary: &kit.EmptyAction{
					Label:   locales.EmptyClearFilters(),
					Key:     "ws-file-filter-clear",
					OnClick: func() { st.FileFilter.Set("") },
				},
			})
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
			ui.Row().Key("ff:"+entry.Path).Style(
				style.Width(style.Fill),
				style.Padding(5, 8),
				style.Radius(6),
				style.Gap(6),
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
				theme.FileIcon(entry.Path, isDir, 13.5)
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1)).Children(func() {
					kit.CutTip(ui.Text(base).Style(
						style.Font(ts.MonoFont),
						style.FontSize(func() float32 { return ts.FontPx(12) }),
						style.TextColor(style.Palette.Text),
						style.MaxLines(1),
					))
					if dir != "" {
						kit.MiddleText(dir, kit.PathTail(dir), func() style.Attr { return style.Of(style.Font(ts.MonoFont()), style.FontSize(11)) }, style.TextColor(style.Palette.TextMuted))
					}
				})
			})
		},
	)
	list.Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(4))
}

func viewContentSearchResults(ts *theme.ThemeState, st *State, hub *session.Hub, term string) {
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
		ui.Box().Style(style.Width(style.Fill), style.Padding(10, 8)).Children(func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Key:          "ws-content-search-empty",
				Size:         kit.EmptyCard,
				Kind:         kit.EmptyNoResults,
				Icon:         "search",
				Title:        locales.EmptyContentSearchNoMatch(term),
				LiveAnnounce: true,
				Primary: &kit.EmptyAction{
					Label:   locales.CommonClearSearch(),
					Key:     "ws-content-search-clear",
					OnClick: func() { st.FileFilter.Set("") },
				},
			})
		})
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Show(st.SearchTruncated, func() {
			ui.Text(locales.WorkspaceSearchTruncated()).Style(
				style.FontSize(11.5),
				style.TextColor(theme.WarningSolid),
				style.Padding(4, 8),
			)
		})
		list := ui.List(
			st.SearchMatches,
			func(m gateway.ContentSearchMatch) string { return m.Path + ":" + strconv.Itoa(m.Line) },
			func(m gateway.ContentSearchMatch, _ ui.ListRow) {
				match := m
				_, base := splitDirBase(match.Path)
				ui.Column().Key("sm:"+match.Path+":"+strconv.Itoa(match.Line)).Style(
					style.Width(style.Fill),
					style.Padding(5, 8),
					style.Radius(6),
					style.Gap(2),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
				).OnClick(func() {
					st.OpenFile(hub, match.Path, match.Line)
				}).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(5), style.Align(style.Center)).Children(func() {
						theme.FileIcon(match.Path, false, 12.5)
						kit.CutTip(ui.Text(base).Style(
							style.Font(ts.MonoFont),
							style.FontSize(12),
							style.FontWeight(style.Medium),
							style.TextColor(style.Palette.Text),
							style.MaxLines(1),
							style.Grow(1),
							style.MinWidth(0),
						))
						ui.Text("L"+strconv.Itoa(match.Line)).Style(
							style.Font(ts.MonoFont),
							style.FontSize(11),
							style.TextColor(style.Palette.Accent),
							style.NoShrink(true),
						)
					})
					kit.CutTip(ui.Text(strings.TrimSpace(match.Text)).Style(
						style.Font(ts.MonoFont),
						style.FontSize(11.5),
						style.TextColor(style.Palette.TextMuted),
						style.MaxLines(1),
					))
				})
			},
		)
		list.Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(4))
	})
}

func viewFileReaderHead(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	ui.Row().Style(
		style.Width(style.Fill),
		style.Height(paneHeadH),
		style.Padding(0, 6, 0, 12),
		style.Gap(2),
		style.Align(style.Center),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(0, 0, 1, 0),
		style.NoShrink(true),
	).Children(func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center)).Children(func() {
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
				Menu: func(p string, m *ui.Menu) {
					if actions.CopyText != nil {
						kit.MenuItem(m, locales.CommonCopyPath(), "copy", func() { actions.CopyText(p) })
					}
					if actions.CiteFile != nil {
						kit.MenuItem(m, locales.WorkspaceFileCite(), "at-sign", func() { actions.CiteFile(p) })
					}
				},
				Content: func(p string, active bool) {
					theme.FileIcon(p, false, ts.FontPx(13))
					kit.PanelTabFileTitle(fileTabTitle(p, st.OpenFiles.Peek()), active, 160, func() style.Attr { return style.Font(ts.MonoFont()) })
				},
			})
		})
		ui.Toolbar(func() {
			ui.Dynamic(func() {
				relPath := st.FileSelectedPath.Get()
				if relPath == "" {
					return
				}
				if isMarkdownPath(relPath) {
					theme.IconButtonFunc(func() string {
						if st.FileMdSource.Get() {
							return "eye"
						}
						return "code"
					}, func() string {
						if st.FileMdSource.Get() {
							return locales.WorkspaceFilePreview()
						}
						return locales.WorkspaceFileSource()
					}, nil).Key("ws-md-toggle").OnClick(func() {
						st.FileMdSource.Set(!st.FileMdSource.Peek())
					})
				}
				if actions.CopyText != nil {
					theme.CopyIconButton(func() {
						actions.CopyText(relPath)
					}).Key("ws-copy-path")
				}
				if actions.CiteFile != nil {
					theme.IconButton("at-sign", locales.WorkspaceFileCite()).Key("ws-cite-file").OnClick(func() {
						actions.CiteFile(relPath)
					})
				}
			})
			viewFilesRefresh(st, hub)
		}).Label(locales.WorkspaceFiles()).Style(style.Gap(2), style.Padding(0), style.NoShrink(true))
	})
}

func viewFileReader(ts *theme.ThemeState, st *State, hub *session.Hub, actions Actions) {
	c := ui.Current()
	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
	).Children(func() {
		viewFileReaderHead(ts, st, hub, actions)
		ui.Dynamic(func() {
			relPath := st.FileSelectedPath.Get()
			if relPath == "" {
				wf := theme.WireframeFiles
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "ws-files-empty",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Wireframe:   &wf,
					Title:       locales.WorkspaceFilesEmptyTitle(),
					Description: locales.WorkspaceFilesEmptyDesc(),
				})
				return
			}
			isMd := isMarkdownPath(relPath)

			if st.FileLoading.Get() {
				kit.Skeleton(kit.SkeletonCode)
				return
			}
			if viewFileReaderErrorOrUnsupported(st, hub, actions, relPath) {
				return
			}
			resp := st.FileContent.Get()
			if isMd && !st.FileMdSource.Get() {
				opts := markdown.Options{
					OnLink: func(dest string) {
						if actions.OpenExternal != nil {
							actions.OpenExternal(dest)
						}
					},
				}
				ui.ScrollView().Key("ws-md:"+relPath).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
					ui.Box().Style(style.Width(style.Fill), style.Padding(16, 20)).Children(func() {
						markdown.View(resp.Content, &opts)
					})
				})
				return
			}
			font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
			edTheme := codeEditorTheme(c.Theme())
			ed := st.fileEditorState(relPath, resp.Content, st.FileHighlightLine.Get(), font, edTheme, c.Theme().Dark)
			row := ui.Row().Key("ws-ed:"+relPath).Style(
				style.Width(style.Fill),
				style.Grow(1),
				style.MinHeight(0),
				style.Align(style.Stretch),
			)
			rowW := row.Size()
			wide := ui.NewMemo(func() bool { return rowW.Get().Width >= minimapMinRowW })
			row.Children(func() {
				ui.Dynamic(func() {
					withMap := wide.Get()
					ed.NoScrollbars = withMap
					editor.View(ed).Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill))
					if !withMap {
						return
					}
					editor.Minimap(ed).Key("ws-minimap").Style(
						style.Width(minimapW),
						style.NoShrink(true),
						style.Height(style.Fill),
						style.BorderColor(theme.BorderSubtle),
						style.BorderWidth(0, 0, 0, 1),
					)
				})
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
