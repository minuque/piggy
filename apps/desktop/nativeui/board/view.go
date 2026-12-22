package board

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func View(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		snap := st.Active.Get()
		b := snap.Board
		ext := snap.Ext
		if b == nil {
			return
		}
		viewActiveBoard(ts, st, hub, b, ext)
	})
}

func viewActiveBoard(ts *theme.ThemeState, st *State, hub *session.Hub, b *session.Board, ext *session.PendingExtensionDialog) {
	c := ui.Current()
	curStep := func() int {
		st.Rev.Get()
		step := st.Step[b.ID]
		if step < 0 || step >= len(b.Questions) {
			return 0
		}
		return step
	}
	isSelect := b.Source == "extension" && b.Method == "select"
	cancel := func() {
		if b.Source == "extension" && ext != nil {
			st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Cancelled: true})
		} else {
			st.DismissAskBoard(hub, b.ID)
		}
	}

	pickOption := func(step, optIdx int) {
		if step < 0 || step >= len(b.Questions) {
			return
		}
		q := b.Questions[step]
		if optIdx < 0 || optIdx >= len(q.Options) {
			return
		}
		opt := q.Options[optIdx]
		if b.Source == "extension" && ext != nil {
			if b.Method == "confirm" {
				confirmed := optIdx == 1
				st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Confirmed: &confirmed})
			} else {
				val := opt.Label
				st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Value: &val})
			}
			return
		}
		answers := st.AnswersFor(b)
		answers[step] = session.ToggleOption(answers[step], opt.Label, q.Multiple)
		st.Answers[b.ID] = answers
		if !q.Multiple {
			st.Custom.Set("")
			if next := session.NextUnanswered(answers, step); next >= 0 {
				st.SetStep(b, next)
				return
			}
		}
		st.bump()
	}

	ui.Shortcut(0, ui.KeyDown, func() {
		if c.FocusTakesText() {
			return
		}
		step := st.Step[b.ID]
		if step >= 0 && step < len(b.Questions) && len(b.Questions[step].Options) > 0 {
			n := len(b.Questions[step].Options)
			st.FocusIdx.Set((st.FocusIdx.Peek() + 1) % n)
		}
	})
	ui.Shortcut(0, ui.KeyUp, func() {
		if c.FocusTakesText() {
			return
		}
		step := st.Step[b.ID]
		if step >= 0 && step < len(b.Questions) && len(b.Questions[step].Options) > 0 {
			n := len(b.Questions[step].Options)
			st.FocusIdx.Set((st.FocusIdx.Peek() - 1 + n) % n)
		}
	})
	ui.Shortcut(0, ui.KeyEnter, func() {
		if c.FocusTakesText() {
			return
		}
		step := st.Step[b.ID]
		if step >= 0 && step < len(b.Questions) && len(b.Questions[step].Options) > 0 {
			pickOption(step, st.FocusIdx.Peek())
		}
	})
	ui.Shortcut(0, ui.KeyLeft, func() {
		if c.FocusTakesText() || len(b.Questions) <= 1 {
			return
		}
		if step := st.Step[b.ID]; step > 0 {
			st.SetStep(b, step-1)
		}
	})
	ui.Shortcut(0, ui.KeyRight, func() {
		if c.FocusTakesText() || len(b.Questions) <= 1 {
			return
		}
		if step := st.Step[b.ID]; step < len(b.Questions)-1 {
			st.SetStep(b, step+1)
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !c.FocusTakesText() {
			cancel()
		}
	})
	if isSelect && len(b.Questions) > 0 {
		for i := range min(len(b.Questions[0].Options), 9) {
			ui.Shortcut(0, ui.Key1+ui.Key(i), func() {
				if !c.FocusTakesText() {
					st.FocusIdx.Set(i)
				}
			})
		}
	} else if b.Source == "ask" {
		for i := range 9 {
			idx := i
			ui.Shortcut(0, ui.Key1+ui.Key(idx), func() {
				if c.FocusTakesText() {
					return
				}
				step := st.Step[b.ID]
				if step >= 0 && step < len(b.Questions) && idx < len(b.Questions[step].Options) {
					st.FocusIdx.Set(idx)
					pickOption(step, idx)
				}
			})
		}
	}

	viewStep := func(part string, content func(step int)) {
		prevStep := ui.Untrack(curStep)
		ui.DynamicOn(curStep, func(step int) {
			attrs := []s.Attr{s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space2)}
			if step != prevStep {
				dx := float32(10)
				if step < prevStep {
					dx = -10
				}
				prevStep = step
				attrs = append(attrs, ui.Animate(kit.ViewSwitchTx), s.Enter(s.Opacity(0), s.X(dx)))
			}
			ui.Column().Key(fmt.Sprintf("board-%s:%s:%d", part, b.ID, step)).Style(attrs...).Children(func() { content(step) })
		})
	}
	ui.Row().Key("board:"+b.ID).Style(
		s.Width(s.Fill),
		s.Justify(s.Center),
		s.Padding(0, 24-theme.ScrollTrack, theme.Space2, 24-theme.ScrollTrack),
		kit.DockRevealMotion(),
	).Children(func() {
		ui.Column().Style(
			s.MaxWidth(ts.ChatWidthLength),
			s.Width(s.Fill),
			s.Padding(theme.Space3, theme.Space4),
			s.Gap(theme.Space2),
			s.Radius(theme.Radius2XL),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
		).Children(func() {
			if isSelect {
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
					viewSelect(st, b, b.Questions[0], func() { pickOption(0, st.FocusIdx.Peek()) }, cancel)
				})
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Start)).Children(func() {
				viewStep("title", func(step int) {
					viewQuestionTitle(b.Questions[step].Question, b.Questions[step].Multiple)
				})
				ui.Toolbar(func() {
					if len(b.Questions) > 1 {
						theme.IconButton("chevron-left", locales.BoardPrev()).Key("board-prev").Disabled(func() bool { return curStep() == 0 }).OnClick(func() {
							if step := st.Step[b.ID]; step > 0 {
								st.SetStep(b, step-1)
							}
						})
						kit.NumberText(kit.NumberQuick, func() string { return fmt.Sprintf("%d / %d", curStep()+1, len(b.Questions)) }, theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
						theme.IconButton("chevron-right", locales.BoardNext()).Key("board-next").Disabled(func() bool { return curStep() >= len(b.Questions)-1 }).OnClick(func() {
							if step := st.Step[b.ID]; step < len(b.Questions)-1 {
								st.SetStep(b, step+1)
							}
						})
					}
					cancelText := locales.BoardSkip()
					if b.Source == "extension" {
						cancelText = locales.CommonCancel()
					}
					theme.CloseButton(cancelText).Key("board-cancel").OnClick(cancel)
				}).Label(locales.BoardActions()).Style(s.Padding(0), s.NoShrink(true))
			})
			hasBody := func() bool {
				q := b.Questions[curStep()]
				return q.Message != "" || len(q.Options) > 0
			}
			ui.Show(hasBody, func() {
				viewStep("body", func(step int) {
					q := b.Questions[step]
					if q.Message != "" {
						ui.Text(q.Message).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
					}

					if len(q.Options) > 0 {
						ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Padding(theme.SpaceHalf, 0, 0, 0)).Children(func() {
							for optIdx, opt := range q.Options {
								idx := optIdx
								option := opt
								isPicked := func() bool {
									st.Rev.Get()
									ans := st.AnswersFor(b)[step]
									return slices.Contains(ans.Picked, option.Label)
								}
								isFocused := func() bool {
									return !c.FocusTakesText() && st.FocusIdx.Get() == idx
								}
								row := viewOptionControl(q.Multiple, isPicked).
									Key(fmt.Sprintf("opt:%s:%d:%d", b.ID, step, idx)).
									Label(option.Label).
									TabStop(false).
									KeepFocus().
									Style(optionRowStyle(isPicked, isFocused))
								row.Children(func() {
									ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
										ui.Text(option.Label).Style(optionLabelStyle(isPicked))
										if option.Description != "" {
											ui.Text(option.Description).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
										}
									})
									viewOptionKey(idx, isPicked)
								})
								row.OnClick(func() {
									st.FocusIdx.Set(idx)
									pickOption(step, idx)
								})
							}
						})
					}
				})
			})
		})
	})
}
