package nativeui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (w *Workbench) activeBoard() (*Board, *PendingExtensionDialog) {
	for i := range w.extDialogs {
		if w.extDialogs[i].SessionID == w.activeSessionID {
			d := &w.extDialogs[i]
			if b := ExtensionBoard(d.Request); b != nil {
				return b, d
			}
		}
	}
	if w.currentPhase() != "idle" {
		return nil, nil
	}
	ask := AskBoard(w.transcriptItems)
	if ask != nil && !w.boardDone[ask.ID] {
		return ask, nil
	}
	return nil, nil
}

func (w *Workbench) answersFor(b *Board) []BoardAnswer {
	ans := w.boardAnswers[b.ID]
	if len(ans) != len(b.Questions) {
		ans = make([]BoardAnswer, len(b.Questions))
		w.boardAnswers[b.ID] = ans
	}
	return ans
}

func (w *Workbench) removeExtDialog(id string) {
	filtered := w.extDialogs[:0]
	for _, d := range w.extDialogs {
		if d.Request.ID != id {
			filtered = append(filtered, d)
		}
	}
	w.extDialogs = filtered
}

func (w *Workbench) respondExtDialog(d *PendingExtensionDialog, resp ExtensionUIResponse) {
	w.removeExtDialog(d.Request.ID)
	w.boardCustom = ""
	w.boardInputKey = ""
	if w.client == nil {
		return
	}
	sessionID := d.SessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := w.client.RespondExtensionUI(ctx, sessionID, resp); err != nil {
			w.runUI(func() {
				w.noticeText = "提交扩展响应失败：" + err.Error()
				w.noticeKind = "error"
			})
		}
	}()
}

func (w *Workbench) submitAskBoard(b *Board) {
	answers := w.answersFor(b)
	if !AllAnswered(answers) {
		return
	}
	w.boardDone[b.ID] = true
	formatted := FormatAskAnswers(b.Questions, answers)
	structured := BuildAskAnswers(b.Questions, answers)
	sessionID := w.activeSessionID
	toolCallID := b.ID
	w.boardCustom = ""
	w.boardInputKey = ""
	if w.client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, _ = w.client.RecordAskAnswers(ctx, sessionID, toolCallID, structured)
		snap, err := w.client.Prompt(ctx, sessionID, formatted, "")
		if err != nil {
			w.runUI(func() {
				w.noticeText = "提交问答失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				w.applySessionSnapshot(*snap)
			})
		}
	}()
}

func (w *Workbench) viewQuestionBoard(c *ui.Context, pal Palette, board *Board, ext *PendingExtensionDialog) {
	t := c.Theme()
	step := w.boardStep[board.ID]
	if step < 0 || step >= len(board.Questions) {
		step = 0
		w.boardStep[board.ID] = 0
	}
	q := board.Questions[step]
	answers := w.answersFor(board)
	curAns := answers[step]

	inputKey := fmt.Sprintf("%s:%d", board.ID, step)
	if w.boardInputKey != inputKey {
		w.boardInputKey = inputKey
		w.boardFocusIdx = 0
		if curAns.Text != "" {
			w.boardCustom = curAns.Text
		} else {
			w.boardCustom = q.Prefill
		}
	}

	pickOption := func(optIdx int) {
		if optIdx < 0 || optIdx >= len(q.Options) {
			return
		}
		opt := q.Options[optIdx]
		if board.Source == "extension" && ext != nil {
			if board.Method == "confirm" {
				confirmed := optIdx == 1
				w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Confirmed: &confirmed})
			} else {
				val := opt.Label
				w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Value: &val})
			}
			return
		}
		answers[step] = ToggleOption(curAns, opt.Label, q.Multiple)
		w.boardAnswers[board.ID] = answers
		w.boardCustom = ""
		if !q.Multiple {
			if next := NextUnanswered(answers, step); next >= 0 {
				w.boardStep[board.ID] = next
			}
		}
	}

	if !c.FocusTakesText() {
		if len(q.Options) > 0 {
			if c.Shortcut(0, ui.KeyDown) {
				w.boardFocusIdx = (w.boardFocusIdx + 1) % len(q.Options)
			}
			if c.Shortcut(0, ui.KeyUp) {
				w.boardFocusIdx = (w.boardFocusIdx - 1 + len(q.Options)) % len(q.Options)
			}
			if c.Shortcut(0, ui.KeyEnter) {
				pickOption(w.boardFocusIdx)
				return
			}
		}
		if len(board.Questions) > 1 {
			if c.Shortcut(0, ui.KeyLeft) && step > 0 {
				w.boardStep[board.ID] = step - 1
				return
			}
			if c.Shortcut(0, ui.KeyRight) && step < len(board.Questions)-1 {
				w.boardStep[board.ID] = step + 1
				return
			}
		}
		if c.Shortcut(0, ui.KeyEscape) {
			if board.Source == "extension" && ext != nil {
				w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Cancelled: true})
			} else {
				w.boardDone[board.ID] = true
			}
			return
		}
	}

	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 8, 24).Children(func() {
		ui.Column(c).MaxWidth(w.chatMaxWidth()).FillWidth().Padding(14, 16).Gap(10).Radius(12).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				badge := q.Header
				if badge == "" {
					badge = "需要确认"
				}
				ui.Text(c, badge).FontSize(11.5).FontWeight(600).TextColor(t.Accent).
					Padding(2, 8).Radius(6).Background(pal.SelectedBg)
				if len(board.Questions) > 1 {
					ui.Text(c, fmt.Sprintf("%d / %d", step+1, len(board.Questions))).
						FontSize(12).TextColor(t.TextMuted)
				}
				ui.Spacer(c)
				if len(board.Questions) > 1 {
					if ui.Button(c, "上一题").Disabled(step == 0).Padding(2, 8).Clicked() {
						w.boardStep[board.ID] = step - 1
					}
					if ui.Button(c, "下一题").Disabled(step >= len(board.Questions)-1).Padding(2, 8).Clicked() {
						w.boardStep[board.ID] = step + 1
					}
				}
				cancelText := "跳过"
				if board.Source == "extension" {
					cancelText = "取消"
				}
				if ui.Button(c, cancelText).Key("board-cancel").Padding(2, 8).Clicked() {
					if board.Source == "extension" && ext != nil {
						w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Cancelled: true})
					} else {
						w.boardDone[board.ID] = true
					}
				}
			})

			ui.Text(c, q.Question).FontWeight(600).FontSize(14)
			if q.Message != "" {
				ui.Text(c, q.Message).FontSize(13).TextColor(t.TextMuted)
			}

			if len(q.Options) > 0 {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					for optIdx, opt := range q.Options {
						idx := optIdx
						picked := slices.Contains(curAns.Picked, opt.Label)
						focused := !c.FocusTakesText() && w.boardFocusIdx == idx
						bg := t.Surface
						borderColor := pal.BorderSubtle
						if picked {
							bg = pal.SelectedBg
							borderColor = t.Accent
						} else if focused {
							bg = pal.HoverBg
						}
						row := ui.Column(c).Key(fmt.Sprintf("opt:%s:%d:%d", board.ID, step, idx)).
							FillWidth().Padding(8, 12).Gap(2).Radius(8).
							Background(bg).Border(1, borderColor).Cursor(ui.CursorPointer)
						row.Children(func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Text(c, fmt.Sprintf("%d.", idx+1)).FontSize(12).TextColor(t.TextMuted)
								ui.Text(c, opt.Label).FontSize(13.5).FontWeight(500)
								if picked {
									ui.Spacer(c)
									ui.Text(c, "已选").FontSize(11.5).TextColor(t.Accent).FontWeight(600)
								}
							})
							if opt.Description != "" {
								ui.Text(c, opt.Description).FontSize(12).TextColor(t.TextMuted)
							}
						})
						if row.Clicked() {
							w.boardFocusIdx = idx
							pickOption(idx)
							return
						}
					}
				})
			}

			if q.Reply != "none" {
				ph := q.Placeholder
				if ph == "" {
					ph = "或者直接输入你的回答…"
				}
				if q.Reply == "multiline" {
					c.Key("board-input:" + inputKey)
					if ui.TextArea(c, &w.boardCustom).
						Placeholder(ph).Lines(2, 6).FillWidth().Changed() {
						answers[step] = BoardAnswer{Text: w.boardCustom}
						w.boardAnswers[board.ID] = answers
					}
				} else {
					c.Key("board-input:" + inputKey)
					in := ui.TextInput(c, &w.boardCustom).
						Placeholder(ph).FillWidth()
					if in.Changed() {
						if strings.TrimSpace(w.boardCustom) != "" {
							answers[step] = BoardAnswer{Text: w.boardCustom}
						} else {
							answers[step] = BoardAnswer{Picked: curAns.Picked}
						}
						w.boardAnswers[board.ID] = answers
					}
					if in.Submitted() && strings.TrimSpace(w.boardCustom) != "" {
						if board.Source == "extension" && ext != nil {
							val := w.boardCustom
							w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Value: &val})
							return
						}
						if AllAnswered(answers) {
							w.submitAskBoard(board)
							return
						}
					}
				}
			}

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				if board.Source == "extension" && ext != nil && q.Reply != "none" {
					if ui.PrimaryButton(c, "提交").Key("board-submit").
						Disabled(strings.TrimSpace(w.boardCustom) == "").Clicked() {
						val := w.boardCustom
						w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Value: &val})
					}
				} else if board.Source == "ask" {
					if ui.PrimaryButton(c, "提交回答").Key("board-submit").
						Disabled(!AllAnswered(answers)).Clicked() {
						w.submitAskBoard(board)
					}
				}
			})
		})
	})
}

func (w *Workbench) viewExtensionStatus(c *ui.Context, pal Palette) {
	if len(w.extStatus) == 0 && len(w.extWidgets) == 0 {
		return
	}
	t := c.Theme()
	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 6, 24).Children(func() {
		ui.Column(c).MaxWidth(w.chatMaxWidth()).FillWidth().Padding(6, 12).Gap(4).Radius(8).
			Background(pal.StatusBarBg).Border(1, pal.BorderSubtle).Children(func() {
			if len(w.extStatus) > 0 {
				keys := make([]string, 0, len(w.extStatus))
				for k := range w.extStatus {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				ui.Row(c).Gap(12).Children(func() {
					for _, k := range keys {
						ui.Text(c, w.extStatus[k]).FontSize(12).TextColor(t.TextMuted)
					}
				})
			}
			if len(w.extWidgets) > 0 {
				keys := make([]string, 0, len(w.extWidgets))
				for k := range w.extWidgets {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				for _, k := range keys {
					for _, line := range w.extWidgets[k] {
						ui.Text(c, line).FontSize(12).TextColor(t.TextMuted)
					}
				}
			}
		})
	})
}
