package transcript

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func toolStepVerb(entry *session.ToolCallEntry) string {
	if entry.Running {
		return entry.LiveVerb
	}
	return entry.Verb
}

func toolStepSummary(entry *session.ToolCallEntry) string {
	summary := entry.Target
	if summary == "" || summary == toolStepVerb(entry) {
		summary = ""
		if hasInput(entry.Input) {
			summary = compactJSON(entry.Input)
		}
	}
	return summary
}

func toolStepFilePath(entry *session.ToolCallEntry) string {
	if entry == nil || entry.Variant == "command" {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(entry.ToolName)) {
	case "ls", "list_dir":
		return ""
	}
	raw := strings.TrimSpace(entry.Path)
	if raw == "" || strings.Contains(raw, "://") || strings.HasSuffix(raw, "/") || strings.HasSuffix(raw, `\`) {
		return ""
	}
	if _, ok := inlineCodeFilePath(raw); ok {
		return raw
	}
	if isReadTool(entry.ToolName) || isWriteTool(entry.ToolName) || isEditTool(entry.ToolName) {
		if !strings.ContainsAny(raw, " \t\r\n") && !fileElidedSegment.MatchString(raw) {
			base := fileBasename(raw)
			if fileExtension.MatchString(base) || extensionlessFiles[base] {
				return raw
			}
		}
	}
	return ""
}

func viewStepFileLink(ts *theme.ThemeState, st *State, masked bool, key string, filePath, summary func() string) {
	hovered := ui.NewSignal(false)
	focused := ui.NewSignal(false)
	active := func() bool { return hovered.Get() || focused.Get() }
	link := ui.ButtonBase().
		Key("file:"+key).
		Label(func() string { return locales.CommonOpenFile() + " " + filePath() }).
		Style(
			style.MinWidth(0),
			style.Grow(0),
			style.NoShrink(false),
			style.Align(style.Center),
			style.Gap(theme.Space1),
			style.Radius(theme.Radius2XS),
			style.Cursor(style.CursorPointer),
			style.TextColor(style.Palette.TextMuted),
			style.Hover(style.TextColor(style.Palette.Text)),
			style.FocusVisible(style.TextColor(style.Palette.Text)),
		).
		OnHover(hovered.Set).
		OnFocus(focused.Set).
		ContextMenu(func(m *ui.Menu) {
			if p := filePath(); p != "" {
				kit.StyleMenu(m)
				st.linkMenu(m, userPartDest("file", p))
			}
		}).
		OnClick(func() {
			if p := filePath(); p != "" {
				st.openPartLink(userPartDest("file", p))
			}
		})
	link.Children(func() {
		iconBox := ui.Box().Style(theme.InlineIcon(ts.ProcessSize), style.NoShrink(true))
		var iconSVG *ui.SVG
		var iconCol style.Color
		ui.Effect(func() {
			nextSVG := theme.FileIconSVG(parseFilePosition(filePath()).path)
			if nextSVG == nil {
				nextSVG = theme.StaticSVG("file-text")
			}
			nextCol := style.Palette.TextMuted
			if active() {
				nextCol = style.Palette.Text
			}
			if nextSVG != iconSVG || nextCol != iconCol {
				iconSVG = nextSVG
				iconCol = nextCol
				iconBox.Repaint()
			}
		})
		iconBox.Draw(func(p *ui.Painter, r ui.Rect) {
			if iconSVG != nil {
				p.Icon(iconSVG, r, iconCol)
			}
		})
		kit.MiddleTextInShimmer(masked, summary, kit.SmartTail, func() style.Attr {
			return style.Of(style.Font(ts.BodyFont()), style.FontSize(ts.ProcessSize()))
		}).Style(
			style.Grow(0),
			style.When(active, style.Of(style.Underline(true), style.UnderlineOffset(3))),
		)
	})
}

func viewToolStep(acc *ui.AccordionParts, ts *theme.ThemeState, st *State, hub *session.Hub, key string, item *ui.Store[session.ToolStep]) {
	detailKey := "step:" + key
	open := ui.NewSignal(isExpanded(hub, detailKey))
	entry := item.SelectFunc(func(it *session.ToolStep) *session.ToolCallEntry { return it.Tool }, sameToolEntry)
	card := item.SelectFunc(func(it *session.ToolStep) *session.ToolCallEntry { return it.Tool }, sameToolCard)
	running := item.Select(func(it *session.ToolStep) bool { return it.Tool.Running })
	verb := item.Select(func(it *session.ToolStep) string { return toolStepVerb(it.Tool) })
	summary := item.Select(func(it *session.ToolStep) string { return toolStepSummary(it.Tool) })
	filePath := item.Select(func(it *session.ToolStep) string { return toolStepFilePath(it.Tool) })
	hasFile := func() bool { return filePath.Get() != "" }
	isError := item.Select(func(it *session.ToolStep) bool { return it.Tool.IsError })
	added := item.Select(func(it *session.ToolStep) int { return it.Tool.Added })
	removed := item.Select(func(it *session.ToolStep) int { return it.Tool.Removed })
	imageCount := item.Select(func(it *session.ToolStep) int { return it.Tool.ImageTotal() })
	stepDur := item.Select(func(it *session.ToolStep) string {
		e := it.Tool
		if !e.Running && e.StartedAt > 0 && e.EndedAt > e.StartedAt {
			return formatStepDuration(e.EndedAt - e.StartedAt)
		}
		return ""
	})
	rowLabel := func() string { return strings.TrimSpace(verb.Get() + " " + summary.Get()) }
	rowTextColor := func() style.Color {
		if open.Get() {
			return style.Palette.Text
		}
		return style.Palette.TextMuted
	}
	onToggle := func() {
		st.HoldPlace()
		st.setExpanded(hub, detailKey, open.Peek())
	}
	renderTrail := func(hoverTarget ui.Element) {
		ui.DynamicOn(imageCount.Get, func(n int) {
			if n > 0 {
				viewToolMiniThumbs(ts, st, "step:"+key, collectToolStepThumbs(key, entry.Peek()), false)
			}
		})
		ui.Show(func() bool { return stepDur.Get() != "" }, func() {
			ui.Text(stepDur).Style(
				style.Font(ts.BodyFont),
				style.FontSize(func() float32 { return max(10, ts.ProcessSize()-1) }),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
				style.FontFeatures("tnum"),
			)
		})
		viewDisclosureChevron(hoverTarget, open, theme.IconMD).Style(theme.InlineIcon(ts.ProcessSize))
	}
	renderVerb := func() {
		kit.RollingText(verb,
			style.Font(ts.BodyFont),
			style.FontSize(ts.ProcessSize),
			style.FontWeight(theme.WeightMedium),
			style.SingleLine(true),
			style.NoShrink(true),
			style.When(isError, style.TextColor(style.Palette.Danger)),
		)
	}
	renderDiff := func() {
		ui.Show(func() bool { return added.Get() > 0 || removed.Get() > 0 }, func() {
			kit.DiffPair(ts, func() int { return added.Get() }, func() int { return removed.Get() })
		})
	}
	cpPanel := func(cp *ui.CollapsibleParts) {
		cp.Panel(func(panel ui.Element) {
			panel.Style(style.Width(style.Fill), style.Padding(0, theme.Space3, theme.Space3, theme.Space3), style.Gap(theme.Space2), collapsePanelMotion())
			ui.DynamicOn(card.Get, func(e *session.ToolCallEntry) {
				viewToolCard(ts, st, hub, key, e, entry.Get)
			})
		})
	}
	ui.DynamicOn(hasFile, func(isFile bool) {
		if !isFile {
			cp := acc.Item(open)
			tr := cp.Trigger.
				Key(detailKey).
				Label(rowLabel).
				Style(
					style.Width(style.Fill),
					style.Align(style.Center),
					style.Gap(theme.Space2),
					style.Padding(theme.Space2, theme.Space3),
					style.Cursor(style.CursorPointer),
					style.TextColor(rowTextColor),
					style.Hover(style.Of(
						style.Background(theme.HoverBg),
						style.TextColor(style.Palette.Text),
					)),
				).
				OnChange(onToggle)
			tr.Children(func() {
				kit.ShimmerLayers(running, func(masked bool) {
					renderVerb()
					ui.Show(func() bool { return summary.Get() != "" }, func() {
						kit.MiddleTextInShimmer(masked, summary.Get, kit.SmartTail, func() style.Attr { return style.Of(style.Font(ts.BodyFont()), style.FontSize(ts.ProcessSize())) }).Style(style.Grow(0))
					})
					renderDiff()
				}, style.Grow(1), style.MinWidth(0), style.Gap(theme.Space2))
				renderTrail(tr)
			})
			cpPanel(cp)
			return
		}
		var cp *ui.CollapsibleParts
		outer := ui.Row().Group().Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Hover(style.Background(theme.HoverBg)),
		)
		outer.Children(func() {
			cp = acc.Item(open)
			cp.Trigger.
				Key(detailKey).
				Label(rowLabel).
				Style(
					style.Position(style.Absolute),
					style.Top(0),
					style.Bottom(0),
					style.Left(0),
					style.Right(0),
					style.Cursor(style.CursorPointer),
				).
				OnChange(onToggle)
			ui.Row().
				HitTest(func(float32, float32, ui.Rect) bool { return false }).
				Style(
					style.Width(style.Fill),
					style.Align(style.Center),
					style.Gap(theme.Space2),
					style.Padding(theme.Space2, theme.Space3),
					style.TextColor(rowTextColor),
					style.GroupHover(style.TextColor(style.Palette.Text)),
				).Children(func() {
				kit.ShimmerLayers(running, func(masked bool) {
					renderVerb()
					viewStepFileLink(ts, st, masked, key, filePath.Get, summary.Get)
					renderDiff()
				}, style.Grow(1), style.MinWidth(0), style.Gap(theme.Space2)).
					HitTest(func(float32, float32, ui.Rect) bool { return false })
				renderTrail(outer)
			})
		})
		cpPanel(cp)
	})
}
