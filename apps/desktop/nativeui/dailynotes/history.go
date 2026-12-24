package dailynotes

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const searchDelay = 180 * time.Millisecond

type historyRow struct {
	Date     string
	Text     string
	Todos    int
	Comments int
}

type historyState struct {
	open  *ui.Signal[bool]
	query *ui.Signal[string]
	rows  *ui.Signal[[]historyRow]
	ready *ui.Signal[bool]
	seq   int
	timer *time.Timer
}

func newHistoryState() historyState {
	return historyState{
		open:  ui.NewSignal(false),
		query: ui.NewSignal(""),
		rows:  ui.NewSignalFunc([]historyRow(nil), nil),
		ready: ui.NewSignal(false),
	}
}

func (s *State) refreshHistory() {
	if s.history.open.Peek() {
		s.loadHistory(searchDelay)
	}
}

func (s *State) loadHistory(delay time.Duration) {
	client := s.hub.Client
	if client == nil {
		return
	}
	s.history.seq++
	seq, query := s.history.seq, strings.TrimSpace(s.history.query.Peek())
	if s.history.timer != nil {
		s.history.timer.Stop()
	}
	s.history.timer = time.AfterFunc(delay, func() {
		ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
		defer cancel()
		rows, err := historyRows(ctx, client, query)
		s.Actions.RunUI(func() {
			if err != nil || seq != s.history.seq {
				return
			}
			s.history.rows.Set(rows)
			s.history.ready.Set(true)
		})
	})
}

func historyRows(ctx context.Context, client gateway.JSONPort, query string) ([]historyRow, error) {
	var rows []historyRow
	if query != "" {
		hits, err := gateway.DailySearch(ctx, client, query)
		for _, h := range hits {
			rows = append(rows, historyRow{Date: h.Date, Text: strings.Join(h.Snippets, " … ")})
		}
		return rows, err
	}
	list, err := gateway.DailyList(ctx, client)
	for _, d := range list {
		rows = append(rows, historyRow{Date: d.Date, Text: d.Preview, Todos: d.TodoOpen, Comments: d.CommentOpen})
	}
	return rows, err
}

func viewHistory(ts *theme.ThemeState, s *State, anchor ui.Element) {
	h := &s.history
	ui.Watch(h.open.Get, func(open, _ bool) {
		if open {
			h.query.Set("")
			s.loadHistory(0)
		}
	})
	ui.Watch(h.query.Get, func(_, _ string) {
		if h.open.Peek() {
			s.loadHistory(searchDelay)
		}
	})
	place := ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: theme.Space1}
	ui.PopoverBase(anchor, h.open, func(panel ui.Element) {
		panel.Key("daily-history").Label(locales.DailyHistory()).Style(
			theme.PopoverSurface(),
			style.Width(340),
			style.Overflow(style.Clip),
			kit.PopoverMotion(place.Side),
		)
		panel.Children(func() {
			ui.SearchField(h.query).
				Placeholder(locales.DailySearch()).
				Label(locales.DailySearch()).
				Key("daily-search").
				Style(
					style.Width(style.Fill),
					style.MinHeight(theme.ControlXL),
					style.Padding(theme.Space2, theme.Space7, theme.Space2, theme.Space8),
					style.Radius(0),
					style.Background(style.Transparent),
					style.BorderWidth(0, 0, 1, 0),
					style.BorderColor(style.Palette.Border),
					style.Hover(style.BorderColor(style.Palette.Border)),
					style.Focused(style.BorderColor(style.Palette.Border)),
					style.FontSize(ts.UISize),
				).AutoFocus()
			ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(360)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.Space1), style.Gap(theme.SpaceHalf)).Children(func() {
					ui.Dynamic(func() {
						rows := h.rows.Get()
						if len(rows) == 0 {
							ui.Show(h.ready.Get, func() { viewNoHistory(h.query.Peek() != "") })
							return
						}
						for _, row := range rows {
							viewHistoryRow(ts, s, row)
						}
					})
				})
			})
		})
	}, place)
}

func viewNoHistory(searched bool) {
	spec := kit.EmptyStateSpec{
		Key: "daily-history-empty", Size: kit.EmptyMenu, Kind: kit.EmptyFirstUse, Icon: "file-text",
		Title: locales.DailyHistoryEmpty(),
	}
	if searched {
		spec.Kind, spec.Icon, spec.Title, spec.LiveAnnounce = kit.EmptyNoResults, "search", locales.DailySearchEmpty(), true
	}
	kit.EmptyState(spec)
}

func viewHistoryRow(ts *theme.ThemeState, s *State, row historyRow) {
	current := func() bool { return s.Date() == row.Date }
	label := row.Date
	if row.Todos > 0 {
		label += " · " + locales.DailyTodoOpen(row.Todos)
	}
	if row.Comments > 0 {
		label += " · " + locales.DailyCommentOpen(row.Comments)
	}
	ui.ButtonBase().Key("daily-day:"+row.Date).Label(label).Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2),
		style.Radius(theme.RadiusMD),
		style.Cursor(style.CursorPointer),
		style.Background(func() style.Color {
			if current() {
				return theme.SelectedBg
			}
			return style.Transparent
		}),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(func() {
		s.history.open.Set(false)
		s.Show(row.Date)
	}).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceHalf), style.MinWidth(0)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
				ui.Text(row.Date).Style(style.FontSize(ts.UISize), style.FontWeight(500), style.FontFeatures("tnum"), style.Grow(1))
				viewCount("list-todo", row.Todos)
				viewCount("message-square", row.Comments)
			})
			if row.Text != "" {
				ui.Text(row.Text).Style(
					theme.Text(theme.TextSM),
					style.TextColor(style.Palette.TextMuted),
					style.SingleLine(true),
					style.Width(style.Fill),
				)
			}
		})
	})
}
