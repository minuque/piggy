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

func cardToneColors(tone string) (fg, bg, border style.Color) {
	switch tone {
	case "info":
		return theme.Cyan, theme.CyanSubtle, theme.Line(theme.Cyan)
	case "success":
		return style.Palette.Success, theme.SuccessSubtle, theme.Line(style.Palette.Success)
	case "warning":
		return style.Palette.Warning, theme.WarningSubtle, theme.Line(style.Palette.Warning)
	case "danger":
		return style.Palette.Danger, theme.DangerSubtle, theme.Line(style.Palette.Danger)
	default:
		return style.Palette.Text, theme.SurfaceCard, theme.BorderSubtle
	}
}

func cardNoticeIcon(tone string) string {
	switch tone {
	case "success":
		return "circle-check"
	case "warning":
		return "triangle-alert"
	case "danger":
		return "circle-alert"
	default:
		return "info"
	}
}

func viewPiggyCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	if card.Kind == "notice_card" {
		viewNoticeCard(ts, st, hub, slotID, card)
		return
	}
	chatLane().Children(func() {
		switch card.Kind {
		case "kv_card":
			viewKvCard(ts, st, hub, slotID, card)
		case "diff_summary":
			viewDiffSummaryCard(ts, st, hub, slotID, card)
		}
	})
}

func viewCardShell(ts *theme.ThemeState, bg, border style.Color, body func()) {
	ui.Column().Style(
		style.MaxWidth(ts.ChatWidthLength),
		style.Width(style.Fill),
		style.Padding(theme.Space3, theme.Space4),
		style.Gap(theme.Space2),
		style.Radius(theme.RadiusLG),
		style.Background(bg),
		style.BorderWidth(1),
		style.BorderColor(border),
	).Children(body)
}

func viewCardDetail(ts *theme.ThemeState, st *State, hub *session.Hub, key, detail string) {
	if detail == "" {
		return
	}
	open := ui.NewSignal(isExpanded(hub, key))
	cp := ui.CollapsibleBase(open)
	tr := cp.Trigger.
		Key(key).
		Label(locales.CommonExpand()).
		Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(theme.Space2),
			style.Padding(theme.SpaceHalf, 0, 0, 0),
			style.Cursor(style.CursorPointer),
		).
		OnChange(func() {
			st.HoldPlace()
			st.setExpanded(hub, key, open.Peek())
		})
	tr.Children(func() {
		ui.Text(func() string {
			if open.Get() {
				return locales.CommonCollapse()
			}
			return locales.CommonExpand()
		}).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
		viewDisclosureChevron(tr, open, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(theme.Space1, 0, 0, 0), collapsePanelMotion())
		ui.Text(detail).Style(
			style.Font(ts.BodyFont),
			theme.Text(theme.TextSM),
			style.LineHeight(ts.BodyLineHeight),
			style.TextColor(style.Palette.TextMuted),
		)
	})
}

func viewKvCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	viewCardShell(ts, theme.SurfaceCard, theme.BorderSubtle, func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			ui.Text(card.Title).Style(theme.Text(theme.TextXL), style.FontWeight(theme.WeightSemibold), style.Grow(1), style.MinWidth(0))
			if card.Badge != "" {
				fg, bg, _ := cardToneColors(card.Tone)
				if card.Tone == "" || card.Tone == "default" {
					fg = style.Palette.TextMuted
					bg = style.Palette.SurfaceHover
				}
				ui.Text(card.Badge).Style(
					theme.Text(theme.TextSM),
					style.FontWeight(theme.WeightMedium),
					style.TextColor(fg),
					style.Background(bg),
					style.Padding(theme.SpaceHalf, theme.Space2),
					style.Radius(theme.RadiusXS),
					style.NoShrink(true),
				)
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Wrap(true)).Children(func() {
			for idx, it := range card.Items {
				fg, _, _ := cardToneColors(it.Tone)
				ui.Column().Key(fmt.Sprintf("kv:%s:%d", slotID, idx)).Style(
					style.Grow(1),
					style.MinWidth(130),
					style.Padding(theme.Space2, theme.Space3),
					style.Gap(theme.SpaceHalf),
					style.Radius(theme.RadiusSM),
					style.Background(style.Palette.Background),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
				).Children(func() {
					kit.CutTip(ui.Text(it.Label).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.MaxLines(1)))
					kit.CutTip(ui.Text(it.Value).Style(theme.Text(theme.TextLG), style.FontWeight(theme.WeightSemibold), style.TextColor(fg), style.FontFeatures("tnum"), style.MaxLines(1)))
				})
			}
		})
		viewCardDetail(ts, st, hub, "card:"+slotID, card.Detail)
	})
}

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
	if s.OnOpenFileRange != nil || s.OnOpenFile != nil {
		kit.MenuItem(m, locales.TurnSummaryViewFullFile(), "eye", func() {
			s.openFileTarget(localLinkTarget{path: route.path})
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

const diffSummaryAutoCollapseThreshold = 6

func isExpandedDefault(hub *session.Hub, key string, defaultOpen bool) bool {
	if hub != nil {
		if v, ok := hub.ExpandedTools[key]; ok {
			return v
		}
	}
	return defaultOpen
}

func viewDiffSummaryGroup(ts *theme.ThemeState, st *State, hub *session.Hub, key, label string, count int, right func(), rows func()) {
	open := ui.NewSignal(isExpandedDefault(hub, key, count <= diffSummaryAutoCollapseThreshold))
	cp := ui.CollapsibleBase(open)
	ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(theme.RadiusSM),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Overflow(style.Clip),
	).Children(func() {
		tr := cp.Trigger.
			Key(key).
			Label(label).
			Style(
				style.Width(style.Fill),
				style.Padding(theme.Space2, theme.Space3),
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
				style.Font(ts.BodyFont),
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
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
				rows()
			})
		})
	})
}

func viewDiffSummaryCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	hasFiles := len(card.Files) > 0
	hasArtifacts := len(card.Artifacts) > 0
	showGroups := hasFiles && hasArtifacts
	renderFileRows := func() {
		for idx, f := range card.Files {
			file := f
			if idx > 0 {
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			}
			btn := ui.ButtonBase().
				Key(fmt.Sprintf("diff:%s:%d", slotID, idx)).
				Label(file.Path).
				Tooltip(file.Path).
				Style(
					style.Width(style.Fill),
					style.Padding(theme.Space2, theme.Space3),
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
				ui.Text(file.Path).Style(
					style.Font(ts.BodyFont),
					theme.Text(theme.TextSM),
					style.Grow(1),
					style.MinWidth(0),
					style.MaxLines(1),
				)
				ui.Row().Style(style.Gap(theme.Space2), style.NoShrink(true)).Children(func() {
					ui.Text(fmt.Sprintf("+%d", file.Add)).Style(
						style.Font(ts.BodyFont),
						theme.Text(theme.TextSM),
						style.FontWeight(theme.WeightMedium),
						style.FontFeatures("tnum"),
						style.TextColor(style.Palette.Success),
					)
					ui.Text(fmt.Sprintf("-%d", file.Del)).Style(
						style.Font(ts.BodyFont),
						theme.Text(theme.TextSM),
						style.FontWeight(theme.WeightMedium),
						style.FontFeatures("tnum"),
						style.TextColor(style.Palette.Danger),
					)
				})
			})
		}
	}
	renderArtifactRows := func() {
		for idx, a := range card.Artifacts {
			art := a
			if idx > 0 {
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			}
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
					style.Padding(theme.Space2, theme.Space3),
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
				ui.Text(label).Style(
					style.Font(ts.BodyFont),
					theme.Text(theme.TextSM),
					style.Grow(1),
					style.MinWidth(0),
					style.MaxLines(1),
				)
			})
		}
	}
	viewCardShell(ts, theme.SurfaceCard, theme.BorderSubtle, func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			theme.StaticIcon("git-compare", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextXL))
			ui.Text(card.Title).Style(theme.Text(theme.TextXL), style.FontWeight(theme.WeightSemibold), style.Grow(1), style.MinWidth(0))
		})
		if hasFiles {
			if showGroups || len(card.Files) > diffSummaryAutoCollapseThreshold {
				totalAdd, totalDel := 0, 0
				for _, f := range card.Files {
					totalAdd += f.Add
					totalDel += f.Del
				}
				viewDiffSummaryGroup(ts, st, hub, "diff-group:"+slotID+":files", locales.TurnSummaryFilesGroup(), len(card.Files), func() {
					ui.Row().Style(style.Gap(theme.Space2), style.NoShrink(true)).Children(func() {
						ui.Text(fmt.Sprintf("+%d", totalAdd)).Style(
							style.Font(ts.BodyFont),
							theme.Text(theme.TextXS),
							style.FontWeight(theme.WeightMedium),
							style.FontFeatures("tnum"),
							style.TextColor(style.Palette.Success),
						)
						ui.Text(fmt.Sprintf("-%d", totalDel)).Style(
							style.Font(ts.BodyFont),
							theme.Text(theme.TextXS),
							style.FontWeight(theme.WeightMedium),
							style.FontFeatures("tnum"),
							style.TextColor(style.Palette.Danger),
						)
					})
				}, renderFileRows)
			} else {
				ui.Column().Style(
					style.Width(style.Fill),
					style.Radius(theme.RadiusSM),
					style.Background(style.Palette.Background),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Overflow(style.Clip),
				).Children(renderFileRows)
			}
		}
		if hasArtifacts {
			if showGroups || len(card.Artifacts) > diffSummaryAutoCollapseThreshold {
				viewDiffSummaryGroup(ts, st, hub, "diff-group:"+slotID+":artifacts", locales.TurnSummaryArtifactsGroup(), len(card.Artifacts), nil, renderArtifactRows)
			} else {
				ui.Column().Style(
					style.Width(style.Fill),
					style.Radius(theme.RadiusSM),
					style.Background(style.Palette.Background),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Overflow(style.Clip),
				).Children(renderArtifactRows)
			}
		}
		viewCardDetail(ts, st, hub, "card:"+slotID, card.Detail)
	})
}

func viewNoticeCard(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, card *gateway.PiggyUICard) {
	tone := style.Color{}
	switch card.Tone {
	case "success":
		tone = style.Palette.Success
	case "warning":
		tone = style.Palette.Warning
	case "danger":
		tone = style.Palette.Danger
	}
	n := notice{
		key:    "card-notice:" + slotID,
		icon:   cardNoticeIcon(card.Tone),
		tone:   tone,
		title:  card.Title,
		detail: session.FirstLine(card.Body),
	}
	if card.Body != "" {
		n.panel = func() { viewNoticeText(ts, "copycard:"+slotID, card.Body) }
	}
	viewNoticeSlot(ts, func() { viewNotice(ts, st, hub, n) })
}
