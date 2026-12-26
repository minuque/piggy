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

func workKindIcon(kind session.WorkItemKind) string {
	switch kind {
	case session.WorkTerminal, session.WorkBashTask:
		return "square-terminal"
	case session.WorkDispatch:
		return "clipboard-check"
	default:
		return "bot"
	}
}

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

func viewPreviewHeader(ts *theme.ThemeState, st *State, itemMemo *ui.Memo[session.WorkItem]) {
	item := itemMemo.Peek()
	ui.Row().Style(
		style.Width(style.Fill),
		style.Gap(theme.Space3),
		style.Padding(theme.Space4, theme.Space4, 0, theme.Space5),
		style.NoShrink(true),
	).Children(func() {
		ui.Box().Style(style.NoShrink(true), style.Padding(theme.SpaceHalf, 0)).Children(func() {
			theme.StaticIcon(workKindIcon(item.Kind), theme.IconLG, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextLG))
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2)).Children(func() {
				kit.CutTip(ui.Text(item.Title).Style(
					theme.Text(theme.TextLG),
					style.FontWeight(theme.WeightSemibold),
					style.TextColor(style.Palette.Text),
					style.SingleLine(true),
					style.MinWidth(0),
				))
				if label := workStatusLabel(item.Status); label != "" {
					fg, bg := workStatusTone(item.Status)
					kit.Tag(label, fg, bg)
				}
			})
			viewPreviewMetaLine(ts, st, itemMemo)
		})
		theme.SmallIconButton("x", locales.CommonClose()).
			Key("task-preview-close").
			AutoFocus().
			OnClick(func() { st.taskPreview.open.Set(false) })
	})
}

func viewPreviewMetaLine(ts *theme.ThemeState, st *State, itemMemo *ui.Memo[session.WorkItem]) {
	item := itemMemo.Peek()
	muted := func(text ui.Element) ui.Element {
		return text.Style(
			style.Font(ts.BodyFont),
			theme.Text(theme.TextSM),
			style.TextColor(style.Palette.TextMuted),
			style.FontFeatures("tnum"),
			style.NoShrink(true),
		)
	}
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space2), style.Wrap(true)).Children(func() {
		muted(ui.Text(workKindLabel(item.Kind)))
		dur := func() string {
			it := itemMemo.Get()
			var nowMs int64
			if it.Status == session.WorkRunning || it.Status == session.WorkWaiting {
				nowMs = st.ClockSig.Get()
			}
			return workDurationText(it, nowMs)
		}
		ui.Show(func() bool { return dur() != "" }, func() {
			muted(ui.Text("·"))
			muted(ui.Text(dur))
		})
		if item.Model != nil && (item.Model.Provider != "" || item.Model.ID != "") {
			muted(ui.Text("·"))
			ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space1), style.NoShrink(true)).Children(func() {
				theme.ModelLogo(item.Model.Provider, item.Model.ID, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				muted(ui.Text(strings.TrimSpace(item.ModelName + " " + formatThinkingEffort(item.ThinkingLevel))))
			})
		}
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
			theme.StaticIcon(icon, theme.IconMD, fg).Style(theme.TextIcon(theme.TextMD))
		})
		ui.Text(text).Selectable().Style(
			style.Font(ts.BodyFont),
			theme.Text(theme.TextMD),
			style.TextColor(style.Palette.Text),
			style.Grow(1),
			style.MinWidth(0),
		)
	})
}

func viewPreviewActivity(item session.WorkItem) {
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
							style.Top(theme.Space5),
							style.Bottom(-theme.Space2),
							style.Width(1),
							style.Background(style.Palette.Border),
						)
					}
					ui.Box().Style(
						style.Width(style.Fill),
						style.Height(theme.Space5),
						style.Align(style.Center),
						style.Justify(style.Center),
					).Children(func() {
						if current {
							icon, col := workStatusIcon(item.Status)
							theme.StaticIcon(icon, theme.IconMD, col).Style(theme.TextIcon(theme.TextMD))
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

func viewPreviewAgentBody(ts *theme.ThemeState, st *State, key string, item session.WorkItem) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space4)).Children(func() {
		switch item.Status {
		case session.WorkDone:
			if strings.TrimSpace(item.Summary) != "" {
				viewPreviewSection(locales.TaskSectionResult(), func() {
					ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
						markdown.View(item.Summary, &st.MDOpts).Key("dlgmd:" + key)
					})
				})
			}
		case session.WorkFailed:
			if strings.TrimSpace(item.Error) != "" {
				viewPreviewStatusBox(ts, item.Status, item.Error)
			}
		case session.WorkWaiting:
			viewPreviewStatusBox(ts, item.Status, cmp.Or(strings.TrimSpace(item.Detail), locales.DispatchWaiting()))
		}
		if strings.TrimSpace(item.Prompt) != "" {
			viewPreviewSection(locales.TaskSectionPrompt(), func() {
				ui.Text(item.Prompt).Selectable().Style(
					theme.Text(theme.TextMD),
					style.TextColor(style.Palette.Text),
				)
			})
		}
		if len(item.Steps) > 0 {
			viewPreviewSection(locales.TaskSectionActivity(), func() { viewPreviewActivity(item) })
		}
	})
}
