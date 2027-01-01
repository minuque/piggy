package kit

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/minuque/piggy/apps/desktop/locales"
)

const sampleTable = "| 工具 | 说明 |\n| :--- | ---: |\n| `a\\|b` | **粗**, \"引号\" |\n"

func sampleData(t *testing.T, source string) tableData {
	d := parser.Parse(source)
	for i := range d.Len() {
		if d.Block(i).Kind == parser.Table {
			return readTable(d, i)
		}
	}
	t.Fatal("no table")
	return tableData{}
}

func TestTableCopiesAsMarkdownCSVAndHTML(t *testing.T) {
	data := sampleData(t, "> "+strings.ReplaceAll(strings.TrimSpace(sampleTable), "\n", "\n> "))
	if got := data.markdown(); got != sampleTable {
		t.Errorf("markdown = %q, want %q", got, sampleTable)
	}
	if got, want := data.separated(','), "工具,说明\na|b,\"粗, \"\"引号\"\"\"\n"; got != want {
		t.Errorf("csv = %q, want %q", got, want)
	}
	if got := data.html(); !strings.Contains(got, "<th>工具</th>") || !strings.Contains(got, "<td>粗, &#34;引号&#34;</td>") {
		t.Errorf("html = %q", got)
	}
}

func TestEveryTableOffersCopyAndFullscreen(t *testing.T) {
	stream := ui.NewSignal(sampleTable)
	done := ui.NewSignal(false)
	opts := TableTools(&markdown.Options{})
	tt := ui.NewTester(func() { markdown.Stream(stream, done, opts) }, 500, 300)
	defer tt.Close()
	done.Set(true)
	tt.Advance(2 * time.Second)
	for _, label := range []string{locales.TableCopy(), locales.TableFullscreen()} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("finished table has no %q in %q", label, tt.Texts())
		}
	}
	if err := tt.Click(locales.TableFullscreen()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(locales.TableTitle()) {
		t.Errorf("fullscreen did not open: %q", tt.Texts())
	}
}

func TestTableToolsSitOnTheTableCorner(t *testing.T) {
	wide := "| The first very long header | The second very long header | The third very long header | The fourth very long header | 末列 |\n| - | - | - | - | - |\n| a | b | c | d | e |\n"
	for name, c := range map[string]struct {
		source, lastHeader string
	}{"narrow": {sampleTable, "说明"}, "wide": {wide, "末列"}} {
		opts := TableTools(&markdown.Options{})
		tt := ui.NewTester(func() { markdown.View(c.source, opts) }, 500, 300)
		tools, ok := tt.Find(locales.TableFullscreen())
		if !ok {
			t.Fatalf("%s: no tools in %q", name, tt.Texts())
		}
		edge := float32(500)
		if name == "narrow" {
			cell, ok := tt.Find(c.lastHeader)
			if !ok {
				t.Fatalf("%s: no header cell in %q", name, tt.Texts())
			}
			edge = cell.X + cell.W
		}
		if gap := edge - (tools.X + tools.W); gap < 0 || gap > 16 {
			t.Errorf("%s table: tools end %.0f from the corner", name, gap)
		}
		tt.Close()
	}
}

func TestFullScreenTableScrollsUnderItsHeader(t *testing.T) {
	data := sampleData(t, "| 维度 | 说明 |\n| - | - |\n"+strings.Repeat("| 历史 | 这是一段很长很长的说明文字，用来把这一列撑开，让它占满剩下的宽度 |\n", 60)+"| 末行 | 到底了 |\n")
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { viewFullTable(&markdown.Options{}, data) })
	}, 1000, 600)
	defer tt.Close()
	tt.Advance(time.Second)
	before, ok := tt.Find("维度")
	if !ok {
		t.Fatalf("no header in %q", tt.Texts())
	}
	for range 40 {
		tt.Scroll(ui.Point{X: 500, Y: 400}, 0, 400)
		tt.Advance(100 * time.Millisecond)
	}
	if end, ok := tt.Find("到底了"); !ok || end.Y > 600 {
		t.Fatalf("last row is out of reach: %+v %v", end, ok)
	}
	if after, _ := tt.Find("维度"); after != before {
		t.Fatalf("header moved from %+v to %+v", before, after)
	}
}

func TestFullScreenTableKeepsTheColumnAlignment(t *testing.T) {
	body := func(rule string) []byte {
		data := sampleData(t, "| 文件数 | 说明 |\n| "+rule+" | - |\n| 9 | 说明 |\n")
		tt := ui.NewTester(func() { viewFullTable(&markdown.Options{}, data) }, 600, 200)
		defer tt.Close()
		tt.Advance(time.Second)
		img := tt.Image()
		return bytes.Clone(img.Pix[img.PixOffset(0, tableHeadHeight+1):])
	}
	if bytes.Equal(body("-"), body("-:")) {
		t.Fatal("full screen cells must align as the table in the message does")
	}
}
