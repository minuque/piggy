package composer

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type Actions struct {
	HasPickFiles bool
	PickFiles    func()
}

func ViewPopup(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	trig := st.Trigger
	if trig == nil {
		return
	}
	t := c.Theme()
	maxW := session.ChatMaxWidth(hub.Prefs.ChatWidth)
	if trig.Kind == "file" {
		if len(st.MentionResults) == 0 {
			return
		}
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 6, 24).Children(func() {
			ui.Column(c).MaxWidth(maxW).FillWidth().Padding(6, 8).Gap(2).Radius(10).
				Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
				ui.Text(c, "引用文件").FontSize(11).TextColor(t.TextMuted).Padding(2, 6)
				for idx, entry := range st.MentionResults {
					row := ui.Row(c).Key(fmt.Sprintf("mention:%d:%s", idx, entry.Path)).
						FillWidth().Padding(5, 8).Radius(6).Gap(8).AlignItems(ui.Center).
						Cursor(ui.CursorPointer)
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if row.Hovered() {
							p.Fill(r, pal.HoverBg, 6)
						}
					})
					row.Children(func() {
						badge := "文件"
						if entry.Kind == "directory" {
							badge = "目录"
						}
						ui.Text(c, badge).FontSize(11).TextColor(t.TextMuted)
						ui.Text(c, entry.Path).FontSize(pal.FontPx(12.5)).MaxLines(1)
					})
					if row.Clicked() {
						hub.Draft = ReplaceRuneRange(hub.Draft, trig.StartRune, trig.EndRune, "@"+entry.Path+" ")
						st.Reset(hub.Draft)
						hub.SaveActiveToBucket()
					}
				}
			})
		})
		return
	}

	if trig.Kind == "slash" {
		cmds := SlashCandidates(hub, trig.Query)
		if len(cmds) == 0 {
			return
		}
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 6, 24).Children(func() {
			ui.Column(c).MaxWidth(maxW).FillWidth().Padding(6, 8).Gap(2).Radius(10).
				Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
				ui.Text(c, "命令与技能").FontSize(11).TextColor(t.TextMuted).Padding(2, 6)
				for idx, cmd := range cmds {
					row := ui.Row(c).Key(fmt.Sprintf("slash:%d:%s", idx, cmd.Name)).
						FillWidth().Padding(5, 8).Radius(6).Gap(10).AlignItems(ui.Center).
						Cursor(ui.CursorPointer)
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						if row.Hovered() {
							p.Fill(r, pal.HoverBg, 6)
						}
					})
					row.Children(func() {
						ui.Text(c, "/"+cmd.Name).FontSize(pal.FontPx(12.5)).FontWeight(600).TextColor(t.Accent)
						if cmd.Description != "" {
							ui.Text(c, cmd.Description).FontSize(pal.FontPx(12)).TextColor(t.TextMuted).MaxLines(1).Grow(1)
						}
					})
					if row.Clicked() {
						switch cmd.Name {
						case "compact":
							hub.Draft = ""
							st.Reset("")
							hub.RunCompact("")
						case "reload":
							hub.Draft = ""
							st.Reset("")
							hub.RunReload()
						case "new":
							hub.Draft = ""
							st.Reset("")
							hub.CreateSession("")
						default:
							hub.Draft = "/" + cmd.Name + " "
							st.Reset(hub.Draft)
							hub.SaveActiveToBucket()
						}
					}
				}
			})
		})
	}
}

func ViewQueuedPrompts(c *ui.Context, pal theme.Palette, hub *session.Hub) {
	b := hub.PeekBucket(hub.ActiveSessionID)
	if b == nil || len(b.QueuedPrompts) == 0 {
		return
	}
	t := c.Theme()
	maxW := session.ChatMaxWidth(hub.Prefs.ChatWidth)
	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 6, 24).Children(func() {
		ui.Column(c).MaxWidth(maxW).FillWidth().Padding(8, 12).Gap(4).Radius(10).
			Background(pal.SurfaceCard).Border(1, pal.BorderSubtle).Children(func() {
			ui.Text(c, fmt.Sprintf("待发队列 (%d)", len(b.QueuedPrompts))).
				FontSize(11.5).FontWeight(600).TextColor(t.TextMuted)
			for idx, item := range b.QueuedPrompts {
				qItem := item
				preview := session.FirstLine(qItem.Text)
				if preview == "" && len(qItem.Attachments) > 0 {
					preview = fmt.Sprintf("[%d 个附件]", len(qItem.Attachments))
				}
				editing := hub.EditingQueueID == qItem.ID
				bg := ui.Transparent
				if editing {
					bg = pal.SelectedBg
				}
				ui.Row(c).Key("qrow:"+qItem.ID).FillWidth().Padding(4, 6).Radius(6).
					Background(bg).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("%d.", idx+1)).FontSize(11.5).TextColor(t.TextMuted)
					ui.Text(c, preview).FontSize(pal.FontPx(12.5)).MaxLines(1).Grow(1)
					if len(qItem.Attachments) > 0 && qItem.Text != "" {
						ui.Text(c, fmt.Sprintf("+%d 附件", len(qItem.Attachments))).
							FontSize(11).TextColor(t.TextMuted)
					}
					if hub.CurrentPhase() == "turn" && strings.TrimSpace(qItem.Text) != "" {
						if ui.Button(c, "引导").Key("qsteer:"+qItem.ID).Padding(1, 6).FontSize(11.5).Clicked() {
							hub.SteerQueuedPrompt(hub.ActiveSessionID, qItem.ID)
						}
					}
					ui.Toolbar(c, func() {
						if theme.IconButton(c, "square-pen", "编辑").Key("qedit:"+qItem.ID).Clicked() {
							hub.StartEditQueuedPrompt(hub.ActiveSessionID, qItem.ID)
						}
						if theme.IconButton(c, "x", "移除").Key("qdel:"+qItem.ID).Clicked() {
							if hub.EditingQueueID == qItem.ID {
								hub.CancelEditQueuedPrompt()
							}
							hub.RemoveQueuedPrompt(hub.ActiveSessionID, qItem.ID, true)
						}
					}).Label("待发操作").Padding(0).Shrink(0)
				})
			}
		})
	})
}

func View(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, lockedByExt bool, act Actions) {
	phase := hub.CurrentPhase()
	streaming := phase == "turn"
	disabled := hub.ActiveSessionID == "" || !hub.Connected || lockedByExt
	maxW := session.ChatMaxWidth(hub.Prefs.ChatWidth)

	nextMultiline := shouldUseMultiline(pal, st, hub, maxW)
	if nextMultiline != st.Multiline {
		if st.InputFocused {
			st.RefocusInput = true
		}
		st.Multiline = nextMultiline
	}

	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 16, 24).Children(func() {
		if st.Multiline {
			viewMultilineCard(c, pal, st, hub, streaming, disabled, lockedByExt, maxW, act)
		} else {
			viewSingleLinePill(c, pal, st, hub, streaming, disabled, lockedByExt, maxW, act)
		}
	})
}

func shouldUseMultiline(pal theme.Palette, st *State, hub *session.Hub, maxW float32) bool {
	if len(hub.Attachments) > 0 || hub.EditingQueueID != "" {
		return true
	}
	draft := st.Draft()
	if draft == "" {
		return false
	}
	if strings.Contains(draft, "\n") {
		return true
	}
	slotW := st.SingleLineWidth
	if slotW < 120 {
		slotW = max(180, maxW-260)
	}
	textW, _ := ui.ShapeText(draft, ui.Font{Family: pal.UIFont, Size: pal.UISize}, 0).Size()
	if st.Multiline {
		return textW > slotW-40
	}
	return textW > slotW-12
}

func viewSingleLinePill(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, streaming, disabled, lockedByExt bool, maxW float32, act Actions) {
	t := c.Theme()
	card := ui.Row(c).Key("composer-card").MaxWidth(maxW).FillWidth().
		Padding(6, 8, 6, 8).Gap(6).Radius(24).
		Background(pal.SurfaceCard).AlignItems(ui.Center)
	if !disabled {
		if dropped := card.DroppedFiles(); len(dropped) > 0 {
			hub.StageFilePaths(dropped)
		}
	}
	borderColor := t.Border
	if !disabled && card.FileDragOver() {
		borderColor = t.Accent
	}
	card.Border(1, borderColor).Children(func() {
		viewAttachButton(c, pal, disabled, act)
		area := buildComposerTextArea(c, pal, st, hub, streaming, disabled, lockedByExt, false)
		if w := area.Bounds().W; w > 80 {
			st.SingleLineWidth = w
		}
		if !streaming {
			viewModelPicker(c, pal, st, hub)
		}
		viewActionButtons(c, pal, hub, streaming, disabled)
	})
}

func viewMultilineCard(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, streaming, disabled, lockedByExt bool, maxW float32, act Actions) {
	t := c.Theme()
	card := ui.Column(c).Key("composer-card").MaxWidth(maxW).FillWidth().
		Padding(10, 8, 6, 8).Gap(8).Radius(16).
		Background(pal.SurfaceCard)
	if !disabled {
		if dropped := card.DroppedFiles(); len(dropped) > 0 {
			hub.StageFilePaths(dropped)
		}
	}
	borderColor := t.Border
	if !disabled && card.FileDragOver() {
		borderColor = t.Accent
	}
	card.Border(1, borderColor).Children(func() {
		ui.Column(c).FillWidth().Padding(0, 6).Gap(8).Children(func() {
			if hub.EditingQueueID != "" {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "正在编辑待发消息").FontSize(11.5).FontWeight(600).TextColor(t.Accent)
					ui.Text(c, "按 Enter 保存，Esc 取消").FontSize(11.5).TextColor(t.TextMuted)
				})
			}
			if len(hub.Attachments) > 0 {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					for i, att := range hub.Attachments {
						idx := i
						ui.Row(c).Key(fmt.Sprintf("att:%d:%s", idx, att.ID)).
							Padding(3, 8).Gap(6).Radius(8).Background(t.Surface).
							Border(1, pal.BorderSubtle).AlignItems(ui.Center).Children(func() {
							ui.Text(c, att.Name).FontSize(12).MaxLines(1)
							if att.Size > 0 {
								ui.Text(c, FormatAttachmentSize(att.Size)).FontSize(11).TextColor(t.TextMuted)
							}
							ui.Toolbar(c, func() {
								if theme.IconButton(c, "x", "移除附件").Key(fmt.Sprintf("att-rm:%d:%s", idx, att.ID)).Clicked() {
									hub.RemoveAttachmentAt(idx)
								}
							}).Label("附件操作").Padding(0).Shrink(0)
						})
					}
					if len(hub.Attachments) > 1 {
						if ui.Button(c, "清空").Key("clear-attachments").Padding(1, 6).FontSize(11.5).Clicked() {
							hub.ClearAttachments(true)
						}
					}
				})
			}

			buildComposerTextArea(c, pal, st, hub, streaming, disabled, lockedByExt, true)
		})

		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			viewAttachButton(c, pal, disabled, act)
			ui.Spacer(c)
			if !streaming {
				viewModelPicker(c, pal, st, hub)
			}
			viewActionButtons(c, pal, hub, streaming, disabled)
		})
	})
}

func buildComposerTextArea(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, streaming, disabled, lockedByExt, multiline bool) ui.Element {
	ph := "输入消息，/ 使用命令，@ 引用文件…"
	if lockedByExt {
		ph = "请先在上方完成选择…"
	} else if hub.EditingQueueID != "" {
		ph = "编辑待发消息，Enter 保存，Esc 取消…"
	} else if streaming {
		ph = "Enter 加入待发队列，Ctrl + Enter 引导当前回合"
	} else if disabled {
		ph = "先选择或新建一个会话…"
	}

	c.Key(fmt.Sprintf("composer-%d", st.ComposerKey))
	area := ui.TextAreaBufferBase(c, st.Buf).
		Placeholder(ph).
		Label("消息输入框").
		TextColor(c.Theme().Text).
		FontSize(pal.UISize).
		Disabled(disabled).
		OnPaste(func(text string) bool {
			return handlePaste(hub, text)
		}).
		OnTextKey(func(k ui.TextKey) bool {
			switch {
			case k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super):
				if strings.TrimSpace(k.Text()) != "" || (!streaming && len(hub.Attachments) > 0) {
					hub.SubmitTextWithMode(k.Text(), true)
					k.SetText("")
					st.LastBufVersion = st.Buf.Version()
				}
				return true
			case k.Key == ui.KeyEnter && k.Mods == 0:
				if hub.EditingQueueID != "" || strings.TrimSpace(k.Text()) != "" || len(hub.Attachments) > 0 {
					hub.SubmitTextWithMode(k.Text(), false)
					k.SetText("")
					st.LastBufVersion = st.Buf.Version()
				}
				return true
			case k.Key == ui.KeyUp && k.Mods == 0 && st.Trigger == nil && !strings.Contains(k.Text(), "\n"):
				if next, ok := hub.NavigatePromptHistory(-1); ok {
					k.SetText(next)
					st.LastBufVersion = st.Buf.Version()
					hub.Draft = next
					hub.SaveActiveToBucket()
					return true
				}
			case k.Key == ui.KeyDown && k.Mods == 0 && st.Trigger == nil && !strings.Contains(k.Text(), "\n"):
				if next, ok := hub.NavigatePromptHistory(1); ok {
					k.SetText(next)
					st.LastBufVersion = st.Buf.Version()
					hub.Draft = next
					hub.SaveActiveToBucket()
					return true
				}
			case k.Key == ui.KeyEscape && k.Mods == 0:
				if st.Trigger != nil {
					st.Trigger = nil
					st.MentionResults = nil
					return true
				}
				if hub.EditingQueueID != "" {
					hub.CancelEditQueuedPrompt()
					k.SetText("")
					st.LastBufVersion = st.Buf.Version()
					return true
				}
				if streaming {
					hub.AbortTurn()
					return true
				}
			}
			return false
		})
	if multiline {
		area.Lines(2, 8).FillWidth().Padding(2, 2)
	} else {
		area.Lines(1, 1).Grow(1).MinWidth(0).Padding(0, 4)
	}
	if st.RefocusInput {
		st.RefocusInput = false
		area.Focus()
	}
	st.InputFocused = area.Focused()
	if ver := st.Buf.Version(); area.Changed() || ver != st.LastBufVersion {
		st.LastBufVersion = ver
		hub.Draft = st.Buf.String()
		hub.SaveActiveToBucket()
		st.UpdateTrigger(hub)
	}
	return area
}

func viewAttachButton(c *ui.Context, pal theme.Palette, disabled bool, act Actions) {
	if !act.HasPickFiles || act.PickFiles == nil || disabled {
		return
	}
	t := c.Theme()
	btn := ui.ButtonBase(c).Key("add-attachment").Label("添加附件").Tooltip("添加附件").
		Size(34, 34).Radius(17).Justify(ui.Center).AlignItems(ui.Center).Shrink(0)
	btn.Draw(func(p *ui.Painter, r ui.Rect) {
		if btn.Hovered() {
			p.Fill(r, pal.HoverBg, 17)
		}
	})
	btn.Children(func() {
		theme.GlyphFor(c, btn, "plus", 18, t.TextMuted)
	})
	if btn.Clicked() {
		act.PickFiles()
	}
}

func viewActionButtons(c *ui.Context, pal theme.Palette, hub *session.Hub, streaming, disabled bool) {
	t := c.Theme()
	hasPayload := strings.TrimSpace(hub.Draft) != "" || len(hub.Attachments) > 0

	if hub.EditingQueueID != "" {
		cancel := ui.ButtonBase(c).Key("cancel-queue-edit").Label("取消编辑").Tooltip("取消编辑").
			Size(34, 34).Radius(17).Justify(ui.Center).AlignItems(ui.Center).Shrink(0)
		cancel.Draw(func(p *ui.Painter, r ui.Rect) {
			if cancel.Hovered() {
				p.Fill(r, pal.HoverBg, 17)
			}
		})
		cancel.Children(func() { theme.GlyphFor(c, cancel, "x", 16, t.TextMuted) })
		if cancel.Clicked() {
			hub.CancelEditQueuedPrompt()
		}

		save := ui.ButtonBase(c).Key("send-btn").Label("保存修改").Tooltip("保存修改").
			Size(34, 34).Radius(17).Background(t.Accent).
			Justify(ui.Center).AlignItems(ui.Center).Disabled(disabled).Shrink(0)
		save.Children(func() { theme.GlyphFor(c, save, "check", 16, t.AccentText) })
		if save.Clicked() {
			hub.SubmitTextWithMode(hub.Draft, false)
		}
		return
	}

	if streaming {
		if hasPayload {
			queue := ui.ButtonBase(c).Key("send-btn").Label("加入待发队列").Tooltip("加入待发队列").
				Size(34, 34).Radius(17).Background(t.Accent).
				Justify(ui.Center).AlignItems(ui.Center).Disabled(disabled).Shrink(0)
			queue.Children(func() { theme.GlyphFor(c, queue, "list-plus", 16, t.AccentText) })
			if queue.Clicked() {
				hub.SubmitTextWithMode(hub.Draft, false)
			}
		}
		stop := ui.ButtonBase(c).Key("stop-turn").Label("停止").Tooltip("停止生成").
			Size(34, 34).Radius(17).Background(pal.DangerSolid).
			Justify(ui.Center).AlignItems(ui.Center).Shrink(0)
		stop.Children(func() { theme.GlyphFor(c, stop, "square", 14, t.AccentText) })
		if stop.Clicked() {
			hub.AbortTurn()
		}
		return
	}

	canSend := !disabled && hasPayload
	bg := t.SurfaceHover
	fg := t.TextMuted
	if canSend {
		bg = t.Accent
		fg = t.AccentText
	}
	send := ui.ButtonBase(c).Key("send-btn").Label("发送").Tooltip("发送").
		Size(34, 34).Radius(17).Background(bg).
		Justify(ui.Center).AlignItems(ui.Center).Disabled(!canSend).Shrink(0)
	send.Children(func() { theme.GlyphFor(c, send, "arrow-up", 17, fg) })
	if send.Clicked() {
		hub.SubmitTextWithMode(hub.Draft, false)
	}
}

func handlePaste(hub *session.Hub, text string) bool {
	if text == "" {
		if png := mygo.Clipboard.ReadImage(); len(png) > 0 {
			name := fmt.Sprintf("clipboard-%d.png", time.Now().Unix())
			hub.StageBytes(name, "image/png", png)
			return true
		}
	}
	return false
}
