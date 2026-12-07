package transcript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewToolGroupSlot(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	open := ui.NewSignal(hub.ExpandedTools[slot.ID])

	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Column().Style(
			style.MaxWidth(func() style.Length { return style.Px(ts.ChatWidth.Get()) }),
			style.Width(style.Fill),
			style.Gap(6),
		).Children(func() {
			cp := ui.CollapsibleBase(open)
			tr := cp.Trigger.
				Key("grp:" + slot.ID).
				Label(func() string {
					row := slot.Row.Get()
					headerText := row.SummaryLabel
					if row.Live && row.RunningLabel != "" {
						headerText = row.RunningLabel
					}
					ariaParts := []string{headerText}
					if row.Added > 0 {
						ariaParts = append(ariaParts, fmt.Sprintf("+%d", row.Added))
					}
					if row.Removed > 0 {
						ariaParts = append(ariaParts, fmt.Sprintf("-%d", row.Removed))
					}
					if row.FailCount > 0 {
						ariaParts = append(ariaParts, fmt.Sprintf("%d 项失败", row.FailCount))
					}
					if row.ElapsedMs > 0 {
						ariaParts = append(ariaParts, session.FormatDurationShort(row.ElapsedMs))
					}
					return strings.Join(ariaParts, " ")
				}).
				Style(
					style.AlignSelf(style.Start),
					style.Align(style.Center),
					style.Gap(6),
					style.Padding(3, 6, 3, 0),
					style.Radius(6),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
				).
				OnChange(func() {
					st.HoldPlace()
					hub.ExpandedTools[slot.ID] = open.Peek()
				})
			tr.Children(func() {
				theme.GlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14, func() style.Color { return style.Palette.TextMuted })
				ui.Show(func() bool { return slot.Row.Get().Live }, func() {
					ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(theme.Cyan))
				})
				ui.Text(func() string {
					row := slot.Row.Get()
					if row.Live && row.RunningLabel != "" {
						return row.RunningLabel
					}
					return row.SummaryLabel
				}).Style(style.FontSize(func() float32 { return ts.FontPx(12.5) }), style.TextColor(style.Palette.TextMuted))
				ui.Show(func() bool { return slot.Row.Get().Added > 0 }, func() {
					ui.Text(func() string { return fmt.Sprintf("+%d", slot.Row.Get().Added) }).Style(style.FontSize(12), style.TextColor(style.Palette.Success))
				})
				ui.Show(func() bool { return slot.Row.Get().Removed > 0 }, func() {
					ui.Text(func() string { return fmt.Sprintf("-%d", slot.Row.Get().Removed) }).Style(style.FontSize(12), style.TextColor(theme.DangerSolid))
				})
				ui.Show(func() bool { return slot.Row.Get().FailCount > 0 }, func() {
					ui.Text(func() string { return fmt.Sprintf("%d 项失败", slot.Row.Get().FailCount) }).Style(style.FontSize(12), style.TextColor(theme.DangerSolid))
				})
				ui.Show(func() bool { return slot.Row.Get().ElapsedMs > 0 }, func() {
					ui.Text(func() string { return session.FormatDurationShort(slot.Row.Get().ElapsedMs) }).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				})
			})

			cp.Panel(func(panel ui.Element) {
				panel.Style(style.Width(style.Fill))
				ui.Dynamic(func() {
					row := slot.Row.Get()
					if isThinkingOnlySteps(row.Steps) {
						ui.Column().Style(style.Width(style.Fill), style.Padding(2, 0, 4, 6), style.Gap(8)).Children(func() {
							for _, step := range row.Steps {
								if strings.TrimSpace(step.Thinking) != "" {
									viewThoughtQuote(ts, step.Thinking)
								}
							}
						})
						return
					}
					ui.Column().Style(style.Width(style.Fill), style.Padding(4, 0, 2, 20), style.Gap(4)).Children(func() {
						for idx, step := range row.Steps {
							if step.Kind == "thinking" {
								viewThoughtStep(ts, st, hub, fmt.Sprintf("%s:th:%d", row.ID, idx), step)
							} else if step.Tool != nil {
								viewToolStep(ts, st, hub, fmt.Sprintf("%s:tl:%d", row.ID, idx), step.Tool)
							}
						}
					})
				})
			})
		})
	})
}

func isThinkingOnlySteps(steps []session.ToolStep) bool {
	if len(steps) == 0 {
		return false
	}
	for _, step := range steps {
		if step.Kind != "thinking" || step.Tool != nil {
			return false
		}
	}
	return true
}

func viewThoughtQuote(ts *theme.ThemeState, text string) {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(12)).Children(func() {
		ui.Box().Style(style.Width(2), style.Radius(1), style.Background(style.Palette.Border), style.NoShrink(true))
		ui.Text(text).Selectable().Style(
			style.FontSize(func() float32 { return ts.FontPx(12.5) }),
			style.TextColor(style.Palette.TextMuted),
			style.Grow(1),
		)
	})
}

func viewThoughtStep(ts *theme.ThemeState, st *State, hub *session.Hub, key string, step session.ToolStep) {
	open := ui.NewSignal(hub.ExpandedThinking[key])
	cp := ui.CollapsibleBase(open)
	tr := cp.Trigger.
		Key("th:" + key).
		Style(
			style.AlignSelf(style.Start),
			style.Align(style.Center),
			style.Gap(6),
			style.Padding(2, 6, 2, 0),
			style.Radius(5),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
		).
		OnChange(func() {
			st.HoldPlace()
			hub.ExpandedThinking[key] = open.Peek()
		})
	tr.Children(func() {
		lbl := "思考过程"
		if step.Streaming {
			lbl = "正在思考…"
		}
		theme.GlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14, func() style.Color { return style.Palette.TextMuted })
		ui.Text(lbl).Style(
			style.FontSize(func() float32 { return ts.FontPx(12.5) }),
			style.TextColor(style.Palette.TextMuted),
			style.FontWeight(500),
		)
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(2, 0, 2, 6))
		viewThoughtQuote(ts, step.Thinking)
	})
}

func chevron(open bool) string {
	if open {
		return "chevron-down"
	}
	return "chevron-right"
}

func compactJSON(raw json.RawMessage) string {
	var buf bytes.Buffer
	if json.Compact(&buf, raw) == nil {
		return buf.String()
	}
	return strings.TrimSpace(string(raw))
}

func prettyText(text string) string {
	trimmed := strings.TrimSpace(text)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		var buf bytes.Buffer
		if json.Indent(&buf, []byte(trimmed), "", "  ") == nil {
			return buf.String()
		}
	}
	return text
}

func hasInput(raw json.RawMessage) bool {
	s := strings.TrimSpace(string(raw))
	return s != "" && s != "{}" && s != "null"
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "\n…（已截断显示）"
}

func viewToolStep(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	detailKey := "step:" + key
	open := ui.NewSignal(hub.ExpandedTools[detailKey])
	verb := entry.Verb
	if entry.Running {
		verb = entry.LiveVerb
	}
	summary := entry.Target
	if summary == "" || summary == verb {
		summary = ""
		if hasInput(entry.Input) {
			summary = compactJSON(entry.Input)
		}
	}
	cp := ui.CollapsibleBase(open)
	tr := cp.Trigger.
		Key(detailKey).
		Label(strings.TrimSpace(verb + " " + summary)).
		Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(6),
			style.Padding(3, 6, 3, 0),
			style.Radius(6),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
		).
		OnChange(func() {
			st.HoldPlace()
			hub.ExpandedTools[detailKey] = open.Peek()
		})
	tr.Children(func() {
		theme.GlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14, func() style.Color { return style.Palette.TextMuted })
		ui.Text(verb).Style(style.FontSize(12.5), style.FontWeight(500), style.TextColor(style.Palette.Text), style.NoShrink(true))
		if summary != "" {
			ui.Text(summary).Style(
				style.Font(ts.MonoFont),
				style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1) }),
				style.TextColor(style.Palette.TextMuted),
				style.MaxLines(1),
				style.Grow(1),
			)
		} else {
			ui.Spacer()
		}
		if entry.Added > 0 {
			ui.Textf("+%d", entry.Added).Style(style.FontSize(11.5), style.TextColor(style.Palette.Success))
		}
		if entry.Removed > 0 {
			ui.Textf("-%d", entry.Removed).Style(style.FontSize(11.5), style.TextColor(theme.DangerSolid))
		}
		if entry.Running {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(theme.Cyan))
		} else if entry.IsError {
			ui.Text("失败").Style(style.FontSize(11), style.TextColor(theme.DangerSolid))
		}
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(4, 0, 4, 20))
		viewToolCard(ts, st, hub, key, entry)
	})
}

func viewToolCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	c := ui.Current()
	inputKey := "input:" + key
	inputOpen := ui.NewSignal(hub.ExpandedTools[inputKey])
	ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(10),
		style.Background(theme.CodeSurfaceBg),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Overflow(style.Clip),
	).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(4, 4, 4, 12),
			style.Gap(8),
			style.Align(style.Center),
			style.Background(theme.SurfaceCard),
		).Children(func() {
			ui.Text("$ "+entry.ToolName).Style(
				style.Font(ts.MonoFont),
				style.FontSize(ts.CodeSize),
				style.TextColor(style.Palette.Text),
				style.MaxLines(1),
				style.Grow(1),
			)
			switch {
			case entry.Running:
				ui.Text("运行中").Style(style.FontSize(11.5), style.TextColor(theme.Cyan))
			case entry.IsError:
				theme.Glyph("x", 16, theme.DangerSolid)
			default:
				theme.Glyph("check", 16, style.Palette.Success)
			}
			ui.Toolbar(func() {
				theme.IconButton("copy", "复制", style.Palette.TextMuted).Key("copyout:" + key).OnClick(func() {
					payload := "$ " + entry.ToolName
					if hasInput(entry.Input) {
						payload += "\n" + prettyText(string(entry.Input))
					}
					if entry.Output != "" {
						payload += "\n\n" + entry.Output
					}
					mygo.Clipboard.WriteText(payload)
					c.Toast("已复制")
				})
			}).Label("工具操作").Style(style.Padding(0), style.NoShrink(true))
		})
		if hasInput(entry.Input) {
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			in := ui.Row().Key("in:"+key).Style(style.Width(style.Fill), style.Padding(8, 12), style.Gap(6), style.Align(style.Start), style.Cursor(style.CursorPointer))
			in.Children(func() {
				ui.Text("输入").Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
				ui.Show(inputOpen, func() {
					ui.Text(clip(prettyText(string(entry.Input)), 4000)).Style(
						style.Font(ts.MonoFont),
						style.FontSize(ts.CodeSize),
						style.TextColor(style.Palette.TextMuted),
						style.Grow(1),
					).Selectable()
				}, func() {
					ui.Text(compactJSON(entry.Input)).Style(
						style.Font(ts.MonoFont),
						style.FontSize(ts.CodeSize),
						style.TextColor(style.Palette.TextMuted),
						style.MaxLines(1),
						style.Grow(1),
					)
				})
				theme.GlyphForFunc(in, func() string { return chevron(inputOpen.Get()) }, 14, func() style.Color { return style.Palette.TextMuted })
			})
			in.OnClick(func() {
				st.HoldPlace()
				next := !inputOpen.Peek()
				inputOpen.Set(next)
				hub.ExpandedTools[inputKey] = next
			})
		}
		if entry.Output != "" || (entry.Truncated && entry.ItemID != "") {
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			ui.Column().Style(style.Width(style.Fill), style.Padding(10, 12), style.Gap(8)).Children(func() {
				if entry.Output != "" {
					ui.ScrollView().Key("out:"+key).Style(style.Width(style.Fill), style.MaxHeight(320)).Children(func() {
						ui.Text(clip(prettyText(entry.Output), 6000)).Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.TextColor(style.Palette.Text),
						).Selectable()
					})
				}
				if entry.Truncated && entry.ItemID != "" {
					ui.Button("加载完整输出").Key("full:"+entry.ItemID).Style(style.AlignSelf(style.Start), style.Padding(2, 8), style.FontSize(11.5)).OnClick(func() {
						hub.LoadFullToolOutput(entry.ItemID)
					})
				}
			})
		}
	})
}

func viewAskRecordRow(ts *theme.ThemeState, row session.TimelineRow) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Column().Style(
			style.MaxWidth(func() style.Length { return style.Px(ts.ChatWidth.Get()) }),
			style.Width(style.Fill),
			style.Padding(10, 14),
			style.Gap(6),
			style.Radius(10),
			style.Background(theme.SurfaceCard),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
		).Children(func() {
			ui.Text("已回答").Style(style.FontSize(11), style.TextColor(style.Palette.Accent), style.FontWeight(600))
			for _, line := range row.AskLines {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Text(line.Question).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Grow(1))
					ui.Text(line.Chosen).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(style.Palette.Text))
				})
			}
		})
	})
}
