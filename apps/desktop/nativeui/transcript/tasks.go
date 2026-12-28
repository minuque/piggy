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

func taskIndicator(status string) {
	switch status {
	case "running":
		theme.StaticIcon("circle-dashed", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
	case "completed":
		theme.StaticIcon("check", theme.IconMD, style.Palette.Success).Style(theme.TextIcon(theme.TextMD))
	case "failed":
		theme.StaticIcon("x", theme.IconMD, style.Palette.Danger).Style(theme.TextIcon(theme.TextMD))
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
						style.FontSize(ts.ProcessSize),
						style.FontWeight(theme.WeightMedium),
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
							style.FontSize(func() float32 { return max(10, ts.ProcessSize()-1) }),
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
							style.FontFeatures("tnum"),
							style.NoShrink(true),
						)
					}
					if canOpen {
						theme.StaticIconFor(rowEl, "chevron-right", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextMD))
					}
				})
			}
		})
	})
}

func viewTaskRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Column().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
		).Children(func() {
			ui.Show(func() bool {
				row := slot.Row.Get()
				return row.Item != nil && row.Item.Task != nil
			}, func() {
				ui.Column().Key("taskbox:"+slot.ID).Style(
					style.Width(style.Fill),
					style.Radius(theme.RadiusMD),
					style.BorderWidth(1),
					style.BorderColor(style.Palette.Border),
					style.Overflow(style.Clip),
				).Children(func() {
					viewTaskBoxRow(ts, st, hub, "task:"+slot.ID, func() session.WorkItem {
						row := slot.Row.Get()
						if row.Item == nil || row.Item.Task == nil {
							return session.WorkItem{}
						}
						return session.BashTaskWorkItem(row.Item.Task)
					})
				})
			})
		})
	})
}
