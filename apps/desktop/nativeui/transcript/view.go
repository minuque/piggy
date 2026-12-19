package transcript

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var followGlide = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond}}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, bottomInset func() float32) {
	c := ui.Current()
	ui.Effect(func() {
		syncMarkdownTheme(c, ts, st)
	})
	var stopTick func()
	var tick func()
	tick = func() {
		if !st.ClockRunning.Peek() {
			stopTick = nil
			return
		}
		st.ClockSig.Set(time.Now().UnixMilli())
		stopTick = c.After(time.Second, tick)
	}
	syncTick := func(active bool) {
		if stopTick != nil {
			stopTick()
			stopTick = nil
		}
		if active {
			st.ClockSig.Set(time.Now().UnixMilli())
			stopTick = c.After(time.Second, tick)
		}
	}
	ui.Watch(st.ClockRunning.Get, func(active, _ bool) {
		syncTick(active)
	})
	ui.OnCleanup(func() {
		if stopTick != nil {
			stopTick()
			stopTick = nil
		}
	})

	ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Cursor(func() style.CursorShape {
		if st.queueDragging.Get() {
			return style.CursorGrabbing
		}
		return 0
	})).Selectable().Children(func() {
		ui.Show(st.HistoryFailed, func() {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Padding(16, 24)).Children(func() {
				ui.Row().Style(
					style.MaxWidth(ts.ChatWidthLength),
					style.Width(style.Fill),
					style.Padding(10, 14),
					style.Radius(8),
					style.Background(theme.DangerSubtle),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Align(style.Center),
					style.Gap(10),
				).Children(func() {
					ui.Text(func() string {
						if errText := st.HistoryError.Get(); errText != "" {
							return locales.HistoryLoadFailedWith(errText)
						}
						return locales.HistoryLoadFailed()
					}).Style(style.FontSize(12.5), style.TextColor(theme.DangerSolid), style.Grow(1), style.MinWidth(0))
					kit.SecondaryButton(locales.CommonRetry()).Key("retry-history").Style(style.Padding(3, 10)).OnClick(func() {
						hub.LoadSessionHistory(hub.ActiveSessionID, true)
					})
				})
			})
		})

		ui.DynamicOn(st.SessionEpoch.Get, func(_ uint64) {
			list := ui.List(st.RowsSig, func(sl *RowSlot) string { return sl.Key }, func(sl *RowSlot, _ ui.ListRow) {
				viewTimelineSlot(ts, st, hub, sl)
			}).
				RowStyle(style.Of(style.Width(style.Fill), ui.Animate(rowEnterTx), style.Enter(style.Opacity(0), style.Y(8)))).
				Overscan(6).
				FollowEnd().
				FollowAnimation(followGlide).
				Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Padding(func() style.Edges { return style.Pad(16, 24, 16+bottomInset(), 24) }),
					style.Gap(14),
				)
			list.Key("transcript-list")
			st.listEl = list
			ui.Watch(list.AtEnd, func(atEnd, _ bool) {
				st.atEnd.Set(atEnd)
			})

			ui.Show(func() bool { return len(st.RowsSig.Get()) == 0 }, func() {
				ui.Box().Style(
					style.Position(style.Absolute),
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Justify(style.Center),
					style.Align(style.Center),
					style.Padding(func() style.Edges { return style.Pad(0, 24, bottomInset(), 24) }),
				).PassThrough(true).Children(func() {
					ui.Text(func() string {
						if st.LoadingSig.Get() {
							return locales.HistoryLoading()
						}
						if st.ActiveID.Get() != "" {
							return locales.SessionReadyHint()
						}
						return locales.NoSessionHint()
					}).Style(style.TextColor(style.Palette.TextMuted))
				})
			})
		})
	})
	viewImageLightbox(ts, st)
}

func ScrollToEndButton(ts *theme.ThemeState, st *State, hub *session.Hub) {
	running := func() bool {
		return st.ClockRunning.Get() && hub.IsSessionRunning(hub.ActiveSessionID)
	}
	pill := []style.Attr{
		style.Radius(999),
		style.BorderWidth(1),
		style.BorderColor(theme.TooltipBorder),
		style.Background(theme.SurfaceCard),
		style.Shadow(style.BoxShadow{Y: 4, Blur: 12, Color: theme.TooltipShadow}),
	}
	ui.Show(func() bool { return len(st.RowsSig.Get()) > 0 && !st.atEnd.Get() }, func() {
		ui.Show(running, func() {
			btn := ui.ButtonBase().Key("scroll-to-end").Label(locales.ScrollToBottom()).Tooltip(locales.ScrollToBottom()).
				Style(append(pill,
					style.Padding(5, 12),
					style.Gap(6),
					style.Align(style.Center),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
				)...).
				OnClick(st.ScrollToEnd)
			btn.Children(func() {
				theme.StaticIcon("circle-dashed", 14, theme.Cyan)
				ui.Text(func() string {
					if el := session.FormatElapsedShort(hub.RunningSince(hub.ActiveSessionID), st.ClockSig.Get()); el != "" {
						return locales.SidebarWorking() + " " + el
					}
					return locales.SidebarWorking()
				}).Style(style.FontSize(func() float32 { return max(11, ts.UISize.Get()-2) }), style.TextColor(theme.Cyan), style.FontWeight(500), style.FontFeatures("tnum"), style.NoWrap(true))
			})
		}, func() {
			theme.SmallIconButton("arrow-down", locales.ScrollToBottom(), style.Palette.Text).Key("scroll-to-end").
				Style(append(pill, style.Padding(6))...).
				OnClick(st.ScrollToEnd)
		})
	})
}

func activeTurnStartAt(rows []session.TimelineRow) int64 {
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].TurnStartAt > 0 {
			return rows[i].TurnStartAt
		}
		if rows[i].Role == "user" && rows[i].Timestamp > 0 {
			return rows[i].Timestamp
		}
	}
	return 0
}

func formatElapsedSec(ms int64) string {
	if ms < 1000 {
		return "0s"
	}
	return session.FormatDurationShort(ms)
}

func activityElapsedStart(st *State, turnStart int64) int64 {
	if act := st.Activity.Get(); act != nil && act.Kind == "compaction" && act.StartedAt > 0 {
		return act.StartedAt
	}
	return turnStart
}

func viewTurnStatusSlot(ts *theme.ThemeState, st *State, slot *RowSlot) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Row().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Gap(6),
			style.Align(style.Center),
			style.TextColor(style.Palette.TextMuted),
		).Children(func() {
			viewRetrySpinner(st)
			kit.RollText(func() string {
				now := st.ClockSig.Get()
				label := st.FormatActivityLabel(now)
				if st.IsRetrying() {
					return label
				}
				if startMs := activityElapsedStart(st, slot.TurnStartAt.Get()); startMs > 0 {
					elapsed := max(int64(0), now-startMs)
					return fmt.Sprintf("%s %s", label, formatElapsedSec(elapsed))
				}
				return label
			}, true, style.FontSize(12.5), style.SingleLine(true), style.MinWidth(0))
			viewRetryDots(st)
		})
	})
	viewImageLightbox(ts, st)
}

func viewTimelineSlot(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	switch slot.Role {
	case "turn-tail":
		viewTurnStatusSlot(ts, st, slot)

	case "user":
		viewUserRow(ts, st, hub, slot)

	case "queued":
		viewQueuedRow(ts, st, hub, slot)

	case "queued-toggle":
		viewQueuedToggle(ts, st, hub, slot)

	case "tools":
		viewToolGroupSlot(ts, st, hub, slot)

	case "ask":
		viewAskRecordRow(ts, st, hub, slot)

	case "assistant":
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(6),
			).Children(func() {
				ui.Show(func() bool { return slot.Text.Get() != "" }, func() {
					ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
						src := fileLinkedSource(slot.Text.Get)
						if slot.InitStreaming && !slot.Done.Peek() {
							markdown.Stream(src, slot.Done, &st.MDOpts).Key(slot.ID + ":md")
						} else {
							markdown.View(src, &st.MDOpts).Key(slot.ID + ":md")
						}
					})
				})
				viewTurnEndNotice(ts, st, hub, slot)
				ui.Show(slot.Streaming, func() {
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(2, 0), style.TextColor(style.Palette.TextMuted)).Children(func() {
						viewRetrySpinner(st)
						kit.RollText(func() string {
							now := st.ClockSig.Get()
							label := st.FormatActivityLabel(now)
							if st.IsRetrying() {
								return label
							}
							if startMs := activityElapsedStart(st, slot.TurnStartAt.Get()); startMs > 0 {
								elapsed := max(int64(0), now-startMs)
								return fmt.Sprintf("%s %s", label, formatElapsedSec(elapsed))
							}
							return label
						}, true, style.FontSize(12), style.SingleLine(true), style.MinWidth(0))
						viewRetryDots(st)
					})
				}, func() {
					ui.Show(func() bool { return slot.Text.Get() != "" && slot.LastInTurn.Get() }, func() {
						row := slot.Row.Peek()
						ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(2, 0)).Children(func() {
							if rel := session.FormatRelativeTime(row.Timestamp, time.Now()); rel != "" {
								ui.Text(rel).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
							}
							theme.SmallCopyIconButton(func() {
								mygo.Clipboard.WriteText(slot.Text.Peek())
							}).Key("copy:" + slot.ID)
						})
					})
				})
			})
		})

	case "retry":
		viewRetryRow(ts, st, hub, slot)

	case "event":
		viewEventRow(ts, st, hub, slot)

	case "alert":
		viewAlertRow(ts, st, hub, slot)

	case "extension":
		viewExtensionRow(ts, st, hub, slot)

	case "system":
		row := slot.Row.Peek()
		if row.Text != "" {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
				ui.Text(row.Text).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Padding(2, 10))
			})
		}

	case "task":
		viewTaskRow(ts, hub, slot)

	case "history-older":
		viewOlderHistoryRow(ts, st, hub)
	}
}

func viewOlderHistoryRow(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Row().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(12),
		).Children(func() {
			ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
			ui.ButtonBase().Key("load-older-history").Label(locales.HistoryLoadEarlier()).
				Style(
					style.Padding(2, 4),
					style.Radius(4),
					style.TextColor(style.Palette.TextMuted),
					style.Hover(style.TextColor(style.Palette.Text)),
					style.Cursor(style.CursorPointer),
				).
				OnClick(func() { st.LoadOlder(hub) }).
				Children(func() {
					ui.Text(func() string {
						if st.OlderLoading.Get() {
							return locales.HistoryLoadingEarlier()
						}
						return locales.HistoryLoadEarlier()
					}).Style(style.FontSize(12.5))
				})
			ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
		})
	})
}
