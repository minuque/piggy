package kit

import (
	"strings"
	"testing"
	"time"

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
