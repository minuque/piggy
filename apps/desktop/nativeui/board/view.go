package board

import (
	"fmt"
	"slices"
	"strings"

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
		st.Custom.Set("")
		if !q.Multiple {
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
		if c.FocusTakesText() {
			return
		}
		if b.Source == "extension" && ext != nil {
			st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Cancelled: true})
		} else {
			st.DismissAskBoard(hub, b.ID)
		}
	})

	ui.DynamicOn(curStep, func(step int) {
		q := b.Questions[step]
		inputKey := fmt.Sprintf("%s:%d", b.ID, step)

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
				s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: s.RGBA(0, 0, 0, 0.18)}),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					badge := q.Header
					if badge == "" {
						badge = locales.BoardNeedsConfirm()
					}
					ui.Text(badge).Style(
						s.FontSize(11.5),
						s.FontWeight(600),
						s.TextColor(s.Palette.Accent),
						s.Padding(2, 8),
						s.Radius(6),
						s.Background(theme.SelectedBg),
					)
					ui.Spacer()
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
						theme.IconButton("x", cancelText).Key("board-cancel").OnClick(func() {
							if b.Source == "extension" && ext != nil {
								st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Cancelled: true})
							} else {
								st.DismissAskBoard(hub, b.ID)
							}
						})
					}).Label(locales.BoardActions()).Style(s.Padding(0), s.NoShrink(true))
				})

				ui.Text(q.Question).Style(s.FontWeight(600), s.FontSize(14.5))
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
							row := ui.Row().Key(fmt.Sprintf("opt:%s:%d:%d", b.ID, step, idx)).
								Style(
									s.Width(s.Fill),
									s.Padding(8, 11),
									s.Gap(10),
									s.Radius(9),
									s.Align(s.Center),
									s.BorderWidth(1),
									s.Cursor(s.CursorPointer),
									s.Hover(s.Background(theme.HoverBg)),
									s.Background(func() s.Color {
										if isPicked() {
											return theme.SelectedBg
										}
										if isFocused() {
											return theme.HoverBg
										}
										return s.Palette.Background.Alpha(0.55)
									}),
									s.BorderColor(func() s.Color {
										if isPicked() {
											return s.Palette.Accent
										}
										return s.Palette.Border
									}),
								)
							row.Children(func() {
								ui.Row().Style(
									s.Width(22),
									s.Height(22),
									s.Radius(11),
									s.NoShrink(true),
									s.Justify(s.Center),
									s.Align(s.Center),
									s.Background(func() s.Color {
										if isPicked() {
											return s.Palette.Accent
										}
										return s.Palette.SurfacePressed
									}),
								).Children(func() {
									ui.Text(string(rune('A'+idx%26))).Style(
										s.FontSize(11.5),
										s.FontWeight(700),
										s.TextColor(func() s.Color {
											if isPicked() {
												return s.Palette.AccentText
											}
											return s.Palette.TextMuted
										}),
									)
								})
								ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
									ui.Text(option.Label).Style(s.FontSize(13.5), s.FontWeight(500))
									if option.Description != "" {
										ui.Text(option.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
									}
								})
								ui.Show(isPicked, func() {
									ui.Text(locales.BoardSelected()).Style(s.FontSize(11.5), s.TextColor(s.Palette.Accent), s.FontWeight(600))
								})
							})
							row.OnClick(func() {
								st.FocusIdx.Set(idx)
								pickOption(step, idx)
							})
						}
					})
				}

				if q.Reply != "none" {
					ph := q.Placeholder
					if ph == "" {
						ph = locales.BoardCustomPlaceholder()
					}
					if q.Reply == "multiline" {
						ui.TextArea(st.Custom).
							Placeholder(ph).
							Lines(2, 6).
							OnChange(func() {
								answers := st.AnswersFor(b)
								answers[step] = session.BoardAnswer{Text: st.Custom.Peek()}
								st.Answers[b.ID] = answers
								st.bump()
							}).
							Key("board-input:" + inputKey).
							Style(s.Width(s.Fill))
					} else {
						ui.TextInput(st.Custom).
							Placeholder(ph).
							OnChange(func() {
								answers := st.AnswersFor(b)
								txt := st.Custom.Peek()
								if strings.TrimSpace(txt) != "" {
									answers[step] = session.BoardAnswer{Text: txt}
								} else {
									answers[step] = session.BoardAnswer{Picked: answers[step].Picked}
								}
								st.Answers[b.ID] = answers
								st.bump()
							}).
							OnSubmit(func() {
								txt := st.Custom.Peek()
								if strings.TrimSpace(txt) == "" {
									return
								}
								if b.Source == "extension" && ext != nil {
									val := txt
									st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Value: &val})
									return
								}
								answers := st.AnswersFor(b)
								if session.AllAnswered(answers) {
									st.SubmitAskBoard(hub, b)
								}
							}).
							Key("board-input:" + inputKey).
							Style(s.Width(s.Fill))
					}
				}

				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Spacer()
					if b.Source == "extension" && ext != nil && q.Reply != "none" {
						ui.PrimaryButton(locales.CommonSubmit()).Key("board-submit").
							Disabled(func() bool { return strings.TrimSpace(st.Custom.Get()) == "" }).
							OnClick(func() {
								val := st.Custom.Peek()
								st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Value: &val})
							})
					} else if b.Source == "ask" {
						ui.PrimaryButton(locales.BoardSubmitAnswers()).Key("board-submit").
							Disabled(func() bool {
								st.Rev.Get()
								return !session.AllAnswered(st.AnswersFor(b))
							}).
							OnClick(func() {
								st.SubmitAskBoard(hub, b)
							})
					}
				})
			})
		})
	})
}

func ViewExtensionStatus(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(st.hasExtInfo, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(0, 24-theme.ScrollTrack, 6, 24-theme.ScrollTrack)).Children(func() {
			ui.Column().Style(
				s.MaxWidth(ts.ChatWidthLength),
				s.Width(s.Fill),
				s.Padding(6, 12),
				s.Gap(4),
				s.Radius(8),
				s.Background(theme.StatusBarBg),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Dynamic(func() {
					st.ExtRev.Get()
					if len(hub.ExtStatus) > 0 {
						keys := make([]string, 0, len(hub.ExtStatus))
						for k := range hub.ExtStatus {
							keys = append(keys, k)
						}
						slices.Sort(keys)
						ui.Row().Style(s.Gap(12)).Children(func() {
							for _, k := range keys {
								ui.Text(hub.ExtStatus[k]).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							}
						})
					}
					if len(hub.ExtWidgets) > 0 {
						keys := make([]string, 0, len(hub.ExtWidgets))
						for k := range hub.ExtWidgets {
							keys = append(keys, k)
						}
						slices.Sort(keys)
						for _, k := range keys {
							for _, line := range hub.ExtWidgets[k] {
								ui.Text(line).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							}
						}
					}
				})
			})
		})
	})
}
