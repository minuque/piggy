package kit

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

type PaletteItem struct {
	ID       string
	Title    string
	Mark     func()
	Icon     func()
	Detail   func()
	Trailing func(row ui.ListRow)
}

type PaletteState struct {
	Open   *ui.Signal[bool]
	Query  *ui.Signal[string]
	Chosen *ui.Signal[string]
}

func NewPaletteState() *PaletteState {
	return &PaletteState{Open: ui.NewSignal(false), Query: ui.NewSignal(""), Chosen: ui.NewSignal("")}
}

type PaletteOptions struct {
	Label       func() string
	Placeholder func() string
	Empty       func() string
	EmptyDesc   func() string
	TextSize    func() float32
	OnBack      func()
}

const (
	paletteWidth     = 560
	paletteRowHeight = 50
	paletteRows      = 7

	paletteListHeight = paletteRowHeight*paletteRows + theme.SpaceHalf*(paletteRows-1) + theme.Space1*2
)

func CommandPalette(s *PaletteState, opts PaletteOptions, items func() []PaletteItem, choose func(id string)) {
	ui.Watch(s.Open.Get, func(open, _ bool) {
		if !open {
			s.Query.Set("")
		}
	})
	ui.Dialog(s.Open, func(panel ui.Element) {
		panel.Key("command-palette").Label(opts.Label).Style(
			style.Width(paletteWidth),
			style.MaxWidth(style.Percent(100)),
			style.Padding(0),
			style.Gap(0),
			style.Radius(theme.RadiusXL),
			style.Background(theme.SurfaceCard),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Overflow(style.Clip),
		)
		viewPalette(s, opts, items, choose)
	})
}

func viewPalette(s *PaletteState, opts PaletteOptions, items func() []PaletteItem, choose func(id string)) {
	shown := ui.NewMemoFunc(items, nil)
	var list *ui.ListElement[PaletteItem, string]

	indexOf := func(id string) int {
		return slices.IndexFunc(shown.Peek(), func(it PaletteItem) bool { return it.ID == id })
	}
	pick := func(id string) {
		if indexOf(id) < 0 {
			return
		}
		s.Open.Set(false)
		choose(id)
	}
	step := func(n int) {
		rows := shown.Peek()
		if len(rows) == 0 {
			return
		}
		i := min(max(indexOf(s.Chosen.Peek())+n, 0), len(rows)-1)
		s.Chosen.Set(rows[i].ID)
		if list != nil {
			list.ScrollTo(i, 0)
		}
	}

	lastQuery := s.Query.Peek()
	type shownQuery struct {
		rows []PaletteItem
		q    string
	}
	ui.WatchFunc(func() shownQuery { return shownQuery{shown.Get(), s.Query.Get()} }, func(v, _ shownQuery) {
		keep := v.q == lastQuery && indexOf(s.Chosen.Peek()) >= 0
		lastQuery = v.q
		if !keep {
			id := ""
			if len(v.rows) > 0 {
				id = v.rows[0].ID
			}
			s.Chosen.Set(id)
		}
	}, nil)

	field := ui.SearchField(s.Query).
		Placeholder(opts.Placeholder).
		OnSubmit(func() { pick(s.Chosen.Peek()) }).
		Label(opts.Label).
		Key("command-palette-input").
		Style(
			style.Width(style.Fill),
			style.MinHeight(46),
			style.Padding(theme.Space3, theme.Space8, theme.Space3, theme.Space9),
			style.Radius(0),
			style.Background(style.Transparent),
			style.BorderWidth(0, 0, 1, 0),
			style.BorderColor(style.Palette.Border),
			style.Hover(style.BorderColor(style.Palette.Border)),
			style.Focused(style.BorderColor(style.Palette.Border)),
			style.FontSize(opts.TextSize),
		)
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
			step(paletteRows)
		case ui.KeyPageUp:
			step(-paletteRows)
		case ui.KeyEscape:
			s.Open.Set(false)
		case ui.KeyBackspace:
			if opts.OnBack == nil || s.Query.Peek() != "" {
				return false
			}
			opts.OnBack()
		default:
			return false
		}
		return true
	})

	ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
		ui.Box().Style(
			style.Width(style.Fill),
			style.Height(paletteListHeight),
		).Children(func() {
			ui.Dynamic(func() {
				q := s.Query.Get()
				if q == "" {
					EmptyState(EmptyStateSpec{Size: EmptyMenu, Kind: EmptyAllDone, Title: opts.Empty()})
					return
				}
				desc := ""
				if opts.EmptyDesc != nil {
					desc = opts.EmptyDesc()
				}
				NoResults(NoResultsSpec{
					Key:         "palette-no-results",
					Title:       opts.Empty(),
					Description: desc,
					ClearKey:    "palette-clear-search",
					OnClear:     func() { s.Query.Set("") },
				})
			})
		})
	}, func() {
		list = ui.List(shown, func(it PaletteItem) string { return it.ID }, func(it PaletteItem, row ui.ListRow) {
			row.Element().OnClick(func() { pick(it.ID) })
			if it.Icon != nil {
				ui.Box().Style(style.Height(paletteRowHeight-16), style.Align(style.Center), style.NoShrink(true)).Children(it.Icon)
			}
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.SpaceHalf), style.Justify(style.Center)).Children(func() {
				ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.MinWidth(0)).Children(func() {
					CutTip(ui.Text(it.Title).Style(style.FontSize(opts.TextSize), style.FontWeight(theme.WeightMedium), style.SingleLine(true), style.MinWidth(0)))
					if it.Mark != nil {
						it.Mark()
					}
				})
				if it.Detail != nil {
					ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.MinWidth(0)).Children(it.Detail)
				}
			})
			if it.Trailing != nil {
				ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.NoShrink(true)).Children(func() { it.Trailing(row) })
			}
		}).
			Select(s.Chosen).
			SelectionColor(theme.SelectedBg).
			SelectionTextColor(style.Palette.Text).
			KeepFocus().
			RowHeight(paletteRowHeight).
			RowLabel(func(it PaletteItem) string { return it.Title }).
			RowStyle(style.Of(
				style.Direction(style.Horizontal),
				style.Align(style.Center),
				style.Gap(theme.Space2),
				style.Padding(0, theme.Space3),
				style.Radius(theme.RadiusMD),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(theme.HoverBg)),
			))
		list.Key("command-palette-list").Label(opts.Label).Style(
			style.Height(paletteListHeight),
			style.MinHeight(0),
			style.Padding(theme.Space1),
			style.Gap(theme.SpaceHalf),
		)
	})

	ui.Row().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2, theme.Space4),
		style.Gap(theme.Space3),
		style.Align(style.Center),
		style.Background(theme.HoverBg),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(style.Palette.Border),
	).Children(func() {
		paletteHint(locales.PaletteNavigate(), "↑", "↓")
		paletteHint(locales.PaletteSelect(), "Enter")
		paletteHint(locales.CommonClose(), "Esc")
	})
}

func paletteHint(label string, keys ...string) {
	ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center)).Children(func() {
		for _, k := range keys {
			ui.Box().Style(
				style.MinWidth(18),
				style.Height(18),
				style.Padding(0, theme.Space1),
				style.Radius(theme.RadiusXS),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Background(style.Palette.Border),
			).Children(func() {
				ui.Text(k).Style(theme.Text(theme.TextSM), style.FontWeight(theme.WeightMedium))
			})
		}
		ui.Text(label).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
	})
}
