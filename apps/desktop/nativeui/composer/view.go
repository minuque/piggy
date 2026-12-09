package composer

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Actions struct {
	HasPickFiles bool
	PickFiles    func()
}

func ViewQueuedPrompts(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(func() bool { return len(st.QueueSig.Get()) > 0 }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24-theme.ScrollTrack, 6, 24-theme.ScrollTrack)).Children(func() {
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
				ui.Text(func() string { return locales.ComposerQueueTitle(len(st.QueueSig.Get())) }).
					Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				ui.Dynamic(func() {
					items := st.QueueSig.Get()
					for idx, item := range items {
						qItem := item
						preview := session.FirstLine(qItem.Text)
						if preview == "" && len(qItem.Attachments) > 0 {
							preview = locales.ComposerQueueAttachmentsOnly(len(qItem.Attachments))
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
								ui.Text(locales.ComposerQueueAttachmentsMore(len(qItem.Attachments))).
									Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							}
							ui.Show(func() bool { return st.StreamingSig.Get() && strings.TrimSpace(qItem.Text) != "" }, func() {
								ui.Button(locales.ComposerSteer()).Key("qsteer:"+qItem.ID).Style(s.Padding(1, 6), s.FontSize(11.5)).OnClick(func() {
									hub.SteerQueuedPrompt(hub.ActiveSessionID, qItem.ID)
								})
							})
							ui.Toolbar(func() {
								theme.IconButton("square-pen", locales.CommonEdit()).Key("qedit:" + qItem.ID).OnClick(func() {
									hub.StartEditQueuedPrompt(hub.ActiveSessionID, qItem.ID)
								})
								theme.IconButton("x", locales.CommonRemove()).Key("qdel:" + qItem.ID).OnClick(func() {
									if hub.EditingQueueID == qItem.ID {
										hub.CancelEditQueuedPrompt()
									}
									hub.RemoveQueuedPrompt(hub.ActiveSessionID, qItem.ID, true)
								})
							}).Label(locales.ComposerQueueActions()).Style(s.Padding(0), s.NoShrink(true))
						})
					}
				})
			})
		})
	})
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	if st.Answers.Current != nil {
		ui.Watch(st.Answers.Current, func(next, prev Answer) {
			st.applyAnswer(ts, hub, next, prev)
		})
	}
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24-theme.ScrollTrack, 16, 24-theme.ScrollTrack)).Children(func() {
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

	viewPopup(ts, st, hub, card)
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

	viewPopup(ts, st, hub, card)
	card.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 6), s.Gap(8)).Children(func() {
			ui.Show(func() bool { return st.EditingQueueSig.Get() != "" }, func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(locales.ComposerEditingQueued()).Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(s.Palette.Accent))
					ui.Text(locales.ComposerEditHint()).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Show(func() bool {
				return st.AnswerSig.Get().Key == "" && (len(st.AttachmentsSig.Get()) > 0 || len(st.PastedSig.Get()) > 0)
			}, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Dynamic(func() {
						for i, text := range st.PastedSig.Get() {
							idx := i
							ui.Row().Key(fmt.Sprintf("pasted:%d", idx)).Tooltip(session.FirstLine(text)).Style(
								s.Padding(3, 8),
								s.Gap(6),
								s.Radius(8),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1),
								s.BorderColor(theme.BorderSubtle),
								s.Align(s.Center),
							).Children(func() {
								ui.ButtonBase().Key(fmt.Sprintf("pasted-expand:%d", idx)).Label(locales.ComposerExpandPasted()).Style(
									s.Gap(6),
									s.Padding(0, 2),
									s.Radius(4),
									s.Align(s.Center),
									s.Cursor(s.CursorPointer),
									s.Hover(s.Background(theme.HoverBg)),
								).OnClick(func() {
									expandPasted(ts, st, hub, idx)
								}).Children(func() {
									ui.Text(locales.ComposerPastedLines(pastedLineCount(text))).Style(s.FontSize(12), s.MaxLines(1))
									ui.Text(FormatAttachmentSize(len(text))).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								})
								ui.Toolbar(func() {
									theme.SmallIconButton("x", locales.ComposerRemovePasted()).Key(fmt.Sprintf("pasted-rm:%d", idx)).OnClick(func() {
										hub.RemovePastedAt(idx)
									})
								}).Label(locales.ComposerAttachmentActions()).Style(s.Padding(0), s.NoShrink(true))
							})
						}
					})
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
									theme.SmallIconButton("x", locales.ComposerRemoveAttachment()).Key(fmt.Sprintf("att-rm:%d:%s", idx, a.ID)).OnClick(func() {
										hub.RemoveAttachmentAt(idx)
									})
								}).Label(locales.ComposerAttachmentActions()).Style(s.Padding(0), s.NoShrink(true))
							})
						}
						if len(atts) > 1 {
							ui.Button(locales.CommonClear()).Key("clear-attachments").Style(s.Padding(1, 6), s.FontSize(11.5)).OnClick(func() {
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

func fitOneLine(text string, attrs s.Attr, width float32) string {
	if width <= 0 {
		return text
	}
	l := ui.ShapeText(text, attrs, width)
	if !l.Truncated || len(l.Lines) == 0 {
		return text
	}
	return strings.TrimRight(string(l.Runes[:l.Lines[0].End]), " ") + "…"
}

func composerPlaceholder(st *State) string {
	if a := st.AnswerSig.Get(); a.Key != "" {
		return a.Placeholder
	}
	if st.EditingQueueSig.Get() != "" {
		return locales.ComposerPlaceholderEditing()
	}
	if st.StreamingSig.Get() {
		return locales.ComposerPlaceholderRunning()
	}
	if st.DisabledSig.Get() {
		return locales.ComposerPlaceholderNoSession()
	}
	return locales.ComposerPlaceholder()
}

func syncDraft(ts *theme.ThemeState, st *State, hub *session.Hub) {
	if st.Answering() {
		text := st.PlainDraft()
		st.DraftSig.Set(text)
		st.Answers.Change(text)
		st.UpdateMultiline(ts, hub)
		return
	}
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
	if st.Answering() {
		if key == ui.KeyEnter && (mods == 0 || mods == ui.Ctrl || mods == ui.Super) {
			if st.Answers.CanSubmit() {
				st.Answers.Submit()
			}
			return true
		}
		return false
	}
	plain := st.PlainDraft()
	switch {
	case key == ui.KeyEnter && (mods == ui.Ctrl || mods == ui.Super):
		if strings.TrimSpace(plain) != "" || len(hub.Pasted) > 0 || (!streaming && len(hub.Attachments) > 0) {
			hub.SubmitTextWithMode(st.Draft(), true)
			setDraft(ts, st, hub, "")
		}
		return true
	case key == ui.KeyEnter && mods == 0:
		if hub.EditingQueueID != "" || strings.TrimSpace(plain) != "" || len(hub.Pasted) > 0 || len(hub.Attachments) > 0 {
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
	laidOut := ui.NewSignal(uint64(0))
	if multiline {
		host.Style(s.Width(s.Fill), s.Height(func() float32 {
			st.Doc.Version()
			laidOut.Get()
			h, ok := st.Doc.ContentHeight()
			if !ok {
				h = lineH() * 2
			}
			return min(max(h, lineH()*2), lineH()*8)
		}))
	} else {
		host.Style(s.Grow(1), s.MinWidth(0), s.Height(lineH), s.Padding(0, 4))
	}
	hostSize := host.Size()
	placeholder := ui.NewMemo(func() string {
		text := composerPlaceholder(st)
		if multiline || st.DraftSig.Peek() != "" {
			return text
		}
		return fitOneLine(text, s.Of(s.Font(ts.UIFont.Get()), s.FontSize(ts.UISize.Get()), s.SingleLine(true)), hostSize.Get().Width-12)
	})
	ui.Watch(placeholder.Get, func(_, _ string) {
		if st.inputFocused() {
			st.RefocusInput = true
		}
	})
	clip := ui.Current().Clipboard()
	host.Children(func() {
		ui.Dynamic(func() {
			ed := richtext.EditorBase(st.Doc, richtext.EditorOptions{
				Label:       locales.ComposerInputLabel(),
				Placeholder: placeholder.Get(),
				FontSize:    ts.UISize.Peek(),
				NoScrollbar: !multiline,
				OnChange:    func() { syncDraft(ts, st, hub) },
				OnKey: func(key ui.Key, mods ui.Modifiers) bool {
					if key == ui.KeyV && mods == ui.Cmd {
						return pasteMarkdown(clip, ts, st, hub, true)
					}
					return composerKey(ts, st, hub, key, mods)
				},
				OnCommand: func(name string) bool {
					if name != "paste" && name != "pasteAndMatchStyle" {
						return false
					}
					return pasteMarkdown(clip, ts, st, hub, name == "paste")
				},
				TagStyle: func(tag string) s.Attr {
					return s.Of(s.TextColor(theme.Cyan), s.Background(theme.CyanSubtle), s.Radius(4))
				},
			})
			ed.Key("composer-input").Disabled(func() bool {
				a := st.AnswerSig.Get()
				return st.DisabledSig.Get() || (a.Key != "" && !a.Editable)
			}).Style(s.Width(s.Fill), s.Height(s.Fill), s.TextColor(s.Palette.Text))
			st.Input = ed
			edSize := ed.Size()
			ui.Watch(edSize.Get, func(_, _ ui.Size) {
				laidOut.Update(func(v uint64) uint64 { return v + 1 })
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
	ui.Show(func() bool { return !st.DisabledSig.Get() && st.AnswerSig.Get().Key == "" }, func() {
		btn := ui.ButtonBase().Key("add-attachment").Label(locales.ComposerAddAttachment()).Tooltip(locales.ComposerAddAttachment()).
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
		return strings.TrimSpace(st.DraftSig.Get()) != "" || len(st.AttachmentsSig.Get()) > 0 || len(st.PastedSig.Get()) > 0
	}

	ui.Show(func() bool { return st.AnswerSig.Get().Key != "" }, func() {
		viewSendButton("submit-answer", st.Answers.SubmitLabel, st.Answers.CanSubmit, st.Answers.Submit)
	}, func() {
		viewDraftActions(st, hub, hasPayload)
	})
}

func viewDraftActions(st *State, hub *session.Hub, hasPayload func() bool) {
	ui.Show(func() bool { return st.EditingQueueSig.Get() != "" }, func() {
		cancel := ui.ButtonBase().Key("cancel-queue-edit").Label(locales.ComposerCancelEdit()).Tooltip(locales.ComposerCancelEdit()).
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

		save := ui.ButtonBase().Key("send-btn").Label(locales.ComposerSaveEdit()).Tooltip(locales.ComposerSaveEdit()).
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
				queue := ui.ButtonBase().Key("send-btn").Label(locales.ComposerQueue()).Tooltip(locales.ComposerQueue()).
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
			stop := ui.ButtonBase().Key("stop-turn").Label(locales.ComposerStop()).Tooltip(locales.ComposerStopGenerating()).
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
			viewSendButton("send-btn", locales.ComposerSend, func() bool { return !st.DisabledSig.Get() && hasPayload() }, func() {
				hub.SubmitTextWithMode(st.Draft(), false)
			})
		})
	})
}

func viewSendButton(key string, label func() string, canSend func() bool, onSend func()) {
	send := ui.ButtonBase().Key(key).Label(label).Tooltip(label).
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
		theme.GlyphForFunc(send, func() string { return "send" }, 17, func() s.Color {
			if canSend() {
				return s.Palette.AccentText
			}
			return s.Palette.TextMuted
		})
	})
	send.OnClick(onSend)
}
