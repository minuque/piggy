package board

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	confirmMessageMaxHeight float32 = 160
	replyKeyDelay                   = time.Second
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

func replyKeysReady(st *State) func() bool {
	c := ui.Current()
	ready := ui.NewSignal(false)
	ui.Watch(func() bool { return st.KeysLive == nil || st.KeysLive() }, func(live, _ bool) {
		ready.Set(false)
		if live {
			ui.OnCleanup(c.After(replyKeyDelay, func() { ready.Set(true) }))
		}
	})
	return ready.Get
}

func boardKeyCap(label string, onAccent bool, ready func() bool) {
	bg := s.Palette.SurfaceHover
	fg := s.Palette.TextMuted
	if onAccent {
		bg = s.Palette.AccentText.Alpha(0.18)
		fg = s.Palette.AccentText
	}
	ui.Box().Style(
		s.Padding(0, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.Background(bg),
		s.NoShrink(true),
		s.Opacity(func() float32 {
			if ready() {
				return 1
			}
			return 0.4
		}),
	).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(fg), s.SingleLine(true))
	})
}

func viewConfirmRow(q session.BoardQuestion, ready func() bool, onDeny, onAllow func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space3, theme.Space2, theme.Space4),
		s.Gap(theme.Space1),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinHeight(theme.ControlMD),
			s.Gap(theme.Space2),
			s.Align(s.Center),
		).Children(func() {
			theme.StaticIcon("message-circle-question", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextLG))
			ui.Text(q.Question).Style(
				theme.Text(theme.TextLG),
				s.FontWeight(500),
				s.TextColor(s.Palette.Text),
				s.SingleLine(q.Message == ""),
				s.Grow(1),
				s.MinWidth(0),
			)
			ui.Toolbar(func() {
				deny := ui.ButtonBase().Key("board-confirm-deny").Label(locales.BoardDeny()).KeepFocus().Style(
					s.Height(theme.ControlMD),
					s.Padding(0, theme.Space2),
					s.Gap(theme.Space1),
					s.Radius(theme.RadiusMD),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(onDeny)
				deny.Children(func() {
					ui.Text(locales.BoardDeny()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					boardKeyCap("Esc", false, ready)
				})
				allow := ui.ButtonBase().Key("board-confirm-allow").Label(locales.BoardAllow()).KeepFocus().Style(
					s.Height(theme.ControlMD),
					s.Padding(0, theme.Space2),
					s.Gap(theme.Space1),
					s.Radius(theme.RadiusMD),
					s.Align(s.Center),
					s.Background(s.Palette.Accent),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.AccentHover)),
				).OnClick(onAllow)
				allow.Children(func() {
					ui.Text(locales.BoardAllow()).Style(theme.Text(theme.TextSM), s.FontWeight(500), s.TextColor(s.Palette.AccentText), s.SingleLine(true))
					boardKeyCap("Enter", true, ready)
				})
			}).Label(locales.BoardActions()).Style(s.Padding(0), s.Gap(theme.Space1), s.NoShrink(true))
		})
		if q.Message != "" {
			ui.ScrollView().Style(
				s.Width(s.Fill),
				s.MaxHeight(confirmMessageMaxHeight),
				s.Padding(0, theme.Space1, 0, theme.Space6),
			).Children(func() {
				ui.Text(q.Message).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
			})
		}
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
	isConfirm := b.Source == "extension" && b.Method == "confirm"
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

	ready := func() bool { return true }
	if isConfirm || isSelect {
		ready = replyKeysReady(st)
	}
	if isConfirm {
		ui.Shortcut(0, ui.KeyEnter, func() {
			if ready() && !c.FocusTakesText() {
				pickOption(0, 1)
			}
		})
		ui.Shortcut(0, ui.KeyEscape, func() {
			if ready() && !c.FocusTakesText() {
				cancel()
			}
		})
		ui.Column().Key("board:" + b.ID).Style(s.Width(s.Fill)).Children(func() {
			if len(b.Questions) > 0 {
				viewConfirmRow(b.Questions[0], ready, func() { pickOption(0, 0) }, func() { pickOption(0, 1) })
			}
		})
		return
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
		if !ready() || c.FocusTakesText() {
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
		if ready() && !c.FocusTakesText() {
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
	ui.Column().Key("board:"+b.ID).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space2, theme.Space2, theme.Space2),
		s.Gap(theme.Space2),
	).Children(func() {
		if isSelect {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				viewSelect(st, b, b.Questions[0], func() { pickOption(0, st.FocusIdx.Peek()) }, cancel)
			})
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Start), s.Padding(0, theme.Space1, 0, theme.Space2)).Children(func() {
			viewStep("title", func(step int) {
				viewQuestionTitle(b.Questions[step].Question, b.Questions[step].Multiple)
			})
			ui.Toolbar(func() {
				if len(b.Questions) > 1 {
					theme.SmallIconButton("chevron-left", locales.BoardPrev()).Key("board-prev").KeepFocus().Disabled(func() bool { return curStep() == 0 }).OnClick(func() {
						if step := st.Step[b.ID]; step > 0 {
							st.SetStep(b, step-1)
						}
					})
					kit.NumberText(kit.NumberQuick, func() string { return fmt.Sprintf("%d / %d", curStep()+1, len(b.Questions)) }, theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
					theme.SmallIconButton("chevron-right", locales.BoardNext()).Key("board-next").KeepFocus().Disabled(func() bool { return curStep() >= len(b.Questions)-1 }).OnClick(func() {
						if step := st.Step[b.ID]; step < len(b.Questions)-1 {
							st.SetStep(b, step+1)
						}
					})
				}
				hasBodyNow := func() bool {
					q := b.Questions[curStep()]
					return q.Message != "" || len(q.Options) > 0
				}
				ui.Show(hasBodyNow, func() {
					collapseLabel := func() string {
						if st.Collapsed.Get() {
							return locales.BoardExpand()
						}
						return locales.BoardCollapse()
					}
					btn := ui.ButtonBase().Key("board-collapse").Label(collapseLabel).Tooltip(collapseLabel).KeepFocus().
						Style(
							s.Width(theme.ControlSM),
							s.Height(theme.ControlSM),
							s.Radius(theme.RadiusSM),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.NoShrink(true),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(theme.HoverBg)),
						).OnClick(func() {
						st.Collapsed.Update(func(v bool) bool { return !v })
					})
					btn.Children(func() {
						ui.Show(st.Collapsed.Get, func() {
							theme.StaticIconFor(btn, "chevrons-up-down", theme.IconMD, s.Palette.TextMuted, s.Palette.Text)
						}, func() {
							theme.StaticIconFor(btn, "chevrons-down-up", theme.IconMD, s.Palette.TextMuted, s.Palette.Text)
						})
					})
				})
				cancelText := locales.BoardSkip()
				if b.Source == "extension" {
					cancelText = locales.CommonCancel()
				}
				theme.SmallCloseButton(cancelText).Key("board-cancel").KeepFocus().OnClick(cancel)
			}).Label(locales.BoardActions()).Style(s.Padding(0), s.Gap(theme.SpaceHalf), s.NoShrink(true))
		})
		hasBody := func() bool {
			if st.Collapsed.Get() {
				return false
			}
			q := b.Questions[curStep()]
			return q.Message != "" || len(q.Options) > 0
		}
		ui.Show(hasBody, func() {
			viewStep("body", func(step int) {
				q := b.Questions[step]
				if q.Message != "" {
					ui.Text(q.Message).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.Padding(0, theme.Space2))
				}

				if len(q.Options) > 0 {
					ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceHalf)).Children(func() {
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
}
