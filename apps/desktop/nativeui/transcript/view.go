package transcript

import (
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
	followGlide    = ui.Animation{Duration: theme.MotionBase, Ease: kit.ChatEase}
	scrollButtonTx = &ui.Transition{
		Animation:    ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.2}},
		Opacity:      true,
		Pose:         true,
		ExitDuration: theme.MotionFast,
		ExitEase:     ui.EaseOut,
	}
)

func View(ts *theme.ThemeState, st *State, hub *session.Hub, bottomInset func() float32, openFolder ...func()) {
	var pickFolder func()
	if len(openFolder) > 0 {
		pickFolder = openFolder[0]
	}
	st.bottomInset = func() float32 { return ui.Untrack(bottomInset) }
	c := ui.Current()
	ui.Watch(func() mdThemeKey {
		return readMarkdownThemeKey(c, ts)
	}, func(key, _ mdThemeKey) {
		applyMarkdownTheme(c, ts, st, key)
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

	root := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Selectable()
	st.watchNoteSelection(root)
	rootSize := root.Size()
	root.Children(func() {
		ui.Show(func() bool {
			p := st.ActivePaneSig.Get()
			return st.HistoryFailed.Get() && p != nil && len(p.RowsSig.Get()) > 0
		}, func() {
			chatLane().Style(style.Padding(theme.Space4, theme.Space6)).Children(func() {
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

		ui.ZStack().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.For(st.PanesSig, func(p *SessionPane) string { return p.Key }, func(p *SessionPane) {
				viewSessionPane(ts, st, hub, p, rootSize, bottomInset)
			})
			viewEmptyOverlay(st, hub, bottomInset, pickFolder)
		})
		viewNoteLayer(ts, st, root)
	})
	viewImageLightbox(ts, st)
	viewTaskPreviewDialog(ts, st, hub)
	kit.Confirm(st.ForkOpen, locales.ForkConfirmTitle(), locales.ForkConfirmBody(), locales.CommonCancel(), locales.CommonConfirm(), func() {
		hub.ForkSession(st.forkEntryID)
	})
}

func viewSessionPane(ts *theme.ThemeState, st *State, hub *session.Hub, p *SessionPane, rootSize ui.Reader[ui.Size], bottomInset func() float32) {
	p.flash = ui.NewAnimated(0, ui.Animation{NonMotion: true})
	p.opacity = ui.NewAnimated(1, ui.Animation{NonMotion: true})
	lastReplyID := ui.NewMemo(func() string {
		rows := p.RowsSig.Get()
		for i := len(rows) - 1; i >= 0; i-- {
			sl := rows[i]
			if sl.Role == "assistant" && sl.LastInTurn.Get() && sl.Text.Get() != "" {
				return sl.ID
			}
		}
		return ""
	})
	ui.Watch(p.fadeGen.Get, func(_, _ uint64) {
		p.opacity.Jump(p.fadeFrom)
		p.opacity.Animate(1, p.fadeAnim)
	})
	ui.OnCleanup(func() {
		p.stopLoadOlderTimer()
		p.listEl = nil
		p.flash = nil
		p.opacity = nil
	})
	pane := ui.Box().Key("transcript-pane:"+p.Key).
		Hidden(func() bool { return st.ActivePaneSig.Get() != p }).
		Style(style.Width(style.Fill), style.Height(style.Fill), ui.LiveOpacity(p.opacity))
	pane.Children(func() {
		list := ui.List(p.RowsSig, func(sl *RowSlot) string { return sl.Key }, func(sl *RowSlot, lr ui.ListRow) {
			prevSlot := func() *RowSlot {
				return previousVisibleSlot(p.RowsSig.Get(), sl, lr.Index())
			}
			lr.Element().Style(style.Padding(func() style.Edges {
				st.expandRev.Get()
				return style.Pad(rowGapTop(hub, p.RowsSig.Get(), sl, lr.Index()), 0, 0, 0)
			}))
			viewRowFlash(ts, p, sl)
			viewRowEntry(p, sl, rootSize, bottomInset, func() {
				viewTimelineSlotWithContext(ts, st, hub, sl, lastReplyID, prevSlot)
			})
		}).
			RowStyle(style.Width(style.Fill)).
			Overscan(6).
			FollowEnd().
			FollowAnimation(followGlide).
			Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Padding(func() style.Edges {
					return style.Pad(theme.Space4, theme.Space6, theme.Space4+bottomInset(), theme.Space6)
				}),
				style.Gap(0),
			)
		list.Key("transcript-list")
		p.listEl = list
		ui.Watch(list.AtEnd, func(atEnd, _ bool) {
			p.atEnd.Set(atEnd)
		})
		ui.AfterFrame(func() { st.afterFrame(p) })
		viewMinimap(st, p, rootSize, bottomInset, ts.ChatMaxWidth.Get)
	})
}

func viewEmptyOverlay(st *State, hub *session.Hub, bottomInset func() float32, pickFolder func()) {
	ui.Show(func() bool {
		p := st.ActivePaneSig.Get()
		if p != nil && len(p.RowsSig.Get()) > 0 {
			return false
		}
		return st.LoadingSig.Get() || st.HistoryFailed.Get()
	}, func() {
		ui.Dynamic(func() {
			box := ui.Box().Style(
				style.Position(style.Absolute),
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Padding(func() style.Edges { return style.Pad(0, theme.Space6, bottomInset(), theme.Space6) }),
			)
			if st.LoadingSig.Get() {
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
				}
			})
		})
	})
}

func ScrollToEndButton(ts *theme.ThemeState, st *State, hub *session.Hub) {
	running := func() bool {
		return st.ClockRunning.Get() && hub.IsSessionRunning(hub.ActiveSessionID)
	}
	pill := []style.Attr{
		style.Radius(theme.RadiusFull),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Background(theme.SurfaceCard),
		style.Shadow(theme.ShadowTooltip),
	}
	pill = append(pill,
		ui.Animate(scrollButtonTx),
		style.Enter(style.Opacity(0), style.Y(8)),
		style.Exit(style.Opacity(0), style.Y(8)),
	)
	ui.Show(func() bool {
		p := st.ActivePaneSig.Get()
		return p != nil && len(p.RowsSig.Get()) > 0 && !p.atEnd.Get()
	}, func() {
		ui.Show(running, func() {
			btn := ui.ButtonBase().Key("scroll-to-end").Label(locales.ScrollToBottom()).Tooltip(locales.ScrollToBottom()).
				Style(append(pill,
					style.Padding(theme.Space1, theme.Space3),
					style.Gap(theme.Space2),
					style.Align(style.Center),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
				)...).
				OnClick(st.ScrollToEnd)
			btn.Children(func() {
				kit.Spinner(theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextSM))
				ui.Text(func() string {
					if el := session.FormatElapsedShort(hub.RunningSince(hub.ActiveSessionID), st.ClockSig.Get()); el != "" {
						return locales.SidebarWorking() + " " + el
					}
					return locales.SidebarWorking()
				}).Style(style.FontSize(func() float32 { return max(11, ts.UISize.Get()-2) }), style.TextColor(style.Palette.TextMuted), style.FontWeight(theme.WeightMedium), style.FontFeatures("tnum"), style.NoWrap(true))
			})
		}, func() {
			theme.SmallIconButton("arrow-down", locales.ScrollToBottom(), style.Palette.Text).Key("scroll-to-end").
				Style(append(pill, style.Padding(theme.Space2))...).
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

func turnClockText(st *State, slot *RowSlot) string {
	now := st.ClockSig.Get()
	label := st.FormatActivityLabel(now)
	if st.IsRetrying() {
		return label
	}
	if start := activityElapsedStart(st, slot.TurnStartAt.Get()); start > 0 {
		return label + " " + formatElapsedSec(max(int64(0), now-start))
	}
	return label
}

func chatLane() ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.Align(style.Center))
}

func viewTurnActivitySpinner(ts *theme.ThemeState, st *State) {
	kit.SpinnerFunc(theme.IconMD, func() style.Color {
		if st.IsRetrying() {
			return style.Palette.Warning
		}
		return theme.Cyan
	}).Style(theme.InlineIcon(ts.ProcessSize))
}

func viewTurnStatusSlot(ts *theme.ThemeState, st *State, slot *RowSlot) {
	chatLane().Children(func() {
		ui.Row().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Gap(theme.Space2),
			style.Align(style.Center),
			style.TextColor(style.Palette.TextMuted),
		).Children(func() {
			viewTurnActivitySpinner(ts, st)
			kit.LiveNumberText(kit.NumberQuick, func() string { return turnClockText(st, slot) }, true, style.FontSize(ts.ProcessSize), style.SingleLine(true), style.MinWidth(0))
		})
	})
}

func forkableEntryID(hub *session.Hub, row session.TimelineRow) string {
	if row.Item == nil || hub == nil || session.IsDraftSessionID(hub.ActiveSessionID) {
		return ""
	}
	return row.Item.ID
}

func forkEntryButton(st *State, hub *session.Hub, slotID, entryID string) {
	if entryID == "" || st.Side {
		return
	}
	theme.SmallIconButton("split", locales.ForkSession()).Key("fork:" + slotID).OnClick(func() {
		st.forkEntryID = entryID
		st.ForkOpen.Set(true)
	})
}

func replyActionButton(st *State, hub *session.Hub, slot *RowSlot, row session.TimelineRow) {
	entryID := forkableEntryID(hub, row)
	if entryID == "" {
		return
	}
	if st.Side {
		if st.OnAddToChat != nil {
			theme.SmallStaticIconButton("message-square-plus", locales.SideChatAddToChat()).Key("add:" + slot.ID).OnClick(func() {
				st.OnAddToChat(entryID, slot.Text.Peek())
			})
		}
		return
	}
	if st.OnAskSide != nil {
		theme.SmallStaticIconButton("message-square-share", locales.SideChatAsk()).Key("ask:" + slot.ID).OnClick(func() {
			st.OnAskSide(entryID, slot.Text.Peek(), "")
		})
	}
}

func viewTimelineSlot(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	viewTimelineSlotWithContext(ts, st, hub, slot, nil, nil)
}

func viewTimelineSlotWithContext(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot, lastReplyID ui.Reader[string], prevSlot func() *RowSlot) {
	switch slot.Role {
	case "turn-tail":
		viewTurnStatusSlot(ts, st, slot)

	case "user":
		viewUserRow(ts, st, hub, slot)

	case "tools":
		viewToolGroupSlot(ts, st, hub, slot)

	case "ask":
		viewAskRecordRow(ts, st, hub, slot)

	case "genui":
		viewGenuiRow(ts, st, hub, slot)

	case "assistant":
		prevIsAbortedTools := func() bool {
			if prevSlot == nil {
				return false
			}
			prev := prevSlot()
			return prev != nil && prev.Role == "tools" && prev.Row.Get().Aborted
		}
		ui.Show(func() bool {
			return !(slot.Text.Get() == "" && slot.Aborted.Get() && prevIsAbortedTools())
		}, func() {
			chatLane().Children(func() {
				ui.Column().Group().Style(
					style.MaxWidth(ts.ChatWidthLength),
					style.Width(style.Fill),
					style.Gap(theme.Space2),
				).Children(func() {
					ui.Show(func() bool { return slot.Text.Get() != "" }, func() {
						ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
							src := st.markedSource(slot)
							if slot.InitStreaming && !slot.Done.Peek() {
								slot.body = markdown.Stream(src, slot.Done, &st.MDOpts)
							} else {
								slot.body = markdown.View(src, &st.MDOpts)
							}
							slot.body.Key(slot.ID + ":md")
						})
					})
					viewTurnEndNotice(ts, st, hub, slot)
					ui.Show(slot.Streaming, func() {
						ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.Padding(theme.SpaceHalf, 0), style.TextColor(style.Palette.TextMuted), kit.CollapseMotion()).Children(func() {
							viewTurnActivitySpinner(ts, st)
							kit.LiveNumberText(kit.NumberQuick, func() string { return turnClockText(st, slot) }, true, style.FontSize(ts.ProcessSize), style.SingleLine(true), style.MinWidth(0))
						})
					}, func() {
						ui.Show(func() bool { return slot.Aborted.Get() && !prevIsAbortedTools() }, func() {
							row := slot.Row.Get()
							ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.Padding(theme.SpaceHalf, 0)).Children(func() {
								theme.StaticIcon("square", theme.IconMD, theme.DangerSolid).Style(theme.InlineIcon(ts.ProcessSize))
								lbl := locales.TurnAborted()
								if clock := session.FormatClock(row.EndedAt(), time.Now()); clock != "" {
									lbl += " · " + clock
								}
								ui.Text(lbl).Tooltip(session.FormatFullTime(row.EndedAt())).Style(style.FontSize(ts.ProcessSize), style.TextColor(style.Palette.TextMuted))
								if slot.Text.Get() != "" {
									forkEntryButton(st, hub, slot.ID, forkableEntryID(hub, row))
									replyActionButton(st, hub, slot, row)
									theme.SmallCopyIconButton(func() {
										mygo.Clipboard.WriteText(slot.Text.Peek())
									}).Key("copy:" + slot.ID)
								}
							})
						})
						ui.Show(func() bool { return !slot.Aborted.Get() && slot.Text.Get() != "" && slot.LastInTurn.Get() }, func() {
							alwaysVisible := func() bool {
								return lastReplyID == nil || lastReplyID.Get() == slot.ID
							}
							renderMeta := func(pinned bool) {
								row := slot.Row.Peek()
								attrs := []style.Attr{
									style.Gap(theme.Space2),
									style.Align(style.Center),
									style.Padding(theme.SpaceHalf, 0),
									ui.Animate(kit.FadeTx),
								}
								if pinned {
									attrs = append(attrs, style.Enter(style.Opacity(0)))
								} else {
									attrs = append(attrs,
										style.Opacity(0),
										style.GroupHover(style.Opacity(1)),
										style.FocusWithin(style.Opacity(1)),
									)
								}
								ui.Row().Style(attrs...).Children(func() {
									if clock := session.FormatClock(row.EndedAt(), time.Now()); clock != "" {
										ui.Text(clock).Tooltip(session.FormatFullTime(row.EndedAt())).Style(style.FontSize(func() float32 { return max(10, ts.ProcessSize()-2) }), style.TextColor(style.Palette.TextMuted))
									}
									forkEntryButton(st, hub, slot.ID, forkableEntryID(hub, row))
									replyActionButton(st, hub, slot, row)
									theme.SmallCopyIconButton(func() {
										mygo.Clipboard.WriteText(slot.Text.Peek())
									}).Key("copy:" + slot.ID)
								})
							}
							ui.Show(alwaysVisible, func() { renderMeta(true) }, func() { renderMeta(false) })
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
			chatLane().Children(func() {
				ui.Text(row.Text).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.Padding(theme.SpaceHalf, theme.Space3))
			})
		}

	case "shell":
		viewShellRow(ts, st, hub, slot)

	case "task":
		viewTaskRow(ts, st, hub, slot)

	case "history-older":
		viewOlderHistoryRow(ts, st, hub)
	case "side-context":
		viewSideContextRow(ts, slot)
	}
}

func viewSideContextRow(ts *theme.ThemeState, slot *RowSlot) {
	chatLane().Children(func() {
		ui.Row().Key("side-context-notice").Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(theme.Space3),
		).Children(func() {
			ui.Box().Style(style.Grow(1), style.MinWidth(theme.Space4), style.Height(1), style.Background(theme.BorderSubtle))
			kit.CutTip(ui.Text(slot.Text.Get).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.SingleLine(true),
				style.MinWidth(0),
				style.Shrink(1),
			))
			ui.Box().Style(style.Grow(1), style.MinWidth(theme.Space4), style.Height(1), style.Background(theme.BorderSubtle))
		})
	})
}

func viewOlderHistoryRow(ts *theme.ThemeState, st *State, hub *session.Hub) {
	chatLane().Children(func() {
		ui.Row().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(theme.Space3),
		).Children(func() {
			ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
			ui.ButtonBase().Key("load-older-history").
				Label(func() string {
					if st.OlderLoading.Get() {
						return locales.HistoryLoadingEarlier()
					}
					return locales.HistoryLoadEarlier()
				}).
				Disabled(st.OlderLoading.Get).
				Style(
					style.Align(style.Center),
					style.Gap(theme.Space2),
					style.Padding(theme.SpaceHalf, theme.Space1),
					style.Radius(theme.RadiusXS),
					style.TextColor(style.Palette.TextMuted),
					style.Hover(style.TextColor(style.Palette.Text)),
					style.Cursor(func() style.CursorShape {
						if st.OlderLoading.Get() {
							return style.CursorDefault
						}
						return style.CursorPointer
					}),
				).
				OnClick(func() {
					if st.OlderLoading.Peek() {
						return
					}
					st.LoadOlder(hub)
				}).
				Children(func() {
					ui.Show(st.OlderLoading.Get, func() {
						kit.Spinner(theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
					}, func() {
						theme.StaticIcon("rotate-cw", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
					})
					ui.Text(func() string {
						if st.OlderLoading.Get() {
							return locales.HistoryLoadingEarlier()
						}
						return locales.HistoryLoadEarlier()
					}).Style(theme.Text(theme.TextMD))
				})
			ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
		})
	})
}
