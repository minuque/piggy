package composer

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type Actions struct {
	HasPickFiles bool
	PickFiles    func()
}

const menuRowHeight = 34

func ViewPopup(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(func() bool { return len(st.MenuItems.Get()) > 0 }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24, 6, 24)).Children(func() {
			card := ui.Column().Style(
				s.MaxWidth(ts.ChatWidthLength),
				s.Width(s.Fill),
				s.Padding(6),
				s.Radius(12),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			)
			card.Children(func() {
				list := ui.List(st.MenuItems, func(it MenuItem) string { return it.Key }, func(it MenuItem, row ui.ListRow) {
					row.Element().OnClick(func() { applyMenuItem(ts, st, hub, it) })
					viewMenuRow(ts, it)
				}).
					Select(st.MenuSel).
					RowHeight(menuRowHeight).
					RowLabel(func(it MenuItem) string { return it.Name }).
					SelectionColor(theme.SelectedBg).
					SelectionTextColor(s.Palette.Text).
					RowStyle(s.Of(
						s.Direction(s.Horizontal),
						s.Align(s.Center),
						s.Gap(10),
						s.Padding(0, 12),
						s.Radius(8),
						s.Hover(s.Background(theme.HoverBg)),
					)).
					Label("补全建议")
				list.KeepFocus().Key("composer-menu")
				list.Style(s.Width(s.Fill), s.MinHeight(0), s.Padding(0), s.Height(func() float32 {
					return float32(min(len(st.MenuItems.Get()), 9)) * menuRowHeight
				}))
				st.MenuList = list
			})
		})
	})
}

func viewMenuRow(ts *theme.ThemeState, it MenuItem) {
	switch it.Kind {
	case "file", "directory":
		theme.FileIcon(it.Name, it.Kind == "directory", 16)
		ui.Text(it.Name).Style(s.FontSize(func() float32 { return ts.FontPx(13) }), s.FontWeight(500), s.SingleLine(true), s.NoShrink(true))
	default:
		ui.Text("/"+it.Name).Style(s.FontSize(func() float32 { return ts.FontPx(13) }), s.FontWeight(600), s.SingleLine(true), s.NoShrink(true))
	}
	if it.Detail != "" {
		ui.Text(it.Detail).Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	}
}

func applyMenuItem(ts *theme.ThemeState, st *State, hub *session.Hub, it MenuItem) {
	trig := st.Trigger.Peek()
	if trig == nil {
		return
	}
	switch it.Kind {
	case "builtin":
		hub.Draft = ""
		st.Reset("")
		switch it.Name {
		case "compact":
			hub.RunCompact("")
		case "reload":
			hub.RunReload()
		case "new":
			hub.CreateSession("")
		}
		return
	}
	st.Doc.Edit(func(e *richtext.Edit) {
		switch it.Kind {
		case "file", "directory":
			ref := "@" + strings.TrimPrefix(it.Key, "file:")
			e.ReplaceString(trig.StartRune, trig.EndRune, " ", richtext.Attributes{})
			e.ReplaceString(trig.StartRune, trig.StartRune, ref, richtext.Attributes{Tag: "file"})
			n := trig.StartRune + len([]rune(ref)) + 1
			e.Select(n, n)
		default:
			cmd := "/" + it.Name + " "
			e.ReplaceString(trig.StartRune, trig.EndRune, cmd, richtext.Attributes{})
			n := trig.StartRune + len([]rune(cmd))
			e.Select(n, n)
		}
	})
	st.Doc.SetTypingAttributes(richtext.Attributes{})
	syncDraft(ts, st, hub)
	st.CloseMenu()
}

func ViewQueuedPrompts(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(func() bool { return len(st.QueueSig.Get()) > 0 }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24, 6, 24)).Children(func() {
			ui.Column().Style(
				s.MaxWidth(ts.ChatWidthLength),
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
		s.MaxWidth(ts.ChatWidthLength),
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
		area := buildComposerInput(ts, st, hub, false)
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
		s.MaxWidth(ts.ChatWidthLength),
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

			buildComposerInput(ts, st, hub, true)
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

func composerPlaceholder(st *State) string {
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
}

func syncDraft(ts *theme.ThemeState, st *State, hub *session.Hub) {
	draft := st.Draft()
	hub.Draft = draft
	st.DraftSig.Set(draft)
	hub.SaveActiveToBucket()
	_, caret := st.Doc.Selection()
	st.UpdateTrigger(hub, st.PlainDraft(), caret)
	st.UpdateMultiline(ts, hub)
}

func setDraft(ts *theme.ThemeState, st *State, hub *session.Hub, draft string) {
	st.Doc.SetText(richtext.ParseMarkdown(draft))
	hub.Draft = draft
	st.DraftSig.Set(draft)
	st.CloseMenu()
	st.UpdateMultiline(ts, hub)
}

func composerKey(ts *theme.ThemeState, st *State, hub *session.Hub, key ui.Key, mods ui.Modifiers) bool {
	streaming := st.StreamingSig.Peek()
	if st.MenuOpen() && mods == 0 {
		switch key {
		case ui.KeyUp:
			st.StepMenu(-1)
			return true
		case ui.KeyDown:
			st.StepMenu(1)
			return true
		case ui.KeyEnter, ui.KeyTab:
			if it, ok := st.ChosenMenuItem(); ok {
				applyMenuItem(ts, st, hub, it)
				return true
			}
		}
	}
	plain := st.PlainDraft()
	switch {
	case key == ui.KeyEnter && (mods == ui.Ctrl || mods == ui.Super):
		if strings.TrimSpace(plain) != "" || (!streaming && len(hub.Attachments) > 0) {
			hub.SubmitTextWithMode(st.Draft(), true)
			setDraft(ts, st, hub, "")
		}
		return true
	case key == ui.KeyEnter && mods == 0:
		if hub.EditingQueueID != "" || strings.TrimSpace(plain) != "" || len(hub.Attachments) > 0 {
			hub.SubmitTextWithMode(st.Draft(), false)
			setDraft(ts, st, hub, "")
		}
		return true
	case key == ui.KeyUp && mods == 0 && st.Trigger.Peek() == nil && !strings.Contains(plain, "\n"):
		if next, ok := hub.NavigatePromptHistory(-1); ok {
			setDraft(ts, st, hub, next)
			hub.SaveActiveToBucket()
			return true
		}
	case key == ui.KeyDown && mods == 0 && st.Trigger.Peek() == nil && !strings.Contains(plain, "\n"):
		if next, ok := hub.NavigatePromptHistory(1); ok {
			setDraft(ts, st, hub, next)
			hub.SaveActiveToBucket()
			return true
		}
	case key == ui.KeyEscape && mods == 0:
		if st.Trigger.Peek() != nil {
			st.CloseMenu()
			return true
		}
		if hub.EditingQueueID != "" {
			hub.CancelEditQueuedPrompt()
			setDraft(ts, st, hub, "")
			return true
		}
		if streaming {
			hub.AbortTurn()
			return true
		}
	}
	return false
}

func buildComposerInput(ts *theme.ThemeState, st *State, hub *session.Hub, multiline bool) ui.Element {
	lineH := func() float32 { return ts.UISize.Get() * 1.6 }
	host := ui.Box()
	if multiline {
		host.Style(s.Width(s.Fill), s.Height(func() float32 {
			st.Doc.Version()
			h, ok := st.Doc.ContentHeight()
			if !ok {
				h = lineH() * 2
			}
			return min(max(h, lineH()*2), lineH()*8)
		}))
	} else {
		host.Style(s.Grow(1), s.MinWidth(0), s.Height(lineH), s.Padding(0, 4))
	}
	placeholder := ui.NewMemo(func() string { return composerPlaceholder(st) })
	ui.Watch(placeholder.Get, func(_, _ string) {
		if st.InputFocused {
			st.RefocusInput = true
		}
	})
	host.Children(func() {
		ui.Dynamic(func() {
			ed := richtext.EditorBase(st.Doc, richtext.EditorOptions{
				Label:       "消息输入框",
				Placeholder: placeholder.Get(),
				FontSize:    ts.UISize.Peek(),
				NoScrollbar: !multiline,
				OnChange:    func() { syncDraft(ts, st, hub) },
				OnKey: func(key ui.Key, mods ui.Modifiers) bool {
					return composerKey(ts, st, hub, key, mods)
				},
				OnCommand: func(name string) bool {
					if name != "paste" && name != "pasteAndMatchStyle" {
						return false
					}
					return mygo.Clipboard.ReadText() == "" && handlePaste(hub, "")
				},
				TagStyle: func(tag string) s.Attr {
					return s.Of(s.TextColor(theme.Cyan), s.Background(theme.CyanSubtle), s.Radius(4))
				},
			})
			ed.Key("composer-input").Disabled(st.DisabledSig).Style(s.Width(s.Fill), s.Height(s.Fill), s.TextColor(s.Palette.Text))
			ed.OnFocus(func(focused bool) {
				st.InputFocused = focused
			})
			if st.RefocusInput {
				st.RefocusInput = false
				ed.AutoFocus()
			}
		})
	})
	return host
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
			theme.MutedGlyphFor(btn, "plus", 18)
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
		cancel.Children(func() { theme.MutedGlyphFor(cancel, "x", 16) })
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
