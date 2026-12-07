package transcript

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func isExpanded(hub *session.Hub, key string) bool {
	if hub == nil {
		return false
	}
	return hub.ExpandedTools[key]
}

func setExpanded(hub *session.Hub, key string, val bool) {
	if hub != nil {
		hub.ExpandedTools[key] = val
	}
}

func taskStatusLabel(task *gateway.TaskInfo) string {
	isBash := task.Kind == "bash"
	switch task.Status {
	case "running":
		if isBash {
			return "后台命令运行中"
		}
		return "子代理运行中"
	case "queued":
		if isBash {
			return "后台命令排队中"
		}
		return "子代理排队中"
	case "completed":
		if isBash {
			return "后台命令已完成"
		}
		return "子代理已完成"
	case "failed":
		if isBash {
			return "后台命令失败"
		}
		return "子代理失败"
	case "stopped":
		if isBash {
			return "后台命令已停止"
		}
		return "子代理已停止"
	default:
		if isBash {
			return "后台命令 " + task.Status
		}
		return "任务 " + task.Status
	}
}

func taskIndicator(status string) {
	switch status {
	case "running":
		loading.Ring(loading.Options{Size: 12, Color: theme.Cyan})
	case "completed":
		theme.Glyph("check", 13, style.Palette.Success)
	case "failed":
		theme.Glyph("x", 13, theme.DangerSolid)
	default:
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(style.Palette.TextMuted), style.NoShrink(true))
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
	title := fmt.Sprintf("子任务 (%d)", len(tasks))
	if entry.Target != "" && entry.Target != entry.ToolName {
		title = entry.Target
	}
	ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(10),
		style.Background(theme.CodeSurfaceBg),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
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
		ui.Column().Style(style.Width(style.Fill), style.Padding(6, 8), style.Gap(4)).Children(func() {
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
					style.Padding(5, 8),
					style.Radius(6),
					style.Gap(8),
					style.Align(style.Center),
				)
				if canOpen {
					rowEl.Style(style.Cursor(style.CursorPointer), style.Hover(style.Background(theme.HoverBg))).OnClick(func() {
						hub.SelectSession(t.SessionID)
					})
				}
				rowEl.Children(func() {
					taskIndicator(t.Status)
					ui.Text(name).Style(
						style.FontSize(12.5),
						style.FontWeight(500),
						style.TextColor(style.Palette.Text),
						style.NoShrink(true),
					)
					if detail != "" {
						col := style.Palette.TextMuted
						if t.Status == "failed" {
							col = theme.DangerSolid
						}
						ui.Text(detail).Style(
							style.Font(ts.MonoFont),
							style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-0.5) }),
							style.TextColor(col),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						)
					} else {
						ui.Spacer()
					}
					if t.StartedAt > 0 && t.CompletedAt > t.StartedAt {
						ui.Text(session.FormatDurationShort(t.CompletedAt - t.StartedAt)).Style(
							style.Font(ts.MonoFont),
							style.FontSize(11.5),
							style.TextColor(style.Palette.TextMuted),
							style.NoShrink(true),
						)
					}
					if canOpen {
						theme.MutedGlyphFor(rowEl, "chevron-right", 14)
					}
				})
			}
		})
	})
}

func viewEventRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		isDanger := row.EventLevel == "error"
		toneCol := style.Palette.TextMuted
		if isDanger {
			toneCol = theme.DangerSolid
		}
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(6),
			).Children(func() {
				if row.EventBody == "" {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10), style.Padding(2, 0)).Children(func() {
						ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
						ui.Row().Style(style.Align(style.Center), style.Gap(6), style.NoShrink(true)).Children(func() {
							if row.EventTitle != "" {
								ui.Text(row.EventTitle).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(toneCol))
							}
							if row.EventDetail != "" {
								ui.Text(row.EventDetail).Style(style.FontSize(12), style.TextColor(toneCol))
							}
						})
						ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
					})
					return
				}

				key := "evt:" + slot.ID
				open := ui.NewSignal(isExpanded(hub, key))
				cp := ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key(key).
					Label(strings.TrimSpace(row.EventTitle + " " + row.EventDetail)).
					Style(
						style.Width(style.Fill),
						style.Align(style.Center),
						style.Gap(8),
						style.Padding(2, 0),
						style.Cursor(style.CursorPointer),
						style.TextColor(toneCol),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, key, open.Peek())
					})
				if !isDanger {
					tr.Style(style.Hover(style.TextColor(style.Palette.Text)))
				}
				tr.Children(func() {
					ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
					ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MaxWidth(style.Percent(82)), style.MinWidth(0)).Children(func() {
						if row.EventTitle != "" {
							ui.Text(row.EventTitle).Style(style.FontSize(12), style.FontWeight(500), style.NoShrink(true))
						}
						if row.EventDetail != "" {
							ui.Text(row.EventDetail).Style(style.FontSize(12), style.SingleLine(true), style.MinWidth(0))
						}
						theme.MutedGlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14)
					})
					ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
				})
				cp.Panel(func(panel ui.Element) {
					panel.Style(
						style.Width(style.Fill),
						style.Padding(10, 12),
						style.Radius(8),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
					)
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(8)).Children(func() {
						bodyCol := style.Palette.TextMuted
						if isDanger {
							bodyCol = theme.DangerSolid
						}
						ui.Text(clip(row.EventBody, 4000)).Selectable().Style(
							style.FontSize(12.5),
							style.TextColor(bodyCol),
							style.Grow(1),
						)
						if isDanger {
							theme.SmallCopyIconButton(func() {
								mygo.Clipboard.WriteText(row.EventBody)
							}).Key("copyevt:" + slot.ID)
						}
					})
				})
			})
		})
	})
}

func viewAlertRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		isErr := row.EventLevel == "error"
		fg := theme.WarningSolid
		bg := theme.WarningSubtle
		if isErr {
			fg = theme.DangerSolid
			bg = theme.DangerSubtle
		}
		key := "alert:" + slot.ID
		open := ui.NewSignal(isExpanded(hub, key))

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(6),
			).Children(func() {
				cp := ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key(key).
					Label(strings.TrimSpace(row.EventTitle + " " + row.EventDetail)).
					Style(
						style.Width(style.Fill),
						style.Align(style.Center),
						style.Gap(6),
						style.Padding(6, 10),
						style.Radius(8),
						style.Background(bg),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						style.Cursor(style.CursorPointer),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, key, open.Peek())
					})
				tr.Children(func() {
					ui.Text(row.EventTitle).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(fg), style.NoShrink(true))
					if row.EventDetail != "" {
						ui.Text(row.EventDetail).Style(
							style.FontSize(12.5),
							style.TextColor(style.Palette.Text),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						)
					} else {
						ui.Spacer()
					}
					theme.MutedGlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14)
				})
				cp.Panel(func(panel ui.Element) {
					panel.Style(
						style.Width(style.Fill),
						style.Padding(10, 12),
						style.Radius(8),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
					)
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(8)).Children(func() {
						ui.Text(clip(row.EventBody, 4000)).Selectable().Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.TextColor(style.Palette.TextMuted),
							style.Grow(1),
						)
						theme.SmallCopyIconButton(func() {
							mygo.Clipboard.WriteText(row.EventBody)
						}).Key("copyalert:" + slot.ID)
					})
				})
			})
		})
	})
}

func viewExtensionRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		key := "ext:" + slot.ID
		open := ui.NewSignal(isExpanded(hub, key))

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(6),
			).Children(func() {
				cp := ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key(key).
					Label(strings.TrimSpace(row.EventTitle + " " + row.EventDetail)).
					Style(
						style.Width(style.Fill),
						style.Align(style.Center),
						style.Gap(6),
						style.Padding(2, 0),
						style.Cursor(style.CursorPointer),
						style.TextColor(style.Palette.TextMuted),
						style.Hover(style.TextColor(style.Palette.Text)),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, key, open.Peek())
					})
				tr.Children(func() {
					ui.Text(row.EventTitle).Style(style.FontSize(12.5), style.FontWeight(500), style.NoShrink(true))
					ui.Show(func() bool { return !open.Get() && row.EventDetail != "" }, func() {
						ui.Text("· "+row.EventDetail).Style(
							style.FontSize(12.5),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						)
					})
					theme.MutedGlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14)
				})
				cp.Panel(func(panel ui.Element) {
					panel.Style(
						style.Width(style.Fill),
						style.Padding(10, 12),
						style.Radius(8),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
					)
					ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
						if row.EventBody != "" {
							ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
								markdown.View(row.EventBody, &st.MDOpts).Key(slot.ID + ":extmd")
							})
						}
						if len(row.Images) > 0 {
							ui.Row().Style(style.Gap(8)).Children(func() {
								for idx, img := range row.Images {
									if src := st.DecodeInlineImage(fmt.Sprintf("%s:extimg:%d", row.ID, idx), img.Data, img.MimeType); src != nil {
										imgSrc := src
										ui.Image(func() ui.ImageSource { return imgSrc }).Style(style.Height(110), style.Radius(6))
									}
								}
							})
						}
					})
				})
			})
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
			labelCol = theme.DangerSolid
		} else if task.Status == "running" {
			labelCol = theme.Cyan
		}
		canOpen := task.Kind == "agent" && task.SessionID != "" && hub != nil

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(4),
			).Children(func() {
				rowEl := ui.Row().Style(
					style.Width(style.Fill),
					style.Padding(6, 10),
					style.Radius(8),
					style.Background(theme.StatusBarBg),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Align(style.Center),
					style.Gap(8),
				)
				if canOpen {
					rowEl.Style(style.Cursor(style.CursorPointer), style.Hover(style.Background(theme.HoverBg))).OnClick(func() {
						hub.SelectSession(task.SessionID)
					})
				}
				rowEl.Children(func() {
					taskIndicator(task.Status)
					ui.Text(lbl).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(labelCol), style.NoShrink(true))
					if desc != "" {
						ui.Text("· "+desc).Style(
							style.FontSize(12),
							style.TextColor(style.Palette.TextMuted),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						)
					} else {
						ui.Spacer()
					}
					if task.StartedAt > 0 && task.CompletedAt > task.StartedAt {
						ui.Text(session.FormatDurationShort(task.CompletedAt - task.StartedAt)).Style(
							style.Font(ts.MonoFont),
							style.FontSize(11.5),
							style.TextColor(style.Palette.TextMuted),
							style.NoShrink(true),
						)
					}
					if canOpen {
						theme.MutedGlyphFor(rowEl, "chevron-right", 14)
					}
				})
				if task.Status == "failed" && task.Error != "" {
					ui.Text(session.FirstLine(task.Error)).Selectable().Style(
						style.FontSize(12),
						style.TextColor(theme.DangerSolid),
						style.Padding(0, 10),
					)
				}
			})
		})
	})
}

func viewAskRecordRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Padding(10, 14),
				style.Gap(6),
				style.Radius(10),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Text("已回答").Style(style.FontSize(11), style.TextColor(style.Palette.Accent), style.FontWeight(600))
				for idx, item := range row.AskLines {
					line := item
					if len(line.Others) == 0 {
						ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
							ui.Text(line.Question).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Grow(1))
							ui.Text(line.Chosen).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(style.Palette.Text))
						})
						continue
					}
					key := fmt.Sprintf("ask:%s:%d", slot.ID, idx)
					open := ui.NewSignal(isExpanded(hub, key))
					cp := ui.CollapsibleBase(open)
					tr := cp.Trigger.
						Key(key).
						Label(strings.TrimSpace(line.Question + " " + line.Chosen)).
						Style(
							style.Width(style.Fill),
							style.Gap(8),
							style.Align(style.Center),
							style.Cursor(style.CursorPointer),
						).
						OnChange(func() {
							st.HoldPlace()
							setExpanded(hub, key, open.Peek())
						})
					tr.Children(func() {
						ui.Text(line.Question).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Grow(1))
						ui.Text(line.Chosen).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(style.Palette.Text), style.NoShrink(true))
						theme.MutedGlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14)
					})
					cp.Panel(func(panel ui.Element) {
						panel.Style(style.Width(style.Fill), style.Padding(2, 0, 2, 8))
						ui.Text("其他选项：" + strings.Join(line.Others, " · ")).Style(
							style.FontSize(12),
							style.TextColor(style.Palette.TextMuted),
						)
					})
				}
			})
		})
	})
}
