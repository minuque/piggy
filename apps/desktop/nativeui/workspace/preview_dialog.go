package workspace

import (
	"path/filepath"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func ViewPreviewDialog(ts *theme.ThemeState, st *State, hub *session.Hub, actions PreviewActions) {
	if st == nil || st.Preview == nil {
		return
	}
	pv := st.Preview
	ui.Watch(pv.Session.Get, func(cur, prev uint64) {
		if cur != 0 {
			pv.prevSession = cur
			return
		}
		if prev == 0 {
			return
		}
		if !pv.handleDismiss(st) {
			pv.Session.Set(prev)
			return
		}
		pv.resetAll()
	})
	kit.DialogFor(pv.Session, func(_ uint64, panel ui.Element) {
		panel.Style(
			theme.PageDialogSurface(),
			kit.DialogPanelMotion(),
			style.Padding(0),
			style.Gap(0),
			style.Background(style.Palette.Background),
		).Label(func() string {
			if pv.Mode.Get() == PreviewDiff {
				return locales.WorkspaceDiffPreviewTitle()
			}
			return locales.WorkspaceFilePreviewTitle()
		})
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(0)).Children(func() {
			ui.DynamicOn(pv.Mode.Get, func(mode PreviewMode) {
				switch mode {
				case PreviewFile:
					viewPreviewFileBody(ts, st, pv, hub, actions)
				case PreviewDiff:
					viewPreviewDiffBody(ts, st, pv, hub, actions)
				}
			})
		})
	})
}

func previewHeaderDivider() {
	ui.Box().Style(
		style.Width(1),
		style.Height(theme.IconMD),
		style.Background(theme.BorderSubtle),
		style.NoShrink(true),
		style.Margin(0, theme.Space1),
	)
}

func viewPreviewFileBody(ts *theme.ThemeState, st *State, pv *PreviewDialogState, hub *session.Hub, actions PreviewActions) {
	c := ui.Current()
	v := pv.File
	notify := actions.Notify
	if notify == nil {
		notify = func(kind, title string) {
			c.AddToast(ui.Toast{Title: title, Type: kind})
		}
	}
	resolveDiskPath := func(p string) string {
		if p == "" {
			return ""
		}
		if v.IsOutside.Peek() || filepath.IsAbs(p) {
			return p
		}
		cwd := st.Cwd.Peek()
		if cwd == "" {
			return ""
		}
		return filepath.Join(cwd, filepath.FromSlash(p))
	}
	ui.Row().Key("preview-file-head").Style(
		style.Width(style.Fill),
		style.Height(paneHeadH),
		style.NoShrink(true),
		style.Padding(0, theme.Space3),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		ui.Dynamic(func() {
			p := v.DisplayPath.Get()
			if p == "" {
				p = v.Path.Get()
			}
			isOutside := v.IsOutside.Get()
			errText := v.Error.Get()
			loading := v.Loading.Get()
			hasData := v.HasData.Get()
			attachable := pv.Attachable.Get()
			if p != "" {
				theme.FileIcon(p, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					kit.MiddleText(p, kit.PathTail(p), func() style.Attr {
						return style.Of(style.Font(ts.MonoFont()), theme.TextNow(theme.TextSM))
					}, style.TextColor(style.Palette.Text))
				})
			} else {
				ui.Box().Style(style.Grow(1), style.MinWidth(0))
			}
			if isOutside {
				kit.Tag(locales.WorkspaceFileOutsideReadonly(), style.Palette.Warning, theme.WarningSubtle).Key("preview-outside-tag")
			}
			ui.Toolbar(func() {
				targetHub := pv.attachTargetHub(hub)
				canAttach := actions.CanAttach == nil || actions.CanAttach(targetHub)
				if attachable && !loading && errText == "" && hasData && canAttach && p != "" {
					btn := kit.SmallGhostButton("").Key("preview-attach").Label(locales.LightboxAddToChat()).
						Disabled(pv.Attaching.Get).
						OnClick(func() {
							diskPath := resolveDiskPath(p)
							toastFn := notify
							if pv.onAttachToast != nil {
								toastFn = pv.onAttachToast
							}
							var canFn func() bool
							if actions.CanAttach != nil {
								canFn = func() bool { return actions.CanAttach(targetHub) }
							}
							attachLocalFileWith(targetHub, diskPath, canFn, toastFn, pv.localAttachmentReader(), pv.Attaching)
						})
					btn.Children(func() {
						theme.MutedGlyphFor(btn, "message-square-plus", theme.IconLG).Style(theme.GlyphTextIcon(theme.TextSM))
						ui.Text(locales.LightboxAddToChat())
					})
				}
				if p != "" && kit.IsHTMLFilePath(p) && !loading && errText == "" && hasData && actions.OpenInBrowser != nil {
					if fileURL, ok := kit.LocalFileURL(resolveDiskPath(p)); ok {
						btn := kit.SmallGhostButton("").Key("preview-open-browser").Label(locales.LinkOpenBuiltin()).OnClick(func() {
							pv.Close()
							actions.OpenInBrowser(fileURL)
						})
						btn.Children(func() {
							theme.MutedGlyphFor(btn, "globe", theme.IconLG).Style(theme.GlyphTextIcon(theme.TextSM))
							ui.Text(locales.LinkOpenBuiltin())
						})
					}
				}
				if p != "" && isPreviewablePath(p) && !loading && errText == "" && hasData {
					icon, label := "code", locales.WorkspaceFileSource()
					if v.SourceMode.Get() {
						icon, label = "eye", locales.WorkspaceFilePreview()
					}
					theme.SmallIconButton(icon, label).Key("preview-md-toggle").OnClick(func() {
						v.SourceMode.Set(!v.SourceMode.Peek())
					})
				}
				if p != "" && actions.CopyText != nil {
					theme.SmallCopyIconButton(func() {
						actions.CopyText(p)
					}).Key("preview-copy-path")
				}
				if !isOutside && p != "" && actions.CiteFile != nil {
					theme.SmallIconButton("at-sign", locales.WorkspaceFileCiteToInput()).Key("preview-cite-file").OnClick(func() {
						actions.CiteFile(v.Path.Peek(), false)
					})
				}
				if !isOutside && p != "" && !loading && errText == "" && hasData && actions.OpenInFilePanel != nil {
					btn := kit.SmallGhostButton("").Key("preview-open-panel").Label(locales.WorkspaceFileOpenInPanel()).OnClick(func() {
						rel := v.Path.Peek()
						line := v.TargetLine.Peek()
						endLine := v.TargetEndLine.Peek()
						src := v.SourceMode.Peek()
						pv.Close()
						actions.OpenInFilePanel(rel, line, endLine, src)
					})
					btn.Children(func() {
						theme.MutedGlyphFor(btn, "panel-right", theme.IconLG).Style(theme.GlyphTextIcon(theme.TextSM))
						ui.Text(locales.WorkspaceFileOpenInPanel())
					})
				}
				previewHeaderDivider()
				theme.SmallCloseButton(locales.CommonClose()).Key("preview-close").OnClick(pv.Close)
			}).Label(locales.WorkspaceFilePreviewTitle()).Style(style.Gap(theme.SpaceHalf), style.Padding(0), style.NoShrink(true))
		})
	})

	ui.DynamicOn(func() string {
		if p := v.Path.Get(); p != "" {
			return p
		}
		return v.DisplayPath.Get()
	}, func(activeRel string) {
		ViewFileViewer(ts, v, FileViewerOptions{
			KeyPrefix:       "dlg",
			ShowHeader:      false,
			CiteCode:        actions.CiteCode,
			Side:            actions.Side,
			CopyText:        actions.CopyText,
			OpenPath:        actions.OpenPath,
			RevealPath:      actions.RevealPath,
			Comments:        &st.commentStore,
			CommentScope:    fileCommentScope(st.Cwd.Peek(), activeRel),
			ResolveDiskPath: resolveDiskPath,
			Notify:          notify,
			OnClose:         pv.Close,
			OnRetry: func() {
				p := v.Path.Peek()
				if p == "" {
					p = v.DisplayPath.Peek()
				}
				v.openWithResolvedMode(hub, st.Cwd.Peek(), p, v.TargetLine.Peek(), v.TargetEndLine.Peek(), v.SourceMode.Peek(), pv.Attachable.Peek(), nil)
			},
			OnLink: func(dest string) bool {
				cur := v.Path.Peek()
				if cur == "" {
					cur = v.DisplayPath.Peek()
				}
				res := resolvePreviewMarkdownLink(st.Cwd.Peek(), cur, v.IsOutside.Peek(), dest)
				switch {
				case res.anchor:
					return false
				case res.isWeb:
					if actions.OpenExternal != nil {
						actions.OpenExternal(dest)
					}
					return true
				case res.blocked:
					return true
				case res.isDir:
					if actions.OpenDirInPanel != nil {
						pv.Close()
						actions.OpenDirInPanel(res.target)
					}
					return true
				default:
					pv.openFileInPlace(hub, st.Cwd.Peek(), res.target, res.line, res.endLine, false, nil)
					return true
				}
			},
		})
	})
}

func viewPreviewDiffBody(ts *theme.ThemeState, st *State, pv *PreviewDialogState, hub *session.Hub, actions PreviewActions) {
	c := ui.Current()
	view := ui.NewMemo(func() gitEntryView {
		relPath := pv.DiffPath.Get()
		st.GitFileCacheRev.Get()
		e := st.cachedGitDiffEntry(relPath)
		if e == nil {
			return gitEntryView{}
		}
		return gitEntryView{entry: e, loading: e.loading, errText: e.errText, resp: e.resp}
	})
	ui.Row().Key("preview-diff-head").Style(
		style.Width(style.Fill),
		style.Height(paneHeadH),
		style.NoShrink(true),
		style.Padding(0, theme.Space3),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		ui.Dynamic(func() {
			p := pv.DiffPath.Get()
			theme.FileIcon(p, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
			ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				kit.MiddleText(p, kit.PathTail(p), func() style.Attr {
					return style.Of(style.Font(ts.MonoFont()), theme.TextNow(theme.TextSM))
				}, style.TextColor(style.Palette.Text))
			})
			if f, ok := findGitDiffFile(st.GitDiff.Get(), p); ok {
				viewDiffCounts(ts, f)
			} else if cur := view.Get(); cur.entry != nil {
				if add, del, ok := pv.diffPreviewStats(cur.entry, p); ok {
					viewDiffCounts(ts, gateway.GitDiffFile{Path: p, Added: &add, Deleted: &del})
				}
			}
			ui.Toolbar(func() {
				theme.SmallIconButtonFunc(
					func() string { return "columns-2" },
					func() string {
						if pv.DiffSplit.Get() {
							return locales.WorkspaceUnifiedDiff()
						}
						return locales.WorkspaceSplitDiff()
					},
					pv.DiffSplit.Get,
				).Key("preview-diff-split").OnClick(func() {
					pv.DiffSplit.Set(!pv.DiffSplit.Peek())
				})
				theme.SmallIconButton("at-sign", locales.WorkspaceFileCiteToInput()).Key("preview-diff-cite").OnClick(func() {
					if actions.CiteFile != nil {
						actions.CiteFile(p, false)
					}
				})
				openGitBtn := kit.SmallGhostButton("").
					Key("preview-diff-open-git").
					Label(locales.WorkspaceFileOpenInGitPanel()).
					Tooltip(locales.WorkspaceFileOpenInGitPanel()).
					OnClick(func() {
						pv.Close()
						if actions.OpenInGitPanel != nil {
							actions.OpenInGitPanel(p)
						} else {
							st.FocusAndExpandGitFile(hub, p)
						}
					})
				openGitBtn.Children(func() {
					theme.MutedGlyphFor(openGitBtn, "panel-right", theme.IconLG).Style(theme.GlyphTextIcon(theme.TextSM))
					ui.Text(locales.WorkspaceFileOpenInPanel())
				})
				previewHeaderDivider()
				theme.SmallCloseButton(locales.CommonClose()).Key("preview-diff-close").OnClick(pv.Close)
			}).Label(locales.WorkspaceDiffPreviewTitle()).Style(style.Gap(theme.SpaceHalf), style.Padding(0), style.NoShrink(true))
		})
	})

	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Dynamic(func() {
			relPath := pv.DiffPath.Get()
			cur := view.Get()
			switch {
			case cur.entry == nil || cur.loading:
				kit.Skeleton(kit.SkeletonCode)
			case cur.errText != "":
				kit.EmptyState(kit.EmptyStateSpec{
					Key:    "preview-diff-failed",
					Size:   kit.EmptyPage,
					Kind:   kit.EmptyFailed,
					Figure: hairline.Branches,
					Title:  locales.EmptyGitFileFailedTitle(),
					Primary: &kit.EmptyAction{
						Label: locales.CommonRetry(),
						Retry: true,
						OnClick: func() {
							st.LoadGitFileDiff(hub, relPath)
						},
					},
				})
			case cur.resp != nil && cur.resp.Binary:
				kit.EmptyState(kit.EmptyStateSpec{
					Key:    "preview-diff-binary",
					Size:   kit.EmptyPage,
					Kind:   kit.EmptyFirstUse,
					Figure: hairline.Riffle,
					Title:  locales.WorkspaceDiffBinary(),
				})
			case cur.resp != nil && cur.resp.TooLarge:
				kit.EmptyState(kit.EmptyStateSpec{
					Key:    "preview-diff-too-large",
					Size:   kit.EmptyPage,
					Kind:   kit.EmptyFirstUse,
					Figure: hairline.Riffle,
					Title:  locales.WorkspaceDiffTooLarge(),
				})
			default:
				font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
				split := pv.DiffSplit.Get()
				d := pv.diffPreviewState(cur.entry, relPath, split, font, theme.CodeEditorTheme(c.Theme()), c.Theme().Dark)
				if d == nil {
					kit.Skeleton(kit.SkeletonCode)
					return
				}
				scope := st.gitFileCacheKey(st.Cwd.Peek(), st.GitBase.Peek(), st.GitCommit.Peek(), relPath)
				bindDiffCite(st, d, relPath, scope, Actions{
					CiteCode: actions.CiteCode,
					Side:     actions.Side,
				})
				layoutKey := "u"
				if split {
					layoutKey = "s"
				}
				editor.DiffView(d).Key("preview-dv:"+relPath+":"+layoutKey).Style(
					style.Width(style.Fill),
					style.Grow(1),
					style.MinHeight(0),
				)
			}
		})
	})
}

func findGitDiffFile(diff *gateway.GitDiff, relPath string) (gateway.GitDiffFile, bool) {
	if diff == nil {
		return gateway.GitDiffFile{}, false
	}
	for _, f := range diff.Files {
		if f.Path == relPath {
			return f, true
		}
	}
	return gateway.GitDiffFile{}, false
}
