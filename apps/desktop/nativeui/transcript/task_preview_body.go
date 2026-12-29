package transcript

import (
	"cmp"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const previewPromptLines = 2

func workStatusTone(status session.WorkItemStatus) (fg, bg style.Color) {
	switch status {
	case session.WorkRunning:
		return theme.Cyan, theme.CyanSubtle
	case session.WorkDone:
		return style.Palette.Success, theme.SuccessSubtle
	case session.WorkFailed:
		return style.Palette.Danger, theme.DangerSubtle
	case session.WorkWaiting:
		return style.Palette.Warning, theme.WarningSubtle
	default:
		return style.Palette.TextMuted, style.Palette.SurfaceHover
	}
}

func previewDuration(st *State, item session.WorkItem) string {
	var nowMs int64
	if item.Status == session.WorkRunning || item.Status == session.WorkWaiting {
		nowMs = st.ClockSig.Get()
	}
	return workDurationText(item, nowMs)
}

func viewPreviewHeader(ts *theme.ThemeState, st *State, itemMemo *ui.Memo[session.WorkItem]) {
	item := itemMemo.Peek()
	ui.Row().Style(
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Gap(theme.Space2),
		style.Padding(theme.Space3, theme.Space4, theme.Space3, theme.Space6),
		style.NoShrink(true),
	).Children(func() {
		icon, tone := workStatusIcon(item.Status)
		if icon == "circle-dashed" {
			kit.Spinner(theme.IconLG, tone).Style(theme.TextIcon(theme.TextLG), style.NoShrink(true))
		} else {
			theme.StaticIcon(icon, theme.IconLG, tone).Style(theme.TextIcon(theme.TextLG), style.NoShrink(true))
		}
		kit.CutTip(ui.Text(item.Title).Style(
			theme.Text(theme.TextLG),
			style.FontWeight(theme.WeightSemibold),
			style.TextColor(style.Palette.Text),
			style.SingleLine(true),
			style.MinWidth(0),
		))
		previewMeta(ts, func() string {
			it := itemMemo.Get()
			label, dur := workStatusLabel(it.Status), previewDuration(st, it)
			if label != "" && dur != "" {
				return label + " · " + dur
			}
			return label + dur
		}).Style(style.NoShrink(true))
		ui.Spacer()
		theme.CloseButton(locales.CommonClose()).
			Key("task-preview-close").
			AutoFocus().
			OnClick(func() { st.taskPreview.open.Set(false) })
	})
	ui.Divider()
}

func previewMeta[V ui.StringValue](ts *theme.ThemeState, text V) ui.Element {
	return ui.Text(text).Style(
		style.Font(ts.BodyFont),
		theme.Text(theme.TextSM),
		style.TextColor(style.Palette.TextMuted),
		style.FontFeatures("tnum"),
		style.SingleLine(true),
	)
}

func hasPreviewModel(item session.WorkItem) bool {
	return item.Model != nil && (item.Model.Provider != "" || item.Model.ID != "")
}

func viewPreviewModel(ts *theme.ThemeState, item session.WorkItem) {
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space1), style.MinWidth(0)).Children(func() {
		theme.ModelLogo(item.Model.Provider, item.Model.ID, theme.IconMD).Style(theme.TextIcon(theme.TextSM), style.NoShrink(true))
		kit.CutTip(previewMeta(ts, strings.TrimSpace(item.ModelName+" "+formatThinkingEffort(item.ThinkingLevel))).Style(style.MinWidth(0)))
	})
}

func viewWorkMetaTip(ts *theme.ThemeState, st *State, itemMemo *ui.Memo[session.WorkItem]) {
	item := itemMemo.Peek()
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space2)).Children(func() {
		previewMeta(ts, func() string {
			label, dur := workKindLabel(item.Kind), previewDuration(st, itemMemo.Get())
			if dur != "" {
				return label + " · " + dur
			}
			return label
		}).Style(style.NoShrink(true))
		if hasPreviewModel(item) {
			previewMeta(ts, "·")
			viewPreviewModel(ts, item)
		}
	})
}

func viewPreviewPrompt(ts *theme.ThemeState, prompt string, expanded *ui.Signal[bool]) {
	ui.Column().Key("task-preview-prompt").Style(
		style.Width(style.Fill),
		style.Gap(theme.Space2),
		style.Padding(theme.Space3),
		style.Radius(theme.RadiusLG),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
	).Children(func() {
		text := ui.Text(prompt).Selectable().Style(
			style.Font(ts.BodyFont),
			style.FontSize(ts.MarkdownSize),
			style.LineHeight(ts.BodyLineHeight),
			style.TextColor(style.Palette.TextMuted),
			style.MaxLines(func() int {
				if expanded.Get() {
					return 0
				}
				return previewPromptLines
			}),
			style.Width(style.Fill),
		)
		cut := text.Truncated()
		ui.Show(func() bool { return expanded.Get() || cut.Get() }, func() {
			ui.Box().Style(style.AlignSelf(style.End)).Children(func() {
				viewShowMoreButton("task-preview-prompt-toggle", expanded.Get, func() { expanded.Set(!expanded.Peek()) })
			})
		})
	})
}

func viewPreviewSection(title string, body func()) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
		ui.Text(title).Style(
			theme.Text(theme.TextSM),
			style.FontWeight(theme.WeightMedium),
			style.TextColor(style.Palette.TextMuted),
		)
		body()
	})
}

func viewPreviewStatusBox(ts *theme.ThemeState, status session.WorkItemStatus, text string) {
	icon, _ := workStatusIcon(status)
	fg, bg := workStatusTone(status)
	ui.Row().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2, theme.Space3),
		style.Gap(theme.Space2),
		style.Radius(theme.RadiusMD),
		style.Background(bg),
	).Children(func() {
		ui.Box().Style(style.NoShrink(true), style.Padding(theme.SpaceHalf, 0)).Children(func() {
			if icon == "circle-dashed" {
				kit.Spinner(theme.IconMD, fg).Style(theme.TextIcon(theme.TextMD))
			} else {
				theme.StaticIcon(icon, theme.IconMD, fg).Style(theme.TextIcon(theme.TextMD))
			}
		})
		ui.Text(text).Selectable().Style(
			style.Font(ts.BodyFont),
			theme.Text(theme.TextMD),
			style.LineHeight(theme.LineCompact),
			style.TextColor(style.Palette.Text),
			style.Grow(1),
			style.MinWidth(0),
		)
	})
}

func viewPreviewActivity(ts *theme.ThemeState, item session.WorkItem) {
	lineHeight := func() float32 { return ts.FontPx(theme.TextMD) * theme.LineCompact }
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		for i, step := range item.Steps {
			last := i == len(item.Steps)-1
			current := last && item.Status == session.WorkRunning
			ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
				ui.Box().Style(
					style.Width(theme.IconLG),
					style.NoShrink(true),
					style.AlignSelf(style.Stretch),
				).Children(func() {
					if !last {
						ui.Box().Style(
							style.Position(style.Absolute),
							style.Left((theme.IconLG-1)/2),
							style.Top(lineHeight),
							style.Bottom(-theme.Space2),
							style.Width(1),
							style.Background(style.Palette.Border),
						)
					}
					ui.Box().Style(
						style.Width(style.Fill),
						style.Height(lineHeight),
						style.Align(style.Center),
						style.Justify(style.Center),
					).Children(func() {
						if current {
							icon, col := workStatusIcon(item.Status)
							if icon == "circle-dashed" {
								kit.Spinner(theme.IconMD, col).Style(theme.TextIcon(theme.TextMD))
							} else {
								theme.StaticIcon(icon, theme.IconMD, col).Style(theme.TextIcon(theme.TextMD))
							}
							return
						}
						ui.Box().Style(
							style.Width(theme.Space1),
							style.Height(theme.Space1),
							style.Radius(theme.RadiusFull),
							style.Background(style.Palette.TextMuted),
						)
					})
				})
				col := style.Palette.TextMuted
				if current {
					col = style.Palette.Text
				}
				ui.Text(step).Selectable().Style(
					theme.Text(theme.TextMD),
					style.LineHeight(theme.LineCompact),
					style.TextColor(col),
					style.Grow(1),
					style.MinWidth(0),
				)
			})
		}
	})
}

func viewPreviewTerminalBody(ts *theme.ThemeState, item session.WorkItem) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		if item.Status == session.WorkFailed && strings.TrimSpace(item.Error) != "" {
			viewPreviewStatusBox(ts, item.Status, item.Error)
		}
		if item.Command == "" && item.Output == "" {
			if item.Closed {
				ui.Text(locales.TerminalClosed()).Style(theme.Text(theme.TextMD), style.TextColor(style.Palette.TextMuted))
			}
			return
		}
		ui.Column().Style(
			style.Width(style.Fill),
			style.Radius(theme.RadiusSM),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
			style.Overflow(style.Clip),
		).Children(func() {
			if item.Command != "" {
				ui.Box().Style(
					style.Width(style.Fill),
					style.Padding(theme.Space2, theme.Space3),
					style.Background(theme.CodeSurfaceBg),
				).Children(func() {
					viewCodeText(ts, shellCommandSpans(item.Command))
				})
			}
			if item.Command != "" && item.Output != "" {
				viewAccordionRule()
			}
			if item.Output != "" {
				ui.Box().Style(
					style.Width(style.Fill),
					style.Padding(theme.Space2, theme.Space3),
				).Children(func() {
					viewCodeText(ts, []ui.Span{{Text: item.Output, Style: style.TextColor(style.Palette.Text)}})
				})
			}
		})
	})
}

func viewPreviewAgentBody(ts *theme.ThemeState, st *State, item session.WorkItem, promptOpen *ui.Signal[bool]) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.MaxWidth(ts.ChatWidthLength),
		style.Gap(theme.Space5),
	).Children(func() {
		if prompt := strings.TrimSpace(item.Prompt); prompt != "" {
			viewPreviewPrompt(ts, prompt, promptOpen)
		}
		switch item.Status {
		case session.WorkDone:
			if strings.TrimSpace(item.Summary) != "" {
				ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
					markdown.View(item.Summary, &st.MDOpts).Key("dlgmd:" + item.Key)
				})
			}
		case session.WorkFailed:
			if strings.TrimSpace(item.Error) != "" {
				viewPreviewStatusBox(ts, item.Status, item.Error)
			}
		case session.WorkWaiting:
			viewPreviewStatusBox(ts, item.Status, cmp.Or(strings.TrimSpace(item.Detail), locales.DispatchWaiting()))
		}
		if len(item.Steps) > 0 {
			viewPreviewSection(locales.TaskSectionActivity(), func() { viewPreviewActivity(ts, item) })
		}
	})
}
