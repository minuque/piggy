package composer

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/internal/benchprobe"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type PreviewImage struct {
	Ref      kit.ImageRef
	Name     string
	Key      string
	MimeType string
	Editable bool
}

type Actions struct {
	HasPickFiles      bool
	PickFiles         func()
	RenderContextRing func()
	PreviewImages     func(items []PreviewImage, index int, origin ui.Rect)
	OpenProviders     func()
	QuotaWarning      func(provider string) (string, bool)
	OpenGit           func()
	HasTray           func() bool
	Tray              func()
	TrayMaxHeight     func() float32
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
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24-theme.ScrollTrack, theme.Space2-theme.PaneBorder, 24-theme.ScrollTrack)).Children(func() {
		shell := ui.Column().Style(s.MaxWidth(ts.ChatWidthLength), s.Width(s.Fill))
		shell.Children(func() {
			anchor := ui.Box().Style(s.Width(s.Fill))
			viewPopup(ts, st, hub, anchor)
			anchor.Children(func() {
				viewCard(ts, st, hub, act, anchor)
			})
			viewFooter(ts, st, hub, act, anchor)
		})
	})
}

func viewLeadControl(ts *theme.ThemeState, st *State, act Actions) {
	ui.Show(st.ShellMode, viewShellLead, func() {
		viewAttachButton(ts, st, act)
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
	if st.ShellMode() {
		return locales.ComposerPlaceholderShell()
	}
	if st.replies() {
		return locales.ComposerPlaceholderReply()
	}
	if st.Side && !st.DisabledSig.Get() {
		return locales.ComposerPlaceholderSide()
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
	st.absorbShellBang()
	draft := st.Draft()
	hub.Draft = draft
	st.DraftSig.Set(draft)
	hub.SaveActiveToBucket()
	_, caret := st.Doc.Selection()
	st.UpdateTrigger(hub, st.PlainDraft(), caret)
	st.UpdateMultiline(ts, hub)
}

func setDraft(ts *theme.ThemeState, st *State, hub *session.Hub, draft string) {
	st.setDoc(draft)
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
	plain, empty := st.PlainDraft(), st.Empty()
	switch {
	case key == ui.KeyBackspace && mods == 0 && dropShellBang(ts, st, hub):
		return true
	case key == ui.KeyTab && mods == 0 && st.acceptSuggestion(ts, hub):
		return true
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
		if !empty {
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
	case key == ui.KeyUp && mods == ui.Alt && empty && st.Trigger.Peek() == nil:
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
		if st.ExitMenuSub(hub) {
			return true
		}
		if st.Trigger.Peek() != nil {
			st.CloseMenu()
			return true
		}
		if hub.CancelQueueEdit() {
			return true
		}
		if st.ShellMode() {
			return exitShellMode(ts, st, hub)
		}
		if st.dismissSuggestion(ts, hub) {
			return true
		}
	}
	return st.OnShortcut != nil && st.OnShortcut(key, mods, empty)
}

func inputFace(ts *theme.ThemeState, st *State) (string, float32) {
	if st.ShellMode() {
		return ts.MonoFont(), ts.FontPx(theme.TextMD)
	}
	return ts.BodyFont(), ts.MarkdownSize.Get()
}

func inputLineHeight(ts *theme.ThemeState, st *State) float32 {
	if st.ShellMode() {
		return theme.LineBody
	}
	return ts.BodyLineHeight()
}

func buildComposerInput(ts *theme.ThemeState, st *State, hub *session.Hub, multiline bool) ui.Element {
	lineH := func() float32 {
		_, size := inputFace(ts, st)
		return size * inputLineHeight(ts, st)
	}
	host := ui.Box()
	host.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose:
			st.Composing = ev.Text != ""
			st.ComposingSig.Set(st.Composing)
			if !st.Composing {
				st.syncSuggestion(hub)
				st.UpdateMultiline(ts, hub)
			}
		case ui.InputText:
			if st.Composing {
				st.Composing = false
				st.ComposingSig.Set(false)
				st.syncSuggestion(hub)
				st.UpdateMultiline(ts, hub)
			}
		}
	})
	hostSize := host.Size()
	placeholderFont := func() s.Attr {
		family, size := inputFace(ts, st)
		return s.Of(s.Font(family), s.FontSize(size), s.LineHeight(inputLineHeight(ts, st)))
	}
	suggestion := ui.NewMemo(func() suggestionLayout {
		text := st.offeredSuggestion()
		if text == "" {
			return suggestionLayout{}
		}
		maxLines := 1
		if multiline {
			maxLines = suggestionMaxLines
		}
		return layoutSuggestion(text, placeholderFont(), hostSize.Get().Width-12-suggestionKeyWidth(ts), maxLines)
	})
	laidOut := ui.NewSignal(uint64(0))
	inset := float32(theme.Space1)
	if multiline {
		inset = 0
	}
	if multiline {
		host.Style(s.Width(s.Fill), s.Height(func() float32 {
			st.Doc.Version()
			laidOut.Get()
			if st.DraftSig.Get() == "" && st.offeredSuggestion() != "" {
				return lineH() * float32(max(suggestion.Get().Lines, 2))
			}
			h, ok := st.Doc.ContentHeight()
			if !ok {
				h = lineH() * 2
			}
			return min(max(h, lineH()*2), lineH()*8)
		}), s.NoShrink(true), s.Overflow(s.Clip), ui.Animate(kit.HeightTx))
	} else {
		host.Style(s.Grow(1), s.MinWidth(0), s.Height(lineH), s.Padding(0, theme.Space1))
	}
	placeholder := ui.NewMemo(func() string {
		if next := suggestion.Get(); next.Text != "" {
			return next.Text
		}
		text := composerPlaceholder(st)
		if multiline || st.DraftSig.Peek() != "" {
			return text
		}
		return fitOneLine(text, s.Of(placeholderFont(), s.SingleLine(true)), hostSize.Get().Width-12)
	})
	ui.Watch(placeholder.Get, func(_, _ string) {
		if st.inputFocused() {
			st.RefocusInput = true
		}
	})
	ui.Watch(func() string { return st.Doc.TypingAttributes().Link }, func(link, _ string) { st.typeOutsideChip(link) })
	clip := currentClipboard()
	host.Children(func() {
		viewQuoteEditor(ts, st, hub, host)
		ui.Dynamic(func() {
			shell := st.ShellMode()
			fontFamily, fontSize := inputFace(ts, st)
			ed := richtext.EditorBase(st.Doc, richtext.EditorOptions{
				Label:       locales.ComposerInputLabel(),
				Placeholder: placeholder.Get(),
				Font:        fontFamily,
				FontSize:    fontSize,
				LineHeight:  inputLineHeight(ts, st),
				NoMarkdown:  !st.RichText.Get() || shell,
				NoScrollbar: !multiline,
				OnChange: func() {
					benchprobe.MarkFrame("stream.typing")
					st.claimPastedChips()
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
			})
			ed.Key("composer-input").Disabled(func() bool {
				a := st.AnswerSig.Get()
				return st.DisabledSig.Get() || (a.Key != "" && !a.Editable)
			}).Description(func() string { return suggestionDescription(st) }).
				Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.TextColor(s.Palette.Text))
			st.Input = ed
			edSize := ed.Size()
			ui.Watch(edSize.Get, func(_, _ ui.Size) {
				laidOut.Update(func(v uint64) uint64 { return v + 1 })
			})
			if st.RefocusInput {
				st.RefocusInput = false
				if st.FocusTaken == nil || !st.FocusTaken() {
					st.refocusing = true
					ed.AutoFocus()
					ed.Focus()
				}
			}
		})
		viewSuggestionKey(ts, st, hub, suggestion.Get, lineH, inset)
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
		theme.MutedGlyphFor(btn, "plus", theme.IconXL)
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
		text := st.DraftSig.Get()
		if line, _, ok := session.ParseShellLine(text); ok {
			text = line
		}
		return strings.TrimSpace(text) != "" || len(st.AttachmentsSig.Get()) > 0 || len(st.PastedSig.Get()) > 0
	}

	ui.Show(func() bool { return st.AnswerSig.Get().Key != "" }, func() {
		viewSendButton(ts, "submit-answer", "send", st.Answers.SubmitLabel, st.Answers.CanSubmit, st.Answers.Submit)
	}, func() {
		ui.Show(st.replies, func() {
			viewReplyActions(ts, st, hub, hasPayload)
		}, func() {
			viewDraftActions(ts, st, hub, hasPayload)
		})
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
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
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
				queue.Children(func() { theme.GlyphFor(queue, "list-plus", theme.IconLG, s.Palette.AccentText) })
				queue.OnClick(func() {
					hub.SubmitTextWithMode(st.Draft(), false)
					st.GuardSend()
				})
			})
			ui.Show(st.EditingQueueSig.Get, editSave)
			viewStopButton(ts, st, hub)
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

func viewStopButton(ts *theme.ThemeState, st *State, hub *session.Hub) {
	stopping := st.StoppingSig.Get
	stop := ui.ButtonBase().Key("stop-turn").
		Label(func() string {
			if stopping() {
				return locales.ComposerStopping()
			}
			return locales.ComposerStop()
		}).
		Disabled(stopping).
		Style(
			s.Width(theme.ControlLG),
			s.Height(theme.ControlLG),
			s.Radius(theme.RadiusFull),
			s.Background(func() s.Color {
				if stopping() {
					return s.Palette.SurfaceHover
				}
				return theme.DangerSolid
			}),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.NoShrink(true),
		)
	theme.ShortcutTooltip(ts, stop, func() string {
		if stopping() {
			return locales.ComposerStopping()
		}
		return locales.ComposerStopGenerating()
	}, kit.KeybindingHint(hub.KeyFor, "piggy.interrupt"))
	stop.Children(func() {
		ui.Show(stopping, func() {
			kit.Spinner(theme.IconLG, s.Palette.TextMuted)
		}, func() {
			theme.StaticIcon("square", theme.IconMD, s.Palette.AccentText)
		})
	})
	stop.OnClick(func() {
		st.RequestStop(hub)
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
		theme.GlyphForFunc(send, func() string { return icon }, theme.IconXL, func() s.Color {
			if canSend() {
				return s.Palette.AccentText
			}
			return s.Palette.TextMuted
		})
	})
	theme.ShortcutTooltip(ts, send, label, kit.FixedKeyHint("enter"))
	send.OnClick(onSend)
}
