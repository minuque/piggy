package nativeui

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func (w *Workbench) invalidateTimelineRows() {
	w.rowsGen++
}

func (w *Workbench) ensureTimelineRows() []TimelineRow {
	n := len(w.transcriptItems)
	lastID := ""
	lastStatus := ""
	lastParts := 0
	lastTextLen := 0
	if n > 0 {
		last := w.transcriptItems[n-1]
		lastID = last.ID
		lastStatus = last.Status
		lastParts = len(last.Content)
		for _, p := range last.Content {
			lastTextLen += len(p.Text) + len(p.Thinking) + len(p.Input)
		}
	}
	phase := w.currentPhase()
	if w.rowsBuiltGen == w.rowsGen &&
		w.rowsSrcLen == n &&
		w.rowsLastID == lastID &&
		w.rowsLastStatus == lastStatus &&
		w.rowsLastParts == lastParts &&
		w.rowsLastTextLen == lastTextLen &&
		w.rowsLastPhase == phase {
		return w.timelineRows
	}
	var toolStarts map[string]int64
	var fullOutputs map[string]TranscriptItem
	var timings []TurnTiming
	if b := w.peekBucket(w.activeSessionID); b != nil {
		toolStarts = b.ToolStartedAt
		fullOutputs = b.FullToolOutputs
		timings = b.Timings
	}
	w.timelineRows = buildTimelineRows(w.transcriptItems, timings, toolStarts, fullOutputs, phase == "turn")
	w.rowsBuiltGen = w.rowsGen
	w.rowsSrcLen = n
	w.rowsLastID = lastID
	w.rowsLastStatus = lastStatus
	w.rowsLastParts = lastParts
	w.rowsLastTextLen = lastTextLen
	w.rowsLastPhase = phase
	return w.timelineRows
}

func (w *Workbench) loadMarkdownImage(rawURL string) (ui.ImageSource, error) {
	if strings.HasPrefix(rawURL, "/api/v1/") && w.client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		data, mimeType, err := w.client.FetchBytes(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		if strings.Contains(mimeType, "svg") {
			return ui.ParseSVG(data)
		}
		return ui.DecodeBitmap(data)
	}
	if strings.HasPrefix(rawURL, "data:") {
		comma := strings.IndexByte(rawURL, ',')
		if comma > 0 {
			header := rawURL[:comma]
			payload := rawURL[comma+1:]
			var data []byte
			var err error
			if strings.Contains(header, ";base64") {
				data, err = base64.StdEncoding.DecodeString(payload)
			} else {
				data = []byte(payload)
			}
			if err != nil {
				return nil, err
			}
			if strings.Contains(header, "svg") {
				return ui.ParseSVG(data)
			}
			return ui.DecodeBitmap(data)
		}
	}
	if strings.Contains(rawURL, "://") {
		return nil, os.ErrNotExist
	}
	p := strings.TrimPrefix(rawURL, "file:")
	if !filepath.IsAbs(p) {
		if cwd := w.activeCwd(); cwd != "" {
			p = filepath.Join(cwd, filepath.FromSlash(p))
		}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(filepath.Ext(p), ".svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmap(data)
}

func (w *Workbench) decodeInlineImage(key, b64, mimeType string) ui.ImageSource {
	if src, ok := w.imageCache[key]; ok {
		return src
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil
	}
	var src ui.ImageSource
	if strings.Contains(mimeType, "svg") {
		src, err = ui.ParseSVG(data)
	} else {
		src, err = ui.DecodeBitmap(data)
	}
	if err != nil {
		return nil
	}
	if len(w.imageCache) > 48 {
		clear(w.imageCache)
	}
	w.imageCache[key] = src
	return src
}

func (w *Workbench) loadFullToolOutput(itemID string) {
	if w.client == nil || w.activeSessionID == "" || itemID == "" {
		return
	}
	sessionID := w.activeSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		full, err := w.client.TranscriptItem(ctx, sessionID, itemID)
		if err != nil || full == nil {
			w.runUI(func() {
				if err != nil {
					w.noticeText = "加载完整输出失败：" + err.Error()
					w.noticeKind = "error"
				}
			})
			return
		}
		w.runUI(func() {
			if b := w.peekBucket(sessionID); b != nil {
				b.FullToolOutputs[itemID] = *full
				if w.activeSessionID == sessionID {
					w.invalidateTimelineRows()
				}
			}
		})
	}()
}

func (w *Workbench) viewTranscript(c *ui.Context, pal Palette) {
	t := c.Theme()
	rows := w.ensureTimelineRows()
	phase := w.currentPhase()
	showTurnTail := phase == "turn" && (len(rows) == 0 || !rows[len(rows)-1].Streaming)
	totalRows := len(rows)
	if showTurnTail {
		totalRows++
	}

	w.transcriptList.Key = func(i int) any {
		if i < len(rows) {
			return rows[i].ID
		}
		return "turn-status-tail"
	}
	w.transcriptList.FollowEnd = true
	w.transcriptList.FollowAnimation = &ui.Smooth

	ui.Box(c).Grow(1).FillWidth().Selectable().Children(func() {
		if b := w.peekBucket(w.activeSessionID); b != nil && b.HistoryFailed && len(rows) == 0 {
			ui.Row(c).FillWidth().Justify(ui.Center).Padding(16, 24).Children(func() {
				ui.Row(c).MaxWidth(w.chatMaxWidth()).FillWidth().Padding(10, 14).Radius(8).
					Background(pal.DangerSubtle).Border(1, pal.BorderSubtle).AlignItems(ui.Center).Gap(10).Children(func() {
					msg := "加载会话历史失败"
					if b.HistoryError != "" {
						msg += "：" + b.HistoryError
					}
					ui.Text(c, msg).FontSize(12.5).TextColor(pal.DangerSolid).Grow(1)
					if ui.Button(c, "重试").Key("retry-history").Padding(3, 10).Clicked() {
						w.loadSessionHistory(w.activeSessionID, true)
					}
				})
			})
		}

		c.Key("transcript-list")
		ui.List(c, &w.transcriptList, totalRows, func(i int) {
			if i < len(rows) {
				w.viewTimelineRow(c, pal, rows[i])
			} else {
				w.viewTurnStatusRow(c, pal, w.activeTurnStartAt(rows))
			}
		}).Fill().Padding(16, 24).Gap(14).Justify(ui.End).Children(func() {
			if totalRows == 0 {
				emptyMsg := "选择一个会话，或点击「+ 新会话」开始对话"
				if w.loadingSession {
					emptyMsg = "正在加载会话记录…"
				} else if w.activeSessionID != "" {
					emptyMsg = "会话已就绪，输入内容并按 Enter 发送"
				}
				ui.Text(c, emptyMsg).TextColor(t.TextMuted).Margin(ui.Auto)
			}
		})

		if totalRows > 0 && !w.transcriptList.AtEnd() {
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

func (w *Workbench) activeTurnStartAt(rows []TimelineRow) int64 {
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

func (w *Workbench) viewTurnStatusRow(c *ui.Context, pal Palette, startMs int64) {
	t := c.Theme()
	maxW := w.chatMaxWidth()
	label := "正在工作"
	if w.transcript != nil && w.transcript.Snapshot.Activity != nil {
		switch w.transcript.Snapshot.Activity.Kind {
		case "compaction":
			label = "正在压缩上下文"
		case "retry":
			label = fmt.Sprintf("正在重试 (%d/%d)", w.transcript.Snapshot.Activity.Attempt, w.transcript.Snapshot.Activity.MaxAttempts)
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

func (w *Workbench) viewTimelineRow(c *ui.Context, pal Palette, row TimelineRow) {
	t := c.Theme()
	maxW := w.chatMaxWidth()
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
								if src := w.decodeInlineImage(fmt.Sprintf("%s:img:%d", row.ID, idx), img.Data, img.MimeType); src != nil {
									ui.Image(c, src).Size(72, 72).Radius(6)
								}
							}
						})
					}
					if text != "" {
						ui.Text(c, text).Selectable().FontSize(14)
					}
				})
			})
		})

	case "tools":
		w.viewToolGroupRow(c, pal, row, maxW)

	case "ask":
		w.viewAskRecordRow(c, pal, row, maxW)

	case "assistant":
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).MaxWidth(maxW).FillWidth().Gap(6).Children(func() {
				if row.Text != "" {
					c.Key(row.ID + ":md")
					if row.Streaming {
						markdown.Stream(c, row.Text, &w.mdOpts)
					} else {
						markdown.View(c, row.Text, &w.mdOpts)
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
						copyBtn := ui.Button(c, "复制").Key("copy:"+row.ID).
							Padding(2, 6).Radius(5).Background(ui.Transparent).
							Border(0, ui.Transparent).TextColor(t.TextMuted).FontSize(11.5)
						if copyBtn.Clicked() {
							mygo.Clipboard.WriteText(row.Text)
							c.Toast("已复制")
						}
						if rel := formatRelativeTime(row.Timestamp, time.Now()); rel != "" {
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

func (w *Workbench) viewToolGroupRow(c *ui.Context, pal Palette, row TimelineRow, maxW float32) {
	t := c.Theme()
	open := w.expandedTools[row.ID]
	ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
		ui.Column(c).MaxWidth(maxW).FillWidth().Gap(6).Children(func() {
			headerText := row.SummaryLabel
			if row.Live && row.RunningLabel != "" {
				headerText = row.RunningLabel
			}
			c.Key("grp:" + row.ID)
			cp := ui.CollapsibleBase(c, &open)
			tr := cp.Trigger.Label(headerText).
				AlignSelf(ui.Start).AlignItems(ui.Center).Gap(6).
				Padding(3, 6).Radius(6).Cursor(ui.CursorPointer)
			tr.Draw(func(p *ui.Painter, r ui.Rect) {
				if tr.Hovered() {
					p.Fill(r, pal.HoverBg, 6)
				}
			})
			tr.Children(func() {
				if row.Live {
					ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
				}
				ui.Text(c, headerText).FontSize(12.5).TextColor(t.TextMuted)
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
					ui.Text(c, formatDurationShort(row.ElapsedMs)).FontSize(12).TextColor(t.TextMuted)
				}
				arrow := "›"
				if open {
					arrow = "⌄"
				}
				ui.Text(c, arrow).FontSize(13).TextColor(t.TextMuted)
			})
			if tr.Changed() {
				w.transcriptList.HoldPlace()
				w.expandedTools[row.ID] = open
			}

			cp.Panel(func() {
				for idx, step := range row.Steps {
					if step.Kind == "thinking" {
						w.viewThoughtStep(c, pal, fmt.Sprintf("%s:th:%d", row.ID, idx), step)
					} else if step.Tool != nil {
						w.viewToolStep(c, pal, fmt.Sprintf("%s:tl:%d", row.ID, idx), step.Tool)
					}
				}
			}).FillWidth().Padding(4, 0, 2, 12).Gap(6).
				BorderWidth(0, 0, 0, 2).BorderColor(pal.BorderSubtle)
		})
	})
}

func (w *Workbench) viewThoughtStep(c *ui.Context, pal Palette, key string, step ToolStep) {
	t := c.Theme()
	open := w.expandedThinking[key]
	c.Key("th:" + key)
	cp := ui.CollapsibleBase(c, &open)
	tr := cp.Trigger.AlignSelf(ui.Start).AlignItems(ui.Center).Gap(6).Padding(2, 6).Radius(5).Cursor(ui.CursorPointer)
	tr.Children(func() {
		lbl := "思考过程"
		if step.Streaming {
			lbl = "正在思考…"
		}
		ui.Text(c, lbl).FontSize(12).TextColor(t.TextMuted).FontWeight(500)
		arrow := "›"
		if open {
			arrow = "⌄"
		}
		ui.Text(c, arrow).FontSize(12).TextColor(t.TextMuted)
	})
	if tr.Changed() {
		w.transcriptList.HoldPlace()
		w.expandedThinking[key] = open
	}
	cp.Panel(func() {
		ui.Box(c).FillWidth().Padding(8, 12).Radius(8).
			Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Children(func() {
			ui.Text(c, step.Thinking).Selectable().FontSize(12).TextColor(t.TextMuted)
		})
	}).FillWidth().Padding(2, 0)
}

func (w *Workbench) viewToolStep(c *ui.Context, pal Palette, key string, entry *ToolCallEntry) {
	t := c.Theme()
	detailKey := "step:" + key
	open := w.expandedTools[detailKey]
	verb := entry.Verb
	if entry.Running {
		verb = entry.LiveVerb
	}
	stepLabel := strings.TrimSpace(verb + " " + entry.Target)
	c.Key(detailKey)
	cp := ui.CollapsibleBase(c, &open)
	tr := cp.Trigger.Label(stepLabel).
		FillWidth().AlignItems(ui.Center).Gap(6).Padding(4, 8).Radius(6).Cursor(ui.CursorPointer)
	tr.Draw(func(p *ui.Painter, r ui.Rect) {
		if tr.Hovered() {
			p.Fill(r, pal.HoverBg, 6)
		}
	})
	tr.Children(func() {
		dotColor := t.TextMuted
		if entry.Running {
			dotColor = pal.Cyan
		} else if entry.IsError {
			dotColor = pal.DangerSolid
		}
		ui.Box(c).Size(5, 5).Radius(3).Background(dotColor)
		ui.Text(c, verb).FontSize(12).FontWeight(500).TextColor(t.Text)
		if entry.Target != "" && entry.Target != verb {
			ui.Text(c, entry.Target).FontSize(12).TextColor(t.TextMuted).MaxLines(1).Grow(1)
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
			ui.Text(c, "运行中").FontSize(11).TextColor(pal.Cyan)
		} else if entry.IsError {
			ui.Text(c, "失败").FontSize(11).TextColor(pal.DangerSolid)
		}
	})
	if tr.Changed() {
		w.transcriptList.HoldPlace()
		w.expandedTools[detailKey] = open
	}
	cp.Panel(func() {
		ui.Column(c).FillWidth().Padding(8, 10).Gap(6).Radius(8).
			Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Children(func() {
			if len(entry.Input) > 0 && string(entry.Input) != "{}" && string(entry.Input) != "null" {
				inputStr := string(entry.Input)
				if len(inputStr) > 1200 {
					inputStr = inputStr[:1200] + "…"
				}
				ui.Text(c, "参数").FontSize(11).TextColor(t.TextMuted).FontWeight(600)
				ui.Text(c, inputStr).Selectable().FontSize(11.5).TextColor(t.TextMuted)
			}
			if entry.Output != "" {
				out := entry.Output
				if len(out) > 6000 {
					out = out[:6000] + "\n…（已截断显示）"
				}
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, "输出").FontSize(11).TextColor(t.TextMuted).FontWeight(600)
					ui.Spacer(c)
					if entry.Truncated && entry.ItemID != "" {
						if ui.Button(c, "加载完整输出").Key("full:"+entry.ItemID).Padding(1, 6).FontSize(11).Clicked() {
							w.loadFullToolOutput(entry.ItemID)
						}
					}
					if ui.Button(c, "复制输出").Key("copyout:"+key).Padding(1, 6).FontSize(11).Clicked() {
						mygo.Clipboard.WriteText(entry.Output)
						c.Toast("已复制")
					}
				})
				ui.Text(c, out).Selectable().FontSize(11.5).TextColor(t.Text)
			} else if entry.Truncated && entry.ItemID != "" {
				if ui.Button(c, "加载完整输出").Key("full:"+entry.ItemID).AlignSelf(ui.Start).Padding(2, 8).FontSize(11.5).Clicked() {
					w.loadFullToolOutput(entry.ItemID)
				}
			}
		})
	}).FillWidth().Padding(2, 0, 2, 10)
}

func (w *Workbench) viewAskRecordRow(c *ui.Context, pal Palette, row TimelineRow, maxW float32) {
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
