package transcript

import (
	"encoding/json"
	"fmt"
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

func taskStatusLabel(task *gateway.TaskInfo) string {
	isBash := task.Kind == "bash"
	switch task.Status {
	case "running":
		if isBash {
			return locales.TaskBgRunning()
		}
		return locales.TaskAgentRunning()
	case "queued":
		if isBash {
			return locales.TaskBgQueued()
		}
		return locales.TaskAgentQueued()
	case "completed":
		if isBash {
			return locales.TaskBgDone()
		}
		return locales.TaskAgentDone()
	case "failed":
		if isBash {
			return locales.TaskBgFailed()
		}
		return locales.TaskAgentFailed()
	case "stopped":
		if isBash {
			return locales.TaskBgStopped()
		}
		return locales.TaskAgentStopped()
	default:
		if isBash {
			return locales.TaskBgStatus(task.Status)
		}
		return locales.TaskStatus(task.Status)
	}
}

func taskIndicator(status string) {
	switch status {
	case "running":
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(theme.RadiusFull), style.Background(theme.Cyan), style.NoShrink(true))
	case "completed":
		theme.StaticIcon("check", 14, style.Palette.Success)
	case "failed":
		theme.StaticIcon("x", 14, style.Palette.Danger)
	default:
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(theme.RadiusFull), style.Background(style.Palette.TextMuted), style.NoShrink(true))
	}
}

func taskDetailText(task gateway.TaskInfo) string {
	if task.Error != "" {
		return session.FirstLine(task.Error)
	}
	if task.Kind == "agent" {
		if task.Summary != "" {
			return session.FirstLine(task.Summary)
		}
		if len(task.Steps) > 0 {
			return session.FirstLine(task.Steps[len(task.Steps)-1])
		}
		return session.FirstLine(task.Prompt)
	}
	if task.Output != "" {
		return session.FirstLine(task.Output)
	}
	return session.FirstLine(task.Command)
}

func toolTasksFromDetails(raw json.RawMessage) []gateway.TaskInfo {
	if len(raw) == 0 {
		return nil
	}
	var payload struct {
		Tasks []gateway.TaskInfo `json:"tasks"`
	}
	if json.Unmarshal(raw, &payload) != nil || len(payload.Tasks) == 0 {
		return nil
	}
	return payload.Tasks
}

func viewToolTaskCard(ts *theme.ThemeState, hub *session.Hub, key string, entry *session.ToolCallEntry, tasks []gateway.TaskInfo) {
	title := locales.TaskSubtasks(len(tasks))
	if entry.Target != "" && entry.Target != entry.ToolName {
		title = entry.Target
	}
	ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(theme.RadiusSM),
		style.Background(theme.CodeSurfaceBg),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Overflow(style.Clip),
	).Children(func() {
		viewCodeCardHeader(ts, key, title, func() {
			var b strings.Builder
			for i, t := range tasks {
				if i > 0 {
					b.WriteByte('\n')
				}
				name := t.Description
				if name == "" {
					name = t.Command
				}
				b.WriteString(fmt.Sprintf("[%s] %s", t.Status, name))
				if detail := taskDetailText(t); detail != "" {
					b.WriteString(" - " + detail)
				}
			}
			mygo.Clipboard.WriteText(b.String())
		})
		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space2), style.Gap(theme.Space1)).Children(func() {
			for idx, item := range tasks {
				t := item
				name := t.Description
				if name == "" {
					name = t.Command
				}
				if name == "" {
					name = t.ID
				}
				detail := taskDetailText(t)
				canOpen := t.Kind == "agent" && t.SessionID != "" && hub != nil
				rowEl := ui.Row().Key(fmt.Sprintf("subtask:%s:%d", key, idx)).Style(
					style.Width(style.Fill),
					style.Padding(theme.Space1, theme.Space2),
					style.Radius(theme.RadiusSM),
					style.Gap(theme.Space2),
					style.Align(style.Center),
				)
				if canOpen {
					rowEl.Style(style.Cursor(style.CursorPointer), style.Hover(style.Background(theme.HoverBg))).OnClick(func() {
						hub.SelectSession(t.SessionID)
					})
				}
				rowEl.Children(func() {
					taskIndicator(t.Status)
					running := t.Status == "running"
					kit.RollText(name, running,
						theme.Text(theme.TextMD),
						style.FontWeight(500),
						style.When(!running, style.TextColor(style.Palette.Text)),
						style.NoShrink(true),
					).Style(style.NoShrink(true), kit.WidthTransition(), style.When(running, style.TextColor(style.Palette.TextMuted)))
					if detail != "" {
						col := style.Palette.TextMuted
						if t.Status == "failed" {
							col = style.Palette.Danger
						}
						kit.CutTip(ui.Text(detail).Style(
							style.Font(ts.BodyFont),
							style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-0.5) }),
							style.TextColor(col),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						))
					} else {
						ui.Spacer()
					}
					if t.StartedAt > 0 && t.CompletedAt > t.StartedAt {
						ui.Text(session.FormatDurationShort(t.CompletedAt-t.StartedAt)).Style(
							style.Font(ts.BodyFont),
							theme.Text(theme.TextSM),
							style.TextColor(style.Palette.TextMuted),
							style.NoShrink(true),
						)
					}
					if canOpen {
						theme.StaticIconFor(rowEl, "chevron-right", 14, style.Palette.TextMuted, style.Palette.Text)
					}
				})
			}
		})
	})
}

func viewTaskRow(ts *theme.ThemeState, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		if row.Item == nil || row.Item.Task == nil {
			return
		}
		task := row.Item.Task
		desc := task.Description
		if desc == "" {
			desc = task.Command
		}
		if desc == "" {
			desc = task.ID
		}
		lbl := taskStatusLabel(task)
		labelCol := style.Palette.TextMuted
		if task.Status == "failed" {
			labelCol = style.Palette.Danger
		}
		canOpen := task.Kind == "agent" && task.SessionID != "" && hub != nil

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(theme.Space1),
			).Children(func() {
				rowEl := ui.Row().Style(
					style.Width(style.Fill),
					style.Padding(theme.Space2, theme.Space3),
					style.Radius(theme.RadiusMD),
					style.Background(theme.StatusBarBg),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Align(style.Center),
					style.Gap(theme.Space2),
				)
				if canOpen {
					rowEl.Style(style.Cursor(style.CursorPointer), style.Hover(style.Background(theme.HoverBg))).OnClick(func() {
						hub.SelectSession(task.SessionID)
					})
				}
				rowEl.Children(func() {
					taskIndicator(task.Status)
					running := task.Status == "running"
					kit.RollText(lbl, running, theme.Text(theme.TextSM), style.FontWeight(500), style.When(!running, style.TextColor(labelCol)), style.NoShrink(true)).
						Style(style.NoShrink(true), kit.WidthTransition(), style.When(running, style.TextColor(style.Palette.TextMuted)))
					if desc != "" {
						kit.CutTip(ui.Text("· "+desc).Style(
							theme.Text(theme.TextSM),
							style.TextColor(style.Palette.TextMuted),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						))
					} else {
						ui.Spacer()
					}
					if task.StartedAt > 0 && task.CompletedAt > task.StartedAt {
						ui.Text(session.FormatDurationShort(task.CompletedAt-task.StartedAt)).Style(
							style.Font(ts.BodyFont),
							theme.Text(theme.TextSM),
							style.TextColor(style.Palette.TextMuted),
							style.NoShrink(true),
						)
					}
					if canOpen {
						theme.StaticIconFor(rowEl, "chevron-right", 14, style.Palette.TextMuted, style.Palette.Text)
					}
				})
				if task.Status == "failed" && task.Error != "" {
					ui.Text(session.FirstLine(task.Error)).Selectable().Style(
						theme.Text(theme.TextSM),
						style.TextColor(style.Palette.Danger),
						style.Padding(0, theme.Space3),
					)
				}
			})
		})
	})
}
