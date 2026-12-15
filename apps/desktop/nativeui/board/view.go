package board

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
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

	ui.DynamicOn(curStep, func(step int) {
		q := b.Questions[step]

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24-theme.ScrollTrack, 8, 24-theme.ScrollTrack)).Children(func() {
			ui.Column().Style(
				s.MaxWidth(ts.ChatWidthLength),
				s.Width(s.Fill),
				s.Padding(14, 16),
				s.Gap(10),
				s.Radius(14),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				if isSelect {
					viewSelect(st, b, q, func() { pickOption(0, st.FocusIdx.Peek()) }, cancel)
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
					viewQuestionTitle(q.Question, q.Multiple)
					ui.Toolbar(func() {
						if len(b.Questions) > 1 {
							theme.IconButton("chevron-left", locales.BoardPrev()).Key("board-prev").Disabled(step == 0).OnClick(func() {
								if step > 0 {
									st.SetStep(b, step-1)
								}
							})
							ui.Textf("%d / %d", step+1, len(b.Questions)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							theme.IconButton("chevron-right", locales.BoardNext()).Key("board-next").Disabled(step >= len(b.Questions)-1).OnClick(func() {
								if step < len(b.Questions)-1 {
									st.SetStep(b, step+1)
								}
							})
						}
						cancelText := locales.BoardSkip()
						if b.Source == "extension" {
							cancelText = locales.CommonCancel()
						}
						theme.IconButton("x", cancelText).Key("board-cancel").OnClick(cancel)
					}).Label(locales.BoardActions()).Style(s.Padding(0), s.NoShrink(true))
				})

				if q.Message != "" {
					ui.Text(q.Message).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				}

				if len(q.Options) > 0 {
					ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(2, 0, 0, 0)).Children(func() {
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
							row := ui.Row().Key(fmt.Sprintf("opt:%s:%d:%d", b.ID, step, idx)).Style(optionRowStyle(isPicked, isFocused))
							row.Children(func() {
								if q.Multiple {
									viewCheckIndicator(isPicked)
								} else {
									viewRadioIndicator(isPicked)
								}
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Text(option.Label).Style(optionLabelStyle(isPicked))
									if option.Description != "" {
										ui.Text(option.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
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
}

func ViewUnfinishedTurn(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(st.hasUnfinished, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24-theme.ScrollTrack, 6, 24-theme.ScrollTrack)).Children(func() {
			ui.Row().Style(
				s.MaxWidth(ts.ChatWidthLength),
				s.Width(s.Fill),
				s.Padding(6, 12),
				s.Gap(8),
				s.Align(s.Center),
				s.Radius(8),
				s.Background(theme.StatusBarBg),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Text(locales.UnfinishedTurnNotice()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
				theme.SecondaryButton(locales.UnfinishedTurnTakeover()).Key("unfinished-takeover").OnClick(func() {
					hub.TakeoverSession(hub.ActiveSessionID)
				})
			})
		})
	})
}
