package transcript

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	expandRevMu  sync.Mutex
	expandRevMap = map[*session.Hub]*ui.Signal[uint64]{}
)

func registerExpandRev(hub *session.Hub, rev *ui.Signal[uint64]) {
	if hub == nil || rev == nil {
		return
	}
	expandRevMu.Lock()
	expandRevMap[hub] = rev
	expandRevMu.Unlock()
}

func unregisterExpandRev(hub *session.Hub, rev *ui.Signal[uint64]) {
	if hub == nil || rev == nil {
		return
	}
	expandRevMu.Lock()
	if expandRevMap[hub] == rev {
		delete(expandRevMap, hub)
	}
	expandRevMu.Unlock()
}

func bumpExpandRev(hub *session.Hub) {
	if hub == nil {
		return
	}
	expandRevMu.Lock()
	rev := expandRevMap[hub]
	expandRevMu.Unlock()
	if rev != nil {
		rev.Update(func(v uint64) uint64 { return v + 1 })
	}
}

func isExpanded(hub *session.Hub, key string) bool {
	if hub == nil {
		return false
	}
	return hub.ExpandedTools[key]
}

func setExpanded(hub *session.Hub, key string, val bool) {
	if hub != nil {
		hub.ExpandedTools[key] = val
		bumpExpandRev(hub)
	}
}

var summaryEventKinds = []string{"compaction", "context_handoff", "branch_summary"}

func eventIconName(kind string) string {
	switch kind {
	case "compaction":
		return "minimize-2"
	case "context_handoff":
		return "arrow-left-right"
	case "branch_summary":
		return "git-branch"
	case "compaction_failed", "queued_send_failed":
		return "circle-alert"
	case "retry_recovered":
		return "rotate-ccw"
	case "aborted":
		return "square"
	default:
		return ""
	}
}

func formatThinkingEffort(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "off":
		return "Off"
	case "minimal":
		return "Min"
	case "low":
		return "Low"
	case "medium":
		return "Medium"
	case "high":
		return "High"
	case "xhigh":
		return "Xhigh"
	case "max":
		return "Max"
	default:
		return level
	}
}

func modelIDLabel(m *gateway.ModelRef) string {
	if m == nil {
		return ""
	}
	if m.ID != "" {
		return m.ID
	}
	return m.Provider
}

func viewDividerLine(label func()) {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space2), style.Padding(theme.SpaceHalf, 0)).Children(func() {
		ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
		label()
		ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
	})
}

func viewDividerLabel(icon, title, detail string, col style.Color) {
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space2), style.NoShrink(true)).Children(func() {
		if icon != "" {
			theme.StaticIcon(icon, 14, col)
		}
		if title != "" {
			ui.Text(title).Style(theme.Text(theme.TextSM), style.FontWeight(500), style.TextColor(col))
		}
		if detail != "" {
			if title != "" {
				detail = "· " + detail
			}
			ui.Text(detail).Style(theme.Text(theme.TextSM), style.TextColor(col))
		}
	})
}

func viewModelSide(m *gateway.ModelRef, effort string) {
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space1), style.NoShrink(true)).Children(func() {
		if m != nil {
			if m.Provider != "" || m.ID != "" {
				theme.ModelLogo(m.Provider, m.ID, 14)
			}
			if lbl := modelIDLabel(m); lbl != "" {
				ui.Text(lbl).Style(theme.Text(theme.TextSM), style.FontWeight(500), style.TextColor(style.Palette.Text))
			}
		}
		if effort != "" {
			ui.Text(formatThinkingEffort(effort)).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
		}
	})
}

func viewModelSwitchPill(ms *session.ModelSwitchEvent) {
	modelChanged := ms.From.Model != nil && ms.To.Model != nil && !modelRefEqual(ms.From.Model, ms.To.Model)
	thinkingChanged := ms.From.ThinkingLevel != "" && ms.To.ThinkingLevel != "" && ms.From.ThinkingLevel != ms.To.ThinkingLevel
	current := ms.To.Model
	if current == nil {
		current = ms.From.Model
	}
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space2), style.NoShrink(true)).Children(func() {
		if !modelChanged && !thinkingChanged {
			effort := ms.To.ThinkingLevel
			if effort == "" {
				effort = ms.From.ThinkingLevel
			}
			viewModelSide(current, effort)
			return
		}
		var leftModel *gateway.ModelRef
		var leftEffort string
		if modelChanged && ms.From.Model != nil {
			leftModel = ms.From.Model
		} else if !modelChanged && current != nil {
			leftModel = current
		}
		if thinkingChanged {
			leftEffort = ms.From.ThinkingLevel
		}
		viewModelSide(leftModel, leftEffort)
		theme.StaticIcon("arrow-right", 14, style.Palette.TextMuted)
		var rightModel *gateway.ModelRef
		var rightEffort string
		if modelChanged && ms.To.Model != nil {
			rightModel = ms.To.Model
		}
		if thinkingChanged {
			rightEffort = ms.To.ThinkingLevel
		}
		viewModelSide(rightModel, rightEffort)
	})
}

func viewEventRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		if row.EventKind == "command" {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
				ui.Column().Style(
					style.MaxWidth(ts.ChatWidthLength),
					style.Width(style.Fill),
					style.Align(style.End),
				).Children(func() {
					ui.Box().Key("cmd-bubble:"+slot.ID).Style(
						style.MaxWidth(style.Percent(85)),
						style.Padding(theme.Space2, theme.Space4),
						style.Radius(theme.RadiusXL),
						style.Background(theme.UserBubbleBg),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
					).Children(func() {
						ui.Text(row.EventTitle).Selectable().Style(
							style.FontSize(ts.UISize),
							style.TextColor(theme.Cyan),
						)
					})
				})
			})
			return
		}
		if row.EventKind == "compaction_failed" || row.EventKind == "queued_send_failed" {
			n := notice{
				key:    "evt:" + slot.ID,
				icon:   "circle-alert",
				tone:   style.Palette.Danger,
				title:  row.EventTitle,
				detail: row.EventDetail,
				count:  row.Count,
			}
			if row.EventBody != "" {
				n.panel = func() { viewNoticeText(ts, "copyevt:"+slot.ID, row.EventBody) }
			}
			viewNoticeSlot(ts, func() { viewNotice(ts, st, hub, n) })
			return
		}
		isDanger := row.EventLevel == "error"
		toneCol := style.Palette.TextMuted
		iconCol := style.Palette.TextMuted
		if isDanger {
			iconCol = style.Palette.Danger
		}
		icon := eventIconName(row.EventKind)
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(theme.Space2),
			).Children(func() {
				if row.EventBody == "" {
					viewDividerLine(func() {
						if row.ModelSwitch != nil {
							viewModelSwitchPill(row.ModelSwitch)
						} else {
							viewDividerLabel(icon, row.EventTitle, row.EventDetail, toneCol)
						}
					})
					return
				}

				key := "evt:" + slot.ID
				open := ui.NewSignal(isExpanded(hub, key))
				cp := ui.CollapsibleBase(open)
				clicked := false
				tr := cp.Trigger.
					Key(key).
					Label(strings.TrimSpace(row.EventTitle+" "+row.EventDetail)).
					Style(
						style.Width(style.Fill),
						style.Align(style.Center),
						style.Gap(theme.Space2),
						style.Padding(theme.SpaceHalf, 0),
						style.Cursor(style.CursorPointer),
						style.TextColor(toneCol),
						style.Hover(style.TextColor(style.Palette.Text)),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, key, open.Peek())
						clicked = open.Peek()
					})
				tr.Children(func() {
					ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
					ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space2), style.MaxWidth(style.Percent(82)), style.MinWidth(0)).Children(func() {
						if icon != "" {
							if isDanger {
								theme.StaticIconFor(tr, icon, 14, iconCol, style.Color{})
							} else {
								theme.StaticIconFor(tr, icon, 14, style.Palette.TextMuted, style.Palette.Text)
							}
						}
						if row.EventTitle != "" {
							ui.Text(row.EventTitle).Style(theme.Text(theme.TextSM), style.FontWeight(500), style.NoShrink(true))
						}
						if row.EventDetail != "" {
							detail := row.EventDetail
							if row.EventTitle != "" {
								detail = "· " + detail
							}
							kit.CutTip(ui.Text(detail).Style(theme.Text(theme.TextSM), style.SingleLine(true), style.MinWidth(0)))
						}
						viewCountBadge(ts, row.Count)
						viewDisclosureChevron(tr, open, 14)
					})
					ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
				})
				cp.Panel(func(panel ui.Element) {
					if clicked {
						st.revealPanel(tr, panel)
					}
					panel.Style(
						style.Width(style.Fill),
						style.Padding(theme.Space2, theme.Space3),
						style.Radius(theme.RadiusMD),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						collapsePanelMotion(),
					)
					if !isDanger && slices.Contains(summaryEventKinds, row.EventKind) {
						ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
							markdown.View(row.EventBody, &st.MDOpts).Key(slot.ID + ":evtmd")
						})
						return
					}
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(theme.Space2)).Children(func() {
						ui.Text(clip(row.EventBody, 4000)).Selectable().Style(
							theme.Text(theme.TextMD),
							style.TextColor(style.Palette.TextMuted),
							style.Grow(1),
							style.MinWidth(0),
						)
						if isDanger {
							theme.SmallCopyIconButton(func() {
								mygo.Clipboard.WriteText(row.EventBody)
							}).Key("copyevt:" + slot.ID)
						}
					})
				})
			})
		})
	})
}

type notice struct {
	key    string
	icon   string
	tone   style.Color
	title  string
	detail string
	count  int
	panel  func()
}

func viewCountBadge(ts *theme.ThemeState, count int) {
	if count < 2 {
		return
	}
	kit.DiffChip(ts, fmt.Sprintf("×%d", count), style.Palette.TextMuted, theme.HoverBg)
}

func viewNotice(ts *theme.ThemeState, st *State, hub *session.Hub, n notice) {
	iconCol, iconHover := style.Palette.TextMuted, style.Palette.Text
	if n.tone.IsSet() {
		iconCol, iconHover = n.tone, style.Color{}
	}
	content := func(tr ui.Element, open *ui.Signal[bool]) {
		theme.StaticIconFor(tr, n.icon, 14, iconCol, iconHover)
		ui.Text(n.title).Style(theme.Text(theme.TextMD), style.FontWeight(500), style.NoShrink(true))
		if n.detail != "" {
			ui.Show(func() bool { return open == nil || !open.Get() }, func() {
				kit.CutTip(ui.Text("· "+n.detail).Style(theme.Text(theme.TextMD), style.SingleLine(true), style.MinWidth(0)))
			})
		}
		viewCountBadge(ts, n.count)
		if open != nil {
			viewDisclosureChevron(tr, open, 14)
		}
	}
	lineStyle := []style.Attr{
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Gap(theme.Space2),
		style.Padding(theme.SpaceHalf, 0),
		style.TextColor(style.Palette.TextMuted),
	}
	if n.panel == nil {
		line := ui.Row().Key(n.key).Style(lineStyle...)
		line.Children(func() { content(line, nil) })
		return
	}
	open := ui.NewSignal(isExpanded(hub, n.key))
	cp := ui.CollapsibleBase(open)
	clicked := false
	tr := cp.Trigger.
		Key(n.key).
		Label(strings.TrimSpace(n.title+" "+n.detail)).
		Style(lineStyle...).
		Style(style.Cursor(style.CursorPointer), style.Hover(style.TextColor(style.Palette.Text))).
		OnChange(func() {
			st.HoldPlace()
			setExpanded(hub, n.key, open.Peek())
			clicked = open.Peek()
		})
	tr.Children(func() { content(tr, open) })
	cp.Panel(func(panel ui.Element) {
		if clicked {
			st.revealPanel(tr, panel)
		}
		panel.Style(
			style.Width(style.Fill),
			style.Padding(theme.Space2, theme.Space3),
			style.Radius(theme.RadiusMD),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
			collapsePanelMotion(),
		)
		n.panel()
	})
}

func viewNoticeText(ts *theme.ThemeState, key, body string) {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(theme.Space2)).Children(func() {
		ui.Text(clip(body, 4000)).Selectable().Style(
			style.Font(ts.BodyFont),
			style.FontSize(ts.CodeSize),
			style.TextColor(style.Palette.TextMuted),
			style.Grow(1),
			style.MinWidth(0),
		)
		theme.SmallCopyIconButton(func() {
			mygo.Clipboard.WriteText(body)
		}).Key(key)
	})
}

func viewNoticeSlot(ts *theme.ThemeState, body func()) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Column().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Gap(theme.Space2),
		).Children(body)
	})
}

func viewAlertRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		n := notice{key: "alert:" + slot.ID, icon: "triangle-alert", tone: style.Palette.Warning, title: row.EventTitle, detail: row.EventDetail, count: row.Count}
		if row.EventLevel == "error" {
			n.icon, n.tone = "circle-alert", style.Palette.Danger
		}
		if row.EventBody != "" {
			n.panel = func() { viewNoticeText(ts, "copyalert:"+slot.ID, row.EventBody) }
		}
		viewNoticeSlot(ts, func() { viewNotice(ts, st, hub, n) })
	})
}

func viewRetrySpinner(st *State) {
	ui.DynamicOn(st.Activity.Get, func(act *gateway.SessionActivity) {
		if act == nil || act.Kind != "retry" {
			return
		}
		theme.StaticIcon("circle-dashed", 14, theme.Cyan)
	})
}

func viewRetryDots(st *State) {
	ui.DynamicOn(st.Activity.Get, func(act *gateway.SessionActivity) {
		if act == nil || act.Kind != "retry" || act.MaxAttempts < 2 {
			return
		}
		ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			for i := 1; i <= act.MaxAttempts; i++ {
				col := style.Palette.TextMuted.Alpha(0.35)
				if i < act.Attempt {
					col = theme.Cyan
				} else if i == act.Attempt {
					col = style.Palette.Text
				}
				ui.Box().Style(style.Width(7), style.Height(7), style.Radius(theme.RadiusXS), style.Background(col), style.NoShrink(true))
			}
		})
	})
}

func viewRetryRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		recovered := row.EventKind == "retry_recovered"
		n := notice{key: "retry:" + slot.ID, icon: "circle-alert", tone: style.Palette.Danger, title: row.EventTitle, detail: row.EventDetail, count: row.Count}
		if recovered {
			n.icon = "rotate-ccw"
			n.tone = style.Color{}
		}
		if len(row.Attempts) > 0 {
			attempts := row.Attempts
			n.panel = func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
					for idx, att := range attempts {
						meta := fmt.Sprintf("#%d", idx+1)
						if att.Timestamp > 0 {
							meta += " · " + time.UnixMilli(att.Timestamp).Format("15:04:05")
						}
						ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
							ui.Text(meta).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
							viewNoticeText(ts, fmt.Sprintf("copyretry:%s:%d", slot.ID, idx), att.ErrorMessage)
						})
					}
				})
			}
		}
		viewNoticeSlot(ts, func() { viewNotice(ts, st, hub, n) })
	})
}

func viewExtensionRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		if row.ExtCard != nil {
			viewPiggyCard(ts, st, hub, slot.ID, row.ExtCard)
			return
		}
		n := notice{key: "ext:" + slot.ID, icon: "puzzle", title: row.EventTitle, detail: row.EventDetail}
		if row.Subagent != nil {
			n.icon = "bot"
			if row.EventLevel == "error" {
				n.icon = "circle-alert"
				n.tone = style.Palette.Danger
			}
		}
		if row.Peer != nil {
			n.icon = "message-square"
		}
		if row.Dispatch != nil {
			n.icon = "clipboard-check"
			if row.EventLevel == "error" {
				n.icon = "circle-alert"
				n.tone = style.Palette.Danger
			}
		}
		if row.EventBody != "" || len(row.Images) > 0 {
			n.panel = func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
					if row.EventBody != "" {
						ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
							markdown.View(row.EventBody, &st.MDOpts).Key(slot.ID + ":extmd")
						})
					}
					if len(row.Images) > 0 {
						viewImageThumbnails(st, row.ID+":extimg", row.Images, row.EventTitle, 0, 110, ui.Contain, false)
					}
					if row.Subagent != nil {
						viewOpenSubagent(st, row.ID, *row.Subagent)
					}
					if row.Peer != nil {
						viewOpenPeer(st, row.ID, *row.Peer)
					}
					if row.Dispatch != nil {
						viewOpenDispatch(st, row.ID, *row.Dispatch)
					}
				})
			}
		}
		viewNoticeSlot(ts, func() { viewNotice(ts, st, hub, n) })
	})
}

func viewTurnEndNotice(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		if slot.Aborted.Get() || !slot.IsError.Get() {
			return
		}
		msg := strings.TrimSpace(slot.ErrorMessage.Get())
		n := notice{key: "err:" + slot.ID, icon: "circle-alert", tone: style.Palette.Danger, title: locales.ModelError()}
		if msg != "" {
			n.detail = session.FirstLine(msg)
			n.panel = func() { viewNoticeText(ts, "copyerr:"+slot.ID, msg) }
		}
		viewNotice(ts, st, hub, n)
	})
}
