package transcript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	thoughtLineHeight  float32 = 1.6
	toolCodeLineHeight float32 = 1.4
)

func failedCountParts(n int) (prefix, num, suffix string) {
	num = strconv.Itoa(n)
	full := locales.StepsFailed(n)
	if pre, suf, ok := strings.Cut(full, num); ok {
		return "(" + pre, num, suf + ")"
	}
	return "(", full, ")"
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

func viewAccordionRule() {
	ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle), style.NoShrink(true))
}

func viewToolGroupSlot(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	open := ui.NewSignal(isExpanded(hub, slot.ID))

	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Column().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Gap(theme.Space2),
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
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2)).Children(func() {
				cp = ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key("grp:"+slot.ID).
					Label(func() string {
						row := slot.Row.Get()
						ariaParts := []string{headerText(row, false)}
						if row.FailCount > 0 {
							ariaParts = append(ariaParts, "("+locales.StepsFailed(row.FailCount)+")")
						}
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
						kit.CutTip(kit.LiveNumberText(kit.NumberQuick, func() string {
							return headerText(slot.Row.Get(), true)
						}, func() bool { return slot.Row.Get().Live },
							style.Font(ts.BodyFont),
							style.FontSize(ts.CodeSize),
							style.SingleLine(true),
							style.MinWidth(0),
						))
						ui.Show(func() bool { return slot.Row.Get().FailCount > 0 }, func() {
							ui.RichText(func() {
								pre, num, suf := failedCountParts(slot.Row.Get().FailCount)
								ui.Spans([]ui.Span{
									{Text: pre, Style: style.TextColor(style.Palette.TextMuted)},
									{Text: num, Style: style.TextColor(style.Palette.Danger)},
									{Text: suf, Style: style.TextColor(style.Palette.TextMuted)},
								})
							}).Style(
								style.Font(ts.BodyFont),
								style.FontSize(ts.CodeSize),
								style.FontFeatures("tnum"),
								style.NoWrap(true),
								style.NoShrink(true),
							)
						})
					})
					ui.Show(func() bool {
						r := slot.Row.Get()
						return r.Added > 0 || r.Removed > 0
					}, func() {
						kit.DiffPair(ts, func() int { return slot.Row.Get().Added }, func() int { return slot.Row.Get().Removed })
					})
					ui.Show(hasDuration, func() {
						ui.Text(durationText).Style(
							style.Font(ts.BodyFont),
							style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-0.5) }),
							style.Margin(0, 0, 0, theme.SpaceHalf),
							style.NoShrink(true),
							style.TextColor(style.Palette.TextMuted),
							style.FontFeatures("tnum"),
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
						ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceHalf, 0, theme.Space1, theme.Space2), style.Gap(theme.Space2)).Children(func() {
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
						style.Radius(theme.RadiusMD),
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
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(theme.Space3)).Children(func() {
		ui.Box().Style(style.Width(2), style.Radius(theme.Radius2XS), style.Background(style.Palette.Border), style.NoShrink(true))
		ui.Text(text).Selectable().Style(
			style.Font(ts.BodyFont),
			style.FontSize(ts.CodeSize),
			style.LineHeight(thoughtLineHeight),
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
				style.Font(ts.BodyFont),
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
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2), style.Padding(theme.Space2, theme.Space3)).Children(func() {
				ui.Text(locales.ThinkingEncrypted()).Style(
					style.Font(ts.BodyFont),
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
				kit.RollText(lbl, streaming,
					style.Font(ts.BodyFont),
					style.FontSize(ts.CodeSize),
					style.SingleLine(true),
					style.MinWidth(0),
				)
			})
			durText()
			viewDisclosureChevron(tr, open, 14)
		})
		cp.Panel(func(panel ui.Element) {
			panel.Style(style.Width(style.Fill), style.Padding(0, theme.Space3, theme.Space2, theme.Space3), collapsePanelMotion())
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

func toolStepFilePath(entry *session.ToolCallEntry) string {
	if entry == nil || entry.Variant == "command" {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(entry.ToolName)) {
	case "ls", "list_dir":
		return ""
	}
	raw := strings.TrimSpace(entry.Path)
	if raw == "" || strings.Contains(raw, "://") || strings.HasSuffix(raw, "/") || strings.HasSuffix(raw, `\`) {
		return ""
	}
	if _, ok := inlineCodeFilePath(raw); ok {
		return raw
	}
	if isReadTool(entry.ToolName) || isWriteTool(entry.ToolName) || isEditTool(entry.ToolName) {
		if !strings.ContainsAny(raw, " \t\r\n") && !fileElidedSegment.MatchString(raw) {
			base := fileBasename(raw)
			if fileExtension.MatchString(base) || extensionlessFiles[base] {
				return raw
			}
		}
	}
	return ""
}

func viewStepFileLink(ts *theme.ThemeState, st *State, key string, filePath, summary func() string) {
	hovered := ui.NewSignal(false)
	focused := ui.NewSignal(false)
	active := func() bool { return hovered.Get() || focused.Get() }
	link := ui.ButtonBase().
		Key("file:"+key).
		Label(func() string { return locales.CommonOpenFile() + " " + filePath() }).
		Style(
			style.MinWidth(0),
			style.Grow(0),
			style.NoShrink(false),
			style.Align(style.Center),
			style.Gap(theme.Space1),
			style.Radius(theme.Radius2XS),
			style.Cursor(style.CursorPointer),
			style.TextColor(style.Palette.TextMuted),
			style.Hover(style.TextColor(style.Palette.Text)),
			style.FocusVisible(style.TextColor(style.Palette.Text)),
		).
		OnHover(hovered.Set).
		OnFocus(focused.Set).
		OnClick(func() {
			if p := filePath(); p != "" {
				st.openPartLink(userPartDest("file", p))
			}
		})
	link.Children(func() {
		theme.StaticIconFunc("file-text", 13, func() style.Color {
			if active() {
				return style.Palette.Text
			}
			return style.Palette.TextMuted
		})
		kit.MiddleTextFuncNoTip(summary, kit.SmartTail, func() style.Attr {
			return style.Of(style.Font(ts.BodyFont()), style.FontSize(ts.CodeSize.Get()))
		}).Style(
			style.Grow(0),
			style.When(active, style.Of(style.Underline(true), style.UnderlineOffset(3))),
		)
	})
}

func viewToolStep(acc *ui.AccordionParts, ts *theme.ThemeState, st *State, hub *session.Hub, key string, item *ui.Store[stepItem]) {
	detailKey := "step:" + key
	open := ui.NewSignal(isExpanded(hub, detailKey))
	entry := item.SelectFunc(func(it *stepItem) *session.ToolCallEntry { return it.Step.Tool }, func(a, b *session.ToolCallEntry) bool { return a == b })
	running := item.Select(func(it *stepItem) bool { return it.Step.Tool.Running })
	verb := item.Select(func(it *stepItem) string { return toolStepVerb(it.Step.Tool) })
	summary := item.Select(func(it *stepItem) string { return toolStepSummary(it.Step.Tool) })
	filePath := item.Select(func(it *stepItem) string { return toolStepFilePath(it.Step.Tool) })
	hasFile := func() bool { return filePath.Get() != "" }
	isError := item.Select(func(it *stepItem) bool { return it.Step.Tool.IsError })
	added := item.Select(func(it *stepItem) int { return it.Step.Tool.Added })
	removed := item.Select(func(it *stepItem) int { return it.Step.Tool.Removed })
	imageCount := item.Select(func(it *stepItem) int { return it.Step.Tool.ImageTotal() })
	stepDur := item.Select(func(it *stepItem) string {
		e := it.Step.Tool
		if !e.Running && e.StartedAt > 0 && e.EndedAt > e.StartedAt {
			return formatStepDuration(e.EndedAt - e.StartedAt)
		}
		return ""
	})
	rowLabel := func() string { return strings.TrimSpace(verb.Get() + " " + summary.Get()) }
	rowTextColor := func() style.Color {
		if open.Get() {
			return style.Palette.Text
		}
		return style.Palette.TextMuted
	}
	onToggle := func() {
		st.HoldPlace()
		st.setExpanded(hub, detailKey, open.Peek())
	}
	renderTrail := func(hoverTarget ui.Element) {
		ui.DynamicOn(imageCount.Get, func(n int) {
			if n > 0 {
				viewToolMiniThumbs(ts, st, "step:"+key, collectToolStepThumbs(key, entry.Peek()), false)
			}
		})
		ui.Show(func() bool { return stepDur.Get() != "" }, func() {
			ui.Text(stepDur).Style(
				style.Font(ts.BodyFont),
				style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1) }),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
		})
		viewDisclosureChevron(hoverTarget, open, 14)
	}
	renderVerb := func() {
		kit.RollingText(verb,
			style.Font(ts.BodyFont),
			style.FontSize(ts.CodeSize),
			style.FontWeight(500),
			style.SingleLine(true),
			style.NoShrink(true),
			style.When(isError, style.TextColor(style.Palette.Danger)),
		)
	}
	renderDiff := func() {
		ui.Show(func() bool { return added.Get() > 0 || removed.Get() > 0 }, func() {
			kit.DiffPair(ts, func() int { return added.Get() }, func() int { return removed.Get() })
		})
	}
	cpPanel := func(cp *ui.CollapsibleParts) {
		cp.Panel(func(panel ui.Element) {
			panel.Style(style.Width(style.Fill), style.Padding(0, theme.Space3, theme.Space3, theme.Space3), style.Gap(theme.Space2), collapsePanelMotion())
			ui.DynamicOn(entry.Get, func(e *session.ToolCallEntry) {
				viewToolCard(ts, st, hub, key, e)
			})
		})
	}
	ui.DynamicOn(hasFile, func(isFile bool) {
		if !isFile {
			cp := acc.Item(open)
			tr := cp.Trigger.
				Key(detailKey).
				Label(rowLabel).
				Style(
					style.Width(style.Fill),
					style.Align(style.Center),
					style.Gap(theme.Space2),
					style.Padding(theme.Space2, theme.Space3),
					style.Cursor(style.CursorPointer),
					style.TextColor(rowTextColor),
					style.Hover(style.Of(
						style.Background(theme.HoverBg),
						style.TextColor(style.Palette.Text),
					)),
				).
				OnChange(onToggle)
			tr.Children(func() {
				kit.ShimmerRow(running, func() {
					renderVerb()
					ui.Show(func() bool { return summary.Get() != "" }, func() {
						kit.MiddleTextFuncNoTip(summary.Get, kit.SmartTail, func() style.Attr { return style.Of(style.Font(ts.BodyFont()), style.FontSize(ts.CodeSize.Get())) }).Style(style.Grow(0))
					})
					renderDiff()
				}, style.Grow(1), style.MinWidth(0), style.Gap(theme.Space2))
				renderTrail(tr)
			})
			cpPanel(cp)
			return
		}
		var cp *ui.CollapsibleParts
		outer := ui.Row().Group().Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Hover(style.Background(theme.HoverBg)),
		)
		outer.Children(func() {
			cp = acc.Item(open)
			cp.Trigger.
				Key(detailKey).
				Label(rowLabel).
				Style(
					style.Position(style.Absolute),
					style.Top(0),
					style.Bottom(0),
					style.Left(0),
					style.Right(0),
					style.Cursor(style.CursorPointer),
				).
				OnChange(onToggle)
			ui.Row().
				HitTest(func(float32, float32, ui.Rect) bool { return false }).
				Style(
					style.Width(style.Fill),
					style.Align(style.Center),
					style.Gap(theme.Space2),
					style.Padding(theme.Space2, theme.Space3),
					style.TextColor(rowTextColor),
					style.GroupHover(style.TextColor(style.Palette.Text)),
				).Children(func() {
				kit.ShimmerRow(running, func() {
					renderVerb()
					viewStepFileLink(ts, st, key, filePath.Get, summary.Get)
					renderDiff()
				}, style.Grow(1), style.MinWidth(0), style.Gap(theme.Space2)).
					HitTest(func(float32, float32, ui.Rect) bool { return false })
				renderTrail(outer)
			})
		})
		cpPanel(cp)
	})
}
