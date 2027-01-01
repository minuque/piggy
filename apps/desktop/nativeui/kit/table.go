package kit

import (
	"encoding/csv"
	"html"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type tableData struct {
	align        []parser.Align
	source, text [][]string
}

func TableTools(opts *markdown.Options) *markdown.Options {
	opts.Block = func(d *parser.Document, i int) bool {
		b := d.Block(i)
		if b.Kind != parser.Table || d.Streaming() && b.Open {
			return false
		}
		viewTable(opts, readTable(d, i))
		return true
	}
	return opts
}

func readTable(d *parser.Document, i int) tableData {
	t := tableData{align: append([]parser.Align(nil), d.Block(i).Align...)}
	for row := range d.Children(i) {
		var source, text []string
		for cell := range d.Children(row) {
			c := d.Block(cell)
			source = append(source, strings.TrimSpace(d.Source()[c.Start:c.End]))
			text = append(text, parser.PlainText(d.Inlines(cell)))
		}
		t.source, t.text = append(t.source, source), append(t.text, text)
	}
	return t
}

func (t tableData) markdown() string {
	var b strings.Builder
	for i, row := range t.source {
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
		if i > 0 {
			continue
		}
		for column := range row {
			rule := "---"
			if column < len(t.align) {
				switch t.align[column] {
				case parser.AlignLeft:
					rule = ":---"
				case parser.AlignCenter:
					rule = ":---:"
				case parser.AlignRight:
					rule = "---:"
				}
			}
			b.WriteString("| " + rule + " ")
		}
		b.WriteString("|\n")
	}
	return b.String()
}

func (t tableData) separated(comma rune) string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = comma
	_ = w.WriteAll(t.text)
	return b.String()
}

func (t tableData) html() string {
	var b strings.Builder
	b.WriteString(`<meta charset="utf-8"><table>`)
	for i, row := range t.text {
		tag := "td"
		if i == 0 {
			tag = "th"
		}
		b.WriteString("<tr>")
		for _, cell := range row {
			b.WriteString("<" + tag + ">" + html.EscapeString(cell) + "</" + tag + ">")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</table>")
	return b.String()
}

var quoteMarks = strings.NewReplacer("<mark>", "", "</mark>", "")

func viewTable(opts *markdown.Options, t tableData) {
	full := ui.NewSignal(false)
	source := t.markdown()
	ui.Column().Group().Style(style.AlignSelf(style.Start), style.MaxWidth(style.Fill), style.MinWidth(0)).Children(func() {
		markdown.View(source, theme.NestedMarkdownOptions(opts, true))
		hoverTools(func() bool { return false }, func() {
			tableCopyButton(t)
			diagramButton("table-fullscreen", "maximize-2", locales.TableFullscreen, func() { full.Set(true) })
		})
	})
	Dialog(full, DialogLarge, func(ui.Element) {
		DialogHeader("table-close", func() { full.Set(false) }, func() {
			DialogTitle(locales.TableTitle()).Style(style.Grow(1))
		})
		viewFullTable(opts, t)
	})
}

const (
	tableNarrowColumn = 360
	tableWideColumn   = 240

	tableWidgetPadX = 10
	tableWidgetPadY = 6

	tableHeadHeight = 32
)

func (t tableData) columns(font float32) []ui.TableColumn {
	columns := make([]ui.TableColumn, len(t.text[0]))
	stretches := false
	for i := range columns {
		var widest float32
		for _, row := range t.text {
			if i < len(row) {
				widest = max(widest, textWidth(row[i], font))
			}
		}
		columns[i] = ui.TableColumn{ID: strconv.Itoa(i), MinWidth: tableWideColumn}
		if i < len(t.align) {
			switch t.align[i] {
			case parser.AlignCenter:
				columns[i].Align = style.Center
			case parser.AlignRight:
				columns[i].Align = style.End
			}
		}
		if widest <= tableNarrowColumn {
			columns[i].Width, columns[i].MinWidth = widest+theme.Space8, 0
			continue
		}
		stretches = true
	}
	if !stretches {
		for i := range columns {
			columns[i].MinWidth, columns[i].Width = columns[i].Width, 0
		}
	}
	return columns
}

func textWidth(s string, font float32) float32 {
	var width float32
	for _, r := range s {
		if r < 0x2E80 {
			width += font * 0.6
		} else {
			width += font
		}
	}
	return width
}

func viewFullTable(opts *markdown.Options, t tableData) {
	rows := make([]int, len(t.source)-1)
	for i := range rows {
		rows[i] = i + 1
	}
	var look markdown.Theme
	if opts.Theme != nil {
		look = *opts.Theme
	}
	if look.FontSize <= 0 {
		look.FontSize = ui.Current().Theme().FontSize
	}
	padX, padY := look.TableCellPadding[0]*look.FontSize, look.TableCellPadding[1]*look.FontSize
	align := func(column int) style.Alignment {
		if column < len(t.align) {
			switch t.align[column] {
			case parser.AlignCenter:
				return style.Center
			case parser.AlignRight:
				return style.End
			}
		}
		return style.Start
	}
	cells := theme.NestedMarkdownOptions(opts, false)
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	columnRule := func(column int) style.Attr {
		return style.Dynamic(func() style.Attr {
			last := strconv.Itoa(len(t.text[0]) - 1)
			if order := layout.Get().Order; len(order) == len(t.text[0]) {
				last = order[len(order)-1]
			}
			if strconv.Itoa(column) == last {
				return style.Of()
			}
			return style.Of(style.BorderWidth(0, 1, 0, 0), style.BorderColor(theme.BorderSubtle))
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.MinHeight(0), style.Shrink(1)).Children(func() {
		ui.Box().Style(
			style.Position(style.Absolute),
			style.Top(0),
			style.Left(0),
			style.Right(0),
			style.Height(tableHeadHeight),
			style.Background(style.Palette.Text.Alpha(0.04)),
		)
		table := ui.Table(rows, func(row int) int { return row }, t.columns(look.FontSize), func(row, column int) {
			if column >= len(t.source[row]) {
				return
			}
			ui.Box().Style(
				style.Grow(1),
				style.AlignSelf(style.Stretch),
				style.MinWidth(0),
				style.NoWrap(false),
				style.Margin(-tableWidgetPadY, -tableWidgetPadX),
				style.Padding(padY, padX),
				style.TextAlign(align(column)),
				columnRule(column),
			).Children(func() {
				source := t.source[row][column]
				if d := parser.Parse(source); d.Len() > 1 && d.Block(1).Kind != parser.Paragraph {
					ui.Text(source).Selectable()
					return
				}
				markdown.View(source, cells)
			})
		}).RowHeight(0).Columns(layout)
		table.HeaderCell(func(cell ui.Element, column int) {
			title := t.text[0][column]
			cell.Label(title).Style(style.Padding(0, padX), style.Gap(0))
			cell.Children(func() {
				ui.Text(title).Style(
					style.Font(look.Font),
					style.FontSize(look.FontSize),
					style.FontWeight(theme.WeightSemibold),
					style.TextColor(style.Palette.Text),
					style.SingleLine(true),
				).AccessHidden(true)
			})
		})
		table.Rows.RowStyle(style.Of(style.BorderWidth(0, 0, 1, 0), style.BorderColor(theme.BorderSubtle)))
		table.Label(locales.TableTitle()).Style(style.Width(style.Fill), style.MinHeight(0), style.Shrink(1))
	})
}

func tableCopyButton(t tableData) {
	c := ui.Current()
	copied := ui.NewSignal(false)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	done := func() {
		copied.Set(true)
		if cancel != nil {
			cancel()
		}
		cancel = c.After(1500*time.Millisecond, func() { copied.Set(false) })
	}
	b := ui.Button("").Key("table-copy").Label(locales.TableCopy).Tooltip(locales.TableCopy).Style(pillStyle())
	b.Menu(func(m *ui.Menu) {
		StyleMenu(m)
		MenuItem(m, locales.TableCopyMarkdown(), "copy", func() {
			mygo.Clipboard.WriteText(quoteMarks.Replace(t.markdown()))
			done()
		})
		MenuItem(m, locales.TableCopyCSV(), "copy", func() {
			mygo.Clipboard.WriteText(t.separated(','))
			done()
		})
		MenuItem(m, locales.TableCopyRich(), "copy", func() {
			_ = mygo.Clipboard.Write(transfer.New(transfer.NewItem(
				transfer.Bytes(transfer.HTML, []byte(t.html())),
				transfer.Bytes(transfer.Text, []byte(t.separated('\t'))),
			)))
			done()
		})
	})
	b.Children(func() {
		rest := func() style.Color {
			if copied.Get() {
				return style.Palette.Success
			}
			return style.Palette.TextMuted
		}
		theme.GlyphDynamic(func() string {
			if copied.Get() {
				return "check"
			}
			return "copy"
		}, theme.IconMD, rest, rest, &b)
	})
}
