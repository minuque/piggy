package contextview

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	ctxPreviewListMin = float32(200)
	ctxPreviewListMax = float32(520)
)

func PreviewDialog(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.DialogFor(st.Preview, func(initialKey string, panel ui.Element) {
		initTab := initialKey
		if _, ok := contextGroupByKey(nil, initTab); !ok {
			initTab = previewTabAll
		}
		activeTab := ui.NewSignal(initTab)
		filter := ui.NewSignal("")
		preview := ui.NewSignal[*gateway.ContextUsagePreview](nil)
		loading := ui.NewSignal(true)
		failed := ui.NewSignal("")
		order := ui.NewSignal(previewInOrder)
		chosen := ui.NewSignal(-1)
		listOpen := ui.NewSignal(true)
		detailMode := ui.NewSignal(detailModePreview)

		index := ui.NewMemo(func() *previewIndex { return newPreviewIndex(preview.Get()) })
		rows := ui.NewMemoFunc(func() []previewRow {
			return previewRows(index.Get(), activeTab.Get(), order.Get(), filter.Get())
		}, nil).Get
		hasChanges := func() bool {
			return index.Get().stats[activeTab.Get()].changed
		}
		current := func() (gateway.ContextPreviewItem, bool) {
			return previewItem(preview.Get(), chosen.Get())
		}
		load := func(manual bool) {
			failed.Set("")
			loading.Set(true)
			hub.RefreshContextUsage(hub.ActiveSessionID)
			hub.LoadContextPreview(func(p *gateway.ContextUsagePreview, err error) {
				loading.Set(false)
				if err != nil {
					failed.Set(err.Error())
					if manual {
						hub.Notify("error", locales.EmptyContextFailedTitle())
					}
					return
				}
				preview.Set(p)
				if manual {
					hub.Notify("success", locales.ContextPreviewRefreshed())
				}
			})
		}

		ui.Effect(func() {
			if order.Get() == previewChanges && !hasChanges() {
				order.Set(previewInOrder)
			}
		})
		ui.Effect(func() {
			list := rows()
			cur := chosen.Peek()
			if cur != -1 && slices.ContainsFunc(list, func(r previewRow) bool { return !r.header && r.key == cur }) {
				return
			}
			chosen.Set(firstSelectableKey(list))
		})
		ui.Watch(chosen.Get, func(k, _ int) {
			if it, ok := previewItem(preview.Peek(), k); ok {
				detailMode.Set(defaultDetailMode(it))
			}
		})
		load(false)

		panel.Style(
			s.Width(1080),
			s.Height(780),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Padding(0),
			s.Gap(0),
			theme.DialogSurface(),
			s.Background(theme.SidebarBg),
		).Label(locales.ContextWindowTitle())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			viewPreviewTopBar(ts, st, filter, order, func() { load(true) })
			ui.Divider()
			viewPreviewNavBar(ts, st, preview, index.Get, activeTab, listOpen, order, hasChanges)
			ui.Divider()
			viewPreviewSplit(st, listOpen, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					viewPreviewList(ts, st, rows, chosen, preview, loading, failed, filter, order)
				})
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Dynamic(func() {
						if it, ok := current(); ok {
							viewPreviewDetail(ts, st.UsageSig.Get(), it, detailMode)
							return
						}
						viewPreviewDetailEmpty(preview, loading, failed, filter, activeTab, func() { load(false) })
					})
				})
			})
		})
	})
}

func viewPreviewSplit(st *State, listOpen *ui.Signal[bool], rail, main func()) {
	slotAnim := ui.AnimateTo(func() float32 {
		if listOpen.Get() {
			return st.PreviewW.Get()
		}
		return 0
	}, kit.SlotAnim)
	slotW := slotAnim.Get
	ui.Row().Key("context-preview-split").Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Align(s.Stretch),
	).Children(func() {
		ui.Show(func() bool { return slotW() > 0.5 }, func() {
			ui.Box().Key("context-preview-list-slot").Style(
				s.Width(func() s.Length { return s.Px(slotW()) }),
				s.NoShrink(true),
				s.Height(s.Fill),
				s.Overflow(s.Clip),
				s.BorderColor(s.Palette.Border),
				s.BorderWidth(0, 1, 0, 0),
			).Children(func() {
				ui.Box().Style(
					s.Width(func() s.Length { return s.Px(st.PreviewW.Get()) }),
					s.Height(s.Fill),
				).Children(rail)
			})
		})
		ui.Show(listOpen, func() {
			var dragging bool
			var lastX float32
			ui.Box().Key("context-preview-resize").Label(locales.SidebarResize()).Style(
				s.Position(s.Absolute),
				s.Left(func() float32 { return slotW() - 3 }),
				s.Top(0),
				s.Bottom(0),
				s.Width(6),
				s.ZIndex(5),
				s.Cursor(s.CursorResizeEW),
			).OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Clicks == 2 {
						st.PreviewW.Set(ctxPreviewListW)
						return
					}
					dragging = true
					lastX = ev.Window.X
				case ui.PointerMove:
					if dragging {
						dx := ev.Window.X - lastX
						lastX = ev.Window.X
						next := min(max(st.PreviewW.Peek()+dx, ctxPreviewListMin), ctxPreviewListMax)
						st.PreviewW.Set(next)
						if listOpen.Peek() {
							slotAnim.Jump(next)
						}
					}
				case ui.PointerRelease, ui.PointerCancel:
					dragging = false
				}
			})
		})
		ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill)).Children(main)
	})
}

func viewPreviewTopBar(ts *theme.ThemeState, st *State, filter *ui.Signal[string], order *ui.Signal[int], onRefresh func()) {
	size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
	ui.Row().Style(s.Width(s.Fill), s.Padding(theme.ScrollTrack), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		ui.Row().Style(
			s.Grow(1),
			s.MinWidth(160),
			s.MaxWidth(420),
			s.Padding(theme.Space1, theme.Space3),
			s.Gap(theme.Space2),
			s.Radius(theme.RadiusSM),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Align(s.Center),
		).Children(func() {
			theme.Glyph("search", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
			ui.TextInput(filter).
				Placeholder(locales.ContextPreviewSearchPlaceholder()).
				Key("context-preview-search").
				Label(locales.ContextPreviewSearchLabel()).
				Style(
					s.Grow(1),
					s.MinWidth(0),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Background(s.Transparent),
					s.Padding(theme.SpaceHalf, 0),
					s.FontSize(size(theme.TextMD)),
				)
			ui.Show(func() bool { return strings.TrimSpace(filter.Get()) != "" }, func() {
				clearBtn := ui.ButtonBase().Key("context-preview-search-clear").Label(locales.CommonClearSearch()).
					Style(s.Width(20), s.Height(20), s.Radius(theme.RadiusLG), s.Justify(s.Center), s.Align(s.Center), s.Hover(s.Background(theme.HoverBg)))
				clearBtn.Children(func() { theme.MutedGlyphFor(clearBtn, "x", theme.IconMD) })
				clearBtn.OnClick(func() { filter.Set("") })
			})
		})
		ui.Show(func() bool { return order.Get() == previewChanges }, func() {
			ui.Text(func() string { return previewReasons(st.UsageSig.Get()) }).
				Style(s.FontSize(size(theme.TextMD)), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
		})
		ui.Spacer()
		theme.IconButton("rotate-cw", locales.CommonRefresh()).Key("context-preview-refresh").
			Style(s.Background(s.Transparent), s.BorderWidth(0), s.Hover(s.Background(theme.HoverBg))).
			OnClick(onRefresh)
		theme.CloseButton(locales.CommonClose()).Key("context-preview-close").OnClick(func() {
			st.Preview.Set("")
		})
	})
}

func viewPreviewNavBar(ts *theme.ThemeState, st *State, preview *ui.Signal[*gateway.ContextUsagePreview], index func() *previewIndex, activeTab *ui.Signal[string], listOpen *ui.Signal[bool], order *ui.Signal[int], hasChanges func() bool) {
	groups := contextGroups(nil)
	ids := make([]string, 0, len(groups)+1)
	ids = append(ids, previewTabAll)
	for _, g := range groups {
		ids = append(ids, g.key)
	}
	sel := ui.NewSignal(max(0, slices.Index(ids, activeTab.Peek())))
	ui.Watch(activeTab.Get, func(v, _ string) {
		if i := slices.Index(ids, v); i >= 0 {
			sel.Set(i)
		}
	})
	size := func() float32 { return ts.FontPx(theme.TextMD) }
	ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.ScrollTrack), s.Gap(theme.Space2), s.Align(s.Center), s.Background(theme.SurfaceCard)).Children(func() {
		toggleLabel := func() string {
			if listOpen.Get() {
				return locales.SidebarCollapse()
			}
			return locales.SidebarExpand()
		}
		toggleBtn := ui.ButtonBase().Key("context-preview-list-toggle").Label(toggleLabel).Tooltip(toggleLabel).Style(
			s.Width(theme.ControlMD),
			s.Height(theme.ControlMD),
			s.Radius(theme.RadiusSM),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.NoShrink(true),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			listOpen.Set(!listOpen.Peek())
		})
		toggleBtn.Children(func() {
			theme.MutedGlyphFor(toggleBtn, "sidebar", theme.IconLG)
		})
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.ScrollX), s.Align(s.Center)).Children(func() {
			tabs := ui.TabsBase(sel)
			tabs.List.Key("context-preview-tabs").Label(locales.ContextPreviewTabScope()).
				Style(s.Direction(s.Horizontal), s.Gap(theme.Space1), s.Align(s.Center)).
				OnChange(func() {
					if i := sel.Peek(); i >= 0 && i < len(ids) {
						activeTab.Set(ids[i])
					}
				})
			tabs.List.Children(func() {
				for i, id := range ids {
					idx, tabID := i, id
					var label string
					var dotColor s.Color
					if tabID == previewTabAll {
						label = locales.ContextPreviewAll()
					} else {
						g, _ := contextGroupByKey(nil, tabID)
						label = g.label
						dotColor = g.color
					}
					active := func() bool { return sel.Get() == idx }
					tokText := func() string {
						if preview.Get() != nil {
							return formatTokens(index().stats[tabID].tokens)
						}
						if u := st.UsageSig.Get(); u != nil {
							if tabID == previewTabAll {
								return formatTokens(u.Used)
							}
							if g, ok := contextGroupByKey(u, tabID); ok {
								return formatTokens(g.tokens())
							}
						}
						return ""
					}
					tab := tabs.Tab().Key("context-preview-tab-"+tabID).Label(label).
						Style(
							s.Direction(s.Horizontal),
							s.Align(s.Center),
							s.Gap(theme.Space2),
							s.Padding(theme.Space1, theme.Space2),
							s.Radius(theme.RadiusSM),
							s.NoShrink(true),
							s.Cursor(s.CursorPointer),
							s.BorderWidth(1),
							s.BorderColor(func() s.Color {
								if active() {
									return s.Palette.Border
								}
								return s.Transparent
							}),
							s.Background(func() s.Color {
								if active() {
									return theme.SidebarBg
								}
								return s.Transparent
							}),
							s.Hover(s.Background(theme.HoverBg)),
						)
					tab.Children(func() {
						if tabID != previewTabAll {
							ui.Box().Style(s.Width(6), s.Height(6), s.Radius(theme.RadiusFull), s.NoShrink(true), s.Background(dotColor))
						}
						ui.Text(label).Style(
							s.FontSize(size),
							s.FontWeight(func() s.Weight {
								if active() {
									return s.Weight(600)
								}
								return s.Weight(400)
							}),
							s.TextColor(func() s.Color {
								if active() {
									return s.Palette.Text
								}
								return s.Palette.TextMuted
							}),
							s.MaxLines(1),
						)
						ui.Text(tokText).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
						ui.Show(func() bool { return tabID != previewTabAll && index().stats[tabID].changed }, func() {
							ui.Box().Style(s.Width(5), s.Height(5), s.Radius(theme.RadiusFull), s.NoShrink(true), s.Background(s.Palette.Warning))
						})
					})
				}
			})
		})
		viewPreviewOrderSegmented(ts, order, hasChanges)
	})
}

func viewPreviewOrderSegmented(ts *theme.ThemeState, order *ui.Signal[int], hasChanges func() bool) {
	render := func(key string, labels []string) {
		seg := ui.SegmentedBase(order)
		seg.Group.Key(key).Label(locales.ContextPreviewView()).Style(
			s.NoShrink(true),
			s.Padding(theme.SpaceHalf),
			s.Gap(theme.SpaceHalf),
			s.Radius(theme.RadiusMD),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(theme.BorderSubtle),
		)
		seg.Group.Children(func() {
			for i, label := range labels {
				idx, text := i, label
				active := func() bool { return order.Get() == idx }
				item := seg.Segment().Label(text).Style(
					s.Padding(theme.Space1, theme.Space2),
					s.Radius(theme.RadiusSM),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					theme.RaisedHover(active),
					theme.RaisedLift(active),
					s.Background(func() s.Color {
						if active() {
							return theme.SidebarBg
						}
						return s.Transparent
					}),
				)
				item.Children(func() {
					ui.Text(text).Style(
						theme.Text(theme.TextSM),
						s.FontWeight(func() s.Weight {
							if active() {
								return s.Weight(600)
							}
							return s.Weight(400)
						}),
						s.TextColor(func() s.Color {
							if active() {
								return s.Palette.Text
							}
							return s.Palette.TextMuted
						}),
						s.MaxLines(1),
					)
				})
			}
		})
	}
	ui.Show(hasChanges, func() {
		render("context-preview-order-changes", []string{
			locales.ContextPreviewInOrder(),
			locales.ContextPreviewBySize(),
			locales.ContextPreviewChanges(),
		})
	})
	ui.Show(func() bool { return !hasChanges() }, func() {
		render("context-preview-order", []string{
			locales.ContextPreviewInOrder(),
			locales.ContextPreviewBySize(),
		})
	})
}

func viewPreviewList(ts *theme.ThemeState, st *State, rows func() []previewRow, chosen *ui.Signal[int], preview *ui.Signal[*gateway.ContextUsagePreview], loading *ui.Signal[bool], failed *ui.Signal[string], filter *ui.Signal[string], order *ui.Signal[int]) {
	size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
	ui.Show(func() bool { return len(rows()) == 0 }, func() {
		ui.Dynamic(func() {
			if loading.Get() && preview.Get() == nil {
				kit.Skeleton(kit.SkeletonList)
				return
			}
			if failed.Get() != "" {
				return
			}
			if q := strings.TrimSpace(filter.Get()); q != "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyMenu,
					Kind:  kit.EmptyNoResults,
					Title: locales.EmptyContextSearchNoMatch(q),
				})
			}
		})
	})
	ui.List(rows, func(r previewRow) int { return r.key }, func(r previewRow, lr ui.ListRow) {
		if r.header {
			lr.Element().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Background(theme.SidebarBg), s.Hover(s.Background(theme.SidebarBg)))
			ui.Text(previewKindLabel(r.item.Kind)+" · "+fmt.Sprint(r.count)).
				Style(s.FontSize(size(theme.TextSM)), s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true))
			ui.Text(formatTokens(r.total)).Style(s.FontSize(size(theme.TextSM)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
			return
		}
		chip, hasChip := previewSourceChip(r.item)
		sub := previewSubtitle(r.item)
		rightMeta := ""
		if r.item.Request > 0 {
			rightMeta = locales.ContextPreviewRequestTurn(r.item.Request)
		}
		if order.Peek() == previewBySize && r.item.Tokens > 0 {
			if u := st.UsageSig.Peek(); u != nil && u.Window > 0 {
				shareText := formatShare(r.item.Tokens, u.Window)
				if rightMeta != "" {
					rightMeta += " · " + shareText
				} else {
					rightMeta = shareText
				}
			}
		}
		ui.Column().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				if r.showDot {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(theme.RadiusFull), s.NoShrink(true), s.Background(previewBucketColor(r.item.Bucket)))
				}
				switch r.mark {
				case "+":
					kit.DiffChip(ts, r.mark, s.Palette.Success, theme.SuccessSubtle)
				case "−":
					kit.DiffChip(ts, r.mark, s.Palette.Danger, theme.DangerSubtle)
				case "~":
					kit.DiffChip(ts, r.mark, s.Palette.Warning, theme.WarningSubtle)
				}
				ui.Text(previewTitle(r.item)).Style(s.FontSize(size(theme.TextMD)), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				ui.Text(previewTokens(r.item)).Style(s.FontSize(size(theme.TextSM)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
			})
			if hasChip || sub != "" || rightMeta != "" {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
					if hasChip {
						viewPreviewChip(ts, chip)
					}
					ui.Text(sub).Style(s.FontSize(size(theme.TextSM)), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if rightMeta != "" {
						ui.Text(rightMeta).Style(s.FontSize(size(theme.TextSM)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
					}
				})
			}
			if r.share > 0 {
				ui.Box().Style(s.Width(s.Fill), s.Height(3), s.Radius(theme.Radius2XS), s.Background(theme.BorderSubtle)).Children(func() {
					ui.Box().Style(s.Width(s.Percent(max(r.share*100, 4))), s.Height(s.Fill), s.Radius(theme.Radius2XS), s.Background(s.Palette.TextMuted.Alpha(0.65)))
				})
			}
		})
	}).
		Header(func(r previewRow) bool { return r.header }).
		Select(chosen).
		RowHeight(ctxPreviewRowH).
		RowLabel(func(r previewRow) string {
			if r.header {
				return previewKindLabel(r.item.Kind) + " " + formatTokens(r.total)
			}
			return previewKindLabel(r.item.Kind) + " " + previewTitle(r.item) + " " + previewTokens(r.item)
		}).
		SelectionColor(theme.SelectedBg).
		SelectionTextColor(s.Palette.Text).
		RowStyle(s.Of(
			s.Direction(s.Vertical),
			s.Justify(s.Center),
			s.Padding(0, theme.Space3),
			s.Radius(theme.RadiusSM),
			s.Hover(s.Background(theme.HoverBg)),
		)).
		Key("context-preview-list").
		Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(theme.ScrollTrack), s.Gap(ctxPreviewRowGap))
}

func viewPreviewChip(ts *theme.ThemeState, chip previewChip) {
	ui.Box().Style(
		s.NoShrink(true),
		s.Padding(theme.SpaceHalf, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.Background(chip.bg),
	).Children(func() {
		ui.Text(chip.text).Style(
			theme.Text(theme.TextXS),
			s.TextColor(chip.fg),
			s.MaxLines(1),
		)
	})
}
