package genui

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	tableCollapsedRows         = 10
	tableColumnWidth   float32 = 96
)

type tableColumn struct {
	Label string `json:"label"`
	Align string `json:"align"`
}

type tableProps struct {
	Columns []tableColumn `json:"columns"`
	Rows    [][]any       `json:"rows"`
}

func (p tableProps) check() error {
	if len(p.Columns) == 0 {
		return errors.New("columns is empty")
	}
	return nil
}

func (p tableProps) cell(row, col int) any {
	if col >= len(p.Rows[row]) {
		return nil
	}
	return p.Rows[row][col]
}

func (p tableProps) numeric(col int) bool {
	found := false
	for row := range p.Rows {
		switch p.cell(row, col).(type) {
		case json.Number:
			found = true
		case nil:
		default:
			return false
		}
	}
	return found
}

func (p tableProps) align(col int) style.Alignment {
	if align := p.Columns[col].Align; align == "end" || align == "" && p.numeric(col) {
		return style.End
	}
	return style.Start
}

func cellRank(v any) int {
	switch v.(type) {
	case json.Number:
		return 0
	case string:
		return 1
	case bool:
		return 2
	}
	return 3
}

func compareCells(a, b any) int {
	if order := cmp.Compare(cellRank(a), cellRank(b)); order != 0 {
		return order
	}
	switch x := a.(type) {
	case json.Number:
		left, _ := x.Float64()
		right, _ := b.(json.Number).Float64()
		return cmp.Compare(left, right)
	case string:
		return strings.Compare(strings.ToLower(x), strings.ToLower(b.(string)))
	case bool:
		switch y := b.(bool); {
		case x == y:
			return 0
		case x:
			return -1
		}
		return 1
	}
	return 0
}

func (p tableProps) sorted(order ui.SortOrder) []int {
	rows := make([]int, len(p.Rows))
	for i := range rows {
		rows[i] = i
	}
	col, err := strconv.Atoi(order.Column)
	if err != nil || col < 0 || col >= len(p.Columns) {
		return rows
	}
	slices.SortStableFunc(rows, func(a, b int) int {
		x, y := p.cell(a, col), p.cell(b, col)
		if x == nil || y == nil || !order.Descending {
			return compareCells(x, y)
		}
		return compareCells(y, x)
	})
	return rows
}

func viewTable(c Context, p tableProps) {
	order := Local(c, "sort", func() *ui.Signal[ui.SortOrder] { return ui.NewSignal(ui.SortOrder{}) })
	widths := Local(c, "columns", func() *ui.Signal[ui.TableLayout] {
		return ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	})
	expanded := Local(c, "expanded", func() *ui.Signal[bool] { return ui.NewSignal(false) })
	holdOnChange(c, order.Get)
	holdOnChange(c, expanded.Get)

	rows := ui.NewMemoFunc(func() []int {
		all := p.sorted(order.Get())
		if len(all) > tableCollapsedRows && !expanded.Get() {
			return all[:tableCollapsedRows]
		}
		return all
	}, slices.Equal)
	columns := make([]ui.TableColumn, len(p.Columns))
	for i, col := range p.Columns {
		columns[i] = ui.TableColumn{
			ID:       strconv.Itoa(i),
			Title:    col.Label,
			MinWidth: c.Theme.FontPx(tableColumnWidth),
			Align:    p.align(i),
			Sortable: true,
		}
	}
	label := c.Element.Alt
	if label == "" {
		label = locales.GenuiTable()
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
		table := ui.Table(rows, func(row int) int { return row }, columns, func(row, col int) {
			viewCell(p.cell(row, col), p.align(col))
		}).RowHeight(0).Sort(order).Columns(widths)
		table.Key(c.Key("table")).Label(label).Style(style.Width(style.Fill), theme.Text(theme.TextMD), style.FontFeatures("tnum"))
		if len(p.Rows) > tableCollapsedRows {
			kit.SmallGhostButton("").Key(c.Key("rows")).
				Label(func() string { return tableToggleLabel(expanded.Get(), len(p.Rows)) }).
				Style(style.AlignSelf(style.Start)).
				OnClick(func() { expanded.Set(!expanded.Peek()) }).
				Children(func() {
					ui.Text(func() string { return tableToggleLabel(expanded.Get(), len(p.Rows)) }).Style(theme.Text(theme.TextSM))
				})
		}
	})
}

func tableToggleLabel(expanded bool, rows int) string {
	if expanded {
		return locales.UserMessageShowLess()
	}
	return locales.GenuiShowAllRows(rows)
}

func viewCell(v any, align style.Alignment) {
	switch x := v.(type) {
	case string:
		ui.Text(x).Selectable().Style(style.NoWrap(false), style.LineHeight(theme.LineCompact), style.MinWidth(0), style.TextAlign(align))
	case json.Number:
		ui.Text(x.String()).Selectable().Style(style.FontFeatures("tnum"))
	case bool:
		icon, color := "x", style.Palette.TextMuted
		if x {
			icon, color = "check", style.Palette.Success
		}
		theme.StaticIcon(icon, theme.IconMD, color).Style(theme.TextIcon(theme.TextMD)).Role(ui.RoleImage).Label(strconv.FormatBool(x))
	default:
		ui.Text("—").Style(style.TextColor(style.Palette.TextMuted))
	}
}
