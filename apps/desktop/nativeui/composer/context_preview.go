package composer

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewContextPreview(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.DialogFor(st.ContextPreview, func(initialKey string, panel ui.Element) {
		initTab := initialKey
		if _, ok := contextGroupByKey(nil, initTab); !ok {
			initTab = previewTabAll
		}
		activeTab := ui.NewSignal(initTab)
		filter := ui.NewSignal("")
		preview := ui.NewSignal[*gateway.ContextUsagePreview](nil)
		failed := ui.NewSignal("")
		order := ui.NewSignal(previewInOrder)
		chosen := ui.NewSignal(-1)
		listOpen := ui.NewSignal(true)
		detailMode := ui.NewSignal(detailModePreview)

		rows := func() []previewRow {
			return previewRows(preview.Get(), activeTab.Get(), order.Get(), filter.Get())
		}
		hasChanges := func() bool {
			return previewTabHasChanges(preview.Get(), activeTab.Get())
		}
		current := func() (gateway.ContextPreviewItem, bool) {
			return previewItem(preview.Get(), chosen.Get())
		}
		load := func() {
			failed.Set("")
			hub.RefreshContextUsage(hub.ActiveSessionID)
			hub.LoadContextPreview(func(p *gateway.ContextUsagePreview, err error) {
				if err != nil {
					failed.Set(locales.ContextPreviewFailed(err.Error()))
					return
				}
				preview.Set(p)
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
		load()

		size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
		panel.Style(
			s.Width(1200),
			s.Height(800),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Padding(0),
			s.Gap(0),
			s.Radius(14),
			s.Background(theme.SidebarBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 48, Color: s.RGBA(0, 0, 0, 0.32)}),
			s.Overflow(s.Clip),
		).Label(locales.ContextWindowTitle())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			viewPreviewTopBar(ts, st, listOpen, filter, order, hasChanges, load)
			ui.Divider()
			viewPreviewTabs(ts, st, preview, activeTab)
			ui.Divider()
			detail := func() {
				ui.Dynamic(func() {
					if it, ok := current(); ok {
						viewPreviewDetail(ts, st.ContextUsageSig.Get(), it, detailMode)
					} else if preview.Get() != nil {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
							ui.Text(locales.ContextPreviewEmpty()).Style(s.FontSize(size(13.5)), s.TextColor(s.Palette.TextMuted))
						})
					}
				})
			}
			ui.DynamicOn(listOpen.Get, func(open bool) {
				if !open {
					ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(detail)
					return
				}
				ui.Split(st.ContextPreviewW, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 8, 0, 0)).Children(func() {
						viewPreviewList(ts, st, rows, chosen, preview, failed, filter, order)
					})
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(detail)
				}).Limits(ui.SplitLimits{FirstMin: 220, FirstMax: 640, SecondMin: 360}).
					Reset(ctxPreviewListW).
					Key("context-preview-split").
					Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			})
		})
	})
}

func viewPreviewTopBar(ts *theme.ThemeState, st *State, listOpen *ui.Signal[bool], filter *ui.Signal[string], order *ui.Signal[int], hasChanges func() bool, onRefresh func()) {
	size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
	ui.Row().Style(s.Width(s.Fill), s.Padding(10, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
		theme.IconButtonLabel("sidebar", func() string {
			if listOpen.Get() {
				return locales.SidebarCollapse()
			}
			return locales.SidebarExpand()
		}).Key("context-preview-list-toggle").OnClick(func() {
			listOpen.Set(!listOpen.Peek())
		})
		ui.Row().Style(
			s.Grow(1),
			s.MinWidth(140),
			s.MaxWidth(360),
			s.Padding(4, 10),
			s.Gap(6),
			s.Radius(8),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Align(s.Center),
		).Children(func() {
			theme.Glyph("search", 14, s.Palette.TextMuted)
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
					s.Padding(2, 0),
					s.FontSize(size(13)),
				)
			ui.Show(func() bool { return strings.TrimSpace(filter.Get()) != "" }, func() {
				clearBtn := ui.ButtonBase().Key("context-preview-search-clear").Label(locales.CommonClearSearch()).
					Style(s.Width(20), s.Height(20), s.Radius(10), s.Justify(s.Center), s.Align(s.Center), s.Hover(s.Background(theme.HoverBg)))
				clearBtn.Children(func() { theme.MutedGlyphFor(clearBtn, "x", 12) })
				clearBtn.OnClick(func() { filter.Set("") })
			})
		})
		ui.Show(func() bool { return order.Get() == previewChanges }, func() {
			ui.Text(func() string { return previewReasons(st.ContextUsageSig.Get()) }).
				Style(s.FontSize(size(12.5)), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
		})
		ui.Spacer()
		ui.Show(hasChanges, func() {
			ui.Segmented(order, locales.ContextPreviewInOrder(), locales.ContextPreviewBySize(), locales.ContextPreviewChanges()).
				Key("context-preview-order-changes").Label(locales.ContextPreviewView())
		})
		ui.Show(func() bool { return !hasChanges() }, func() {
			ui.Segmented(order, locales.ContextPreviewInOrder(), locales.ContextPreviewBySize()).
				Key("context-preview-order").Label(locales.ContextPreviewView())
		})
		theme.IconButton("rotate-cw", locales.CommonRefresh()).Key("context-preview-refresh").OnClick(onRefresh)
		theme.CloseButton(locales.CommonClose()).Key("context-preview-close").OnClick(func() {
			st.ContextPreview.Set("")
		})
	})
}

func viewPreviewTabs(ts *theme.ThemeState, st *State, preview *ui.Signal[*gateway.ContextUsagePreview], activeTab *ui.Signal[string]) {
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
	size := func() float32 { return ts.FontPx(12.5) }
	ui.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Background(theme.SurfaceCard), s.Overflow(s.ScrollX)).Children(func() {
		tabs := ui.TabsBase(sel)
		tabs.List.Key("context-preview-tabs").Label(locales.ContextPreviewTabScope()).
			Style(s.Direction(s.Horizontal), s.Gap(4), s.Align(s.Center)).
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
					if p := preview.Get(); p != nil {
						return formatTokens(previewTabTokens(p, tabID))
					}
					if u := st.ContextUsageSig.Get(); u != nil {
						if tabID == previewTabAll {
							return formatTokens(u.Used)
						}
						if g, ok := contextGroupByKey(u, tabID); ok {
							return formatTokens(g.tokens())
						}
					}
					return ""
				}
				tab := tabs.Tab().Key("context-preview-tab-" + tabID).Label(label).
					Style(
						s.Direction(s.Horizontal),
						s.Align(s.Center),
						s.Gap(6),
						s.Padding(5, 10),
						s.Radius(7),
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
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.Background(dotColor))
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
					ui.Text(tokText).Style(s.FontSize(func() float32 { return ts.FontPx(12) }), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
					ui.Show(func() bool { return tabID != previewTabAll && previewTabHasChanges(preview.Get(), tabID) }, func() {
						ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.NoShrink(true), s.Background(theme.WarningSolid))
					})
				})
			}
		})
	})
}

func viewPreviewList(ts *theme.ThemeState, st *State, rows func() []previewRow, chosen *ui.Signal[int], preview *ui.Signal[*gateway.ContextUsagePreview], failed *ui.Signal[string], filter *ui.Signal[string], order *ui.Signal[int]) {
	size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
	ui.Show(func() bool { return len(rows()) == 0 }, func() {
		ui.Text(func() string {
			switch {
			case failed.Get() != "":
				return failed.Get()
			case preview.Get() == nil:
				return locales.ContextPreviewLoading()
			case strings.TrimSpace(filter.Get()) != "":
				return locales.ContextPreviewNoMatch()
			}
			return locales.ContextPreviewEmpty()
		}).Style(s.Padding(12, 16), s.FontSize(size(13)), s.TextColor(s.Palette.TextMuted))
	})
	ui.List(rows, func(r previewRow) int { return r.key }, func(r previewRow, lr ui.ListRow) {
		if r.header {
			lr.Element().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Background(theme.SidebarBg), s.Hover(s.Background(theme.SidebarBg)))
			ui.Text(previewKindLabel(r.item.Kind)+" · "+fmt.Sprint(r.count)).
				Style(s.FontSize(size(12)), s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true))
			ui.Text(formatTokens(r.total)).Style(s.FontSize(size(12)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
			return
		}
		sub := previewSubtitle(r.item)
		rightMeta := ""
		if r.item.Request > 0 {
			rightMeta = locales.ContextPreviewRequestTurn(r.item.Request)
		}
		if order.Peek() == previewBySize && r.item.Tokens > 0 {
			if u := st.ContextUsageSig.Peek(); u != nil && u.Window > 0 {
				shareText := formatShare(r.item.Tokens, u.Window)
				if rightMeta != "" {
					rightMeta += " · " + shareText
				} else {
					rightMeta = shareText
				}
			}
		}
		ui.Column().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				if r.showDot {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.Background(previewBucketColor(r.item.Bucket)))
				}
				switch r.mark {
				case "+":
					theme.DiffChip(ts, r.mark, s.Palette.Success, theme.SuccessSubtle)
				case "−":
					theme.DiffChip(ts, r.mark, theme.DangerSolid, theme.DangerSubtle)
				case "~":
					theme.DiffChip(ts, r.mark, theme.WarningSolid, theme.WarningSolid.Alpha(0.14))
				}
				ui.Text(previewTitle(r.item)).Style(s.FontSize(size(13)), s.FontWeight(500), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				if chip, ok := previewSourceChip(r.item); ok {
					viewPreviewChip(ts, chip)
				}
				ui.Text(previewTokens(r.item)).Style(s.FontSize(size(12)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
			})
			if sub != "" || rightMeta != "" {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(sub).Style(s.FontSize(size(12)), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if rightMeta != "" {
						ui.Text(rightMeta).Style(s.FontSize(size(11.5)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
					}
				})
			}
			if r.share > 0 {
				ui.Box().Style(s.Width(s.Fill), s.Height(3), s.Radius(2), s.Background(theme.BorderSubtle)).Children(func() {
					ui.Box().Style(s.Width(s.Percent(max(r.share*100, 4))), s.Height(s.Fill), s.Radius(2), s.Background(s.Palette.TextMuted.Alpha(0.65)))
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
			s.Padding(0, 10),
			s.Radius(8),
			s.Hover(s.Background(theme.HoverBg)),
		)).
		Key("context-preview-list").
		Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(8, 0, 8, 8), s.Gap(ctxPreviewRowGap))
}

func viewPreviewChip(ts *theme.ThemeState, chip previewChip) {
	ui.Box().Style(
		s.NoShrink(true),
		s.Padding(1, 5),
		s.Radius(4),
		s.Background(chip.bg),
	).Children(func() {
		ui.Text(chip.text).Style(
			s.FontSize(func() float32 { return ts.FontPx(11) }),
			s.TextColor(chip.fg),
			s.MaxLines(1),
		)
	})
}
