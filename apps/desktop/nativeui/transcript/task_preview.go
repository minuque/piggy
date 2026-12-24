package transcript

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type taskPreviewState struct {
	open    *ui.Signal[bool]
	item    *ui.Signal[session.WorkItem]
	refresh func() session.WorkItem
}

func newTaskPreviewState() taskPreviewState {
	return taskPreviewState{
		open: ui.NewSignal(false),
		item: ui.NewSignalFunc(session.WorkItem{}, nil),
	}
}

func (s *State) openTaskPreview(item session.WorkItem, refresh func() session.WorkItem, trigger ui.Element) {
	if trigger != (ui.Element{}) {
		trigger.Focus()
	}
	s.taskPreview.refresh = refresh
	s.taskPreview.item.Set(item)
	s.taskPreview.open.Set(true)
}

func (s *State) PreviewWork(hub *session.Hub, item session.WorkItem) {
	refresh := func() session.WorkItem {
		switch item.Kind {
		case session.WorkSubagent:
			return session.SubagentWorkItem(hub, session.SubagentSubject{SessionID: item.SessionID, Name: item.Title}, item.Title, item.Prompt, item.Summary, item.StartedAt)
		case session.WorkDispatch:
			return session.DispatchWorkItem(hub, session.DispatchSubject{TaskID: item.TaskID, SessionID: item.SessionID, Title: item.Title}, item.Title, item.Prompt, item.StartedAt)
		case session.WorkTerminal:
			return session.TerminalWorkItem(session.TerminalSubject{TerminalID: item.TerminalID, Title: item.Title, Command: item.Command, Status: "running", Ports: item.Ports}, s.readTermSnap, item.StartedAt)
		default:
			return item
		}
	}
	s.openTaskPreview(refresh(), refresh, ui.Element{})
}

func sameWorkItemFull(a, b session.WorkItem) bool {
	return a.Kind == b.Kind &&
		a.Key == b.Key &&
		a.ID == b.ID &&
		a.SessionID == b.SessionID &&
		a.TerminalID == b.TerminalID &&
		a.TaskID == b.TaskID &&
		a.Title == b.Title &&
		a.Status == b.Status &&
		a.Detail == b.Detail &&
		a.Error == b.Error &&
		a.Summary == b.Summary &&
		a.Prompt == b.Prompt &&
		a.Command == b.Command &&
		a.Output == b.Output &&
		a.ThinkingLevel == b.ThinkingLevel &&
		a.ModelName == b.ModelName &&
		a.CanStop == b.CanStop &&
		a.Closed == b.Closed &&
		a.StartedAt == b.StartedAt &&
		a.UpdatedAt == b.UpdatedAt &&
		a.EndedAt == b.EndedAt &&
		modelRefEqual(a.Model, b.Model) &&
		slices.Equal(a.Ports, b.Ports) &&
		slices.Equal(a.Steps, b.Steps)
}

func (s *State) currentPreviewItem() session.WorkItem {
	s.taskRev.Get()
	fallback := s.taskPreview.item.Get()
	if s.taskPreview.refresh != nil {
		return s.taskPreview.refresh()
	}
	return fallback
}

func (s *State) stopWorkItem(hub *session.Hub, item session.WorkItem) {
	if !item.CanStop {
		return
	}
	switch item.Kind {
	case session.WorkSubagent, session.WorkDispatch:
		if hub != nil && item.SessionID != "" {
			hub.StopBackgroundSession(item.SessionID)
		}
	case session.WorkTerminal:
		if s.StopTerminal != nil && item.TerminalID != "" {
			s.StopTerminal(item.TerminalID)
		}
	case session.WorkBashTask:
		if hub != nil && item.TaskID != "" {
			hub.StopTask(hub.ActiveSessionID, item.TaskID)
		}
	}
}

func (s *State) openPortURL(port int) {
	if port <= 0 {
		return
	}
	url := fmt.Sprintf("http://localhost:%d", port)
	if s.OpenURL != nil {
		s.OpenURL(url)
		return
	}
	if s.openExternal != nil {
		s.openExternal(url)
	}
}

func workKindLabel(kind session.WorkItemKind) string {
	switch kind {
	case session.WorkSubagent:
		return locales.TaskKindSubagent()
	case session.WorkDispatch:
		return locales.TaskKindDispatch()
	case session.WorkTerminal:
		return locales.TaskKindTerminal()
	case session.WorkBashTask:
		return locales.TaskKindBash()
	default:
		return ""
	}
}

func workStatusIcon(status session.WorkItemStatus) (string, style.Color) {
	switch status {
	case session.WorkRunning:
		return "circle-dashed", theme.Cyan
	case session.WorkDone:
		return "check", style.Palette.Success
	case session.WorkFailed:
		return "circle-alert", style.Palette.Danger
	case session.WorkWaiting:
		return "message-circle-question", style.Palette.Warning
	case session.WorkStopped:
		return "square", style.Palette.TextMuted
	default:
		return "circle-dashed", style.Palette.TextMuted
	}
}

func workStatusLabel(status session.WorkItemStatus) string {
	switch status {
	case session.WorkRunning:
		return locales.SubagentGroupRunning()
	case session.WorkWaiting:
		return locales.DispatchWaiting()
	case session.WorkDone:
		return locales.SubagentGroupDone()
	case session.WorkFailed:
		return locales.SubagentGroupFailed()
	case session.WorkStopped:
		return locales.SubagentStopped()
	default:
		return ""
	}
}

func workDurationText(item session.WorkItem, nowMs int64) string {
	if (item.Status == session.WorkRunning || item.Status == session.WorkWaiting) && item.StartedAt > 0 {
		return formatElapsedSec(max(int64(0), nowMs-item.StartedAt))
	}
	if item.StartedAt > 0 && item.EndedAt > item.StartedAt {
		return session.FormatDurationShort(item.EndedAt - item.StartedAt)
	}
	if item.StartedAt > 0 && item.UpdatedAt > item.StartedAt && item.Status != session.WorkRunning && item.Status != session.WorkWaiting {
		return session.FormatDurationShort(item.UpdatedAt - item.StartedAt)
	}
	return ""
}

func viewPreviewMetaLine(ts *theme.ThemeState, st *State, itemMemo *ui.Memo[session.WorkItem]) {
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space2), style.Wrap(true)).Children(func() {
		item := itemMemo.Peek()
		if item.Model != nil && (item.Model.Provider != "" || item.Model.ID != "") {
			theme.ModelLogo(item.Model.Provider, item.Model.ID, 14)
			ui.Text(item.ModelName).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
			if eff := formatThinkingEffort(item.ThinkingLevel); eff != "" {
				ui.Text(eff).Style(
					theme.Text(theme.TextSM),
					style.TextColor(style.Palette.TextMuted),
					style.NoShrink(true),
				)
			}
			ui.Text("·").Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
		}
		stCol := style.Palette.TextMuted
		if item.Status == session.WorkFailed {
			stCol = style.Palette.Danger
		} else if item.Status == session.WorkWaiting {
			stCol = style.Palette.Warning
		}
		ui.Text(workStatusLabel(item.Status)).Style(theme.Text(theme.TextSM), style.TextColor(stCol), style.NoShrink(true))
		dur := func() string {
			it := itemMemo.Get()
			var nowMs int64
			if it.Status == session.WorkRunning || it.Status == session.WorkWaiting {
				nowMs = st.ClockSig.Get()
			}
			return workDurationText(it, nowMs)
		}
		ui.Show(func() bool { return dur() != "" }, func() {
			ui.Text("·").Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
			ui.Text(dur).Style(
				style.Font(ts.BodyFont),
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.FontFeatures("tnum"),
				style.NoShrink(true),
			)
		})
	})
}

func viewModelMetaLine(ts *theme.ThemeState, item session.WorkItem, nowMs int64) {
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space2), style.Wrap(true)).Children(func() {
		if item.Model != nil && (item.Model.Provider != "" || item.Model.ID != "") {
			theme.ModelLogo(item.Model.Provider, item.Model.ID, 14)
			ui.Text(item.ModelName).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
			if eff := formatThinkingEffort(item.ThinkingLevel); eff != "" {
				ui.Text(eff).Style(
					theme.Text(theme.TextSM),
					style.TextColor(style.Palette.TextMuted),
					style.NoShrink(true),
				)
			}
			ui.Text("·").Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
		}
		stCol := style.Palette.TextMuted
		if item.Status == session.WorkFailed {
			stCol = style.Palette.Danger
		} else if item.Status == session.WorkWaiting {
			stCol = style.Palette.Warning
		}
		ui.Text(workStatusLabel(item.Status)).Style(theme.Text(theme.TextSM), style.TextColor(stCol), style.NoShrink(true))
		if dur := workDurationText(item, nowMs); dur != "" {
			ui.Text("·").Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
			ui.Text(dur).Style(
				style.Font(ts.BodyFont),
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.FontFeatures("tnum"),
				style.NoShrink(true),
			)
		}
	})
}

func viewPreviewSection(title string, body func()) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
		ui.Text(title).Style(
			theme.Text(theme.TextSM),
			style.FontWeight(500),
			style.TextColor(style.Palette.TextMuted),
		)
		body()
	})
}

func viewPreviewStatusBox(ts *theme.ThemeState, text string, tone style.Color) {
	ui.Box().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2, theme.Space3),
		style.Radius(theme.RadiusMD),
		style.BorderWidth(1),
		style.BorderColor(tone.Alpha(0.4)),
	).Children(func() {
		ui.Text(text).Selectable().Style(
			style.Font(ts.BodyFont),
			theme.Text(theme.TextMD),
			style.TextColor(tone),
		)
	})
}

func viewPreviewTerminalBody(ts *theme.ThemeState, item session.WorkItem) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		if item.Status == session.WorkFailed && strings.TrimSpace(item.Error) != "" {
			viewPreviewStatusBox(ts, item.Error, style.Palette.Danger)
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
				viewPreviewSection(locales.TaskSectionError(), func() {
					viewPreviewStatusBox(ts, item.Error, style.Palette.Danger)
				})
			}
		case session.WorkWaiting:
			msg := cmp.Or(strings.TrimSpace(item.Detail), locales.DispatchWaiting())
			viewPreviewSection(locales.TaskSectionWaiting(), func() {
				viewPreviewStatusBox(ts, msg, style.Palette.Warning)
			})
		}
		if len(item.Steps) > 0 {
			viewPreviewSection(locales.TaskSectionActivity(), func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
					for _, step := range item.Steps {
						ui.Text(step).Selectable().Style(
							theme.Text(theme.TextMD),
							style.TextColor(style.Palette.TextMuted),
						)
					}
				})
			})
		}
		if strings.TrimSpace(item.Prompt) != "" {
			viewPreviewSection(locales.TaskSectionPrompt(), func() {
				ui.Text(item.Prompt).Selectable().Style(
					theme.Text(theme.TextMD),
					style.TextColor(style.Palette.Text),
				)
			})
		}
	})
}

func viewTaskPreviewDialog(ts *theme.ThemeState, st *State, hub *session.Hub) {
	c := ui.Current()
	size := c.Size()
	ui.DialogBase(st.taskPreview.open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			style.Background(theme.Scrim),
			style.Padding(theme.Space6),
			style.Align(style.Center),
			style.Justify(style.Center),
		)
		panel.Key("task-preview-dialog").
			Label(func() string { return st.currentPreviewItem().Title }).
			Style(
				theme.DialogSurface(),
				style.Background(style.Palette.Background),
				style.Direction(style.Vertical),
				style.Dynamic(func() style.Attr {
					sz := size.Get()
					wRoom := max(sz.Width-theme.Space10, 0)
					hRoom := max(sz.Height-theme.Space10, 0)
					return style.Of(
						style.Width(min(600, wRoom)),
						style.MaxHeight(min(560, hRoom)),
					)
				}),
			)
		panel.Children(func() {
			itemMemo := ui.NewMemoFunc(st.currentPreviewItem, sameWorkItemFull)
			ui.Dynamic(func() {
				item := itemMemo.Get()
				icon, iconCol := workStatusIcon(item.Status)
				ui.Column().Style(
					style.Width(style.Fill),
					style.Padding(theme.Space4, theme.Space4, theme.Space3, theme.Space4),
					style.Gap(theme.Space1),
					style.BorderWidth(0, 0, 1, 0),
					style.BorderColor(theme.BorderSubtle),
				).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2)).Children(func() {
						theme.StaticIcon(icon, 14, iconCol)
						ui.Text(item.Title).Style(
							theme.Text(theme.TextLG),
							style.FontWeight(500),
							style.TextColor(theme.TextStrong),
							style.SingleLine(true),
							style.MinWidth(0),
						)
						ui.Text(workKindLabel(item.Kind)).Style(
							theme.Text(theme.TextSM),
							style.TextColor(style.Palette.TextMuted),
							style.NoShrink(true),
						)
						ui.Spacer()
						theme.SmallIconButton("x", locales.CommonClose()).
							Key("task-preview-close").
							AutoFocus().
							OnClick(func() { st.taskPreview.open.Set(false) })
					})
					ui.Box().Style(style.Padding(0, 0, 0, theme.Space5+theme.SpaceHalf)).Children(func() {
						viewPreviewMetaLine(ts, st, itemMemo)
					})
				})

				ui.ScrollView().Key("task-preview-scroll").Style(
					style.Width(style.Fill),
					style.Grow(1),
					style.MinHeight(0),
				).Children(func() {
					ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space4)).Children(func() {
						if item.Kind == session.WorkTerminal || item.Kind == session.WorkBashTask {
							viewPreviewTerminalBody(ts, item)
						} else {
							viewPreviewAgentBody(ts, st, item.Key, item)
						}
					})
				})

				hasStop := item.Status == session.WorkRunning && item.CanStop
				canOpenTerm := item.Kind == session.WorkTerminal && item.TerminalID != "" && st.HasTerminal != nil && st.HasTerminal(item.TerminalID) && st.OnOpenTerminal != nil
				canOpenSes := item.Kind != session.WorkTerminal && item.SessionID != "" && st.OnOpenSession != nil
				if hasStop || canOpenTerm || canOpenSes {
					ui.Row().Style(
						style.Width(style.Fill),
						style.Justify(style.End),
						style.Gap(theme.Space2),
						style.Padding(theme.Space3, theme.Space4),
						style.BorderWidth(1, 0, 0, 0),
						style.BorderColor(theme.BorderSubtle),
					).Children(func() {
						if hasStop {
							kit.SmallButton(kit.ButtonSecondary, locales.ComposerStop()).
								Key("task-preview-stop").
								OnClick(func() {
									st.stopWorkItem(hub, item)
								})
						}
						if canOpenTerm {
							kit.SmallButton(kit.ButtonSecondary, locales.TerminalOpenPanel()).
								Key("task-preview-open-term").
								OnClick(func() {
									st.taskPreview.open.Set(false)
									st.OnOpenTerminal(item.TerminalID)
								})
						} else if canOpenSes {
							lbl := locales.TaskOpenSession()
							if item.Status == session.WorkWaiting {
								lbl = locales.TaskGoConfirm()
							}
							kit.SmallButton(kit.ButtonSecondary, lbl).
								Key("task-preview-open-session").
								OnClick(func() {
									st.taskPreview.open.Set(false)
									st.OnOpenSession(item.SessionID)
								})
						}
					})
				}
			})
		})
	})
}

func viewReportPreviewLine(ts *theme.ThemeState, st *State, hub *session.Hub, slotID string, row session.TimelineRow) {
	icon := "clipboard-check"
	tone := style.Color{}
	if row.Subagent != nil {
		icon = "bot"
	}
	if row.EventLevel == "error" {
		icon = "circle-alert"
		tone = style.Palette.Danger
	}
	resolve := func() session.WorkItem {
		var it session.WorkItem
		if row.Subagent != nil {
			it = session.SubagentWorkItem(hub, *row.Subagent, row.EventTitle, "", row.EventBody, row.Timestamp)
		} else if row.Dispatch != nil {
			it = session.DispatchWorkItem(hub, *row.Dispatch, row.EventTitle, "", row.Timestamp)
		}
		if it.Summary == "" && it.Status == session.WorkDone && row.EventBody != "" {
			it.Summary = row.EventBody
		}
		if it.Error == "" && it.Status == session.WorkFailed && row.EventBody != "" {
			it.Error = row.EventBody
		}
		return it
	}
	viewNoticeSlot(ts, func() {
		var btn ui.Element
		iconCol, iconHover := style.Palette.TextMuted, style.Palette.Text
		if tone.IsSet() {
			iconCol, iconHover = tone, style.Color{}
		}
		btn = ui.ButtonBase().
			Key("report:"+slotID).
			Label(strings.TrimSpace(row.EventTitle+" "+row.EventDetail)).
			Style(
				style.Width(style.Fill),
				style.Align(style.Center),
				style.Justify(style.Start),
				style.Gap(theme.Space2),
				style.Padding(theme.SpaceHalf, 0),
				style.TextColor(style.Palette.TextMuted),
				style.Cursor(style.CursorPointer),
				style.Hover(style.TextColor(style.Palette.Text)),
			).
			OnClick(func() {
				st.openTaskPreview(resolve(), resolve, btn)
			})
		btn.Children(func() {
			theme.StaticIconFor(btn, icon, 14, iconCol, iconHover)
			ui.Text(row.EventTitle).Style(style.FontSize(ts.ProcessSize), style.FontWeight(500), style.NoShrink(true))
			if row.EventDetail != "" {
				kit.CutTip(ui.Text("· "+row.EventDetail).Style(style.FontSize(ts.ProcessSize), style.SingleLine(true), style.MinWidth(0)))
			}
			viewCountBadge(ts, row.Count)
		})
	})
}

func modelRefForTooltip(item session.WorkItem) (provider, id, effort string) {
	if item.Model != nil {
		provider = item.Model.Provider
		id = item.Model.ID
	}
	effort = formatThinkingEffort(item.ThinkingLevel)
	return provider, id, effort
}
