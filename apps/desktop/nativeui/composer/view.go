package composer

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type Actions struct {
	HasPickFiles bool
	PickFiles    func()
}

func ViewPopup(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		trig := st.Trigger.Get()
		if trig == nil {
			return
		}
		if trig.Kind == "file" {
			entries := st.MentionResults.Get()
			if len(entries) == 0 {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24, 6, 24)).Children(func() {
				ui.Column().Style(
					s.MaxWidth(func() s.Length { return s.Px(ts.ChatWidth.Get()) }),
					s.Width(s.Fill),
					s.Padding(6, 8),
					s.Gap(2),
					s.Radius(10),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					ui.Text("引用文件").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(2, 6))
					for idx, entry := range entries {
						e := entry
						row := ui.Row().Key(fmt.Sprintf("mention:%d:%s", idx, e.Path)).
							Style(
								s.Width(s.Fill),
								s.Padding(5, 8),
								s.Radius(6),
								s.Gap(8),
								s.Align(s.Center),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(theme.HoverBg)),
							)
						row.Children(func() {
							badge := "文件"
							if e.Kind == "directory" {
								badge = "目录"
							}
							ui.Text(badge).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							ui.Text(e.Path).Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.MaxLines(1))
						})
						row.OnClick(func() {
							hub.Draft = ReplaceRuneRange(hub.Draft, trig.StartRune, trig.EndRune, "@"+e.Path+" ")
							st.Reset(hub.Draft)
							hub.SaveActiveToBucket()
						})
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
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24, 6, 24)).Children(func() {
				ui.Column().Style(
					s.MaxWidth(func() s.Length { return s.Px(ts.ChatWidth.Get()) }),
					s.Width(s.Fill),
					s.Padding(6, 8),
					s.Gap(2),
					s.Radius(10),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					ui.Text("命令与技能").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(2, 6))
					for idx, cmd := range cmds {
						item := cmd
						row := ui.Row().Key(fmt.Sprintf("slash:%d:%s", idx, item.Name)).
							Style(
								s.Width(s.Fill),
								s.Padding(5, 8),
								s.Radius(6),
								s.Gap(10),
								s.Align(s.Center),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(theme.HoverBg)),
							)
						row.Children(func() {
							ui.Text("/"+item.Name).Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.FontWeight(600), s.TextColor(s.Palette.Accent))
							if item.Description != "" {
								ui.Text(item.Description).Style(s.FontSize(func() float32 { return ts.FontPx(12) }), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Grow(1))
							}
						})
						row.OnClick(func() {
							switch item.Name {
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
								hub.Draft = "/" + item.Name + " "
								st.Reset(hub.Draft)
								hub.SaveActiveToBucket()
							}
						})
					}
				})
			})
		}
	})
}

func ViewQueuedPrompts(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(func() bool { return len(st.QueueSig.Get()) > 0 }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24, 6, 24)).Children(func() {
			ui.Column().Style(
				s.MaxWidth(func() s.Length { return s.Px(ts.ChatWidth.Get()) }),
				s.Width(s.Fill),
				s.Padding(8, 12),
				s.Gap(4),
				s.Radius(10),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("待发队列 (%d)", len(st.QueueSig.Get())) }).
					Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				ui.Dynamic(func() {
					items := st.QueueSig.Get()
					for idx, item := range items {
						qItem := item
						preview := session.FirstLine(qItem.Text)
						if preview == "" && len(qItem.Attachments) > 0 {
							preview = fmt.Sprintf("[%d 个附件]", len(qItem.Attachments))
						}
						ui.Row().Key("qrow:"+qItem.ID).Style(
							s.Width(s.Fill),
							s.Padding(4, 6),
							s.Radius(6),
							s.Gap(8),
							s.Align(s.Center),
							s.Background(func() s.Color {
								if st.EditingQueueSig.Get() == qItem.ID {
									return theme.SelectedBg
								}
								return s.Transparent
							}),
						).Children(func() {
							ui.Textf("%d.", idx+1).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
							ui.Text(preview).Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.MaxLines(1), s.Grow(1))
							if len(qItem.Attachments) > 0 && qItem.Text != "" {
								ui.Textf("+%d 附件", len(qItem.Attachments)).
									Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							}
							ui.Show(func() bool { return st.StreamingSig.Get() && strings.TrimSpace(qItem.Text) != "" }, func() {
								ui.Button("引导").Key("qsteer:"+qItem.ID).Style(s.Padding(1, 6), s.FontSize(11.5)).OnClick(func() {
									hub.SteerQueuedPrompt(hub.ActiveSessionID, qItem.ID)
								})
							})
							ui.Toolbar(func() {
								theme.IconButton("square-pen", "编辑").Key("qedit:" + qItem.ID).OnClick(func() {
									hub.StartEditQueuedPrompt(hub.ActiveSessionID, qItem.ID)
								})
								theme.IconButton("x", "移除").Key("qdel:" + qItem.ID).OnClick(func() {
									if hub.EditingQueueID == qItem.ID {
										hub.CancelEditQueuedPrompt()
									}
									hub.RemoveQueuedPrompt(hub.ActiveSessionID, qItem.ID, true)
								})
							}).Label("待发操作").Style(s.Padding(0), s.NoShrink(true))
						})
					}
				})
			})
		})
	})
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24, 16, 24)).Children(func() {
		ui.Show(st.Multiline, func() {
			viewMultilineCard(ts, st, hub, act)
		}, func() {
			viewSingleLinePill(ts, st, hub, act)
		})
	})
}

func viewSingleLinePill(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	dragOver := ui.NewSignal(false)
	card := ui.Row().Key("composer-card").Style(
		s.MaxWidth(func() s.Length { return s.Px(ts.ChatWidth.Get()) }),
		s.Width(s.Fill),
		s.Padding(6, 8, 6, 8),
		s.Gap(6),
		s.Radius(24),
		s.Background(theme.SurfaceCard),
		s.Align(s.Center),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if !st.DisabledSig.Get() && dragOver.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}),
	).OnFileDragOver(dragOver.Set).OnFileDrop(func(files []string) {
		if !st.DisabledSig.Peek() && len(files) > 0 {
			hub.StageFilePaths(files)
		}
	})

	card.Children(func() {
		viewAttachButton(st, act)
		area := buildComposerTextArea(ts, st, hub, false)
		areaSize := area.Size()
		ui.Effect(func() {
			if w := areaSize.Get().Width; w > 80 {
				st.SingleLineWidth = w
			}
		})
		ui.Show(func() bool { return !st.StreamingSig.Get() }, func() {
			viewModelPicker(ts, st, hub)
		})
		viewActionButtons(st, hub)
	})
}

func viewMultilineCard(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	dragOver := ui.NewSignal(false)
	card := ui.Column().Key("composer-card").Style(
		s.MaxWidth(func() s.Length { return s.Px(ts.ChatWidth.Get()) }),
		s.Width(s.Fill),
		s.Padding(10, 8, 6, 8),
		s.Gap(8),
		s.Radius(16),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if !st.DisabledSig.Get() && dragOver.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}),
	).OnFileDragOver(dragOver.Set).OnFileDrop(func(files []string) {
		if !st.DisabledSig.Peek() && len(files) > 0 {
			hub.StageFilePaths(files)
		}
	})

	card.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 6), s.Gap(8)).Children(func() {
			ui.Show(func() bool { return st.EditingQueueSig.Get() != "" }, func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text("正在编辑待发消息").Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(s.Palette.Accent))
					ui.Text("按 Enter 保存，Esc 取消").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Show(func() bool { return len(st.AttachmentsSig.Get()) > 0 }, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Dynamic(func() {
						atts := st.AttachmentsSig.Get()
						for i, att := range atts {
							idx := i
							a := att
							ui.Row().Key(fmt.Sprintf("att:%d:%s", idx, a.ID)).Style(
								s.Padding(3, 8),
								s.Gap(6),
								s.Radius(8),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1),
								s.BorderColor(theme.BorderSubtle),
								s.Align(s.Center),
							).Children(func() {
								ui.Text(a.Name).Style(s.FontSize(12), s.MaxLines(1))
								if a.Size > 0 {
									ui.Text(FormatAttachmentSize(a.Size)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								}
								ui.Toolbar(func() {
									theme.IconButton("x", "移除附件").Key(fmt.Sprintf("att-rm:%d:%s", idx, a.ID)).OnClick(func() {
										hub.RemoveAttachmentAt(idx)
									})
								}).Label("附件操作").Style(s.Padding(0), s.NoShrink(true))
							})
						}
						if len(atts) > 1 {
							ui.Button("清空").Key("clear-attachments").Style(s.Padding(1, 6), s.FontSize(11.5)).OnClick(func() {
								hub.ClearAttachments(true)
							})
						}
					})
				})
			})

			buildComposerTextArea(ts, st, hub, true)
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
			viewAttachButton(st, act)
			ui.Spacer()
			ui.Show(func() bool { return !st.StreamingSig.Get() }, func() {
				viewModelPicker(ts, st, hub)
			})
			viewActionButtons(st, hub)
		})
	})
}

func buildComposerTextArea(ts *theme.ThemeState, st *State, hub *session.Hub, multiline bool) ui.Element {
	ta := ui.TextAreaBufferBase(st.Buf).
		Placeholder(func() string {
			if st.LockedByExtSig.Get() {
				return "请先在上方完成选择…"
			}
			if st.EditingQueueSig.Get() != "" {
				return "编辑待发消息，Enter 保存，Esc 取消…"
			}
			if st.StreamingSig.Get() {
				return "Enter 加入待发队列，Ctrl + Enter 引导当前回合"
			}
			if st.DisabledSig.Get() {
				return "先选择或新建一个会话…"
			}
			return "输入消息，/ 使用命令，@ 引用文件…"
		}).
		OnPaste(func(text string) bool {
			return handlePaste(hub, text)
		}).
		OnChange(func() {
			draft := st.Buf.String()
			hub.Draft = draft
			st.DraftSig.Set(draft)
			hub.SaveActiveToBucket()
			st.UpdateTrigger(hub)
			st.UpdateMultiline(ts, hub)
		}).
		OnTextKey(func(k ui.TextKey) bool {
			streaming := st.StreamingSig.Peek()
			switch {
			case k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super):
				if strings.TrimSpace(k.Text()) != "" || (!streaming && len(hub.Attachments) > 0) {
					hub.SubmitTextWithMode(k.Text(), true)
					k.SetText("")
					st.DraftSig.Set("")
					st.Trigger.Set(nil)
					st.MentionResults.Set(nil)
					st.UpdateMultiline(ts, hub)
				}
				return true
			case k.Key == ui.KeyEnter && k.Mods == 0:
				if hub.EditingQueueID != "" || strings.TrimSpace(k.Text()) != "" || len(hub.Attachments) > 0 {
					hub.SubmitTextWithMode(k.Text(), false)
					k.SetText("")
					st.DraftSig.Set("")
					st.Trigger.Set(nil)
					st.MentionResults.Set(nil)
					st.UpdateMultiline(ts, hub)
				}
				return true
			case k.Key == ui.KeyUp && k.Mods == 0 && st.Trigger.Peek() == nil && !strings.Contains(k.Text(), "\n"):
				if next, ok := hub.NavigatePromptHistory(-1); ok {
					k.SetText(next)
					hub.Draft = next
					st.DraftSig.Set(next)
					hub.SaveActiveToBucket()
					st.UpdateMultiline(ts, hub)
					return true
				}
			case k.Key == ui.KeyDown && k.Mods == 0 && st.Trigger.Peek() == nil && !strings.Contains(k.Text(), "\n"):
				if next, ok := hub.NavigatePromptHistory(1); ok {
					k.SetText(next)
					hub.Draft = next
					st.DraftSig.Set(next)
					hub.SaveActiveToBucket()
					st.UpdateMultiline(ts, hub)
					return true
				}
			case k.Key == ui.KeyEscape && k.Mods == 0:
				if st.Trigger.Peek() != nil {
					st.Trigger.Set(nil)
					st.MentionResults.Set(nil)
					return true
				}
				if hub.EditingQueueID != "" {
					hub.CancelEditQueuedPrompt()
					k.SetText("")
					st.DraftSig.Set("")
					st.UpdateMultiline(ts, hub)
					return true
				}
				if streaming {
					hub.AbortTurn()
					return true
				}
			}
			return false
		})

	var el ui.Element
	if multiline {
		el = ta.Lines(2, 8).
			Key("composer-input").
			Label("消息输入框").
			Disabled(st.DisabledSig).
			Style(s.TextColor(s.Palette.Text), s.FontSize(ts.UISize), s.Width(s.Fill), s.Padding(2, 2))
	} else {
		el = ta.Lines(1, 1).
			Key("composer-input").
			Label("消息输入框").
			Disabled(st.DisabledSig).
			Style(s.TextColor(s.Palette.Text), s.FontSize(ts.UISize), s.Grow(1), s.MinWidth(0), s.Padding(0, 4))
	}

	el.OnFocus(func(focused bool) {
		st.InputFocused = focused
	})
	if st.RefocusInput {
		st.RefocusInput = false
		el.AutoFocus()
	}
	return el
}

func viewAttachButton(st *State, act Actions) {
	if !act.HasPickFiles || act.PickFiles == nil {
		return
	}
	ui.Show(func() bool { return !st.DisabledSig.Get() }, func() {
		btn := ui.ButtonBase().Key("add-attachment").Label("添加附件").Tooltip("添加附件").
			Style(
				s.Width(34),
				s.Height(34),
				s.Radius(17),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
				s.Hover(s.Background(theme.HoverBg)),
			)
		btn.Children(func() {
			theme.GlyphFor(btn, "plus", 18, s.Palette.TextMuted)
		})
		btn.OnClick(func() {
			act.PickFiles()
		})
	})
}

func viewActionButtons(st *State, hub *session.Hub) {
	hasPayload := func() bool {
		return strings.TrimSpace(st.DraftSig.Get()) != "" || len(st.AttachmentsSig.Get()) > 0
	}

	ui.Show(func() bool { return st.EditingQueueSig.Get() != "" }, func() {
		cancel := ui.ButtonBase().Key("cancel-queue-edit").Label("取消编辑").Tooltip("取消编辑").
			Style(
				s.Width(34),
				s.Height(34),
				s.Radius(17),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
				s.Hover(s.Background(theme.HoverBg)),
			)
		cancel.Children(func() { theme.GlyphFor(cancel, "x", 16, s.Palette.TextMuted) })
		cancel.OnClick(func() {
			hub.CancelEditQueuedPrompt()
		})

		save := ui.ButtonBase().Key("send-btn").Label("保存修改").Tooltip("保存修改").
			Style(
				s.Width(34),
				s.Height(34),
				s.Radius(17),
				s.Background(s.Palette.Accent),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
			).Disabled(st.DisabledSig)
		save.Children(func() { theme.GlyphFor(save, "check", 16, s.Palette.AccentText) })
		save.OnClick(func() {
			hub.SubmitTextWithMode(st.Draft(), false)
		})
	}, func() {
		ui.Show(st.StreamingSig, func() {
			ui.Show(hasPayload, func() {
				queue := ui.ButtonBase().Key("send-btn").Label("加入待发队列").Tooltip("加入待发队列").
					Style(
						s.Width(34),
						s.Height(34),
						s.Radius(17),
						s.Background(s.Palette.Accent),
						s.Justify(s.Center),
						s.Align(s.Center),
						s.NoShrink(true),
					).Disabled(st.DisabledSig)
				queue.Children(func() { theme.GlyphFor(queue, "list-plus", 16, s.Palette.AccentText) })
				queue.OnClick(func() {
					hub.SubmitTextWithMode(st.Draft(), false)
				})
			})
			stop := ui.ButtonBase().Key("stop-turn").Label("停止").Tooltip("停止生成").
				Style(
					s.Width(34),
					s.Height(34),
					s.Radius(17),
					s.Background(theme.DangerSolid),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.NoShrink(true),
				)
			stop.Children(func() { theme.GlyphFor(stop, "square", 14, s.Palette.AccentText) })
			stop.OnClick(func() {
				hub.AbortTurn()
			})
		}, func() {
			canSend := func() bool { return !st.DisabledSig.Get() && hasPayload() }
			send := ui.ButtonBase().Key("send-btn").Label("发送").Tooltip("发送").
				Style(
					s.Width(34),
					s.Height(34),
					s.Radius(17),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.NoShrink(true),
					s.Background(func() s.Color {
						if canSend() {
							return s.Palette.Accent
						}
						return s.Palette.SurfaceHover
					}),
				).Disabled(func() bool { return !canSend() })
			send.Children(func() {
				theme.GlyphForFunc(send, func() string { return "arrow-up" }, 17, func() s.Color {
					if canSend() {
						return s.Palette.AccentText
					}
					return s.Palette.TextMuted
				})
			})
			send.OnClick(func() {
				hub.SubmitTextWithMode(st.Draft(), false)
			})
		})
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
