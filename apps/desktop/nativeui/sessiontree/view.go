package sessiontree

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	rowHeight  = theme.ControlLG
	visibleMax = 9
	indentStep = 14
	kindWidth  = 52
)

func View(ts *theme.ThemeState, st *State, hub *session.Hub) {
	kit.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(theme.Scrim), kit.DialogBackdropMotion())
		panel.Style(
			theme.PageDialogSurface(),
			kit.DialogPanelMotion(),
			style.Background(theme.FrameBg),
		).Label(locales.TreeLabel()).Key("session-tree")
		viewBody(st, hub)
	})
}

func viewBody(st *State, hub *session.Hub) {
	index := ui.NewMemo(func() *treeIndex { return newTreeIndex(st.Tree.Get()) })
	rows := ui.NewMemoFunc(func() []Row {
		return index.Get().rows(Filter(st.Filter.Get()), st.Query.Get())
	}, nil)
	var list *ui.ListElement[Row, string]

	indexOf := func(id string) int {
		return slices.IndexFunc(rows.Peek(), func(r Row) bool { return r.Node.ID == id })
	}
	step := func(n int) {
		rs := rows.Peek()
		if len(rs) == 0 {
			return
		}
		i := min(max(indexOf(st.Chosen.Peek())+n, 0), len(rs)-1)
		st.Chosen.Set(rs[i].Node.ID)
		if list != nil {
			list.ScrollTo(i, 0)
		}
	}
	ui.WatchFunc(rows.Get, func(rs, _ []Row) {
		if len(rs) > 0 && indexOf(st.Chosen.Peek()) < 0 {
			st.Chosen.Set(rs[0].Node.ID)
		}
	}, nil)

	card := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
	card.Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Gap(theme.Space2),
			style.Align(style.Center),
			style.Padding(theme.Space3, theme.Space4),
			style.BorderWidth(0, 0, 1, 0),
			style.BorderColor(style.Palette.Border),
		).Children(func() {
			field := kit.SearchField(st.Query, locales.TreeSearch(), "session-tree-search").OnSubmit(st.AskNavigate)
			field.Style(style.Grow(1), style.MinWidth(120))
			field.Focus()
			field.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyDown:
					step(1)
				case ui.KeyUp:
					step(-1)
				case ui.KeyPageDown:
					step(visibleMax)
				case ui.KeyPageUp:
					step(-visibleMax)
				case ui.KeyEscape:
					st.Close()
				default:
					return false
				}
				return true
			})
			ui.Segmented(st.Filter,
				locales.TreeFilterDefault(),
				locales.TreeFilterNoTools(),
				locales.TreeFilterUser(),
				locales.TreeFilterLabeled(),
				locales.TreeFilterAll(),
			).Key("session-tree-filter").Style(style.NoShrink(true))
			theme.CloseButton(locales.CommonClose()).Key("session-tree-close").OnClick(st.Close)
		})

		ui.Show(func() bool { return st.Loading.Get() || len(rows.Get()) == 0 }, func() {
			ui.Show(st.Loading.Get, func() {
				ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					kit.Skeleton(kit.SkeletonList)
				})
			}, func() {
				ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill), style.Padding(theme.Space2, theme.Space2)).Children(func() {
					ui.Dynamic(func() {
						hasQuery := strings.TrimSpace(st.Query.Get()) != ""
						hasFilter := Filter(st.Filter.Get()) != FilterDefault
						switch {
						case hasFilter:
							kit.EmptyState(kit.EmptyStateSpec{
								Key:   "session-tree-empty",
								Size:  kit.EmptyRow,
								Kind:  kit.EmptyNoResults,
								Title: locales.TreeEmpty(),
								Primary: &kit.EmptyAction{
									Label: locales.EmptyClearFilters(),
									Key:   "session-tree-clear",
									OnClick: func() {
										st.Query.Set("")
										st.Filter.Set(int(FilterDefault))
									},
								},
							})
						case hasQuery:
							kit.NoResults(kit.NoResultsSpec{
								Key:     "session-tree-empty",
								Title:   locales.TreeEmpty(),
								Compact: true,
							})
						default:
							kit.EmptyState(kit.EmptyStateSpec{
								Key:   "session-tree-empty",
								Size:  kit.EmptyRow,
								Kind:  kit.EmptyFirstUse,
								Title: locales.TreeEmptyNoMessages(),
							})
						}
					})
				})
			})
		}, func() {
			list = ui.List(rows, func(r Row) string { return r.Node.ID }, func(r Row, row ui.ListRow) {
				row.Element().OnClick(func() { st.Chosen.Set(r.Node.ID) })
				viewRow(r)
			}).
				Select(st.Chosen).
				OnActivate(func(r Row) {
					st.Chosen.Set(r.Node.ID)
					st.AskNavigate()
				}).
				SelectionColor(theme.SelectedBg).
				SelectionTextColor(style.Palette.Text).
				KeepFocus().
				RowHeight(rowHeight).
				RowLabel(func(r Row) string { return KindLabel(r.Node.Kind) + " " + r.Node.Text }).
				RowStyle(style.Of(
					style.Direction(style.Horizontal),
					style.Align(style.Center),
					style.Gap(theme.Space2),
					style.Padding(0, theme.Space3),
					style.Radius(theme.RadiusSM),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(theme.HoverBg)),
				))
			list.Key("session-tree-list").Label(locales.TreeLabel()).Style(
				style.Grow(1),
				style.MinHeight(0),
				style.Padding(theme.Space2, theme.Space2),
				style.Gap(theme.SpaceHalf),
			)
		})

		ui.Row().Style(
			style.Width(style.Fill),
			style.Gap(theme.Space2),
			style.Align(style.Center),
			style.Padding(theme.Space3, theme.Space4),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(style.Palette.Border),
		).Children(func() {
			ui.Box().Style(style.Grow(1))
			label := locales.TreeNavigate()
			btn := kit.PrimaryButton("").Key("session-tree-navigate").Label(label).
				Disabled(func() bool {
					return st.Busy.Get() || st.Chosen.Get() == "" || st.Chosen.Get() == st.Tree.Get().LeafID
				}).
				OnClick(st.AskNavigate)
			btn.Children(func() {
				ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
					theme.GlyphFor(btn, "split", theme.IconMD, style.Palette.AccentText).Style(theme.TextIcon(theme.TextMD))
					ui.Text(label).Style(theme.Text(theme.TextMD), style.FontWeight(theme.WeightMedium), style.TextColor(style.Palette.AccentText))
				})
			})
		})
	})
	kit.ConfirmWith(st.ConfirmOpen, locales.TreeConfirmTitle(), func() {
		ui.Text(locales.TreeConfirmBody()).Style(style.TextColor(style.Palette.TextMuted))
		ui.RadioGroup(func() {
			ui.Radio(st.Summarize, false, locales.TreeSwitchOnly()).Key("session-tree-plain")
			ui.Radio(st.Summarize, true, locales.TreeSummarize()).Key("session-tree-summarize")
		}).Label(locales.TreeSwitchMode()).Style(style.Gap(theme.Space2), style.Padding(theme.Space1, 0, 0, 0))
	}, locales.CommonCancel(), locales.CommonConfirm(), func() {
		st.Navigate(hub)
	})
}

func viewRow(r Row) {
	for range r.Depth {
		ui.Box().Style(
			style.Width(indentStep),
			style.Height(rowHeight),
			style.NoShrink(true),
			style.Margin(0, -theme.Space2, 0, 0),
			style.BorderWidth(0, 0, 0, 1),
			style.BorderColor(style.Palette.Border),
		)
	}
	fg, bg := KindColors(r.Node.Kind)
	ui.Box().Style(
		style.MinWidth(kindWidth),
		style.NoShrink(true),
		style.Padding(theme.SpaceHalf, theme.Space2),
		style.Radius(theme.RadiusXS),
		style.Align(style.Center),
		style.Background(bg),
	).Children(func() {
		ui.Text(KindLabel(r.Node.Kind)).Style(theme.Text(theme.TextXS), style.FontWeight(theme.WeightMedium), style.TextColor(fg), style.SingleLine(true))
	})
	text := ui.Text(r.Node.Text).Style(style.Grow(1), style.MinWidth(0), theme.Text(theme.TextMD), style.SingleLine(true))
	if r.Node.Kind != "user" {
		text.Style(style.TextColor(style.Palette.TextMuted))
	}
	kit.CutTip(text)
	if r.Node.Label != "" {
		ui.Text(r.Node.Label).Style(theme.Text(theme.TextSM), style.TextColor(theme.AccentInk), style.NoShrink(true))
	}
	if r.Current {
		ui.Box().Label(locales.TreeCurrent()).Style(
			style.Width(7),
			style.Height(7),
			style.Radius(theme.RadiusXS),
			style.NoShrink(true),
			style.Background(style.Palette.Accent),
		)
	}
}
