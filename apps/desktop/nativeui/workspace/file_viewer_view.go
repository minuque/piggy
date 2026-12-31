package workspace

import (
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type FileViewerOptions struct {
	KeyPrefix       string
	ShowHeader      bool
	OnOpenInPanel   func(relPath string, line int)
	OnClose         func()
	OnRetry         func()
	CiteCode        func(session.CodeQuote, kit.CiteDest)
	Side            kit.SideCite
	CopyText        func(text string)
	OpenPath        func(path string)
	RevealPath      func(path string)
	Comments        *commentStore
	CommentScope    string
	ResolveDiskPath func(p string) string
	Notify          func(kind, text string)
	OnLink          func(dest string) bool
}

func ViewFileViewer(ts *theme.ThemeState, v *FileViewerState, opts FileViewerOptions) {
	prefix := opts.KeyPrefix
	if prefix == "" {
		prefix = "ws"
	}
	c := ui.Current()
	ui.Column().Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		style.Background(style.Palette.Background),
	).Children(func() {
		if opts.ShowHeader {
			viewFileViewerHeader(ts, v, opts, prefix)
		}
		ui.Dynamic(func() {
			filePath := v.Path.Get()
			display := v.DisplayPath.Get()
			if filePath == "" && display == "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         prefix + "-files-empty",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Figure:      hairline.Riffle,
					Title:       locales.WorkspaceFilesEmptyTitle(),
					Description: locales.WorkspaceFilesEmptyDesc(),
				})
				return
			}
			activePath := filePath
			if activePath == "" {
				activePath = display
			}
			isOutside := v.IsOutside.Get()
			kind := classifyFilePreview(activePath)

			if v.Loading.Get() {
				kit.Skeleton(kit.SkeletonCode)
				return
			}
			if viewFileViewerErrorOrUnsupported(v, opts, prefix, activePath, isOutside, kind) {
				return
			}
			if kind == PreviewKindImage {
				viewPreviewImage(v, prefix, activePath)
				return
			}
			if kind == PreviewKindAudio || kind == PreviewKindVideo {
				viewPreviewMedia(ts, v, opts, prefix, activePath, kind)
				return
			}
			content := v.Content.Get()
			fallbackReason := ""
			if kind != PreviewKindHTML && !v.SourceMode.Get() {
				switch kind {
				case PreviewKindMarkdown:
					ui.ScrollView().Key(prefix + "-md:" + activePath).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
						ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space4, theme.Space5)).Children(func() {
							ui.Dynamic(func() {
								mdOpts := kit.TableTools(ts.MarkdownOptions(c.Theme()))
								if opts.OnLink != nil {
									mdOpts.OnLink = opts.OnLink
								}
								markdown.View(content, mdOpts)
							})
						})
					})
					return
				case PreviewKindSVG:
					viewPreviewSVG(v, prefix, activePath, content)
					return
				case PreviewKindMermaid:
					viewPreviewMermaid(ts, v, prefix, activePath, content)
					return
				case PreviewKindTable:
					parsed := parseDelimitedTable(content, delimitedRune(activePath))
					if !parsed.Fallback {
						viewPreviewTable(ts, prefix, activePath, parsed)
						return
					}
					fallbackReason = parsed.FallbackReason
				}
			}
			if fallbackReason != "" {
				viewPreviewFallbackBanner(prefix, fallbackReason)
			}
			font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
			edTheme := theme.CodeEditorTheme(c.Theme())
			ed := v.EditorState(activePath, content, v.TargetLine.Get(), font, edTheme, c.Theme().Dark)
			canComment := !isOutside && opts.CiteCode != nil && opts.Comments != nil
			bindFileLineComments(v, ed, activePath, opts, canComment)

			row := ui.Row().Key(prefix + "-ed:" + activePath).Style(
				style.Width(style.Fill),
				style.Grow(1),
				style.MinHeight(0),
				style.Align(style.Stretch),
				style.Background(theme.CodeSurfaceBg),
			)
			row.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown {
					x, y := row.LocalToWindow(ev.X, ev.Y)
					v.lastClickPt = ui.Point{X: x, Y: y}
				}
			})
			if canComment {
				row.OnHover(func(in bool) {
					if !in && v.gutterHover.Peek().line >= 0 {
						v.gutterHover.Set(fileGutterHover{line: -1})
					}
				})
			}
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
					editor.Minimap(ed).Key(prefix + "-minimap").Style(
						style.Width(minimapW),
						style.NoShrink(true),
						style.Height(style.Fill),
						style.Background(theme.CodeSurfaceBg),
					)
				})
				if canComment {
					viewFileGutterButton(v, ed, row)
				}
				if !isOutside {
					viewFileSelectionCite(v.selected, ed, activePath, func() float32 {
						if wide.Get() {
							return theme.Space3 + minimapW
						}
						return theme.Space3
					}, Actions{CiteCode: opts.CiteCode, Side: opts.Side})
				}
				if canComment {
					viewFileNotePopover(ts, v, ed, activePath, opts, row)
				}
			})
		})
	})
}

func viewFileViewerHeader(ts *theme.ThemeState, v *FileViewerState, opts FileViewerOptions, prefix string) {
	ui.Row().Key(prefix + "-fv-head").Style(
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
				kit.Tag(locales.WorkspaceFileOutsideReadonly(), style.Palette.Warning, theme.WarningSubtle).Key(prefix + "-outside-tag")
			}
			ui.Toolbar(func() {
				if p != "" && isPreviewablePath(p) {
					icon, label := "code", locales.WorkspaceFileSource()
					if v.SourceMode.Get() {
						icon, label = "eye", locales.WorkspaceFilePreview()
					}
					theme.SmallIconButton(icon, label).Key(prefix + "-fv-md-toggle").OnClick(func() {
						v.SourceMode.Set(!v.SourceMode.Peek())
					})
				}
				if !isOutside && p != "" && opts.OnOpenInPanel != nil {
					kit.SmallGhostButton(locales.WorkspaceFileOpenInPanel()).Key(prefix + "-fv-open-panel").OnClick(func() {
						opts.OnOpenInPanel(v.Path.Peek(), v.TargetLine.Peek())
					})
				}
				if p != "" && opts.CopyText != nil {
					theme.SmallCopyIconButton(func() {
						opts.CopyText(p)
					}).Key(prefix + "-fv-copy")
				}
				if opts.OnClose != nil {
					theme.SmallCloseButton(locales.CommonClose()).Key(prefix + "-fv-close").OnClick(opts.OnClose)
				}
			}).Label(locales.WorkspaceFiles()).Style(style.Gap(theme.SpaceHalf), style.Padding(0), style.NoShrink(true))
		})
	})
}

func viewFileViewerErrorOrUnsupported(v *FileViewerState, opts FileViewerOptions, prefix, activePath string, isOutside bool, kind FilePreviewKind) bool {
	if errText := v.Error.Get(); errText != "" {
		if v.IsAttachment.Get() && kit.ClassifyError(errText) == kit.ErrNotFound {
			var closeAction *kit.EmptyAction
			if opts.OnClose != nil {
				closeAction = &kit.EmptyAction{
					Label:   locales.CommonClose(),
					Key:     prefix + "-att-close-missing",
					OnClick: opts.OnClose,
				}
			}
			kit.EmptyState(kit.EmptyStateSpec{
				Key:         prefix + "-att-missing",
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Figure:      hairline.Riffle,
				Title:       locales.WorkspaceAttachmentMissingTitle(),
				Description: locales.WorkspaceAttachmentMissingDesc(),
				Secondary:   closeAction,
			})
			return true
		}
		if kit.ClassifyError(errText) == kit.ErrPermission {
			var openDir *kit.EmptyAction
			if opts.OpenPath != nil {
				diskPath := activePath
				if !isOutside && opts.ResolveDiskPath != nil {
					diskPath = opts.ResolveDiskPath(activePath)
				}
				if diskPath != "" {
					targetDir := filepath.Dir(diskPath)
					openDir = &kit.EmptyAction{
						Label:   locales.ExtOpenLocation(),
						Key:     prefix + "-file-open-dir",
						OnClick: func() { opts.OpenPath(targetDir) },
					}
				}
			}
			var closeAction *kit.EmptyAction
			if opts.OnClose != nil {
				closeAction = &kit.EmptyAction{
					Label:   locales.CommonClose(),
					Key:     prefix + "-file-close-denied",
					OnClick: opts.OnClose,
				}
			}
			kit.EmptyState(kit.EmptyStateSpec{
				Key:         prefix + "-file-no-access",
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyNoAccess,
				Figure:      hairline.Padlock,
				Title:       locales.EmptyFileNoAccessTitle(path.Base(filepath.ToSlash(activePath))),
				Description: locales.EmptyFileNoAccessDesc(),
				Primary:     openDir,
				Secondary:   closeAction,
			})
			return true
		}
		var primary *kit.EmptyAction
		if opts.OnRetry != nil {
			primary = &kit.EmptyAction{
				Label:   locales.CommonRetry(),
				Key:     prefix + "-file-retry",
				Retry:   true,
				Busy:    v.Loading.Get,
				OnClick: opts.OnRetry,
			}
		}
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         prefix + "-file-failed",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFailed,
			Figure:      hairline.Query,
			Title:       locales.EmptyFileReadFailedTitle(),
			Description: kit.FriendlyErrorDesc(errText, locales.EmptyFileReadFailedDesc()),
			Detail:      errText,
			DetailLabel: locales.EmptyDetails(),
			Primary:     primary,
		})
		return true
	}
	if !v.HasData.Get() {
		kit.Skeleton(kit.SkeletonCode)
		return true
	}
	isBinary := v.Binary.Get()
	isTooLarge := v.TooLarge.Get()
	ignoreBinary := kind == PreviewKindImage || (kind == PreviewKindSVG && v.Content.Get() != "")
	if (isBinary && !ignoreBinary) || isTooLarge {
		title := locales.WorkspaceDiffBinary()
		if isTooLarge {
			title = locales.WorkspaceDiffTooLarge()
		}
		var openExt *kit.EmptyAction
		diskPath := activePath
		if !isOutside && opts.ResolveDiskPath != nil {
			diskPath = opts.ResolveDiskPath(activePath)
		}
		if diskPath != "" {
			switch {
			case kit.CanOpenExternally(diskPath) && opts.OpenPath != nil:
				openExt = &kit.EmptyAction{
					Label:   locales.EmptyOpenExternal(),
					Key:     prefix + "-file-open-ext",
					OnClick: func() { opts.OpenPath(diskPath) },
				}
			case opts.RevealPath != nil:
				openExt = &kit.EmptyAction{
					Label:   locales.RevealInFolder(),
					Key:     prefix + "-file-reveal",
					OnClick: func() { opts.RevealPath(diskPath) },
				}
			case opts.OpenPath != nil:
				openExt = &kit.EmptyAction{
					Label:   locales.RevealInFolder(),
					Key:     prefix + "-file-reveal",
					OnClick: func() { opts.OpenPath(diskPath) },
				}
			}
		}
		kit.EmptyState(kit.EmptyStateSpec{
			Key:         prefix + "-file-unsupported",
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyFirstUse,
			Figure:      hairline.Riffle,
			Title:       title,
			Description: locales.EmptyFilePreviewUnsupportedDesc(),
			Secondary:   openExt,
		})
		return true
	}
	return false
}

func bindFileLineComments(v *FileViewerState, ed *editor.State, activePath string, opts FileViewerOptions, enabled bool) {
	if !enabled {
		ed.GutterMarkColumn = false
		ed.GutterMarkHint = editor.GutterMark{}
		ed.GutterMarks = nil
		ed.OnGutterMarkClick = nil
		ed.OnGutterClick = nil
		ed.OnInput = nil
		return
	}
	scope := opts.CommentScope
	openLine := func(line int) {
		if line < 0 || line >= ed.Buffer.LineCount() {
			return
		}
		v.noteLine.Set(line)
		v.noteText.Set("")
		v.noteAt.Set(v.lastClickPt)
		v.noteOpen.Set(true)
	}
	ed.GutterMarkColumn = true
	ed.GutterMarkHint = editor.GutterMark{}
	ed.OnGutterMarkClick = openLine
	ed.OnGutterClick = openLine
	ed.OnInput = func(ev editor.InputEvent) bool {
		switch ev.Kind {
		case editor.InputPointerMove:
			v.updateGutterHover(ed, ev.X, ev.Y)
		case editor.InputScroll:
			if v.gutterHover.Peek().line >= 0 {
				v.gutterHover.Set(fileGutterHover{line: -1})
			}
		}
		return false
	}
	ui.Effect(func() {
		opts.Comments.CommentRev.Get()
		ed.GutterMarks = opts.Comments.fileGutterMarks(scope)
		ed.Refresh()
	})
}

func (v *FileViewerState) updateGutterHover(ed *editor.State, x, y float32) {
	clear := func() {
		if v.gutterHover.Peek().line >= 0 {
			v.gutterHover.Set(fileGutterHover{line: -1})
		}
	}
	if ed == nil || x < 0 || y < 0 || x >= ed.GutterWidth()+40 || float64(y) >= ed.ViewportHeight() {
		clear()
		return
	}
	off, ok := ed.OffsetAt(ui.Point{X: ed.TextX() + 1, Y: y})
	if !ok {
		clear()
		return
	}
	line := ed.Buffer.Pos(off).Line
	if line < 0 || line >= ed.Buffer.LineCount() {
		clear()
		return
	}
	rect, ok := ed.Rect(ed.Buffer.Offset(editor.Pos{Line: line, Col: 0}))
	if !ok || rect.H <= 0 || rect.Y+rect.H <= 0 || float64(rect.Y) >= ed.ViewportHeight() {
		clear()
		return
	}
	next := fileGutterHover{line: line, top: rect.Y, height: rect.H}
	if v.gutterHover.Peek() != next {
		v.gutterHover.Set(next)
	}
}

func viewFileGutterButton(v *FileViewerState, ed *editor.State, row ui.Element) {
	ui.Dynamic(func() {
		h := v.gutterHover.Get()
		if h.line < 0 {
			return
		}
		line := h.line
		top := h.top + 2
		btnH := max(float32(12), h.height-4)
		ui.Box().
			Key("file-gutter-add").
			Role(ui.RoleButton).
			Label(locales.LineCommentPlaceholder()).
			Style(
				style.Position(style.Absolute),
				style.Left(2),
				style.Top(top),
				style.Width(16),
				style.Height(btnH),
				style.ZIndex(4),
				style.Radius(theme.RadiusXS),
				style.Background(style.Palette.Accent),
				style.Cursor(style.CursorPointer),
			).
			OnClick(func() {
				if line < 0 || line >= ed.Buffer.LineCount() {
					return
				}
				x, y := row.LocalToWindow(20, top+btnH/2)
				v.lastClickPt = ui.Point{X: x, Y: y}
				v.noteLine.Set(line)
				v.noteText.Set("")
				v.noteAt.Set(v.lastClickPt)
				v.noteOpen.Set(true)
			}).
			Draw(func(p *ui.Painter, r ui.Rect) {
				t := p.Theme()
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				p.Line(cx-4, cy, cx+4, cy, 1.5, t.AccentText)
				p.Line(cx, cy-4, cx, cy+4, 1.5, t.AccentText)
			})
	})
}

func viewFileNotePopover(ts *theme.ThemeState, v *FileViewerState, ed *editor.State, activePath string, opts FileViewerOptions, host ui.Element) {
	c := ui.Current()
	scope := opts.CommentScope
	submit := func(_ bool) {
		line := v.noteLine.Peek()
		body := strings.TrimSpace(v.noteText.Peek())
		v.noteText.Set("")
		if body == "" || line < 0 || line >= ed.Buffer.LineCount() {
			return
		}
		code := ed.Buffer.Line(line)
		quote, ok := session.NewCodeQuote(activePath, line+1, line+1, code, "", body)
		if !ok {
			return
		}
		opts.Comments.addFileComment(scope, line, code, body)
		ed.GutterMarks = opts.Comments.fileGutterMarks(scope)
		ed.Refresh()
		opts.CiteCode(quote, kit.CiteDest{})
		if opts.Notify != nil {
			opts.Notify("success", locales.CiteAdded())
		} else {
			c.AddToast(ui.Toast{Title: locales.CiteAdded(), Type: "success"})
		}
	}
	kit.NoteEditor(ts, kit.PointAnchor(host, v.noteAt.Get), kit.NoteEditorSpec{
		Key:         "file-line-comment-popover",
		Label:       locales.LineCommentPlaceholder,
		Placeholder: locales.LineCommentPlaceholder,
		SubmitOnly:  true,
		Open:        v.noteOpen,
		Text:        v.noteText,
		Place:       ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: theme.Space1},
		Fits:        session.ReplyCommentFits,
		Header: func() {
			ui.Dynamic(func() {
				line := v.noteLine.Get()
				if line < 0 {
					return
				}
				commentLines("L" + strconv.Itoa(line+1))
				opts.Comments.CommentRev.Get()
				existing := opts.Comments.commentsAtLine(scope, line)
				for _, cm := range existing {
					item := cm
					ui.Row().Key("file-lc:"+strconv.Itoa(item.id)).Style(
						style.Width(style.Fill),
						style.Gap(theme.Space2),
						style.Padding(theme.Space1, theme.Space2),
						style.Radius(theme.RadiusSM),
						style.Background(theme.HoverBg),
						style.Align(style.Start),
					).Children(func() {
						ui.Text(item.body).Style(
							theme.Text(theme.TextSM),
							style.TextColor(style.Palette.Text),
							style.Grow(1),
							style.MinWidth(0),
							style.MaxLines(6),
						)
						theme.SmallIconButton("trash", locales.LineCommentDelete()).Key("file-lc-del:" + strconv.Itoa(item.id)).OnClick(func() {
							opts.Comments.removeComment(item.id)
							ed.GutterMarks = opts.Comments.fileGutterMarks(scope)
							ed.Refresh()
						})
					})
				}
			})
		},
		Save:    submit,
		Cancel:  func() { v.noteText.Set("") },
		Dismiss: func() { v.noteText.Set("") },
	})
}
