package transcript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	collapsePanelTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}
	chevronRotateTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}
	heightExpandTx  = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Height: true}
	fadeOverlayTx   = &ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true}
)

func collapsePanelMotion() style.Attr {
	return style.Of(
		ui.Animate(collapsePanelTx),
		style.Enter(style.Collapse(true), style.Opacity(0)),
		style.Exit(style.Collapse(true), style.Opacity(0)),
	)
}

func viewDisclosureChevron(trigger ui.Element, open *ui.Signal[bool], size float32) ui.Element {
	return theme.StaticIconFor(trigger, "chevron-right", size, style.Palette.TextMuted, style.Palette.Text).Style(
		ui.Animate(chevronRotateTx),
		style.Dynamic(func() style.Attr {
			if open.Get() {
				return style.Rotate(90)
			}
			return style.Rotate(0)
		}),
	)
}

func formatStepDuration(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return session.FormatDurationShort(ms)
}

func viewAccordionRule() {
	ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle), style.NoShrink(true))
}

func viewToolGroupSlot(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	open := ui.NewSignal(isExpanded(hub, slot.ID))

	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Column().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Gap(6),
		).Children(func() {
			headerText := func(row session.TimelineRow, withClock bool) string {
				if row.Live {
					if withClock {
						if act := st.Activity.Get(); act != nil {
							var nowMs int64
							if act.RetryAt > 0 {
								nowMs = st.ClockSig.Get()
							}
							if ov := formatActivityText(act, nowMs, true); ov != "" {
								return ov
							}
						}
					} else if ov := st.ActivityOverride.Get(); ov != "" {
						return ov
					}
					if row.RunningLabel != "" {
						return row.RunningLabel
					}
				}
				return row.SummaryLabel
			}
			hasDuration := func() bool {
				row := slot.Row.Get()
				if row.Live {
					return row.Timestamp > 0 || row.TurnStartAt > 0
				}
				return row.ElapsedMs > 0
			}
			durationText := func() string {
				row := slot.Row.Get()
				if row.Live {
					startMs := row.Timestamp
					if startMs <= 0 {
						startMs = row.TurnStartAt
					}
					if startMs > 0 {
						return formatElapsedSec(max(int64(0), st.ClockSig.Get()-startMs))
					}
					return ""
				}
				if row.ElapsedMs > 0 {
					return session.FormatDurationShort(row.ElapsedMs)
				}
				return ""
			}
			var cp *ui.CollapsibleParts
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
				cp = ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key("grp:"+slot.ID).
					Label(func() string {
						row := slot.Row.Get()
						ariaParts := []string{headerText(row, false)}
						if row.Added > 0 {
							ariaParts = append(ariaParts, fmt.Sprintf("+%d", row.Added))
						}
						if row.Removed > 0 {
							ariaParts = append(ariaParts, fmt.Sprintf("-%d", row.Removed))
						}
						if !row.Live && row.ElapsedMs > 0 {
							ariaParts = append(ariaParts, session.FormatDurationShort(row.ElapsedMs))
						}
						return strings.Join(ariaParts, " ")
					}).
					Style(
						style.MaxWidth(style.Fill),
						style.MinWidth(0),
						style.Align(style.Center),
						style.Gap(6),
						style.Padding(2, 0),
						style.Cursor(style.CursorPointer),
						style.TextColor(style.Palette.TextMuted),
						style.Hover(style.TextColor(style.Palette.Text)),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, slot.ID, open.Peek())
					})
				tr.Children(func() {
					ui.Show(func() bool { return slot.Row.Get().Live }, func() {
						loading.Ring(loading.Options{Size: 13, Color: theme.Cyan})
					})
					ui.Text(func() string {
						return headerText(slot.Row.Get(), true)
					}).Style(
						style.Font(ts.MonoFont),
						style.FontSize(ts.CodeSize),
						style.SingleLine(true),
						style.MinWidth(0),
					)
					ui.Show(func() bool { return slot.Row.Get().Added > 0 }, func() {
						viewDiffChip(ts, func() string { return fmt.Sprintf("+%d", slot.Row.Get().Added) }, style.Palette.Success, theme.SuccessSubtle)
					})
					ui.Show(func() bool { return slot.Row.Get().Removed > 0 }, func() {
						viewDiffChip(ts, func() string { return fmt.Sprintf("-%d", slot.Row.Get().Removed) }, theme.DangerSolid, theme.DangerSubtle)
					})
					ui.Show(hasDuration, func() {
						ui.Text(durationText).Style(
							style.Font(ts.MonoFont),
							style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-0.5) }),
							style.Margin(0, 0, 0, 2),
							style.NoShrink(true),
						)
					})
					viewDisclosureChevron(tr, open, 14)
				})
				ui.Spacer()
				ui.Dynamic(func() {
					thumbs := collectToolGroupThumbs(slot.Row.Get())
					if len(thumbs) > 0 {
						viewToolMiniThumbs(ts, st, "grp:"+slot.ID, thumbs, true)
					}
				})
			})

			cp.Panel(func(panel ui.Element) {
				panel.Style(style.Width(style.Fill), collapsePanelMotion())
				ui.Dynamic(func() {
					row := slot.Row.Get()
					if isThinkingOnlySteps(row.Steps) {
						ui.Column().Style(style.Width(style.Fill), style.Padding(2, 0, 4, 6), style.Gap(8)).Children(func() {
							for _, step := range row.Steps {
								if txt := thinkingDisplayText(step); txt != "" {
									viewThoughtQuote(ts, txt)
								}
							}
						})
						return
					}
					acc := ui.AccordionBase()
					acc.Root.Style(
						style.Width(style.Fill),
						style.Radius(8),
						style.BorderWidth(1),
						style.BorderColor(style.Palette.Border),
						style.Overflow(style.Clip),
					).Children(func() {
						rendered := 0
						for idx, step := range row.Steps {
							if step.Kind == "thinking" {
								if rendered > 0 {
									viewAccordionRule()
								}
								viewThoughtStep(acc, ts, st, hub, fmt.Sprintf("%s:th:%d", row.ID, idx), step)
								rendered++
							} else if step.Tool != nil {
								if rendered > 0 {
									viewAccordionRule()
								}
								viewToolStep(acc, ts, st, hub, fmt.Sprintf("%s:tl:%d", row.ID, idx), step.Tool)
								rendered++
							}
						}
					})
				})
			})
		})
	})
}

func isThinkingOnlySteps(steps []session.ToolStep) bool {
	if len(steps) == 0 {
		return false
	}
	for _, step := range steps {
		if step.Kind != "thinking" || step.Tool != nil {
			return false
		}
	}
	return true
}

func viewThoughtQuote(ts *theme.ThemeState, text string) {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(12)).Children(func() {
		ui.Box().Style(style.Width(2), style.Radius(1), style.Background(style.Palette.Border), style.NoShrink(true))
		ui.Text(text).Selectable().Style(
			style.Font(ts.MonoFont),
			style.FontSize(ts.CodeSize),
			style.TextColor(style.Palette.TextMuted),
			style.Grow(1),
		)
	})
}

func thinkingDisplayText(step session.ToolStep) string {
	if strings.TrimSpace(step.Thinking) != "" {
		return step.Thinking
	}
	if step.Redacted {
		return locales.ThinkingEncrypted()
	}
	return ""
}

func viewThoughtStep(acc *ui.AccordionParts, ts *theme.ThemeState, st *State, hub *session.Hub, key string, step session.ToolStep) {
	var stepDur string
	if !step.Streaming && step.StartedAt > 0 && step.EndedAt > step.StartedAt {
		stepDur = formatStepDuration(step.EndedAt - step.StartedAt)
	}
	if step.Redacted && strings.TrimSpace(step.Thinking) == "" {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10), style.Padding(8, 12)).Children(func() {
			ui.Text(locales.ThinkingEncrypted()).Style(
				style.Font(ts.MonoFont),
				style.FontSize(ts.CodeSize),
				style.TextColor(style.Palette.TextMuted),
				style.Grow(1),
				style.MinWidth(0),
			)
			if stepDur != "" {
				ui.Text(stepDur).Style(
					style.Font(ts.MonoFont),
					style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1) }),
					style.TextColor(style.Palette.TextMuted),
					style.NoShrink(true),
				)
			}
		})
		return
	}
	initOpen := false
	if hub != nil {
		initOpen = hub.ExpandedThinking[key]
	}
	open := ui.NewSignal(initOpen)
	lbl := locales.ThinkingProcess()
	if step.Streaming {
		lbl = locales.ThinkingInProgress()
	}
	cp := acc.Item(open)
	tr := cp.Trigger.
		Key("th:"+key).
		Label(lbl).
		Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(10),
			style.Padding(8, 12),
			style.Cursor(style.CursorPointer),
			style.TextColor(func() style.Color {
				if open.Get() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}),
			style.Hover(style.Of(
				style.Background(theme.HoverBg),
				style.TextColor(style.Palette.Text),
			)),
		).
		OnChange(func() {
			st.HoldPlace()
			if hub != nil {
				hub.ExpandedThinking[key] = open.Peek()
			}
		})
	tr.Children(func() {
		ui.Text(lbl).Style(
			style.Font(ts.MonoFont),
			style.FontSize(ts.CodeSize),
			style.SingleLine(true),
			style.Grow(1),
			style.MinWidth(0),
		)
		if step.Streaming {
			loading.Ring(loading.Options{Size: 12, Color: theme.Cyan})
		} else if stepDur != "" {
			ui.Text(stepDur).Style(
				style.Font(ts.MonoFont),
				style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1) }),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
		}
		viewDisclosureChevron(tr, open, 14)
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(0, 12, 10, 12), collapsePanelMotion())
		viewThoughtQuote(ts, step.Thinking)
	})
}

func compactJSON(raw json.RawMessage) string {
	var buf bytes.Buffer
	if json.Compact(&buf, raw) == nil {
		return buf.String()
	}
	return strings.TrimSpace(string(raw))
}

func prettyText(text string) string {
	trimmed := strings.TrimSpace(text)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		var buf bytes.Buffer
		if json.Indent(&buf, []byte(trimmed), "", "  ") == nil {
			return buf.String()
		}
	}
	return text
}

func hasInput(raw json.RawMessage) bool {
	s := strings.TrimSpace(string(raw))
	return s != "" && s != "{}" && s != "null"
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "\n" + locales.OutputTruncated()
}

func viewToolStep(acc *ui.AccordionParts, ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	detailKey := "step:" + key
	open := ui.NewSignal(isExpanded(hub, detailKey))
	verb := entry.Verb
	if entry.Running {
		verb = entry.LiveVerb
	}
	summary := entry.Target
	if summary == "" || summary == verb {
		summary = ""
		if hasInput(entry.Input) {
			summary = compactJSON(entry.Input)
		}
	}
	var stepDur string
	if !entry.Running && entry.StartedAt > 0 && entry.EndedAt > entry.StartedAt {
		stepDur = formatStepDuration(entry.EndedAt - entry.StartedAt)
	}
	cp := acc.Item(open)
	tr := cp.Trigger.
		Key(detailKey).
		Label(strings.TrimSpace(verb+" "+summary)).
		Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(10),
			style.Padding(8, 12),
			style.Cursor(style.CursorPointer),
			style.TextColor(func() style.Color {
				if open.Get() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}),
			style.Hover(style.Of(
				style.Background(theme.HoverBg),
				style.TextColor(style.Palette.Text),
			)),
		).
		OnChange(func() {
			st.HoldPlace()
			setExpanded(hub, detailKey, open.Peek())
		})
	tr.Children(func() {
		ui.Row().Style(
			style.Grow(1),
			style.MinWidth(0),
			style.Align(style.Center),
			style.Gap(6),
		).Children(func() {
			verbEl := ui.Text(verb).Style(
				style.Font(ts.MonoFont),
				style.FontSize(ts.CodeSize),
				style.FontWeight(500),
				style.NoShrink(true),
			)
			if entry.IsError {
				verbEl.Style(style.TextColor(theme.DangerSolid))
			}
			if summary != "" {
				ui.Text(summary).Style(
					style.Font(ts.MonoFont),
					style.FontSize(ts.CodeSize),
					style.SingleLine(true),
					style.MinWidth(0),
				)
			}
			if entry.Added > 0 {
				viewDiffChip(ts, fmt.Sprintf("+%d", entry.Added), style.Palette.Success, theme.SuccessSubtle)
			}
			if entry.Removed > 0 {
				viewDiffChip(ts, fmt.Sprintf("-%d", entry.Removed), theme.DangerSolid, theme.DangerSubtle)
			}
		})
		if len(entry.Images) > 0 {
			viewToolMiniThumbs(ts, st, "step:"+key, collectToolStepThumbs(key, entry), false)
		}
		if entry.Running {
			loading.Ring(loading.Options{Size: 12, Color: theme.Cyan})
		}
		if stepDur != "" {
			ui.Text(stepDur).Style(
				style.Font(ts.MonoFont),
				style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1) }),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
		}
		viewDisclosureChevron(tr, open, 14)
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(0, 12, 12, 12), style.Gap(8), collapsePanelMotion())
		viewToolCard(ts, st, hub, key, entry)
	})
}

func viewDiffChip[V ui.StringValue](ts *theme.ThemeState, text V, fg, bg style.Color) {
	ui.Box().Style(
		style.Padding(1, 5),
		style.Radius(4),
		style.Background(bg),
		style.NoShrink(true),
	).Children(func() {
		ui.Text(text).Style(
			style.Font(ts.MonoFont),
			style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1.5) }),
			style.FontWeight(500),
			style.TextColor(fg),
		)
	})
}
