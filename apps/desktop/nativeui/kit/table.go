package kit

import (
	"encoding/csv"
	"html"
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
		ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Scroll), style.Padding(theme.Space4)).Children(func() {
			markdown.View(source, theme.NestedMarkdownOptions(opts, false))
		})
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
