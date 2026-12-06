package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func (w *Workbench) viewTranscript(c *ui.Context, pal Palette) {
	t := c.Theme()
	w.transcriptList.Key = func(i int) any { return w.transcriptItems[i].ID }
	w.transcriptList.FollowEnd = true
	w.transcriptList.FollowAnimation = &ui.Smooth

	ui.Box(c).Grow(1).FillWidth().Children(func() {
		c.Key("transcript-list")
		ui.List(c, &w.transcriptList, len(w.transcriptItems), func(i int) {
			w.viewTranscriptItem(c, pal, w.transcriptItems[i])
		}).Fill().Padding(16, 24).Gap(14).Justify(ui.End).Children(func() {
			if len(w.transcriptItems) == 0 {
				emptyMsg := "选择一个会话，或点击「+ 新会话」开始对话"
				if w.loadingSession {
					emptyMsg = "正在加载会话记录…"
				} else if w.activeSessionID != "" {
					emptyMsg = "会话已就绪，输入内容并按 Enter 发送"
				}
				ui.Text(c, emptyMsg).TextColor(t.TextMuted).Margin(ui.Auto)
			}
		})

		if len(w.transcriptItems) > 0 && !w.transcriptList.AtEnd() {
			if ui.Button(c, "回到底部").Key("scroll-to-end").
				Absolute().Right(20).Bottom(14).
				Padding(6, 12).Radius(999).
				Background(t.Inverse).TextColor(t.InverseText).
				Clicked() {
				w.transcriptList.ScrollToEnd()
			}
		}
	})
}

func (w *Workbench) viewTranscriptItem(c *ui.Context, pal Palette, item TranscriptItem) {
	t := c.Theme()
	maxW := w.chatMaxWidth()
	switch item.Role {
	case "user":
		text := joinTextParts(item.Content)
		if text == "" {
			text = "[附件消息]"
		}
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Row(c).MaxWidth(maxW).FillWidth().Children(func() {
				ui.Spacer(c)
				ui.Box(c).MaxWidth(620).Padding(10, 14).Radius(12).
					Background(pal.UserBubbleBg).Border(1, pal.BorderSubtle).Children(func() {
					ui.Text(c, text).Selectable().FontSize(14)
				})
			})
		})

	case "assistant":
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).MaxWidth(maxW).FillWidth().Gap(8).Children(func() {
				for idx, part := range item.Content {
					switch part.Type {
					case "thinking":
						if strings.TrimSpace(part.Thinking) == "" {
							continue
						}
						key := fmt.Sprintf("%s:think:%d", item.ID, idx)
						expanded := w.expandedThinking[key]
						label := "展开思考过程"
						if expanded {
							label = "收起思考过程"
						}
						if ui.Button(c, label).Key(key).AlignSelf(ui.Start).Padding(3, 8).Clicked() {
							w.transcriptList.HoldPlace()
							w.expandedThinking[key] = !expanded
						}
						if expanded {
							ui.Box(c).FillWidth().Padding(8, 12).Radius(8).
								Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Children(func() {
								ui.Text(c, part.Thinking).Selectable().FontSize(12.5).TextColor(t.TextMuted)
							})
						}
					case "text":
						if part.Text == "" {
							continue
						}
						c.Key(fmt.Sprintf("%s:md:%d", item.ID, idx))
						if item.Status == "streaming" {
							markdown.Stream(c, part.Text, &w.mdOpts)
						} else {
							markdown.View(c, part.Text, &w.mdOpts)
						}
					case "toolCall":
						if part.ToolName == AskToolName {
							continue
						}
						w.viewToolCallChip(c, pal, item.ID, idx, part)
					}
				}
				if item.Status == "error" || item.Status == "aborted" {
					errMsg := item.ErrorMessage
					if errMsg == "" {
						if item.Status == "aborted" {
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
			})
		})

	case "tool":
		if item.ToolName == AskToolName {
			return
		}
		w.viewToolResultRow(c, pal, item, maxW)

	case "system":
		msg := formatSystemEvent(item.Event)
		if msg != "" {
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				ui.Text(c, msg).FontSize(12).TextColor(t.TextMuted).Padding(2, 10)
			})
		}

	case "task":
		if item.Task != nil {
			label := item.Task.Label
			if label == "" {
				label = item.Task.Command
			}
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				ui.Row(c).MaxWidth(maxW).FillWidth().Padding(6, 10).Radius(6).
					Background(pal.StatusBarBg).Border(1, pal.BorderSubtle).Gap(8).Children(func() {
					ui.Text(c, "任务 "+item.Task.Status).FontSize(12).TextColor(pal.Cyan).FontWeight(500)
					ui.Text(c, label).FontSize(12).TextColor(t.TextMuted).MaxLines(1)
				})
			})
		}
	}
}

func (w *Workbench) viewToolCallChip(c *ui.Context, pal Palette, itemID string, idx int, part ContentPart) {
	t := c.Theme()
	key := fmt.Sprintf("%s:call:%d", itemID, idx)
	expanded := w.expandedTools[key]
	ui.Column(c).FillWidth().Padding(8, 12).Radius(8).
		Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Gap(6).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "工具调用").FontSize(11.5).TextColor(pal.Cyan).FontWeight(600)
			ui.Text(c, part.ToolName).FontSize(12.5).FontWeight(500)
			ui.Spacer(c)
			lbl := "参数"
			if expanded {
				lbl = "收起"
			}
			if ui.Button(c, lbl).Key(key).Padding(2, 8).Clicked() {
				w.transcriptList.HoldPlace()
				w.expandedTools[key] = !expanded
			}
		})
		if expanded && len(part.Input) > 0 {
			ui.Text(c, string(part.Input)).Selectable().FontSize(12).TextColor(t.TextMuted)
		}
	})
}

func (w *Workbench) viewToolResultRow(c *ui.Context, pal Palette, item TranscriptItem, maxW float32) {
	t := c.Theme()
	key := "toolres:" + item.ID
	expanded := w.expandedTools[key]
	statusLabel := "完成"
	statusColor := t.TextMuted
	if item.Status == "running" {
		statusLabel = "运行中"
		statusColor = pal.Cyan
	} else if item.IsError || item.Status == "error" {
		statusLabel = "失败"
		statusColor = pal.DangerSolid
	}
	output := joinTextParts(item.Content)

	ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
		ui.Column(c).MaxWidth(maxW).FillWidth().Padding(8, 12).Radius(8).
			Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Gap(6).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, item.ToolName).FontSize(12.5).FontWeight(500)
				ui.Text(c, statusLabel).FontSize(11.5).TextColor(statusColor)
				ui.Spacer(c)
				if output != "" {
					lbl := "查看输出"
					if expanded {
						lbl = "收起"
					}
					if ui.Button(c, lbl).Key(key).Padding(2, 8).Clicked() {
						w.transcriptList.HoldPlace()
						w.expandedTools[key] = !expanded
					}
				}
			})
			if expanded && output != "" {
				preview := output
				if len(preview) > 4000 {
					preview = preview[:4000] + "\n…（已截断）"
				}
				ui.Text(c, preview).Selectable().FontSize(12).TextColor(t.TextMuted)
			}
		})
	})
}

func joinTextParts(parts []ContentPart) string {
	var b strings.Builder
	for _, p := range parts {
		if p.Type == "text" && p.Text != "" {
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(p.Text)
		}
	}
	return b.String()
}

func formatSystemEvent(ev *SystemEvent) string {
	if ev == nil {
		return ""
	}
	switch ev.Kind {
	case "model_change":
		if ev.Model != nil {
			return fmt.Sprintf("已切换模型：%s / %s", ev.Model.Provider, ev.Model.ID)
		}
	case "thinking_level_change":
		return fmt.Sprintf("已切换思考档位：%s", ev.ThinkingLevel)
	case "compaction":
		if ev.Summary != "" {
			return "上下文已压缩：" + ev.Summary
		}
		return "上下文已压缩"
	case "notice":
		return ev.Message
	case "error":
		return ev.ErrorMessage
	}
	return ""
}
