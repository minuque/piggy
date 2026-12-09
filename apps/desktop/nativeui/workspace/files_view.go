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

	ui.Split(
		st.TreeWidth,
		func() { viewFilesLeftRail(ts, st, hub) },
		func() { viewFileReader(ts, st, hub, actions) },
	).Limits(ui.SplitLimits{
		FirstMin:  minTreeWidth,
		FirstMax:  maxTreeWidth,
		SecondMin: 320,
	}).Reset(DefaultTreeWidth).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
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
					style.FontSize(ts.FontPx(12.5)),
				)
			viewFileTreeMenu(st)
		})
		ui.Show(func() bool { return st.FileCreateKind.Get() != "" }, func() {
			viewCreateEntryRow(ts, st, hub)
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
					tree := ui.Tree(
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
								ui.Text(node.Name).Style(
									style.FontSize(ts.UISize),
									style.TextColor(style.Palette.Text),
									style.MaxLines(1),
									style.Grow(1),
									style.MinWidth(0),
								)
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
			style.Gap(func() float32 { return ts.FontPx(5) }),
			style.Align(style.Center),
		}, attrs...)...).Children(func() {
			ui.DynamicOn(ts.UISize.Get, func(float32) {
				arrow := ts.FontPx(12)
				ui.Box().Style(style.Width(ts.FontPx(1)+float32(r.Depth())*ts.FontPx(16)), style.NoShrink(true))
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
					theme.FolderIcon(r.Expanded, ts.FontPx(16))
					return
				}
				ui.Box().Style(style.Width(arrow), style.NoShrink(true))
				theme.FileIcon(p, false, ts.FontPx(16))
			})
			content()
		})
	}
	ui.Row().Style(
		style.Width(style.Fill),
		style.Height(func() style.Length { return style.Px(ts.FontPx(24)) }),
		style.Cursor(style.CursorPointer),
	).OnClick(func() {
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

func viewFileTreeMenu(st *State) {
	btn := viewHeaderIconBtn("ws-tree-more", "ellipsis-vertical", locales.WorkspaceMore, st.TreeMenuOpen.Get, func() {
		st.TreeMenuOpen.Set(!st.TreeMenuOpen.Peek())
	})
	ui.Popover(btn, st.TreeMenuOpen, func(panel ui.Element) {
		panel.Style(style.Radius(12), style.Padding(4))
		ui.Column().Style(style.Width(180), style.Gap(2)).Children(func() {
			none := func() string { return "" }
			off := func() bool { return false }
			viewPopoverRow("ws-new-file", locales.WorkspaceNewFile(), none, off, func() {
				st.TreeMenuOpen.Set(false)
				st.StartCreateEntry("file")
			})
			viewPopoverRow("ws-new-folder", locales.WorkspaceNewFolder(), none, off, func() {
				st.TreeMenuOpen.Set(false)
				st.StartCreateEntry("directory")
			})
			viewPopoverRow("ws-collapse-tree", locales.WorkspaceCollapseFolders(), none, off, func() {
				st.TreeMenuOpen.Set(false)
				st.CollapseFileTree()
			})
		})
	})
}

func viewCreateEntryRow(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Padding(6, 8),
		style.Gap(4),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(0, 0, 1, 0),
		style.NoShrink(true),
	).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(6), style.Align(style.Center)).Children(func() {
			if st.FileCreateKind.Peek() == "directory" {
				theme.FolderIcon(func() bool { return false }, ts.FontPx(16))
			} else {
				theme.FileIcon("", false, ts.FontPx(16))
			}
			if dir := st.FileCreateDir.Peek(); dir != "." {
				ui.Text(dir+"/").Style(
					style.FontSize(ts.UISize),
					style.TextColor(style.Palette.TextMuted),
					style.MaxLines(1),
					style.MinWidth(0),
				)
			}
			input := ui.TextInput(st.FileCreateDraft).
				Placeholder(func() string {
					if st.FileCreateKind.Get() == "directory" {
						return locales.WorkspaceNewFolder()
					}
					return locales.WorkspaceNewFile()
				}).
				OnSubmit(func() { st.CommitCreateEntry(hub) }).
				OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEscape {
						return false
					}
					st.CancelCreateEntry()
					return true
				}).
				OnChange(func() { st.FileCreateError.Set("") }).
				Key("ws-create-input").
				Style(style.Grow(1), style.MinWidth(0), style.FontSize(ts.UISize)).
				AutoFocus()
			input.OnFocusLeave(func() {
				if st.FileCreateError.Peek() == "" {
					st.CancelCreateEntry()
				}
			})
		})
		ui.Show(func() bool { return st.FileCreateError.Get() != "" }, func() {
			ui.Text(st.FileCreateError.Get).Style(
				style.FontSize(ts.FontPx(12)),
				style.TextColor(theme.DangerSolid),
			)
		})
	})
}

func styleTree[T any](tree *ui.TreeElement[T, string], chosen *ui.Signal[string]) {
	tree.Prefix(func(ui.TreeRow) {})
	tree.Select(chosen)
	tree.SelectionColor(theme.SelectedBg)
	tree.Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(4))
}

func viewFilteredFileResults(ts *theme.ThemeState, st *State, hub *session.Hub) {
	if st.SearchLoading.Get() && len(st.FileFilterEntries.Get()) == 0 {
		viewCenteredEmpty("search", locales.WorkspaceSearching(), "")
		return
	}
	entries := st.FileFilterEntries.Get()
	if len(entries) == 0 {
		viewCenteredEmpty("search", locales.WorkspaceSearchEmpty(), "")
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
					ui.Text(base).Style(
						style.Font(ts.MonoFont),
						style.FontSize(ts.FontPx(12)),
						style.TextColor(style.Palette.Text),
						style.MaxLines(1),
					)
					if dir != "" {
						ui.Text(dir).Style(
							style.Font(ts.MonoFont),
							style.FontSize(11),
							style.TextColor(style.Palette.TextMuted),
							style.MaxLines(1),
						)
					}
				})
			})
		},
	)
	list.Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(4))
}

func viewContentSearchResults(ts *theme.ThemeState, st *State, hub *session.Hub, term string) {
	if term == "" {
		viewCenteredEmpty("search", locales.WorkspaceSearchPrompt(), "")
		return
	}
	if st.SearchLoading.Get() && len(st.SearchMatches.Get()) == 0 {
		viewCenteredEmpty("search", locales.WorkspaceSearching(), "")
		return
	}
	matches := st.SearchMatches.Get()
	if len(matches) == 0 {
		viewCenteredEmpty("search", locales.WorkspaceSearchEmpty(), "")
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
						ui.Text(base).Style(
							style.Font(ts.MonoFont),
							style.FontSize(12),
							style.FontWeight(style.Medium),
							style.TextColor(style.Palette.Text),
							style.MaxLines(1),
							style.Grow(1),
							style.MinWidth(0),
						)
						ui.Text("L"+strconv.Itoa(match.Line)).Style(
							style.Font(ts.MonoFont),
							style.FontSize(11),
							style.TextColor(style.Palette.Accent),
							style.NoShrink(true),
						)
					})
					ui.Text(strings.TrimSpace(match.Text)).Style(
						style.Font(ts.MonoFont),
						style.FontSize(11.5),
						style.TextColor(style.Palette.TextMuted),
						style.MaxLines(1),
					)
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
		ui.Dynamic(func() {
			relPath := st.FileSelectedPath.Get()
			if relPath == "" {
				ui.Box().Style(style.Grow(1))
				return
			}
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(6), style.Align(style.Center)).Children(func() {
				theme.FileIcon(relPath, false, ts.FontPx(14))
				ui.Text(relPath).Style(
					style.Font(ts.MonoFont),
					style.FontSize(ts.FontPx(12)),
					style.TextColor(style.Palette.Text),
					style.MaxLines(1),
					style.MinWidth(0),
				)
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
			ui.Show(func() bool { return st.FileSelectedPath.Get() != "" }, func() {
				theme.IconButton("x", locales.CommonClose()).Key("ws-close-file").OnClick(func() {
					st.CloseOpenFile()
				})
			})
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
				viewCenteredEmpty("folder", locales.WorkspaceFilesEmptyTitle(), locales.WorkspaceFilesEmptyDesc())
				return
			}
			isMd := isMarkdownPath(relPath)

			if st.FileLoading.Get() {
				viewCenteredEmpty("file-code", locales.WorkspaceDiffLoading(), "")
				return
			}
			if errText := st.FileError.Get(); errText != "" {
				viewCenteredEmpty("circle-alert", errText, "")
				return
			}
			resp := st.FileContent.Get()
			if resp == nil {
				return
			}
			if resp.Binary {
				viewCenteredEmpty("file-code", locales.WorkspaceDiffBinary(), "")
				return
			}
			if resp.TooLarge {
				viewCenteredEmpty("file-code", locales.WorkspaceDiffTooLarge(), "")
				return
			}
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
			editor.View(ed).Key("ws-ed:"+relPath).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
		})
	})
}
