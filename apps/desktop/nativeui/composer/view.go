package composer

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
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
						ui.Text(c, entry.Path).FontSize(12.5).MaxLines(1)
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
						ui.Text(c, "/"+cmd.Name).FontSize(12.5).FontWeight(600).TextColor(t.Accent)
						if cmd.Description != "" {
							ui.Text(c, cmd.Description).FontSize(12).TextColor(t.TextMuted).MaxLines(1).Grow(1)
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
					ui.Text(c, preview).FontSize(12.5).MaxLines(1).Grow(1)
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
	t := c.Theme()
	phase := hub.CurrentPhase()
	streaming := phase == "turn"
	disabled := hub.ActiveSessionID == "" || !hub.Connected || lockedByExt
	maxW := session.ChatMaxWidth(hub.Prefs.ChatWidth)

	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 16, 24).Children(func() {
		card := ui.Column(c).Key("composer-card").MaxWidth(maxW).FillWidth().
			Padding(10, 12).Gap(8).Radius(12).Background(pal.SurfaceCard)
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
			if hub.EditingQueueID != "" {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(2, 4).Children(func() {
					ui.Text(c, "正在编辑待发消息").FontSize(11.5).FontWeight(600).TextColor(t.Accent)
					ui.Text(c, "按 Enter 保存，Esc 取消").FontSize(11.5).TextColor(t.TextMuted)
				})
			}
			if len(hub.Attachments) > 0 {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					for i, att := range hub.Attachments {
						idx := i
						ui.Row(c).Key(fmt.Sprintf("att:%d:%s", idx, att.ID)).
							Padding(3, 8).Gap(6).Radius(6).Background(t.Surface).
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
			ph := "按 / 使用命令或技能，@ 引用文件，Enter 发送"
			if lockedByExt {
				ph = "请先在上方完成选择…"
			} else if hub.EditingQueueID != "" {
				ph = "编辑待发消息，Enter 保存，Esc 取消…"
			} else if streaming {
				ph = "按 Enter 加入待发队列，Ctrl + Enter 引导当前回合"
			} else if disabled {
				ph = "先选择或新建一个会话…"
			}
			c.Key(fmt.Sprintf("composer-%d", st.ComposerKey))
			area := ui.TextAreaBuffer(c, st.Buf).
				Placeholder(ph).
				Label("消息输入框").
				Lines(1, 8).
				FillWidth().
				Border(0, ui.Transparent).
				Background(ui.Transparent).
				Padding(4, 2).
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
			if ver := st.Buf.Version(); area.Changed() || ver != st.LastBufVersion {
				st.LastBufVersion = ver
				hub.Draft = st.Buf.String()
				hub.SaveActiveToBucket()
				st.UpdateTrigger(hub)
			}

			viewControls(c, pal, st, hub, streaming, disabled, act)
		})
	})
}

func viewControls(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, streaming, disabled bool, act Actions) {
	t := c.Theme()

	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		if act.HasPickFiles && act.PickFiles != nil && !disabled {
			ui.Toolbar(c, func() {
				if theme.IconButton(c, "paperclip", "添加附件").Key("add-attachment").Clicked() {
					act.PickFiles()
				}
			}).Label("输入工具").Padding(0).Shrink(0)
		}

		ui.Spacer(c)

		if hub.ContextUsage != nil && hub.ContextUsage.Window > 0 {
			pct := int(float64(hub.ContextUsage.Used) / float64(hub.ContextUsage.Window) * 100)
			ctxText := fmt.Sprintf("上下文 %dk/%dk (%d%%)", hub.ContextUsage.Used/1000, hub.ContextUsage.Window/1000, pct)
			ctxBtn := ui.Button(c, fmt.Sprintf("%d%%", pct)).Key("context-usage-btn").Label(ctxText).Tooltip(ctxText).
				Padding(3, 8).Radius(6).Background(ui.Transparent).
				Border(0, ui.Transparent).TextColor(t.TextMuted).FontSize(11.5)
			if ctxBtn.Clicked() {
				st.ContextMenuOpen = !st.ContextMenuOpen
			}
			ui.Popover(c, ctxBtn, &st.ContextMenuOpen, func() {
				ui.Column(c).Width(260).Padding(10, 12).Gap(8).Children(func() {
					ui.Text(c, fmt.Sprintf("上下文占用 %d%%", pct)).FontSize(13).FontWeight(600)
					ui.Text(c, fmt.Sprintf("%d / %d tokens", hub.ContextUsage.Used, hub.ContextUsage.Window)).
						FontSize(12).TextColor(t.TextMuted)
					if hub.ContextUsage.Tokens != nil {
						tok := hub.ContextUsage.Tokens
						ui.Text(c, fmt.Sprintf("输入 %d · 输出 %d · 缓存 %d", tok.Input, tok.Output, tok.CacheRead)).
							FontSize(11.5).TextColor(t.TextMuted)
						if tok.Cost > 0 {
							ui.Text(c, fmt.Sprintf("累计费用 $%.4f", tok.Cost)).FontSize(11.5).TextColor(t.TextMuted)
						}
					}
					if ui.Button(c, "压缩上下文").Key("popover-compact").Disabled(streaming || disabled).FillWidth().Padding(5, 10).Clicked() {
						st.ContextMenuOpen = false
						hub.RunCompact("")
					}
				})
			})
		}

		models := hub.AvailableModels()
		if len(models) > 0 && hub.Transcript != nil && !streaming {
			curLabel := hub.Transcript.Snapshot.Model.Provider + "/" + hub.Transcript.Snapshot.Model.ID
			btn := ui.Button(c, "").Key("model-picker").Label(curLabel).Tooltip("选择模型").Padding(4, 8).Children(func() {
				ui.Icon(c, theme.Icon("cpu")).Size(14, 14).TextColor(t.TextMuted)
				ui.Text(c, curLabel).FontSize(12.5).MaxLines(1)
				ui.Icon(c, theme.Icon("chevron-down")).Size(12, 12).TextColor(t.TextMuted)
			})
			if btn.Clicked() {
				st.ModelMenuOpen = !st.ModelMenuOpen
			}
			ui.Popover(c, btn, &st.ModelMenuOpen, func() {
				ui.Column(c).Width(340).MaxHeight(360).Padding(8).Gap(6).Children(func() {
					c.Key("model-filter")
					ui.TextInput(c, &st.ModelFilter).Placeholder("筛选模型…").FillWidth()
					q := strings.ToLower(strings.TrimSpace(st.ModelFilter))
					var favs, others []gateway.ModelMetadata
					for _, m := range models {
						label := m.Provider + "/" + m.ID
						if q != "" && !strings.Contains(strings.ToLower(label), q) && !strings.Contains(strings.ToLower(m.Name), q) {
							continue
						}
						if session.IsFavoriteModel(hub.Prefs, m.Provider, m.ID) {
							favs = append(favs, m)
						} else {
							others = append(others, m)
						}
					}
					renderModelRow := func(prefix string, m gateway.ModelMetadata) {
						label := m.Provider + "/" + m.ID
						active := m.Provider == hub.Transcript.Snapshot.Model.Provider && m.ID == hub.Transcript.Snapshot.Model.ID
						fav := session.IsFavoriteModel(hub.Prefs, m.Provider, m.ID)
						bg := ui.Transparent
						if active {
							bg = pal.SelectedBg
						}
						row := ui.Row(c).Key(prefix+label).FillWidth().Padding(5, 8).Radius(6).
							Background(bg).Gap(6).AlignItems(ui.Center)
						row.Children(func() {
							favLabel := "收藏模型"
							favColor := t.TextMuted
							if fav {
								favLabel = "取消收藏"
								favColor = t.Accent
							}
							ui.Toolbar(c, func() {
								if theme.IconButton(c, "pin", favLabel).Key("fav:"+prefix+label).TextColor(favColor).Clicked() {
									hub.ToggleFavoriteModel(m.Provider, m.ID)
								}
							}).Label("模型操作").Padding(0).Shrink(0)
							pick := ui.Row(c).Key("pick:"+prefix+label).Grow(1).AlignItems(ui.Center).
								Gap(6).Cursor(ui.CursorPointer)
							pick.Children(func() {
								ui.Text(c, label).FontSize(12.5).MaxLines(1).Grow(1)
								if active {
									ui.Text(c, "当前").FontSize(11).TextColor(t.Accent)
								}
							})
							if pick.Clicked() {
								st.ModelMenuOpen = false
								hub.SetModel(gateway.ModelRef{Provider: m.Provider, ID: m.ID})
							}
						})
					}
					ui.Scroll(c).MaxHeight(280).FillWidth().Children(func() {
						ui.Column(c).FillWidth().Gap(2).Children(func() {
							if len(favs) > 0 {
								ui.Text(c, "收藏").FontSize(11).TextColor(t.TextMuted).Padding(2, 6)
								for _, m := range favs {
									renderModelRow("f:", m)
								}
							}
							if len(others) > 0 {
								if len(favs) > 0 {
									ui.Text(c, "全部模型").FontSize(11).TextColor(t.TextMuted).Padding(4, 6, 2, 6)
								}
								for _, m := range others {
									renderModelRow("m:", m)
								}
							}
						})
					})
				})
			})
		}

		if levels := hub.ThinkingOptionsForActive(); len(levels) > 0 && hub.Transcript != nil && !streaming {
			selected := hub.Transcript.Snapshot.ThinkingLevel
			if selected == "" {
				selected = levels[0]
			}
			c.Key("thinking-select")
			if ui.Select(c, &selected, levels).Label("思考强度").Padding(4, 8).Changed() {
				hub.SetThinkingLevel(selected)
			}
		}

		hasPayload := strings.TrimSpace(hub.Draft) != "" || len(hub.Attachments) > 0
		if hub.EditingQueueID != "" {
			if theme.IconButton(c, "x", "取消编辑").Key("cancel-queue-edit").Clicked() {
				hub.CancelEditQueuedPrompt()
			}
			if theme.PrimaryIconButton(c, "check", "保存修改").Key("send-btn").Disabled(disabled).Clicked() {
				hub.SubmitTextWithMode(hub.Draft, false)
			}
		} else if streaming {
			if hasPayload {
				if theme.PrimaryIconButton(c, "list-plus", "加入待发队列").Key("send-btn").Disabled(disabled).Clicked() {
					hub.SubmitTextWithMode(hub.Draft, false)
				}
			}
			if theme.IconButton(c, "square", "停止").Key("stop-turn").
				Background(pal.DangerSolid).TextColor(t.AccentText).Border(0, ui.Transparent).Clicked() {
				hub.AbortTurn()
			}
		} else {
			if theme.PrimaryIconButton(c, "arrow-up", "发送").Key("send-btn").
				Disabled(disabled || !hasPayload).Clicked() {
				hub.SubmitTextWithMode(hub.Draft, false)
			}
		}
	})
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
