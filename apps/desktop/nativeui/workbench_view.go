package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (w *Workbench) viewMain(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		w.viewHeader(c, pal)

		if w.connError != "" {
			ui.Row(c).Padding(8, 16).Gap(8).AlignItems(ui.Center).Background(pal.DangerSubtle).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
				ui.Text(c, w.connError).FontSize(12.5).TextColor(pal.DangerSolid).Grow(1)
				if ui.Button(c, "重试").Padding(2, 10).Clicked() {
					w.Start()
				}
			})
		}

		if w.noticeText != "" {
			bg := pal.StatusBarBg
			fg := t.Text
			if w.noticeKind == "error" {
				bg = pal.DangerSubtle
				fg = pal.DangerSolid
			}
			ui.Row(c).Padding(6, 16).Gap(8).AlignItems(ui.Center).Background(bg).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
				ui.Text(c, w.noticeText).FontSize(12.5).TextColor(fg).Grow(1)
				if ui.Button(c, "关闭").Padding(2, 8).Clicked() {
					w.noticeText = ""
				}
			})
		}

		w.viewTranscript(c, pal)

		board, ext := w.activeBoard()
		if board != nil {
			w.viewQuestionBoard(c, pal, board, ext)
		} else if w.composerTrigger != nil {
			w.viewComposerPopup(c, pal)
		} else {
			w.viewQueuedPrompts(c, pal)
		}

		w.viewExtensionStatus(c, pal)
		w.viewComposer(c, pal, board != nil && board.Source == "extension")
	})
}

func (w *Workbench) viewHeader(c *ui.Context, pal Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	ui.Row(c).Height(h).Padding(0, bar.Right+14, 0, 12).Gap(10).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
		toggleLabel := "收起侧栏"
		if !w.sidebarOpen {
			toggleLabel = "展开侧栏"
		}
		if ui.Button(c, toggleLabel).Key("toggle-sidebar").Padding(4, 8).Clicked() {
			w.sidebarOpen = !w.sidebarOpen
		}

		title := "未选择会话"
		sub := ""
		if w.transcript != nil {
			if w.transcript.Snapshot.Name != "" {
				title = w.transcript.Snapshot.Name
			} else {
				for _, s := range w.sessions {
					if s.ID == w.activeSessionID {
						title = w.sessionTitle(s)
						break
					}
				}
			}
			if w.transcript.Snapshot.Model.ID != "" {
				sub = w.transcript.Snapshot.Model.Provider + " / " + w.transcript.Snapshot.Model.ID
			}
		} else if w.activeSessionID != "" {
			for _, s := range w.sessions {
				if s.ID == w.activeSessionID {
					title = w.sessionTitle(s)
					break
				}
			}
		}

		ui.Column(c).Gap(1).Grow(1).Children(func() {
			ui.Text(c, title).FontWeight(600).FontSize(13.5).MaxLines(1)
			if sub != "" {
				ui.Text(c, sub).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
			}
		})

		if w.currentPhase() == "turn" {
			ui.Row(c).Padding(3, 8).Gap(6).Radius(999).Background(pal.CyanSubtle).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
				ui.Text(c, "生成中").FontSize(11.5).TextColor(pal.Cyan).FontWeight(500)
			})
		}

		if w.showMetrics {
			metric := fmt.Sprintf("Heap %.1fMB · Sys %.1fMB · %.1fms", w.heapMB, w.sysMB, w.lastFrameMs)
			ui.Text(c, metric).FontSize(11).TextColor(t.TextMuted)
		}

		fileLabel := "文件与差异"
		if w.filePane.Open {
			fileLabel = "收起文件"
		}
		if ui.Button(c, fileLabel).Key("toggle-filepane").Padding(4, 8).Clicked() {
			w.toggleFilePane()
		}

		themeLabel := "暗色"
		if t.Dark {
			themeLabel = "亮色"
		}
		if ui.Button(c, themeLabel).Key("toggle-theme").Padding(4, 8).Clicked() {
			if t.Dark {
				w.themeOverride = 1
			} else {
				w.themeOverride = 2
			}
		}
	})
}

func (w *Workbench) viewQueuedPrompts(c *ui.Context, pal Palette) {
	b := w.peekBucket(w.activeSessionID)
	if b == nil || len(b.QueuedPrompts) == 0 {
		return
	}
	t := c.Theme()
	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 6, 24).Children(func() {
		ui.Column(c).MaxWidth(w.chatMaxWidth()).FillWidth().Padding(8, 12).Gap(4).Radius(10).
			Background(pal.SurfaceCard).Border(1, pal.BorderSubtle).Children(func() {
			ui.Text(c, fmt.Sprintf("待发队列 (%d)", len(b.QueuedPrompts))).
				FontSize(11.5).FontWeight(600).TextColor(t.TextMuted)
			for idx, item := range b.QueuedPrompts {
				qItem := item
				preview := firstLine(qItem.Text)
				if preview == "" && len(qItem.Attachments) > 0 {
					preview = fmt.Sprintf("[%d 个附件]", len(qItem.Attachments))
				}
				editing := w.editingQueueID == qItem.ID
				bg := ui.Transparent
				if editing {
					bg = pal.SelectedBg
				}
				ui.Row(c).Key("qrow:"+qItem.ID).FillWidth().Padding(4, 6).Radius(6).
					Background(bg).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("%d.", idx+1)).FontSize(11.5).TextColor(t.TextMuted)
					ui.Text(c, preview).FontSize(12.5).MaxLines(1).Grow(1)
					if len(qItem.Attachments) > 0 && qItem.Text != "" {
						ui.Text(c, fmt.Sprintf("+%d 附件", len(qItem.Attachments))).
							FontSize(11).TextColor(t.TextMuted)
					}
					if w.currentPhase() == "turn" && strings.TrimSpace(qItem.Text) != "" {
						if ui.Button(c, "引导").Key("qsteer:"+qItem.ID).Padding(1, 6).FontSize(11.5).Clicked() {
							w.steerQueuedPrompt(w.activeSessionID, qItem.ID)
						}
					}
					if ui.Button(c, "编辑").Key("qedit:"+qItem.ID).Padding(1, 6).FontSize(11.5).Clicked() {
						w.startEditQueuedPrompt(w.activeSessionID, qItem.ID)
					}
					if ui.Button(c, "移除").Key("qdel:"+qItem.ID).Padding(1, 6).FontSize(11.5).Clicked() {
						if w.editingQueueID == qItem.ID {
							w.cancelEditQueuedPrompt()
						}
						w.removeQueuedPrompt(w.activeSessionID, qItem.ID, true)
					}
				})
			}
		})
	})
}

func (w *Workbench) viewComposer(c *ui.Context, pal Palette, lockedByExt bool) {
	t := c.Theme()
	phase := w.currentPhase()
	streaming := phase == "turn"
	disabled := w.activeSessionID == "" || !w.connected || lockedByExt

	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 16, 24).Children(func() {
		card := ui.Column(c).Key("composer-card").MaxWidth(w.chatMaxWidth()).FillWidth().
			Padding(10, 12).Gap(8).Radius(12).Background(pal.SurfaceCard)
		if !disabled {
			if dropped := card.DroppedFiles(); len(dropped) > 0 {
				w.stageFilePaths(dropped)
			}
		}
		borderColor := t.Border
		if !disabled && card.FileDragOver() {
			borderColor = t.Accent
		}
		card.Border(1, borderColor).Children(func() {
			if w.editingQueueID != "" {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(2, 4).Children(func() {
					ui.Text(c, "正在编辑待发消息").FontSize(11.5).FontWeight(600).TextColor(t.Accent)
					ui.Text(c, "按 Enter 保存，Esc 取消").FontSize(11.5).TextColor(t.TextMuted)
				})
			}
			if len(w.attachments) > 0 {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					for i, att := range w.attachments {
						idx := i
						ui.Row(c).Key(fmt.Sprintf("att:%d:%s", idx, att.ID)).
							Padding(3, 8).Gap(6).Radius(6).Background(t.Surface).
							Border(1, pal.BorderSubtle).AlignItems(ui.Center).Children(func() {
							ui.Text(c, att.Name).FontSize(12).MaxLines(1)
							if att.Size > 0 {
								ui.Text(c, formatAttachmentSize(att.Size)).FontSize(11).TextColor(t.TextMuted)
							}
							if ui.Button(c, "×").Key(fmt.Sprintf("att-rm:%d:%s", idx, att.ID)).
								Padding(0, 4).Background(ui.Transparent).Border(0, ui.Transparent).
								TextColor(t.TextMuted).FontSize(12).Clicked() {
								w.removeAttachmentAt(idx)
							}
						})
					}
					if len(w.attachments) > 1 {
						if ui.Button(c, "清空").Key("clear-attachments").Padding(1, 6).FontSize(11.5).Clicked() {
							w.clearAttachments(true)
						}
					}
				})
			}
			ph := "按 / 使用命令或技能，@ 引用文件，Enter 发送"
			if lockedByExt {
				ph = "请先在上方完成选择…"
			} else if w.editingQueueID != "" {
				ph = "编辑待发消息，Enter 保存，Esc 取消…"
			} else if streaming {
				ph = "按 Enter 加入待发队列，Ctrl + Enter 引导当前回合"
			} else if disabled {
				ph = "先选择或新建一个会话…"
			}
			c.Key(fmt.Sprintf("composer-%d", w.composerKey))
			area := ui.TextArea(c, &w.draft).
				Placeholder(ph).
				Label("消息输入框").
				Lines(1, 8).
				FillWidth().
				Border(0, ui.Transparent).
				Background(ui.Transparent).
				Padding(4, 2).
				Disabled(disabled).
				OnPaste(w.handleComposerPaste).
				OnTextKey(func(k ui.TextKey) bool {
					switch {
					case k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super):
						if strings.TrimSpace(k.Text()) != "" || (!streaming && len(w.attachments) > 0) {
							w.submitTextWithMode(k.Text(), true)
							k.SetText("")
						}
						return true
					case k.Key == ui.KeyEnter && k.Mods == 0:
						if w.editingQueueID != "" || strings.TrimSpace(k.Text()) != "" || len(w.attachments) > 0 {
							w.submitTextWithMode(k.Text(), false)
							k.SetText("")
						}
						return true
					case k.Key == ui.KeyUp && k.Mods == 0 && w.composerTrigger == nil && !strings.Contains(k.Text(), "\n"):
						if next, ok := w.navigatePromptHistory(-1); ok {
							w.draft = next
							k.SetText(next)
							w.saveActiveToBucket()
							return true
						}
					case k.Key == ui.KeyDown && k.Mods == 0 && w.composerTrigger == nil && !strings.Contains(k.Text(), "\n"):
						if next, ok := w.navigatePromptHistory(1); ok {
							w.draft = next
							k.SetText(next)
							w.saveActiveToBucket()
							return true
						}
					case k.Key == ui.KeyEscape && k.Mods == 0:
						if w.composerTrigger != nil {
							w.composerTrigger = nil
							w.mentionResults = nil
							return true
						}
						if w.editingQueueID != "" {
							w.cancelEditQueuedPrompt()
							k.SetText("")
							return true
						}
						if streaming {
							w.abortTurn()
							return true
						}
					}
					return false
				})
			if area.Changed() {
				w.saveActiveToBucket()
				w.updateComposerTrigger()
			}

			w.viewComposerControls(c, pal, streaming, disabled)
		})
	})
}
