package transcript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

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
	rowEnterTx      = &ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut}}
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
						style.NoShrink(false),
						style.Align(style.Center),
						style.Gap(6),
						style.Padding(2, 0),
						style.Cursor(style.CursorPointer),
						style.TextColor(func() style.Color {
							if open.Get() {
								return style.Palette.Text
							}
							return style.Palette.TextMuted
						}),
						style.Hover(style.TextColor(style.Palette.Text)),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, slot.ID, open.Peek())
					})
				tr.Children(func() {
					theme.RollText(func() string {
						return headerText(slot.Row.Get(), true)
					}, func() bool { return slot.Row.Get().Live },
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
							style.TextColor(style.Palette.TextMuted),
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
				ui.DynamicOn(func() bool { return isThinkingOnlySteps(slot.Row.Get().Steps) }, func(thinkingOnly bool) {
					if thinkingOnly {
						ui.Column().Style(style.Width(style.Fill), style.Padding(2, 0, 4, 6), style.Gap(8)).Children(func() {
							ui.Dynamic(func() {
								for _, step := range slot.Row.Get().Steps {
									if txt := thinkingDisplayText(step); txt != "" {
										viewThoughtQuote(ts, txt)
									}
								}
							})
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
						ui.ForStore(func() []stepItem { return stepItems(slot.Row.Get()) }, func(it stepItem) string { return it.Key }, func(item *ui.Store[stepItem]) {
							ui.Show(item.Select(func(it *stepItem) bool { return !it.First }), viewAccordionRule)
							if item.Peek().Step.Tool != nil {
								viewToolStep(acc, ts, st, hub, item.Peek().Key, item)
							} else {
								viewThoughtStep(acc, ts, st, hub, item.Peek().Key, item)
							}
						})
					})
				})
			})
		})
	})
}

type stepItem struct {
	Key   string
	First bool
	Step  session.ToolStep
}

func stepItems(row session.TimelineRow) []stepItem {
	items := make([]stepItem, 0, len(row.Steps))
	for idx, step := range row.Steps {
		switch {
		case step.Kind == "thinking":
			items = append(items, stepItem{Key: fmt.Sprintf("%s:th:%d", row.ID, idx), First: len(items) == 0, Step: step})
		case step.Tool != nil:
			items = append(items, stepItem{Key: fmt.Sprintf("%s:tl:%d", row.ID, idx), First: len(items) == 0, Step: step})
		}
	}
	return items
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
			style.MinWidth(0),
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

func viewThoughtStep(acc *ui.AccordionParts, ts *theme.ThemeState, st *State, hub *session.Hub, key string, item *ui.Store[stepItem]) {
	streaming := item.Select(func(it *stepItem) bool { return it.Step.Streaming })
	thinking := item.Select(func(it *stepItem) string { return it.Step.Thinking })
	stepDur := item.Select(func(it *stepItem) string {
		if !it.Step.Streaming && it.Step.StartedAt > 0 && it.Step.EndedAt > it.Step.StartedAt {
			return formatStepDuration(it.Step.EndedAt - it.Step.StartedAt)
		}
		return ""
	})
	durText := func() {
		ui.Show(func() bool { return stepDur.Get() != "" }, func() {
			ui.Text(stepDur).Style(
				style.Font(ts.MonoFont),
				style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1) }),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
		})
	}
	encrypted := item.Select(func(it *stepItem) bool {
		return it.Step.Redacted && strings.TrimSpace(it.Step.Thinking) == ""
	})
	ui.DynamicOn(encrypted.Get, func(onlyEncrypted bool) {
		if onlyEncrypted {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10), style.Padding(8, 12)).Children(func() {
				ui.Text(locales.ThinkingEncrypted()).Style(
					style.Font(ts.MonoFont),
					style.FontSize(ts.CodeSize),
					style.TextColor(style.Palette.TextMuted),
					style.Grow(1),
					style.MinWidth(0),
				)
				durText()
			})
			return
		}
		initOpen := false
		if hub != nil {
			initOpen = hub.ExpandedThinking[key]
		}
		open := ui.NewSignal(initOpen)
		lbl := func() string {
			if streaming.Get() {
				return locales.ThinkingInProgress()
			}
			return locales.ThinkingDone()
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
			ui.Row().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				theme.RollText(lbl, streaming,
					style.Font(ts.MonoFont),
					style.FontSize(ts.CodeSize),
					style.SingleLine(true),
					style.MinWidth(0),
				)
			})
			durText()
			viewDisclosureChevron(tr, open, 14)
		})
		cp.Panel(func(panel ui.Element) {
			panel.Style(style.Width(style.Fill), style.Padding(0, 12, 10, 12), collapsePanelMotion())
			ui.DynamicOn(thinking.Get, func(text string) {
				viewThoughtQuote(ts, text)
			})
		})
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

func toolStepVerb(entry *session.ToolCallEntry) string {
	if entry.Running {
		return entry.LiveVerb
	}
	return entry.Verb
}

func toolStepSummary(entry *session.ToolCallEntry) string {
	summary := entry.Target
	if summary == "" || summary == toolStepVerb(entry) {
		summary = ""
		if hasInput(entry.Input) {
			summary = compactJSON(entry.Input)
		}
	}
	return summary
}

func viewToolStep(acc *ui.AccordionParts, ts *theme.ThemeState, st *State, hub *session.Hub, key string, item *ui.Store[stepItem]) {
	detailKey := "step:" + key
	open := ui.NewSignal(isExpanded(hub, detailKey))
	entry := item.SelectFunc(func(it *stepItem) *session.ToolCallEntry { return it.Step.Tool }, func(a, b *session.ToolCallEntry) bool { return a == b })
	running := item.Select(func(it *stepItem) bool { return it.Step.Tool.Running })
	verb := item.Select(func(it *stepItem) string { return toolStepVerb(it.Step.Tool) })
	summary := item.Select(func(it *stepItem) string { return toolStepSummary(it.Step.Tool) })
	isError := item.Select(func(it *stepItem) bool { return it.Step.Tool.IsError })
	added := item.Select(func(it *stepItem) int { return it.Step.Tool.Added })
	removed := item.Select(func(it *stepItem) int { return it.Step.Tool.Removed })
	imageCount := item.Select(func(it *stepItem) int { return len(it.Step.Tool.Images) })
	stepDur := item.Select(func(it *stepItem) string {
		e := it.Step.Tool
		if !e.Running && e.StartedAt > 0 && e.EndedAt > e.StartedAt {
			return formatStepDuration(e.EndedAt - e.StartedAt)
		}
		return ""
	})
	cp := acc.Item(open)
	tr := cp.Trigger.
		Key(detailKey).
		Label(func() string { return strings.TrimSpace(verb.Get() + " " + summary.Get()) }).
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
		theme.ShimmerRow(running, func() {
			theme.RollingText(verb,
				style.Font(ts.MonoFont),
				style.FontSize(ts.CodeSize),
				style.FontWeight(500),
				style.SingleLine(true),
				style.NoShrink(true),
				style.When(isError, style.TextColor(theme.DangerSolid)),
			)
			ui.Show(func() bool { return summary.Get() != "" }, func() {
				ui.Text(summary).Style(
					style.Font(ts.MonoFont),
					style.FontSize(ts.CodeSize),
					style.SingleLine(true),
					style.MinWidth(0),
				)
			})
			ui.Show(func() bool { return added.Get() > 0 }, func() {
				viewDiffChip(ts, func() string { return fmt.Sprintf("+%d", added.Get()) }, style.Palette.Success, theme.SuccessSubtle)
			})
			ui.Show(func() bool { return removed.Get() > 0 }, func() {
				viewDiffChip(ts, func() string { return fmt.Sprintf("-%d", removed.Get()) }, theme.DangerSolid, theme.DangerSubtle)
			})
		}, style.Grow(1), style.MinWidth(0), style.Gap(6))
		ui.DynamicOn(imageCount.Get, func(n int) {
			if n > 0 {
				viewToolMiniThumbs(ts, st, "step:"+key, collectToolStepThumbs(key, entry.Peek()), false)
			}
		})
		ui.Show(func() bool { return stepDur.Get() != "" }, func() {
			ui.Text(stepDur).Style(
				style.Font(ts.MonoFont),
				style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1) }),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
		})
		viewDisclosureChevron(tr, open, 14)
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(0, 12, 12, 12), style.Gap(8), collapsePanelMotion())
		ui.DynamicOn(entry.Get, func(e *session.ToolCallEntry) {
			viewToolCard(ts, st, hub, key, e)
		})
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
