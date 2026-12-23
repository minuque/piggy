package composer

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type composerCardMatch struct{}

var (
	composerCardTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionBase, Ease: kit.ChatEase},
		Match:     composerCardMatch{},
		Radius:    true,
	}
)

type Actions struct {
	HasPickFiles      bool
	PickFiles         func()
	SessionDragged    func() bool
	RenderContextRing func()
	PreviewImages     func(srcs []ui.ImageSource, names []string, index int)
	OpenProviders     func()
	QuotaWarning      func(provider string) (string, bool)
}

func (act Actions) sessionDragged() bool {
	return act.SessionDragged != nil && act.SessionDragged()
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	viewTypingGuard(st)
	if st.Answers.Current != nil {
		ui.Watch(func() Answer {
			st.GuardRev.Get()
			next := st.Answers.Current()
			if next.RequestID != "" && st.guard.IsHeld(next.RequestID) {
				return Answer{}
			}
			return next
		}, func(next, prev Answer) {
			st.applyAnswer(ts, hub, next, prev)
		})
	}
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24-theme.ScrollTrack, theme.Space4, 24-theme.ScrollTrack)).Children(func() {
		shell := ui.Column().Style(s.MaxWidth(ts.ChatWidthLength), s.Width(s.Fill))
		shell.Children(func() {
			ui.Show(func() bool { return len(st.StashEntriesSig.Get()) > 0 || st.StashOpen.Get() }, func() {
				anchor := viewStashTab(ts, st, hub)
				viewStashPanel(ts, st, hub, anchor)
			})
			ui.Box().Style(s.Width(s.Fill), ui.Animate(kit.SendFlightTx)).Children(func() {
				ui.Show(st.Multiline, func() {
					viewMultilineCard(ts, st, hub, act)
				}, func() {
					viewSingleLinePill(ts, st, hub, act)
				})
			})
		})
	})
}

func viewSingleLinePill(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	dragOver := ui.NewSignal(false)
	dropping := dropActive(st, act, dragOver)
	card := ui.Row().Key("composer-card").Style(
		s.MaxWidth(ts.ChatWidthLength),
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space2, theme.Space2, theme.Space2),
		s.Radius(theme.RadiusCard),
		s.Overflow(s.Clip),
		s.Background(theme.SurfaceCard),
		s.Align(s.End),
		dropBorder(dropping, st.ShellMode),
		ui.Animate(composerCardTx),
	).OnFileDragOver(dragOver.Set).OnFileDrop(func(files []string) {
		if !st.DisabledSig.Peek() && len(files) > 0 {
			hub.StageFilePaths(files)
		}
	})

	viewPopup(ts, st, hub, card)
	card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(theme.ControlLG), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			viewAttachButton(ts, st, act)
			viewShellChip(st)
			area := buildComposerInput(ts, st, hub, false)
			areaSize := area.Size()
			ui.Effect(func() {
				if w := areaSize.Get().Width; w > 80 {
					st.SingleLineWidth = w
				}
			})
			if act.RenderContextRing != nil {
				act.RenderContextRing()
			}
			viewModelPicker(ts, st, hub, act.OpenProviders, act.QuotaWarning)
			viewActionButtons(ts, st, hub)
		})
		viewDropVeil(act, dropping, 24, false)
	})
}

func viewMultilineCard(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	dragOver := ui.NewSignal(false)
	dropping := dropActive(st, act, dragOver)
	card := ui.Column().Key("composer-card").Style(
		s.MaxWidth(ts.ChatWidthLength),
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space2, theme.Space2, theme.Space2),
		s.Radius(theme.RadiusComposer),
		s.Overflow(s.Clip),
		s.Background(theme.SurfaceCard),
		dropBorder(dropping, st.ShellMode),
		ui.Animate(composerCardTx),
	).OnFileDragOver(dragOver.Set).OnFileDrop(func(files []string) {
		if !st.DisabledSig.Peek() && len(files) > 0 {
			hub.StageFilePaths(files)
		}
	})

	viewPopup(ts, st, hub, card)
	card.Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space2, theme.Space2, theme.Space2), s.Gap(theme.Space2)).Children(func() {
				ui.Show(func() bool {
					a := st.AnswerSig.Get()
					return (a.Key == "" || a.AllowAttachments) && (len(st.VisibleAttachments()) > 0 || len(st.PastedSig.Get()) > 0)
				}, func() {
					ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true), s.NoShrink(true)).Children(func() {
						ui.Dynamic(func() {
							for i, text := range st.PastedSig.Get() {
								idx := i
								ui.Row().Key(fmt.Sprintf("pasted:%d", idx)).Tooltip(session.FirstLine(text)).Style(
									s.Padding(theme.Space1, theme.Space2),
									s.Gap(theme.Space2),
									s.Radius(theme.RadiusMD),
									s.Background(s.Palette.Surface),
									s.BorderWidth(1),
									s.BorderColor(theme.BorderSubtle),
									s.Align(s.Center),
								).Children(func() {
									ui.ButtonBase().Key(fmt.Sprintf("pasted-expand:%d", idx)).Label(locales.ComposerExpandPasted()).Style(
										s.Gap(theme.Space2),
										s.Padding(0, theme.SpaceHalf),
										s.Radius(theme.RadiusXS),
										s.Align(s.Center),
										s.Cursor(s.CursorPointer),
										s.Hover(s.Background(theme.HoverBg)),
									).OnClick(func() {
										expandPasted(ts, st, hub, idx)
									}).Children(func() {
										ui.Text(locales.ComposerPastedLines(pastedLineCount(text))).Style(theme.Text(theme.TextSM), s.MaxLines(1))
										ui.Text(FormatAttachmentSize(len(text))).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
									})
									ui.Toolbar(func() {
										theme.SmallCloseButton(locales.ComposerRemovePasted()).Key(fmt.Sprintf("pasted-rm:%d", idx)).OnClick(func() {
											hub.RemovePastedAt(idx)
										})
									}).Label(locales.ComposerAttachmentActions()).Style(s.Padding(0), s.NoShrink(true))
								})
							}
						})
						viewStagedAttachments(st, hub, act)
					})
				})

				buildComposerInput(ts, st, hub, true)
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			viewAttachButton(ts, st, act)
			viewShellChip(st)
			ui.Spacer()
			if act.RenderContextRing != nil {
				act.RenderContextRing()
			}
			viewModelPicker(ts, st, hub, act.OpenProviders, act.QuotaWarning)
			viewActionButtons(ts, st, hub)
		})
		viewDropVeil(act, dropping, 16, true)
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
	if st.StreamingSig.Get() {
		return locales.ComposerPlaceholderRunning()
	}
	if st.UnfinishedSig.Get() {
		return locales.ComposerPlaceholderExternal()
	}
	if st.DisabledSig.Get() {
		return locales.ComposerPlaceholderNoSession()
	}
	if sub := st.SubagentSig.Get(); sub.Archived {
		return locales.ComposerPlaceholderArchived()
	} else if sub.Name != "" {
		return locales.ComposerPlaceholderSubagent(sub.Name)
	}
	return locales.ComposerPlaceholder()
}

func viewTypingGuard(st *State) {
	c := ui.Current()
	ui.AfterFrame(func() {
		if st.refocusing {
			st.refocusing = false
			st.SyncGuardFocus(true)
			return
		}
		st.SyncGuardFocus(st.inputFocused())
	})
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	ui.Watch(func() time.Time {
		st.GuardRev.Get()
		deadline, ok := st.guard.Deadline()
		if !ok {
			return time.Time{}
		}
		return deadline
	}, func(deadline, _ time.Time) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if deadline.IsZero() {
			return
		}
		cancel = c.After(max(deadline.Sub(c.Now()), 0), func() {
			cancel = nil
			st.GuardIdle()
		})
	})
}

func syncDraft(ts *theme.ThemeState, st *State, hub *session.Hub) {
	if st.Answering() {
		text := st.PlainDraft()
		st.DraftSig.Set(text)
		st.Answers.Change(text)
		st.UpdateMultiline(ts, hub)
		return
	}
	st.GuardType(ui.Current().Now())
	draft := st.Draft()
	hub.Draft = draft
	st.DraftSig.Set(draft)
	hub.SaveActiveToBucket()
	_, caret := st.Doc.Selection()
	st.UpdateTrigger(hub, st.PlainDraft(), caret)
	st.UpdateMultiline(ts, hub)
}

func setDraft(ts *theme.ThemeState, st *State, hub *session.Hub, draft string) {
	st.Doc.SetText(st.draftText(draft))
	hub.Draft = draft
	st.DraftSig.Set(draft)
	st.CloseMenu()
	st.UpdateMultiline(ts, hub)
}

func composerKey(ts *theme.ThemeState, st *State, hub *session.Hub, key ui.Key, mods ui.Modifiers) bool {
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
		return mods&^ui.Shift != 0 && st.OnShortcut != nil && st.OnShortcut(key, mods, st.PlainDraft() == "")
	}
	plain := st.PlainDraft()
	switch {
	case key == ui.KeyEnter && (mods == ui.Ctrl || mods == ui.Super):
		if st.DisabledSig.Peek() || hub.HasFailedAttachments() {
			return true
		}
		if strings.TrimSpace(plain) != "" || len(hub.Pasted) > 0 || len(hub.Attachments) > 0 {
			hub.SubmitTextWithMode(st.Draft(), true)
			setDraft(ts, st, hub, "")
			st.GuardSend()
			return true
		}
		hub.SteerFirstQueued()
		return true
	case key == ui.KeyEnter && mods == 0:
		if st.DisabledSig.Peek() || hub.HasFailedAttachments() {
			return true
		}
		if strings.TrimSpace(plain) != "" || len(hub.Pasted) > 0 || len(hub.Attachments) > 0 {
			hub.SubmitTextWithMode(st.Draft(), false)
			setDraft(ts, st, hub, "")
			st.GuardSend()
		}
		return true
	case key == ui.KeyUp && mods == ui.Alt && plain == "" && st.Trigger.Peek() == nil:
		return hub.EditLastQueued()
	case key == ui.KeyUp && mods == 0 && st.Trigger.Peek() == nil && !hub.EditingQueue() && !strings.Contains(plain, "\n"):
		if next, ok := hub.NavigatePromptHistory(-1); ok {
			setDraft(ts, st, hub, next)
			hub.SaveActiveToBucket()
			return true
		}
	case key == ui.KeyDown && mods == 0 && st.Trigger.Peek() == nil && !hub.EditingQueue() && !strings.Contains(plain, "\n"):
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
		if hub.CancelQueueEdit() {
			return true
		}
	}
	return st.OnShortcut != nil && st.OnShortcut(key, mods, plain == "")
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
		}), s.NoShrink(true), s.Overflow(s.Clip), ui.Animate(kit.HeightTx))
	} else {
		host.Style(s.Grow(1), s.MinWidth(0), s.Height(lineH), s.Padding(0, theme.SpaceHalf))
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
	clip := currentClipboard()
	host.Children(func() {
		viewQuoteEditor(ts, st, hub, host)
		ui.Dynamic(func() {
			ed := richtext.EditorBase(st.Doc, richtext.EditorOptions{
				Label:       locales.ComposerInputLabel(),
				Placeholder: placeholder.Get(),
				FontSize:    ts.UISize.Peek(),
				LineHeight:  1.6,
				NoMarkdown:  !st.RichText.Get(),
				NoScrollbar: !multiline,
				OnChange: func() {
					st.claimPastedQuotes()
					syncDraft(ts, st, hub)
				},
				OnLink: st.openLink,
				Spans:  plainQuoteSpans,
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
					return s.Of(s.TextColor(theme.Cyan), s.Background(theme.CyanSubtle), s.Radius(theme.RadiusXS))
				},
			})
			ed.Key("composer-input").Disabled(func() bool {
				a := st.AnswerSig.Get()
				return st.DisabledSig.Get() || (a.Key != "" && !a.Editable)
			}).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.TextColor(s.Palette.Text))
			st.Input = ed
			edSize := ed.Size()
			ui.Watch(edSize.Get, func(_, _ ui.Size) {
				laidOut.Update(func(v uint64) uint64 { return v + 1 })
			})
			if st.RefocusInput {
				st.RefocusInput = false
				st.refocusing = true
				ed.AutoFocus()
				ed.Focus()
			}
		})
	})
	return host
}

func viewAttachButton(ts *theme.ThemeState, st *State, act Actions) {
	btn := ui.ButtonBase().Key("add-attachment").Label(locales.ComposerAddAttachment()).
		Disabled(func() bool {
			a := st.AnswerSig.Get()
			return !act.HasPickFiles || act.PickFiles == nil || (a.Key != "" && !a.AllowAttachments)
		}).
		Style(
			s.Width(theme.ControlLG),
			s.Height(theme.ControlLG),
			s.Radius(theme.RadiusFull),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.NoShrink(true),
			s.Hover(s.Background(theme.HoverBg)),
		)
	btn.Children(func() {
		theme.MutedGlyphFor(btn, "plus", 18)
	})
	theme.ShortcutTooltip(ts, btn, locales.ComposerAddAttachment, func() string { return "" })
	btn.OnClick(func() {
		if !act.HasPickFiles || act.PickFiles == nil {
			return
		}
		act.PickFiles()
	})
}

func viewActionButtons(ts *theme.ThemeState, st *State, hub *session.Hub) {
	hasPayload := func() bool {
		return strings.TrimSpace(st.DraftSig.Get()) != "" || len(st.AttachmentsSig.Get()) > 0 || len(st.PastedSig.Get()) > 0
	}

	ui.Show(func() bool { return st.AnswerSig.Get().Key != "" }, func() {
		viewSendButton(ts, "submit-answer", "send", st.Answers.SubmitLabel, st.Answers.CanSubmit, st.Answers.Submit)
	}, func() {
		viewDraftActions(ts, st, hub, hasPayload)
	})
}

func viewQueueEditSave(ts *theme.ThemeState, st *State, hub *session.Hub, hasPayload func() bool) {
	label := func() string {
		if st.QueueSavingSig.Get() {
			return locales.QueueEditSaving()
		}
		return locales.QueueEditSave()
	}
	canSave := func() bool {
		return !st.DisabledSig.Get() && !st.QueueSavingSig.Get() && hasPayload() && !hub.HasFailedAttachments()
	}
	viewSendButton(ts, "send-btn", "check", label, canSave, func() {
		hub.SubmitTextWithMode(st.Draft(), false)
		st.GuardSend()
	})
}

func viewDraftActions(ts *theme.ThemeState, st *State, hub *session.Hub, hasPayload func() bool) {
	editSave := func() { viewQueueEditSave(ts, st, hub, hasPayload) }
	ui.Show(st.StreamingSig, func() {
		ui.Show(func() bool { return !st.EditingQueueSig.Get() && hasPayload() }, func() {
			queue := ui.ButtonBase().Key("send-btn").Label(locales.ComposerQueue()).
				Style(
					s.Width(theme.ControlLG),
					s.Height(theme.ControlLG),
					s.Radius(theme.RadiusFull),
					s.Background(s.Palette.Accent),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.NoShrink(true),
				).Disabled(st.DisabledSig)
			theme.ShortcutTooltipEntries(ts, queue,
				theme.ShortcutEntry{Label: locales.ComposerQueue, Keys: kit.FixedKeyHint("enter")},
				theme.ShortcutEntry{Label: locales.ComposerSteer, Keys: kit.FixedKeyHint("ctrl+enter")},
			)
			queue.Children(func() { theme.GlyphFor(queue, "list-plus", 16, s.Palette.AccentText) })
			queue.OnClick(func() {
				hub.SubmitTextWithMode(st.Draft(), false)
				st.GuardSend()
			})
		})
		ui.Show(st.EditingQueueSig.Get, editSave)
		stop := ui.ButtonBase().Key("stop-turn").Label(locales.ComposerStop()).
			Style(
				s.Width(theme.ControlLG),
				s.Height(theme.ControlLG),
				s.Radius(theme.RadiusFull),
				s.Background(theme.DangerSolid),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
			)
		theme.ShortcutTooltip(ts, stop, locales.ComposerStopGenerating, kit.KeybindingHint(hub.KeyFor, "piggy.interrupt"))
		stop.Children(func() { theme.StaticIcon("square", 14, s.Palette.AccentText) })
		stop.OnClick(func() {
			hub.AbortTurn()
		})
	}, func() {
		ui.Show(st.EditingQueueSig.Get, editSave, func() {
			viewSendButton(ts, "send-btn", "send", locales.ComposerSend, func() bool { return !st.DisabledSig.Get() && hasPayload() && !hub.HasFailedAttachments() }, func() {
				hub.SubmitTextWithMode(st.Draft(), false)
				st.GuardSend()
			})
		})
	})
}

func viewSendButton(ts *theme.ThemeState, key, icon string, label func() string, canSend func() bool, onSend func()) {
	send := ui.ButtonBase().Key(key).Label(label).
		Style(
			s.Width(theme.ControlLG),
			s.Height(theme.ControlLG),
			s.Radius(theme.RadiusFull),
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
		theme.GlyphForFunc(send, func() string { return icon }, 18, func() s.Color {
			if canSend() {
				return s.Palette.AccentText
			}
			return s.Palette.TextMuted
		})
	})
	theme.ShortcutTooltip(ts, send, label, kit.FixedKeyHint("enter"))
	send.OnClick(onSend)
}
