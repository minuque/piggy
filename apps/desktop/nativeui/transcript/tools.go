package transcript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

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
			cp := ui.CollapsibleBase(open)
			tr := cp.Trigger.
				Key("grp:" + slot.ID).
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
					style.AlignSelf(style.Start),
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
					)
				})
				theme.MutedGlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14)
			})

			cp.Panel(func(panel ui.Element) {
				panel.Style(style.Width(style.Fill))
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
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(2, 0, 2, 4), style.Gap(10)).Children(func() {
						ui.Box().Style(style.Width(1), style.Background(theme.BorderSubtle), style.NoShrink(true))
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
							for idx, step := range row.Steps {
								if step.Kind == "thinking" {
									viewThoughtStep(ts, st, hub, fmt.Sprintf("%s:th:%d", row.ID, idx), step)
								} else if step.Tool != nil {
									viewToolStep(ts, st, hub, fmt.Sprintf("%s:tl:%d", row.ID, idx), step.Tool)
								}
							}
						})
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
			style.FontSize(func() float32 { return ts.FontPx(12.5) }),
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
		return "思考过程（已加密）"
	}
	return ""
}

func viewThoughtStep(ts *theme.ThemeState, st *State, hub *session.Hub, key string, step session.ToolStep) {
	if step.Redacted && strings.TrimSpace(step.Thinking) == "" {
		ui.Row().Style(style.AlignSelf(style.Start), style.Align(style.Center), style.Gap(6), style.Padding(3, 8)).Children(func() {
			ui.Text("思考过程（已加密）").Style(
				style.Font(ts.MonoFont),
				style.FontSize(ts.CodeSize),
				style.TextColor(style.Palette.TextMuted),
			)
		})
		return
	}
	initOpen := false
	if hub != nil {
		initOpen = hub.ExpandedThinking[key]
	}
	open := ui.NewSignal(initOpen)
	cp := ui.CollapsibleBase(open)
	tr := cp.Trigger.
		Key("th:" + key).
		Style(
			style.AlignSelf(style.Start),
			style.Align(style.Center),
			style.Gap(6),
			style.Padding(3, 8),
			style.Cursor(style.CursorPointer),
			style.TextColor(style.Palette.TextMuted),
			style.Hover(style.TextColor(style.Palette.Text)),
		).
		OnChange(func() {
			st.HoldPlace()
			if hub != nil {
				hub.ExpandedThinking[key] = open.Peek()
			}
		})
	tr.Children(func() {
		lbl := "思考过程"
		if step.Streaming {
			lbl = "正在思考…"
		}
		ui.Text(lbl).Style(
			style.Font(ts.MonoFont),
			style.FontSize(ts.CodeSize),
			style.FontWeight(500),
		)
		theme.MutedGlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14)
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(2, 0, 2, 8))
		viewThoughtQuote(ts, step.Thinking)
	})
}

func chevron(open bool) string {
	if open {
		return "chevron-down"
	}
	return "chevron-right"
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
	return s[:cut] + "\n…（已截断显示）"
}

func viewToolStep(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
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
	cp := ui.CollapsibleBase(open)
	tr := cp.Trigger.
		Key(detailKey).
		Label(strings.TrimSpace(verb + " " + summary)).
		Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(6),
			style.Padding(4, 8),
			style.Radius(6),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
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
			ui.Text(verb).Style(
				style.Font(ts.MonoFont),
				style.FontSize(ts.CodeSize),
				style.FontWeight(500),
				style.TextColor(style.Palette.Text),
				style.NoShrink(true),
			)
			if summary != "" {
				ui.Text(summary).Style(
					style.Font(ts.MonoFont),
					style.FontSize(ts.CodeSize),
					style.TextColor(style.Palette.TextMuted),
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
			if len(entry.Images) > 0 {
				viewDiffChip(ts, fmt.Sprintf("%d 图", len(entry.Images)), style.Palette.TextMuted, theme.HoverBg)
			}
		})
		if entry.Running {
			loading.Ring(loading.Options{Size: 12, Color: theme.Cyan})
		} else if entry.IsError {
			ui.Text("失败").Style(
				style.Font(ts.MonoFont),
				style.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1) }),
				style.TextColor(theme.DangerSolid),
				style.NoShrink(true),
			)
		}
		theme.MutedGlyphForFunc(tr, func() string { return chevron(open.Get()) }, 14)
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(4, 0, 4, 8))
		viewToolCard(ts, st, hub, key, entry)
	})
}

func toolCommandText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return ""
	}
	for _, k := range []string{"command", "cmd", "script"} {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func viewToolCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	if tryViewCodeOrDiffCard(ts, st, hub, key, entry) {
		return
	}
	inputKey := "input:" + key
	inputOpen := ui.NewSignal(isExpanded(hub, inputKey))
	withInput := hasInput(entry.Input)
	cmdText := ""
	if entry.Variant == "command" {
		cmdText = toolCommandText(entry.Input)
	}
	ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(10),
		style.Background(theme.CodeSurfaceBg),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Overflow(style.Clip),
	).Children(func() {
		ui.Column().Style(
			style.Width(style.Fill),
			style.Background(theme.SurfaceCard),
		).Children(func() {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Padding(5, 8, 5, 12),
				style.Gap(8),
				style.Align(style.Center),
			).Children(func() {
				head := ui.Row().Style(
					style.Grow(1),
					style.MinWidth(0),
					style.Gap(8),
					style.Align(style.Center),
				)
				if withInput {
					head.Key("in:" + key).Style(style.Cursor(style.CursorPointer)).OnClick(func() {
						st.HoldPlace()
						next := !inputOpen.Peek()
						inputOpen.Set(next)
						setExpanded(hub, inputKey, next)
					})
				}
				head.Children(func() {
					switch {
					case entry.Variant == "command":
						ui.Text("$").Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.TextColor(style.Palette.TextMuted),
							style.NoShrink(true),
						)
						if cmdText != "" {
							ui.Show(func() bool { return !inputOpen.Get() }, func() {
								ui.Text(session.FirstLine(cmdText)).Style(
									style.Font(ts.MonoFont),
									style.FontSize(ts.CodeSize),
									style.TextColor(style.Palette.Text),
									style.SingleLine(true),
									style.Grow(1),
									style.MinWidth(0),
								)
							})
						} else if withInput {
							ui.Show(func() bool { return !inputOpen.Get() }, func() {
								ui.Text(compactJSON(entry.Input)).Style(
									style.Font(ts.MonoFont),
									style.FontSize(ts.CodeSize),
									style.TextColor(style.Palette.TextMuted),
									style.SingleLine(true),
									style.Grow(1),
									style.MinWidth(0),
								)
							})
						}
					case entry.Variant == "read" && entry.Path != "":
						ui.Text(entry.Path).Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.TextColor(style.Palette.Text),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						)
					default:
						ui.Text("$ "+entry.ToolName).Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.TextColor(style.Palette.Text),
							style.MaxLines(1),
							style.NoShrink(true),
						)
						if withInput {
							ui.Show(func() bool { return !inputOpen.Get() }, func() {
								ui.Text(compactJSON(entry.Input)).Style(
									style.Font(ts.MonoFont),
									style.FontSize(ts.CodeSize),
									style.TextColor(style.Palette.TextMuted),
									style.SingleLine(true),
									style.Grow(1),
									style.MinWidth(0),
								)
							})
						}
					}
				})
				theme.CopyIconButton(func() {
					var payload string
					switch {
					case entry.Variant == "command" && cmdText != "":
						payload = "$ " + cmdText
					case entry.Variant == "read" && entry.Path != "":
						payload = entry.Path
					default:
						payload = "$ " + entry.ToolName
						if withInput {
							payload += "\n" + prettyText(string(entry.Input))
						}
					}
					if entry.Output != "" {
						payload += "\n\n" + entry.Output
					}
					mygo.Clipboard.WriteText(payload)
				}).Key("copyout:" + key)
			})
			if withInput {
				ui.Show(inputOpen, func() {
					detail := prettyText(string(entry.Input))
					if entry.Variant == "command" && cmdText != "" {
						detail = cmdText
					}
					ui.Box().Style(style.Width(style.Fill), style.Padding(0, 12, 8, 12)).Children(func() {
						ui.Text(clip(detail, 4000)).Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.TextColor(style.Palette.TextMuted),
						).Selectable()
					})
				})
			}
		})
		if entry.Output != "" || len(entry.Images) > 0 || (entry.Truncated && entry.ItemID != "") {
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			ui.Column().Style(style.Width(style.Fill), style.Padding(10, 12), style.Gap(8)).Children(func() {
				if entry.Output != "" {
					ui.ScrollView().Key("out:"+key).Style(style.Width(style.Fill), style.MaxHeight(320)).Children(func() {
						ui.Text(clip(prettyText(entry.Output), 6000)).Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.TextColor(style.Palette.Text),
						).Selectable()
					})
				}
				if len(entry.Images) > 0 {
					ui.Row().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
						for idx, img := range entry.Images {
							if src := st.DecodeInlineImage(fmt.Sprintf("%s:toolimg:%d", key, idx), img.Data, img.MimeType); src != nil {
								imgSrc := src
								ui.Image(func() ui.ImageSource { return imgSrc }).Style(style.Height(120), style.Radius(6))
							}
						}
					})
				}
				if entry.Truncated && entry.ItemID != "" && hub != nil {
					ui.Button("加载完整输出").Key("full:"+entry.ItemID).Style(style.AlignSelf(style.Start), style.Padding(2, 8), style.FontSize(11.5)).OnClick(func() {
						hub.LoadFullToolOutput(entry.ItemID)
					})
				}
			})
		}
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
