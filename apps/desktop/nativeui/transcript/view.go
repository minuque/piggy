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

var (
	followGlide    = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond}}
	scrollButtonTx = &ui.Transition{
		Animation:    ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.2}},
		Opacity:      true,
		Pose:         true,
		ExitDuration: 160 * time.Millisecond,
		ExitEase:     ui.EaseOut,
	}
)

func View(ts *theme.ThemeState, st *State, hub *session.Hub, bottomInset func() float32, openFolder ...func()) {
	var pickFolder func()
	if len(openFolder) > 0 {
		pickFolder = openFolder[0]
	}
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

	root := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Cursor(func() style.CursorShape {
		if st.queueDragging.Get() {
			return style.CursorGrabbing
		}
		return 0
	})).Selectable()
	rootSize := root.Size()
	root.Children(func() {
		ui.Show(func() bool { return st.HistoryFailed.Get() && len(st.RowsSig.Get()) > 0 }, func() {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Padding(16, 24)).Children(func() {
				ui.Box().Style(style.MaxWidth(ts.ChatWidthLength), style.Width(style.Fill)).Children(func() {
					kit.EmptyState(kit.EmptyStateSpec{
						Key:   "history-failed-card",
						Size:  kit.EmptyCard,
						Kind:  kit.EmptyFailed,
						Icon:  "circle-alert",
						Title: locales.EmptyHistoryFailedTitle(),
						Primary: &kit.EmptyAction{
							Label: locales.CommonRetry(),
							Key:   "retry-history",
							Retry: true,
							Busy:  st.LoadingSig.Get,
							OnClick: func() {
								hub.LoadSessionHistory(hub.ActiveSessionID, true)
							},
						},
					})
				})
			})
		})

		ui.DynamicOn(st.SessionEpoch.Get, func(_ uint64) {
			st.flash = ui.NewAnimated(0, ui.Animation{NonMotion: true})
			list := ui.List(st.RowsSig, func(sl *RowSlot) string { return sl.Key }, func(sl *RowSlot, _ ui.ListRow) {
				viewRowFlash(ts, st, sl)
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
			ui.AfterFrame(st.afterFrame)
			viewMinimap(st, rootSize, bottomInset, ts.ChatMaxWidth.Get)

			ui.Show(func() bool { return len(st.RowsSig.Get()) == 0 }, func() {
				ui.Dynamic(func() {
					isReadyEmpty := !st.LoadingSig.Get() && !st.HistoryFailed.Get() && st.ActiveID.Get() != ""
					box := ui.Box().Style(
						style.Position(style.Absolute),
						style.Width(style.Fill),
						style.Height(style.Fill),
						style.Padding(func() style.Edges { return style.Pad(0, 24, bottomInset(), 24) }),
					)
					if isReadyEmpty || st.LoadingSig.Get() {
						box.PassThrough(true)
					}
					box.Children(func() {
						switch {
						case st.LoadingSig.Get():
							kit.Skeleton(kit.SkeletonChat)
						case st.HistoryFailed.Get():
							errText := st.HistoryError.Get()
							kit.EmptyState(kit.EmptyStateSpec{
								Key:         "transcript-empty-failed",
								Size:        kit.EmptyPage,
								Kind:        kit.EmptyFailed,
								Icon:        "circle-alert",
								Title:       locales.EmptyHistoryFailedTitle(),
								Description: kit.FriendlyErrorDesc(errText, locales.EmptyHistoryFailedDesc()),
								Detail:      errText,
								DetailLabel: locales.EmptyDetails(),
								Primary: &kit.EmptyAction{
									Label: locales.CommonRetry(),
									Key:   "retry-history",
									Retry: true,
									Busy:  st.LoadingSig.Get,
									OnClick: func() {
										hub.LoadSessionHistory(hub.ActiveSessionID, true)
									},
								},
							})
						case st.ActiveID.Get() != "":
							kit.EmptyState(kit.EmptyStateSpec{
								Key:         "transcript-empty-ready",
								Size:        kit.EmptyPage,
								Kind:        kit.EmptyFirstUse,
								Icon:        "message-square",
								Title:       locales.EmptySessionTitle(),
								Description: locales.EmptySessionDesc(),
							})
						default:
							wf := theme.WireframeChat
							var secondary *kit.EmptyAction
							if pickFolder != nil {
								secondary = &kit.EmptyAction{
									Label:   locales.EmptyOpenFolder(),
									Key:     "empty-open-folder",
									OnClick: pickFolder,
								}
							}
							title, desc := locales.EmptyNoSessionTitle(), locales.EmptyNoSessionDesc()
							if st.HasSessions != nil && st.HasSessions() {
								title, desc = locales.NoSessionSelected(), locales.EmptyPickSessionDesc()
								secondary = nil
							}
							kit.EmptyState(kit.EmptyStateSpec{
								Key:         "transcript-empty-nosession",
								Size:        kit.EmptyPage,
								Kind:        kit.EmptyFirstUse,
								Wireframe:   &wf,
								Title:       title,
								Description: desc,
								Primary: &kit.EmptyAction{
									Label:   locales.CreateSession(),
									Key:     "empty-chat-new-session",
									OnClick: func() { hub.OpenDraftSession("") },
								},
								Secondary: secondary,
							})
						}
					})
				})
			})
		})
	})
	viewImageLightbox(ts, st)
	kit.Confirm(st.ForkOpen, locales.ForkConfirmTitle(), locales.ForkConfirmBody(), locales.CommonCancel(), locales.CommonConfirm(), func() {
		hub.ForkSession(st.forkEntryID)
	})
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
	pill = append(pill,
		ui.Animate(scrollButtonTx),
		style.Enter(style.Opacity(0), style.Y(8)),
		style.Exit(style.Opacity(0), style.Y(8)),
	)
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

func forkableEntryID(hub *session.Hub, row session.TimelineRow) string {
	if row.Item == nil || hub == nil || session.IsDraftSessionID(hub.ActiveSessionID) {
		return ""
	}
	return row.Item.ID
}

func forkEntryButton(st *State, hub *session.Hub, slotID, entryID string) {
	if entryID == "" {
		return
	}
	theme.SmallIconButton("split", locales.ForkSession()).Key("fork:" + slotID).OnClick(func() {
		st.forkEntryID = entryID
		st.ForkOpen.Set(true)
	})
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
							forkEntryButton(st, hub, slot.ID, forkableEntryID(hub, row))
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

	case "shell":
		viewShellRow(ts, st, hub, slot)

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
