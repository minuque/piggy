package transcript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func View(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, bottomInset float32) {
	t := c.Theme()
	syncMarkdownTheme(pal, st)
	rows := st.EnsureRows(hub)
	phase := hub.CurrentPhase()
	showTurnTail := phase == "turn" && (len(rows) == 0 || !rows[len(rows)-1].Streaming)
	totalRows := len(rows)
	if showTurnTail {
		totalRows++
	}

	st.List.Key = func(i int) any {
		if i < len(rows) {
			return rows[i].ID
		}
		return "turn-status-tail"
	}
	st.List.FollowEnd = true
	st.List.FollowAnimation = &ui.Smooth

	maxW := session.ChatMaxWidth(hub.Prefs.ChatWidth)

	ui.Box(c).Fill().Selectable().Children(func() {
		if b := hub.PeekBucket(hub.ActiveSessionID); b != nil && b.HistoryFailed && len(rows) == 0 {
			ui.Row(c).FillWidth().Justify(ui.Center).Padding(16, 24).Children(func() {
				ui.Row(c).MaxWidth(maxW).FillWidth().Padding(10, 14).Radius(8).
					Background(pal.DangerSubtle).Border(1, pal.BorderSubtle).AlignItems(ui.Center).Gap(10).Children(func() {
					msg := "加载会话历史失败"
					if b.HistoryError != "" {
						msg += "：" + b.HistoryError
					}
					ui.Text(c, msg).FontSize(12.5).TextColor(pal.DangerSolid).Grow(1)
					if ui.Button(c, "重试").Key("retry-history").Padding(3, 10).Clicked() {
						hub.LoadSessionHistory(hub.ActiveSessionID, true)
					}
				})
			})
		}

		c.Key("transcript-list")
		ui.List(c, &st.List, totalRows, func(i int) {
			if i < len(rows) {
				viewTimelineRow(c, pal, st, hub, rows[i], maxW)
			} else {
				viewTurnStatusRow(c, pal, hub, activeTurnStartAt(rows), maxW)
			}
		}).Fill().Padding(16, 24, 16+bottomInset, 24).Gap(14).Justify(ui.End).Children(func() {
			if totalRows == 0 {
				emptyMsg := "选择一个会话，或点击「+ 新会话」开始对话"
				if hub.LoadingSession {
					emptyMsg = "正在加载会话记录…"
				} else if hub.ActiveSessionID != "" {
					emptyMsg = "会话已就绪，输入内容并按 Enter 发送"
				}
				ui.Text(c, emptyMsg).TextColor(t.TextMuted).Margin(ui.Auto)
			}
		})

		if totalRows > 0 && !st.List.AtEnd() {
			if theme.IconButton(c, "arrow-down", "回到底部", t.Text).Key("scroll-to-end").
				Absolute().Right(20).Bottom(14+bottomInset).
				Padding(7).Radius(999).Border(1, t.Border).
				Background(pal.SurfaceCard).Shadow(0, 2, 10, 0, ui.RGBA(0, 0, 0, 0.18)).
				Clicked() {
				st.List.ScrollToEnd()
			}
		}
	})
}

func activeTurnStartAt(rows []session.TimelineRow) int64 {
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].TurnStartAt > 0 {
			return rows[i].TurnStartAt
		}
		if rows[i].Role == "user" && rows[i].Timestamp > 0 {
			return rows[i].Timestamp
		}
	}
	return 0
}

func viewTurnStatusRow(c *ui.Context, pal theme.Palette, hub *session.Hub, startMs int64, maxW float32) {
	t := c.Theme()
	label := "正在工作"
	if hub.Transcript != nil && hub.Transcript.Snapshot.Activity != nil {
		switch hub.Transcript.Snapshot.Activity.Kind {
		case "compaction":
			label = "正在压缩上下文"
		case "retry":
			label = fmt.Sprintf("正在重试 (%d/%d)", hub.Transcript.Snapshot.Activity.Attempt, hub.Transcript.Snapshot.Activity.MaxAttempts)
		}
	}
	elapsedText := ""
	if startMs > 0 {
		elapsed := max(int64(0), time.Now().UnixMilli()-startMs)
		elapsedText = fmt.Sprintf("%ds", elapsed/1000)
	}
	ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
		ui.Row(c).MaxWidth(maxW).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
			text := label
			if elapsedText != "" {
				text += " " + elapsedText
			}
			ui.Text(c, text).FontSize(12.5).TextColor(t.TextMuted)
		})
	})
}

func viewTimelineRow(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, row session.TimelineRow, maxW float32) {
	t := c.Theme()
	switch row.Role {
	case "user":
		text := row.Text
		if text == "" && len(row.Images) == 0 {
			text = "[附件消息]"
		}
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Row(c).MaxWidth(maxW).FillWidth().Children(func() {
				ui.Spacer(c)
				bubble := ui.Column(c).MaxWidth(620).Padding(10, 14).Gap(6).Radius(12).
					Background(pal.UserBubbleBg).Border(1, pal.BorderSubtle)
				bubble.ContextMenu(func(m *ui.Menu) {
					if text != "" && m.Item("复制消息").Chosen() {
						mygo.Clipboard.WriteText(text)
						c.Toast("已复制")
					}
				})
				bubble.Children(func() {
					if len(row.Images) > 0 {
						ui.Row(c).Gap(6).Children(func() {
							for idx, img := range row.Images {
								if src := st.DecodeInlineImage(fmt.Sprintf("%s:img:%d", row.ID, idx), img.Data, img.MimeType); src != nil {
									ui.Image(c, src).Size(72, 72).Radius(6)
								}
							}
						})
					}
					if text != "" {
						ui.Text(c, text).Selectable().FontSize(pal.UISize)
					}
				})
			})
		})

	case "tools":
		viewToolGroupRow(c, pal, st, hub, row, maxW)

	case "ask":
		viewAskRecordRow(c, pal, row, maxW)

	case "assistant":
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).MaxWidth(maxW).FillWidth().Gap(6).Children(func() {
				if row.Text != "" {
					c.Key(row.ID + ":md")
					if row.Streaming {
						markdown.Stream(c, row.Text, &st.MDOpts)
					} else {
						markdown.View(c, row.Text, &st.MDOpts)
					}
				}
				if row.IsError || row.Aborted {
					errMsg := row.ErrorMessage
					if errMsg == "" {
						if row.Aborted {
							errMsg = "已中止本轮回复"
						} else {
							errMsg = "模型返回错误"
						}
					}
					ui.Box(c).Padding(8, 12).Radius(8).Background(pal.DangerSubtle).
						Border(1, pal.BorderSubtle).Children(func() {
						ui.Text(c, errMsg).FontSize(12.5).TextColor(pal.DangerSolid)
					})
				}
				if row.Streaming {
					elapsed := ""
					if row.TurnStartAt > 0 {
						sec := max(int64(0), (time.Now().UnixMilli()-row.TurnStartAt)/1000)
						elapsed = fmt.Sprintf(" %ds", sec)
					}
					ui.Row(c).Gap(6).AlignItems(ui.Center).Padding(2, 0).Children(func() {
						ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
						ui.Text(c, "正在工作"+elapsed).FontSize(12).TextColor(t.TextMuted)
					})
				} else if row.Text != "" {
					ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(2, 0).Children(func() {
						ui.Toolbar(c, func() {
							if theme.IconButton(c, "copy", "复制", t.TextMuted).Key("copy:"+row.ID).Clicked() {
								mygo.Clipboard.WriteText(row.Text)
								c.Toast("已复制")
							}
						}).Label("消息操作").Padding(0).Shrink(0)
						if rel := session.FormatRelativeTime(row.Timestamp, time.Now()); rel != "" {
							ui.Text(c, rel).FontSize(11.5).TextColor(t.TextMuted)
						}
					})
				}
			})
		})

	case "system":
		if row.Text != "" {
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				ui.Text(c, row.Text).FontSize(12).TextColor(t.TextMuted).Padding(2, 10)
			})
		}

	case "task":
		if row.Item != nil && row.Item.Task != nil {
			task := row.Item.Task
			label := task.Label
			if label == "" {
				label = task.Command
			}
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				ui.Row(c).MaxWidth(maxW).FillWidth().Padding(6, 10).Radius(6).
					Background(pal.StatusBarBg).Border(1, pal.BorderSubtle).Gap(8).Children(func() {
					ui.Text(c, "任务 "+task.Status).FontSize(12).TextColor(pal.Cyan).FontWeight(500)
					ui.Text(c, label).FontSize(12).TextColor(t.TextMuted).MaxLines(1)
				})
			})
		}
	}
}

func viewToolGroupRow(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, row session.TimelineRow, maxW float32) {
	t := c.Theme()
	open := hub.ExpandedTools[row.ID]
	onlyThinking := isThinkingOnlySteps(row.Steps)
	ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
		ui.Column(c).MaxWidth(maxW).FillWidth().Gap(6).Children(func() {
			headerText := row.SummaryLabel
			if row.Live && row.RunningLabel != "" {
				headerText = row.RunningLabel
			}
			c.Key("grp:" + row.ID)
			cp := ui.CollapsibleBase(c, &open)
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
			tr := cp.Trigger.Label(strings.Join(ariaParts, " ")).
				AlignSelf(ui.Start).AlignItems(ui.Center).Gap(6).
				Padding(3, 6, 3, 0).Radius(6).Cursor(ui.CursorPointer)
			tr.Draw(func(p *ui.Painter, r ui.Rect) {
				if tr.Hovered() {
					p.Fill(ui.Rect{X: r.X - 6, Y: r.Y, W: r.W + 6, H: r.H}, pal.HoverBg, 6)
				}
			})
			tr.Children(func() {
				theme.GlyphFor(c, tr, chevron(open), 14, t.TextMuted)
				if row.Live {
					ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
				}
				ui.Text(c, headerText).FontSize(pal.FontPx(12.5)).TextColor(t.TextMuted)
				if row.Added > 0 {
					ui.Text(c, fmt.Sprintf("+%d", row.Added)).FontSize(12).TextColor(t.Success)
				}
				if row.Removed > 0 {
					ui.Text(c, fmt.Sprintf("-%d", row.Removed)).FontSize(12).TextColor(pal.DangerSolid)
				}
				if row.FailCount > 0 {
					ui.Text(c, fmt.Sprintf("%d 项失败", row.FailCount)).FontSize(12).TextColor(pal.DangerSolid)
				}
				if row.ElapsedMs > 0 {
					ui.Text(c, session.FormatDurationShort(row.ElapsedMs)).FontSize(12).TextColor(t.TextMuted)
				}
			})
			if tr.Changed() {
				st.List.HoldPlace()
				hub.ExpandedTools[row.ID] = open
			}

			if onlyThinking {
				cp.Panel(func() {
					for _, step := range row.Steps {
						if strings.TrimSpace(step.Thinking) != "" {
							viewThoughtQuote(c, pal, step.Thinking)
						}
					}
				}).FillWidth().Padding(2, 0, 4, 6).Gap(8)
			} else {
				cp.Panel(func() {
					for idx, step := range row.Steps {
						if step.Kind == "thinking" {
							viewThoughtStep(c, pal, st, hub, fmt.Sprintf("%s:th:%d", row.ID, idx), step)
						} else if step.Tool != nil {
							viewToolStep(c, pal, st, hub, fmt.Sprintf("%s:tl:%d", row.ID, idx), step.Tool)
						}
					}
				}).FillWidth().Padding(4, 0, 2, 20).Gap(4)
			}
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

func viewThoughtQuote(c *ui.Context, pal theme.Palette, text string) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Stretch).Gap(12).Children(func() {
		ui.Box(c).Width(2).Radius(1).Background(t.Border).Shrink(0)
		ui.Text(c, text).Selectable().FontSize(pal.FontPx(12.5)).TextColor(t.TextMuted).Grow(1)
	})
}

func viewThoughtStep(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, key string, step session.ToolStep) {
	t := c.Theme()
	open := hub.ExpandedThinking[key]
	c.Key("th:" + key)
	cp := ui.CollapsibleBase(c, &open)
	tr := cp.Trigger.AlignSelf(ui.Start).AlignItems(ui.Center).Gap(6).Padding(2, 6, 2, 0).Radius(5).Cursor(ui.CursorPointer)
	tr.Draw(func(p *ui.Painter, r ui.Rect) {
		if tr.Hovered() {
			p.Fill(ui.Rect{X: r.X - 6, Y: r.Y, W: r.W + 6, H: r.H}, pal.HoverBg, 5)
		}
	})
	tr.Children(func() {
		lbl := "思考过程"
		if step.Streaming {
			lbl = "正在思考…"
		}
		theme.GlyphFor(c, tr, chevron(open), 14, t.TextMuted)
		ui.Text(c, lbl).FontSize(pal.FontPx(12.5)).TextColor(t.TextMuted).FontWeight(500)
	})
	if tr.Changed() {
		st.List.HoldPlace()
		hub.ExpandedThinking[key] = open
	}
	cp.Panel(func() {
		viewThoughtQuote(c, pal, step.Thinking)
	}).FillWidth().Padding(2, 0, 2, 6)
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

func viewToolStep(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	t := c.Theme()
	detailKey := "step:" + key
	open := hub.ExpandedTools[detailKey]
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
	c.Key(detailKey)
	cp := ui.CollapsibleBase(c, &open)
	tr := cp.Trigger.Label(strings.TrimSpace(verb + " " + summary)).
		FillWidth().AlignItems(ui.Center).Gap(6).Padding(3, 6, 3, 0).Radius(6).Cursor(ui.CursorPointer)
	tr.Draw(func(p *ui.Painter, r ui.Rect) {
		if tr.Hovered() {
			p.Fill(ui.Rect{X: r.X - 6, Y: r.Y, W: r.W + 6, H: r.H}, pal.HoverBg, 6)
		}
	})
	tr.Children(func() {
		theme.GlyphFor(c, tr, chevron(open), 14, t.TextMuted)
		ui.Text(c, verb).FontSize(12.5).FontWeight(500).TextColor(t.Text).Shrink(0)
		if summary != "" {
			ui.Text(c, summary).Font(pal.MonoFont()).FontSize(max(10, pal.CodeSize-1)).TextColor(t.TextMuted).MaxLines(1).Grow(1)
		} else {
			ui.Spacer(c)
		}
		if entry.Added > 0 {
			ui.Text(c, fmt.Sprintf("+%d", entry.Added)).FontSize(11.5).TextColor(t.Success)
		}
		if entry.Removed > 0 {
			ui.Text(c, fmt.Sprintf("-%d", entry.Removed)).FontSize(11.5).TextColor(pal.DangerSolid)
		}
		if entry.Running {
			ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
		} else if entry.IsError {
			ui.Text(c, "失败").FontSize(11).TextColor(pal.DangerSolid)
		}
	})
	if tr.Changed() {
		st.List.HoldPlace()
		hub.ExpandedTools[detailKey] = open
	}
	cp.Panel(func() {
		viewToolCard(c, pal, st, hub, key, entry)
	}).FillWidth().Padding(4, 0, 4, 20)
}

func viewToolCard(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	t := c.Theme()
	inputKey := "input:" + key
	inputOpen := hub.ExpandedTools[inputKey]
	ui.Column(c).FillWidth().Radius(10).Background(pal.CodeSurfaceBg).Border(1, t.Border).Clip().Children(func() {
		ui.Row(c).FillWidth().Padding(4, 4, 4, 12).Gap(8).AlignItems(ui.Center).Background(pal.SurfaceCard).Children(func() {
			ui.Text(c, "$ "+entry.ToolName).Font(pal.MonoFont()).FontSize(pal.CodeSize).TextColor(t.Text).MaxLines(1).Grow(1)
			switch {
			case entry.Running:
				ui.Text(c, "运行中").FontSize(11.5).TextColor(pal.Cyan)
			case entry.IsError:
				theme.Glyph(c, "x", 16, pal.DangerSolid)
			default:
				theme.Glyph(c, "check", 16, t.Success)
			}
			ui.Toolbar(c, func() {
				if theme.IconButton(c, "copy", "复制", t.TextMuted).Key("copyout:"+key).Clicked() {
					payload := "$ " + entry.ToolName
					if hasInput(entry.Input) {
						payload += "\n" + prettyText(string(entry.Input))
					}
					if entry.Output != "" {
						payload += "\n\n" + entry.Output
					}
					mygo.Clipboard.WriteText(payload)
					c.Toast("已复制")
				}
			}).Label("工具操作").Padding(0).Shrink(0)
		})
		if hasInput(entry.Input) {
			ui.Box(c).FillWidth().Height(1).Background(pal.BorderSubtle)
			in := ui.Row(c).Key("in:"+key).FillWidth().Padding(8, 12).Gap(6).AlignItems(ui.Start).Cursor(ui.CursorPointer)
			in.Children(func() {
				ui.Text(c, "输入").FontSize(11.5).TextColor(t.TextMuted).Shrink(0)
				if inputOpen {
					ui.Text(c, clip(prettyText(string(entry.Input)), 4000)).Font(pal.MonoFont()).FontSize(pal.CodeSize).TextColor(t.TextMuted).Selectable().Grow(1)
				} else {
					ui.Text(c, compactJSON(entry.Input)).Font(pal.MonoFont()).FontSize(pal.CodeSize).TextColor(t.TextMuted).MaxLines(1).Grow(1)
				}
				theme.GlyphFor(c, in, chevron(inputOpen), 14, t.TextMuted)
			})
			if in.Clicked() {
				st.List.HoldPlace()
				hub.ExpandedTools[inputKey] = !inputOpen
			}
		}
		if entry.Output != "" || (entry.Truncated && entry.ItemID != "") {
			ui.Box(c).FillWidth().Height(1).Background(pal.BorderSubtle)
			ui.Column(c).FillWidth().Padding(10, 12).Gap(8).Children(func() {
				if entry.Output != "" {
					ui.Scroll(c).Key("out:"+key).FillWidth().MaxHeight(320).Children(func() {
						ui.Text(c, clip(prettyText(entry.Output), 6000)).Font(pal.MonoFont()).FontSize(pal.CodeSize).TextColor(t.Text).Selectable()
					})
				}
				if entry.Truncated && entry.ItemID != "" {
					if ui.Button(c, "加载完整输出").Key("full:"+entry.ItemID).AlignSelf(ui.Start).Padding(2, 8).FontSize(11.5).Clicked() {
						hub.LoadFullToolOutput(entry.ItemID)
					}
				}
			})
		}
	})
}

func viewAskRecordRow(c *ui.Context, pal theme.Palette, row session.TimelineRow, maxW float32) {
	t := c.Theme()
	ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
		ui.Column(c).MaxWidth(maxW).FillWidth().Padding(10, 14).Gap(6).Radius(10).
			Background(pal.SurfaceCard).Border(1, pal.BorderSubtle).Children(func() {
			ui.Text(c, "已回答").FontSize(11).TextColor(t.Accent).FontWeight(600)
			for _, line := range row.AskLines {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, line.Question).FontSize(12.5).TextColor(t.TextMuted).Grow(1)
					ui.Text(c, line.Chosen).FontSize(12.5).FontWeight(600).TextColor(t.Text)
				})
			}
		})
	})
}
