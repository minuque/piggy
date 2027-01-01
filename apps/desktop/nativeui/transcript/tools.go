package transcript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	toolCodeLineHeight float32 = theme.LineCompact
	slowStepAfter              = 3 * time.Second
)

func failedCountParts(n int) (prefix, num, suffix string) {
	num = strconv.Itoa(n)
	full := locales.StepsFailed(n)
	if pre, suf, ok := strings.Cut(full, num); ok {
		return "(" + pre, num, suf + ")"
	}
	return "(", full, ")"
}

func viewFailedCount(ts *theme.ThemeState, count func() int) {
	ui.Show(func() bool { return count() > 0 }, func() {
		ui.RichText(func() {
			ui.Spans(func() []ui.Span {
				pre, num, suf := failedCountParts(count())
				return []ui.Span{
					{Text: pre, Style: style.TextColor(style.Palette.TextMuted)},
					{Text: num, Style: style.TextColor(style.Palette.Danger)},
					{Text: suf, Style: style.TextColor(style.Palette.TextMuted)},
				}
			})
		}).Style(
			style.Font(ts.BodyFont),
			style.FontSize(ts.ProcessSize),
			style.FontFeatures("tnum"),
			style.NoWrap(true),
			style.NoShrink(true),
		)
	})
}

func collapsePanelMotion() style.Attr {
	return kit.CollapseMotion()
}

func viewDisclosureChevron(trigger ui.Element, open *ui.Signal[bool], size float32) ui.Element {
	return kit.DisclosureChevron(trigger, open.Get, size)
}

func formatStepDuration(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return session.FormatDurationShort(ms)
}

func viewStepDuration(ts *theme.ThemeState, dur func() string) {
	ui.Show(func() bool { return dur() != "" }, func() {
		ui.Text(dur).Style(
			style.Font(ts.BodyFont),
			style.FontSize(ts.ProcessSize),
			style.TextColor(theme.TextDim),
			style.NoShrink(true),
			style.FontFeatures("tnum"),
		)
	})
}

func viewAccordionRule() {
	ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle), style.NoShrink(true))
}

func viewToolGroupSlot(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	open := ui.NewSignal(isExpanded(hub, slot.ID))

	chatLane().Children(func() {
		ui.Column().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Gap(theme.Space3),
		).Children(func() {
			slowStep := ui.NewMemo(func() session.LiveStep {
				row := slot.Row.Get()
				if !row.Live || row.LiveStep.Text == "" || st.ActivityOverride.Get() != "" ||
					st.ClockSig.Get()-row.LiveStep.Since < slowStepAfter.Milliseconds() {
					return session.LiveStep{}
				}
				return row.LiveStep
			})
			slow := ui.NewMemo(func() bool { return slowStep.Get().Text != "" })
			lineChange := func() (added, removed int) {
				if step := slowStep.Get(); step.Text != "" {
					return step.Added, step.Removed
				}
				row := slot.Row.Get()
				return row.Added, row.Removed
			}
			headerText := func(row session.TimelineRow, withClock bool) string {
				if step := slowStep.Get(); step.Text != "" {
					return step.Text
				}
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
				}
				return row.SummaryLabel
			}
			title := ui.NewMemo(func() string { return headerText(slot.Row.Get(), false) })
			hasDuration := func() bool {
				row := slot.Row.Get()
				if row.Live {
					return row.Timestamp > 0 || row.TurnStartAt > 0
				}
				return row.ElapsedMs > 0
			}
			durationText := func() string {
				row := slot.Row.Get()
				if step := slowStep.Get(); step.Text != "" {
					return formatElapsedSec(st.ClockSig.Get() - step.Since)
				}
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
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2)).Children(func() {
				cp = ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key("grp:"+slot.ID).
					Label(func() string {
						row := slot.Row.Get()
						ariaParts := []string{headerText(row, false)}
						if row.FailCount > 0 && !slow.Get() {
							ariaParts = append(ariaParts, "("+locales.StepsFailed(row.FailCount)+")")
						}
						added, removed := lineChange()
						if added > 0 {
							ariaParts = append(ariaParts, fmt.Sprintf("+%d", added))
						}
						if removed > 0 {
							ariaParts = append(ariaParts, fmt.Sprintf("-%d", removed))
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
						style.Gap(theme.Space2),
						style.Padding(theme.SpaceHalf, 0),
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
						st.setExpanded(hub, slot.ID, open.Peek())
					})
				tr.Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space1), style.MinWidth(0), style.NoShrink(false)).Children(func() {
						mounted := false
						ui.ZStack().Style(style.Justify(style.Start), style.MinWidth(0)).Children(func() {
							ui.DynamicOn(title.Get, func(state string) {
								shown := state
								text := func() string {
									row := slot.Row.Get()
									if headerText(row, false) == state {
										shown = headerText(row, true)
									}
									return shown
								}
								kit.CutTip(kit.ShimmerRow(func() bool { return slot.Row.Get().Live }, func() {
									ui.Text(text).Style(
										style.Font(ts.BodyFont),
										style.FontSize(ts.ProcessSize),
										style.SingleLine(true),
										style.MinWidth(0),
										style.FontFeatures("tnum"),
									)
								}, style.MinWidth(0))).Style(kit.LineSwapMotion(mounted))
								mounted = true
							})
						})
						viewFailedCount(ts, func() int {
							if slow.Get() {
								return 0
							}
							return slot.Row.Get().FailCount
						})
					})
					ui.Show(func() bool {
						added, removed := lineChange()
						return added > 0 || removed > 0
					}, func() {
						ui.DynamicOn(slow.Get, func(bool) {
							kit.DiffPair(ts, func() int { added, _ := lineChange(); return added }, func() int { _, removed := lineChange(); return removed })
						})
					})
					ui.Show(hasDuration, func() {
						ui.Text(durationText).Style(
							style.Font(ts.BodyFont),
							style.FontSize(ts.ProcessSize),
							style.Margin(0, 0, 0, theme.SpaceHalf),
							style.NoShrink(true),
							style.TextColor(theme.TextDim),
							style.FontFeatures("tnum"),
							style.NoWrap(true),
						)
					})
					viewDisclosureChevron(tr, open, theme.IconMD).Style(theme.InlineIcon(ts.ProcessSize))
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
						ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceHalf, 0, theme.Space1, theme.Space2), style.Gap(theme.Space2)).Children(func() {
							ui.DynamicOn(func() int { return len(slot.Row.Get().Steps) }, func(count int) {
								for i := range count {
									idx := i
									text := func() string {
										row := slot.Row.Get()
										if idx < len(row.Steps) {
											return thinkingDisplayText(row.Steps[idx])
										}
										return ""
									}
									streaming := func() bool {
										row := slot.Row.Get()
										return idx < len(row.Steps) && row.Steps[idx].Streaming
									}
									ui.Show(func() bool { return text() != "" }, func() {
										viewThoughtQuote(ts, st, fmt.Sprintf("%s:th:%d", slot.ID, idx), text, streaming)
									})
								}
							})
						})
						return
					}
					acc := ui.AccordionBase()
					acc.Root.Style(
						style.Width(style.Fill),
						style.Radius(theme.RadiusMD),
						style.BorderWidth(1),
						style.BorderColor(style.Palette.Border),
						style.Overflow(style.Clip),
					).Children(func() {
						viewStepList(acc, ts, st, hub, slot)
					})
				})
			})
			viewToolGroupExtras(ts, st, hub, slot)
		})
	})
}

const stepRowHeight = 34

type stepRef struct {
	Key   string
	Index int
	First bool
	Tool  bool
}

func stepRefs(row session.TimelineRow) []stepRef {
	refs := make([]stepRef, 0, len(row.Steps))
	for idx, step := range row.Steps {
		switch {
		case step.Kind == "thinking":
			refs = append(refs, stepRef{Key: fmt.Sprintf("%s:th:%d", row.ID, idx), Index: idx, First: len(refs) == 0})
		case step.Tool != nil:
			refs = append(refs, stepRef{Key: fmt.Sprintf("%s:tl:%d", row.ID, idx), Index: idx, First: len(refs) == 0, Tool: true})
		}
	}
	return refs
}

func (r stepRef) step(row session.TimelineRow) (session.ToolStep, bool) {
	if r.Index >= len(row.Steps) || (row.Steps[r.Index].Tool != nil) != r.Tool {
		return session.ToolStep{}, false
	}
	return row.Steps[r.Index], true
}

func viewStepList(acc *ui.AccordionParts, ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	opened := map[string]bool{}
	neverOpened := func(r stepRef) bool {
		if !opened[r.Key] && (isExpanded(hub, "step:"+r.Key) || hub != nil && hub.ExpandedThinking[r.Key]) {
			opened[r.Key] = true
		}
		return !opened[r.Key]
	}
	ui.List(func() []stepRef { return stepRefs(slot.Row.Get()) }, func(r stepRef) string { return r.Key }, func(r stepRef, _ ui.ListRow) {
		initial, ok := r.step(slot.Row.Peek())
		if !ok {
			return
		}
		item := ui.NewStore(initial)
		ui.Watch(func() session.ToolStep {
			if step, ok := r.step(slot.Row.Get()); ok {
				return step
			}
			return item.Peek()
		}, func(step, _ session.ToolStep) { item.Set(step) })
		if !r.First {
			viewAccordionRule()
		}
		if r.Tool {
			viewToolStep(acc, ts, st, hub, r.Key, item)
		} else {
			viewThoughtStep(acc, ts, st, hub, r.Key, item)
		}
	}).
		RowStyle(style.Width(style.Fill)).
		EstimatedRowHeight(stepRowHeight).
		MadeWhileShown(neverOpened).
		Style(style.Width(style.Fill))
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

func viewThoughtQuote(ts *theme.ThemeState, st *State, key string, text func() string, streaming func() bool) {
	c := ui.Current()
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(theme.Space3)).Children(func() {
		ui.Box().Style(style.Width(2), style.Radius(theme.Radius2XS), style.Background(style.Palette.Border), style.NoShrink(true))
		ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			kit.ScrollFadeYWith(toolOutputMaxHeight, style.Palette.Background, func(scroll ui.Element) {
				scroll.Key("th-out:" + key)
				if streaming != nil && ui.Untrack(streaming) {
					scroll.FollowEnd()
				}
			}, func() {
				ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
					ed := st.thoughtEditor(key, ui.Untrack(text), thoughtEditorLook(c, ts), ts.BodyLineHeight())
					editor.View(ed).Style(style.Width(style.Fill))
					followBuffer(ed.Buffer, text)
				})
			})
		})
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

func viewThoughtStep(acc *ui.AccordionParts, ts *theme.ThemeState, st *State, hub *session.Hub, key string, item *ui.Store[session.ToolStep]) {
	streaming := item.Select(func(it *session.ToolStep) bool { return it.Streaming })
	thinking := item.Select(func(it *session.ToolStep) string { return it.Thinking })
	stepDur := item.Select(func(it *session.ToolStep) string {
		if !it.Streaming && it.StartedAt > 0 && it.EndedAt > it.StartedAt {
			return formatStepDuration(it.EndedAt - it.StartedAt)
		}
		return ""
	})
	encrypted := item.Select(func(it *session.ToolStep) bool {
		return it.Redacted && strings.TrimSpace(it.Thinking) == ""
	})
	ui.DynamicOn(encrypted.Get, func(onlyEncrypted bool) {
		if onlyEncrypted {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2), style.Padding(theme.Space2, theme.Space3)).Children(func() {
				ui.Text(locales.ThinkingEncrypted()).Style(
					style.Font(ts.BodyFont),
					style.FontSize(ts.ProcessSize),
					style.TextColor(style.Palette.TextMuted),
					style.Grow(1),
					style.MinWidth(0),
				)
				viewStepDuration(ts, stepDur.Get)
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
				style.Gap(theme.Space2),
				style.Padding(theme.Space2, theme.Space3),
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
				kit.ShimmerRow(streaming, func() {
					ui.Text(lbl).Style(
						style.Font(ts.BodyFont),
						style.FontSize(ts.ProcessSize),
						style.SingleLine(true),
						style.MinWidth(0),
					)
				}, style.MinWidth(0))
			})
			viewStepDuration(ts, stepDur.Get)
			viewDisclosureChevron(tr, open, theme.IconMD).Style(theme.InlineIcon(ts.ProcessSize))
		})
		cp.Panel(func(panel ui.Element) {
			panel.Style(style.Width(style.Fill), style.Padding(0, theme.Space3, theme.Space2, theme.Space3), collapsePanelMotion())
			viewThoughtQuote(ts, st, key, thinking.Get, streaming.Get)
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
