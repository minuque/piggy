package board

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func View(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, b *session.Board, ext *session.PendingExtensionDialog) {
	t := c.Theme()
	step := st.Step[b.ID]
	if step < 0 || step >= len(b.Questions) {
		step = 0
		st.Step[b.ID] = 0
	}
	q := b.Questions[step]
	answers := st.AnswersFor(b)
	curAns := answers[step]

	inputKey := fmt.Sprintf("%s:%d", b.ID, step)
	if st.InputKey != inputKey {
		st.InputKey = inputKey
		st.FocusIdx = 0
		if curAns.Text != "" {
			st.Custom = curAns.Text
		} else {
			st.Custom = q.Prefill
		}
	}

	pickOption := func(optIdx int) {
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
		answers[step] = session.ToggleOption(curAns, opt.Label, q.Multiple)
		st.Answers[b.ID] = answers
		st.Custom = ""
		if !q.Multiple {
			if next := session.NextUnanswered(answers, step); next >= 0 {
				st.Step[b.ID] = next
			}
		}
	}

	if !c.FocusTakesText() {
		if len(q.Options) > 0 {
			if c.Shortcut(0, ui.KeyDown) {
				st.FocusIdx = (st.FocusIdx + 1) % len(q.Options)
			}
			if c.Shortcut(0, ui.KeyUp) {
				st.FocusIdx = (st.FocusIdx - 1 + len(q.Options)) % len(q.Options)
			}
			if c.Shortcut(0, ui.KeyEnter) {
				pickOption(st.FocusIdx)
				return
			}
		}
		if len(b.Questions) > 1 {
			if c.Shortcut(0, ui.KeyLeft) && step > 0 {
				st.Step[b.ID] = step - 1
				return
			}
			if c.Shortcut(0, ui.KeyRight) && step < len(b.Questions)-1 {
				st.Step[b.ID] = step + 1
				return
			}
		}
		if c.Shortcut(0, ui.KeyEscape) {
			if b.Source == "extension" && ext != nil {
				st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Cancelled: true})
			} else {
				st.Done[b.ID] = true
			}
			return
		}
	}

	maxW := session.ChatMaxWidth(hub.Prefs.ChatWidth)

	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 8, 24).Children(func() {
		ui.Column(c).MaxWidth(maxW).FillWidth().Padding(14, 16).Gap(10).Radius(12).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				badge := q.Header
				if badge == "" {
					badge = "需要确认"
				}
				ui.Text(c, badge).FontSize(11.5).FontWeight(600).TextColor(t.Accent).
					Padding(2, 8).Radius(6).Background(pal.SelectedBg)
				if len(b.Questions) > 1 {
					ui.Text(c, fmt.Sprintf("%d / %d", step+1, len(b.Questions))).
						FontSize(12).TextColor(t.TextMuted)
				}
				ui.Spacer(c)
				if len(b.Questions) > 1 {
					if ui.Button(c, "上一题").Disabled(step == 0).Padding(2, 8).Clicked() {
						st.Step[b.ID] = step - 1
					}
					if ui.Button(c, "下一题").Disabled(step >= len(b.Questions)-1).Padding(2, 8).Clicked() {
						st.Step[b.ID] = step + 1
					}
				}
				cancelText := "跳过"
				if b.Source == "extension" {
					cancelText = "取消"
				}
				if ui.Button(c, cancelText).Key("board-cancel").Padding(2, 8).Clicked() {
					if b.Source == "extension" && ext != nil {
						st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Cancelled: true})
					} else {
						st.Done[b.ID] = true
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
						focused := !c.FocusTakesText() && st.FocusIdx == idx
						bg := t.Surface
						borderColor := pal.BorderSubtle
						if picked {
							bg = pal.SelectedBg
							borderColor = t.Accent
						} else if focused {
							bg = pal.HoverBg
						}
						row := ui.Column(c).Key(fmt.Sprintf("opt:%s:%d:%d", b.ID, step, idx)).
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
							st.FocusIdx = idx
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
					if ui.TextArea(c, &st.Custom).
						Placeholder(ph).Lines(2, 6).FillWidth().Changed() {
						answers[step] = session.BoardAnswer{Text: st.Custom}
						st.Answers[b.ID] = answers
					}
				} else {
					c.Key("board-input:" + inputKey)
					in := ui.TextInput(c, &st.Custom).
						Placeholder(ph).FillWidth()
					if in.Changed() {
						if strings.TrimSpace(st.Custom) != "" {
							answers[step] = session.BoardAnswer{Text: st.Custom}
						} else {
							answers[step] = session.BoardAnswer{Picked: curAns.Picked}
						}
						st.Answers[b.ID] = answers
					}
					if in.Submitted() && strings.TrimSpace(st.Custom) != "" {
						if b.Source == "extension" && ext != nil {
							val := st.Custom
							st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Value: &val})
							return
						}
						if session.AllAnswered(answers) {
							st.SubmitAskBoard(hub, b)
							return
						}
					}
				}
			}

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				if b.Source == "extension" && ext != nil && q.Reply != "none" {
					if ui.PrimaryButton(c, "提交").Key("board-submit").
						Disabled(strings.TrimSpace(st.Custom) == "").Clicked() {
						val := st.Custom
						st.RespondExtDialog(hub, ext, gateway.ExtensionUIResponse{ID: b.ID, Value: &val})
					}
				} else if b.Source == "ask" {
					if ui.PrimaryButton(c, "提交回答").Key("board-submit").
						Disabled(!session.AllAnswered(answers)).Clicked() {
						st.SubmitAskBoard(hub, b)
					}
				}
			})
		})
	})
}

func ViewExtensionStatus(c *ui.Context, pal theme.Palette, hub *session.Hub) {
	if len(hub.ExtStatus) == 0 && len(hub.ExtWidgets) == 0 {
		return
	}
	t := c.Theme()
	maxW := session.ChatMaxWidth(hub.Prefs.ChatWidth)
	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 24, 6, 24).Children(func() {
		ui.Column(c).MaxWidth(maxW).FillWidth().Padding(6, 12).Gap(4).Radius(8).
			Background(pal.StatusBarBg).Border(1, pal.BorderSubtle).Children(func() {
			if len(hub.ExtStatus) > 0 {
				keys := make([]string, 0, len(hub.ExtStatus))
				for k := range hub.ExtStatus {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				ui.Row(c).Gap(12).Children(func() {
					for _, k := range keys {
						ui.Text(c, hub.ExtStatus[k]).FontSize(12).TextColor(t.TextMuted)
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
						ui.Text(c, line).FontSize(12).TextColor(t.TextMuted)
					}
				}
			}
		})
	})
}
