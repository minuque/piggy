package transcript

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const diffSummaryAutoCollapseThreshold = 6

type diffSummaryFileRoute struct {
	path        string
	relPath     string
	inWorkspace bool
	openDiff    bool
	blocked     bool
}

func resolveDiffSummaryFileRoute(cwd, rawPath string, isGitRepo bool) diffSummaryFileRoute {
	trimmed := strings.TrimSpace(rawPath)
	if trimmed == "" || kit.IsBlockedLocalPath(trimmed) {
		return diffSummaryFileRoute{blocked: true}
	}
	norm, ok := kit.NormalizeLocalPath(trimmed)
	if !ok {
		return diffSummaryFileRoute{blocked: true}
	}
	if filepath.IsAbs(norm) {
		if rel, inWS := localRelPath(cwd, norm); inWS {
			return diffSummaryFileRoute{
				path:        rel,
				relPath:     rel,
				inWorkspace: true,
				openDiff:    isGitRepo,
			}
		}
		return diffSummaryFileRoute{path: norm}
	}
	if strings.TrimSpace(cwd) != "" {
		full, ok := kit.ResolveLocalPath(norm, cwd)
		if !ok {
			return diffSummaryFileRoute{blocked: true}
		}
		if rel, inWS := localRelPath(cwd, full); inWS {
			return diffSummaryFileRoute{
				path:        rel,
				relPath:     rel,
				inWorkspace: true,
				openDiff:    isGitRepo,
			}
		}
		return diffSummaryFileRoute{path: full}
	}
	slashed := filepath.ToSlash(norm)
	return diffSummaryFileRoute{path: slashed, relPath: slashed}
}

func resolveArtifactDiskPath(cwd, rawTarget string) (string, bool) {
	trimmed := strings.TrimSpace(rawTarget)
	if trimmed == "" || kit.IsBlockedLocalPath(trimmed) {
		return "", false
	}
	full, ok := kit.ResolveLocalPath(trimmed, cwd)
	if !ok || !filepath.IsAbs(full) {
		return "", false
	}
	return full, true
}

func artifactImageIconPath(target string) string {
	switch strings.ToLower(path.Ext(strings.ReplaceAll(target, "\\", "/"))) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".tif", ".tiff", ".svg", ".avif", ".heic":
		return target
	default:
		return "image.png"
	}
}

func (s *State) openDiffSummaryFile(rawPath string) {
	isGit := s.IsGitRepo != nil && s.IsGitRepo()
	route := resolveDiffSummaryFileRoute(s.activeCwd(), rawPath, isGit)
	if route.blocked {
		return
	}
	if route.openDiff && s.OnOpenDiffPreview != nil {
		s.OnOpenDiffPreview(route.relPath)
		return
	}
	s.openFileTarget(localLinkTarget{path: route.path})
}

func (s *State) diffSummaryFileMenu(m *ui.Menu, rawPath string) {
	isGit := s.IsGitRepo != nil && s.IsGitRepo()
	route := resolveDiffSummaryFileRoute(s.activeCwd(), rawPath, isGit)
	if route.blocked {
		return
	}
	if route.openDiff && s.OnOpenDiffPreview != nil {
		kit.MenuItem(m, locales.TurnSummaryPreviewDiff(), "git-compare", func() {
			s.OnOpenDiffPreview(route.relPath)
		})
	}
	if route.openDiff && s.OnOpenGitPanel != nil {
		kit.MenuItem(m, locales.WorkspaceFileOpenInGitPanel(), "panel-right", func() {
			s.OnOpenGitPanel(route.relPath)
		})
	}
	if s.OpenURL != nil {
		if fileURL, ok := s.localHTMLBrowserURL(route.path); ok {
			kit.MenuItem(m, locales.LinkOpenBuiltin(), "globe", func() {
				s.OpenURL(fileURL)
			})
		}
	}
	if s.OnOpenFileRange != nil || s.OnOpenFile != nil {
		kit.MenuItem(m, locales.TurnSummaryViewFullFile(), "eye", func() {
			s.openFilePreviewDialog(localLinkTarget{path: route.path})
		})
	}
	copyPath := route.path
	if route.inWorkspace && route.relPath != "" {
		copyPath = route.relPath
	}
	kit.MenuItem(m, locales.CommonCopyPath(), "copy", func() {
		mygo.Clipboard.WriteText(copyPath)
	})
	if route.inWorkspace && route.relPath != "" && s.OnCiteFile != nil {
		kit.MenuItem(m, locales.WorkspaceFileCiteToInput(), "at-sign", func() {
			s.OnCiteFile(route.relPath, false)
		})
	}
}

func (s *State) openTurnArtifact(art gateway.PiggyUITurnArtifact) {
	switch art.Kind {
	case "file":
		route := resolveDiffSummaryFileRoute(s.activeCwd(), art.Target, false)
		if route.blocked {
			return
		}
		s.openFileTarget(localLinkTarget{path: route.path})
	case "image":
		diskPath, ok := resolveArtifactDiskPath(s.activeCwd(), art.Target)
		if !ok {
			return
		}
		title := strings.TrimSpace(art.Label)
		if title == "" {
			title = filepath.Base(diskPath)
		}
		img := LightboxImage{
			Ref: kit.ImageRef{
				Key: diskPath,
				Fetch: func(context.Context) (kit.EncodedImage, error) {
					return kit.ReadImageFile(diskPath)
				},
			},
			Title:      title,
			Attachable: true,
			FileName:   filepath.Base(diskPath),
			SourceKey:  lightboxSourceKey(diskPath),
		}
		s.OpenLightbox([]LightboxImage{img}, 0)
	case "board":
		if s.OnOpenBoard != nil {
			s.OnOpenBoard()
		}
	}
}

func (s *State) turnArtifactMenu(m *ui.Menu, art gateway.PiggyUITurnArtifact) {
	switch art.Kind {
	case "board":
		if s.OnOpenBoard != nil {
			kit.MenuItem(m, locales.BoardOpen(), "shapes", s.OnOpenBoard)
		}
	case "file", "image":
		route := resolveDiffSummaryFileRoute(s.activeCwd(), art.Target, false)
		if route.blocked {
			return
		}
		kit.MenuItem(m, locales.WorkspaceFilePreview(), "eye", func() {
			s.openTurnArtifact(art)
		})
		copyPath := route.path
		if route.inWorkspace && route.relPath != "" {
			copyPath = route.relPath
		}
		kit.MenuItem(m, locales.CommonCopyPath(), "copy", func() {
			mygo.Clipboard.WriteText(copyPath)
		})
		if route.inWorkspace && route.relPath != "" && s.OnCiteFile != nil {
			kit.MenuItem(m, locales.WorkspaceFileCiteToInput(), "at-sign", func() {
				s.OnCiteFile(route.relPath, false)
			})
		}
	}
}

func isExpandedDefault(hub *session.Hub, key string, defaultOpen bool) bool {
	if hub != nil {
		if v, ok := hub.ExpandedTools[key]; ok {
			return v
		}
	}
	return defaultOpen
}

func splitDisplayPath(raw string) (name, dir string) {
	slashed := strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
	idx := strings.LastIndexByte(slashed, '/')
	if idx < 0 {
		return raw, ""
	}
	return slashed[idx+1:], slashed[:idx]
}

func viewDiffStatPair(ts *theme.ThemeState, add, del int) {
	ui.Row().Style(style.Gap(theme.Space2), style.NoShrink(true)).Children(func() {
		ui.Text(fmt.Sprintf("+%d", add)).Style(
			style.Font(ts.MonoFont()),
			theme.Text(theme.TextXS),
			style.FontWeight(theme.WeightMedium),
			style.FontFeatures("tnum"),
			style.TextColor(style.Palette.Success),
		)
		ui.Text(fmt.Sprintf("-%d", del)).Style(
			style.Font(ts.MonoFont()),
			theme.Text(theme.TextXS),
			style.FontWeight(theme.WeightMedium),
			style.FontFeatures("tnum"),
			style.TextColor(style.Palette.Danger),
		)
	})
}

func viewPathLabelPair(ts *theme.ThemeState, raw string) {
	name, dir := splitDisplayPath(raw)
	ui.Row().Style(
		style.Grow(1),
		style.MinWidth(0),
		style.Gap(theme.Space2),
		style.Align(style.Center),
	).Children(func() {
		ui.Text(name).Style(
			style.Font(ts.BodyFont),
			theme.Text(theme.TextSM),
			style.FontWeight(theme.WeightMedium),
			style.TextColor(style.Palette.Text),
			style.SingleLine(true),
			style.MinWidth(0),
		)
		if dir != "" {
			ui.Text(dir).Style(
				style.Font(ts.BodyFont),
				theme.Text(theme.TextXS),
				style.TextColor(style.Palette.TextMuted),
				style.Grow(1),
				style.MinWidth(0),
				style.SingleLine(true),
			)
		}
	})
}

func viewDiffSummarySection(ts *theme.ThemeState, st *State, hub *session.Hub, key, label string, count int, right func(), rows func()) {
	open := ui.NewSignal(isExpandedDefault(hub, key, count <= diffSummaryAutoCollapseThreshold))
	cp := ui.CollapsibleBase(open)
	ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
	tr := cp.Trigger.
		Key(key).
		Label(label).
		Style(
			style.Width(style.Fill),
			style.Padding(theme.Space1+theme.SpaceHalf, theme.Space3),
			style.Gap(theme.Space2),
			style.Align(style.Center),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
		).
		OnChange(func() {
			st.HoldPlace()
			st.setExpanded(hub, key, open.Peek())
		})
	tr.Children(func() {
		viewDisclosureChevron(tr, open, theme.IconMD).Style(theme.TextIcon(theme.TextXS))
		ui.Text(label).Style(
			style.Font(ts.BodyFont),
			theme.Text(theme.TextXS),
			style.FontWeight(theme.WeightMedium),
			style.TextColor(style.Palette.TextMuted),
			style.SingleLine(true),
		)
		ui.Text(fmt.Sprintf("%d", count)).Style(
			style.Font(ts.MonoFont()),
			theme.Text(theme.TextXS),
			style.FontFeatures("tnum"),
			style.TextColor(theme.TextDim),
			style.NoShrink(true),
		)
		ui.Box().Style(style.Grow(1), style.MinWidth(0))
		if right != nil {
			right()
		}
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), collapsePanelMotion())
		ui.Column().Style(style.Width(style.Fill)).Children(rows)
	})
}

func viewDiffSummaryCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	hasFiles := len(card.Files) > 0
	hasArtifacts := len(card.Artifacts) > 0
	showGroups := hasFiles && hasArtifacts
	totalItems := len(card.Files) + len(card.Artifacts)
	totalAdd, totalDel := 0, 0
	for _, f := range card.Files {
		totalAdd += f.Add
		totalDel += f.Del
	}

	renderFileRows := func(indented bool) {
		var leftPad float32 = theme.Space3
		if indented {
			leftPad = theme.Space6
		}
		for idx, f := range card.Files {
			file := f
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			btn := ui.ButtonBase().
				Key(fmt.Sprintf("diff:%s:%d", slotID, idx)).
				Label(file.Path).
				Tooltip(file.Path).
				Style(
					style.Width(style.Fill),
					style.Padding(theme.Space2, theme.Space3, theme.Space2, leftPad),
					style.Gap(theme.Space2),
					style.Align(style.Center),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
				).
				OnClick(func() {
					st.openDiffSummaryFile(file.Path)
				})
			btn.ContextMenu(func(m *ui.Menu) {
				st.diffSummaryFileMenu(m, file.Path)
			})
			btn.Children(func() {
				theme.FileIcon(file.Path, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				viewPathLabelPair(ts, file.Path)
				viewDiffStatPair(ts, file.Add, file.Del)
			})
		}
	}

	renderArtifactRows := func(indented bool) {
		var leftPad float32 = theme.Space3
		if indented {
			leftPad = theme.Space6
		}
		for idx, a := range card.Artifacts {
			art := a
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			label := strings.TrimSpace(art.Label)
			if label == "" {
				label = art.Target
			}
			btn := ui.ButtonBase().
				Key(fmt.Sprintf("artifact:%s:%d", slotID, idx)).
				Label(label).
				Tooltip(art.Target).
				Style(
					style.Width(style.Fill),
					style.Padding(theme.Space2, theme.Space3, theme.Space2, leftPad),
					style.Gap(theme.Space2),
					style.Align(style.Center),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
				).
				OnClick(func() {
					st.openTurnArtifact(art)
				})
			btn.ContextMenu(func(m *ui.Menu) {
				st.turnArtifactMenu(m, art)
			})
			btn.Children(func() {
				switch art.Kind {
				case "image":
					theme.FileIcon(artifactImageIconPath(art.Target), false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				case "board":
					theme.Glyph("shapes", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
				default:
					theme.FileIcon(art.Target, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				}
				viewPathLabelPair(ts, label)
			})
		}
	}

	ui.Column().Style(
		style.MaxWidth(ts.ChatWidthLength),
		style.Width(style.Fill),
		style.Radius(theme.RadiusLG),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Overflow(style.Clip),
	).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(theme.Space2, theme.Space3),
			style.Gap(theme.Space2),
			style.Align(style.Center),
			style.Background(theme.HoverBg),
		).Children(func() {
			theme.StaticIcon("git-compare", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
			ui.Text(card.Title).Style(
				style.Font(ts.BodyFont),
				theme.Text(theme.TextSM),
				style.FontWeight(theme.WeightSemibold),
				style.TextColor(style.Palette.Text),
				style.Grow(1),
				style.MinWidth(0),
				style.SingleLine(true),
			)
			ui.Text(locales.TurnSummaryItemCount(totalItems)).Style(
				style.Font(ts.BodyFont),
				theme.Text(theme.TextXS),
				style.FontFeatures("tnum"),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
			if hasFiles {
				viewDiffStatPair(ts, totalAdd, totalDel)
			}
		})
		if hasFiles {
			if showGroups || len(card.Files) > diffSummaryAutoCollapseThreshold {
				viewDiffSummarySection(ts, st, hub, "diff-group:"+slotID+":files", locales.TurnSummaryFilesGroup(), len(card.Files), func() {
					viewDiffStatPair(ts, totalAdd, totalDel)
				}, func() {
					renderFileRows(true)
				})
			} else {
				renderFileRows(false)
			}
		}
		if hasArtifacts {
			if showGroups || len(card.Artifacts) > diffSummaryAutoCollapseThreshold {
				viewDiffSummarySection(ts, st, hub, "diff-group:"+slotID+":artifacts", locales.TurnSummaryArtifactsGroup(), len(card.Artifacts), nil, func() {
					renderArtifactRows(true)
				})
			} else {
				renderArtifactRows(false)
			}
		}
		if card.Detail != "" {
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space3)).Children(func() {
				viewCardDetail(ts, st, hub, "card:"+slotID, card.Detail)
			})
		}
	})
}
