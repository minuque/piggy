package dailynotes

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/richtext"
)

func merged(t *testing.T, base, ours, theirs string) (*richtext.Document, bool) {
	t.Helper()
	doc := richtext.NewDocument(parse(ours))
	return doc, mergeInto(doc, parse(base), parse(theirs))
}

func TestMergeKeepsBothSides(t *testing.T) {
	for name, c := range map[string]struct {
		base, ours, theirs, want string
		conflict                 bool
	}{
		"agent appends":           {"a\n\nb", "a\n\nb mine", "a\n\nb\n\nc", "a\n\nb mine\n\nc", false},
		"both append":             {"a", "a\n\nmine", "a\n\ntheirs", "a\n\nmine\n\ntheirs", false},
		"other paragraph changed": {"a\n\nb\n\nc", "a\n\nb\n\nc+", "A\n\nb\n\nc", "A\n\nb\n\nc+", false},
		"neighbours changed":      {"a\n\nb", "a+\n\nb", "a\n\nB", "a+\n\nB", false},
		"same change":             {"a\n\nb", "a\n\nB", "a\n\nB", "a\n\nB", false},
		"same paragraph":          {"a\n\nb\n\nc", "a\n\nmine\n\nc", "a\n\ntheirs\n\nc", "a\n\nmine\n\ntheirs\n\nc", true},
		"deleted what I edited":   {"a\n\nb", "a\n\nb+", "a", "a\n\nb+", false},
		"deleted elsewhere":       {"a\n\nb\n\nc", "a\n\nb\n\nc+", "b\n\nc", "b\n\nc+", false},
		"deleted the last":        {"a\n\nb", "a+\n\nb", "a", "a+", false},
		"todo toggled":            {"- [ ] x\n- [ ] y\n\nz", "- [ ] x\n- [ ] y\n\nz+", "- [x] x\n- [ ] y\n\nz", "- [x] x\n- [ ] y\n\nz+", false},
		"todos after heading":     {"# T", "# T", "# T\n\n- [ ] x\n- [ ] y", "# T\n\n- [ ] x\n- [ ] y", false},
		"before the first":        {"- [ ] x", "- [ ] x", "# T\n\n- [ ] x", "# T\n\n- [ ] x", false},
		"into an empty note":      {"", "", "# T\n\nx", "# T\n\nx", false},
		"emptied":                 {"# T\n\nx", "# T\n\nx", "", "", false},
		"code between paragraphs": {"a\n\nb", "a\n\nb", "a\n\n```go\nx := 1\n\ny := 2\n```\n\nb", "a\n\n```go\nx := 1\n\ny := 2\n```\n\nb", false},
	} {
		doc, conflict := merged(t, c.base, c.ours, c.theirs)
		if got := strings.TrimSpace(doc.Text().Markdown()); got != c.want || conflict != c.conflict {
			t.Errorf("%s: got %q conflict=%v, want %q conflict=%v", name, got, conflict, c.want, c.conflict)
		}
	}
}

func TestMergeKeepsCaretAndUndo(t *testing.T) {
	base := "# 今天\n\n第一段\n\n正在写"
	doc := richtext.NewDocument(parse(base))
	doc.InsertText("的这句")
	caret := func() string {
		at, end := doc.Selection()
		if at != end {
			t.Fatalf("selection %d-%d", at, end)
		}
		start, _ := doc.Text().ParagraphRange(at)
		return doc.Text().Slice(start, at).PlainText()
	}
	mergeInto(doc, parse(base), parse("# 今天\n\n远端加的\n\n第一段改了\n\n正在写\n\n- [ ] 末尾"))
	if got := caret(); got != "正在写的这句" {
		t.Fatalf("caret moved: %q", got)
	}
	doc.InsertText("+")
	want := "# 今天\n\n远端加的\n\n第一段改了\n\n正在写的这句+\n\n- [ ] 末尾"
	if got := doc.Text().Markdown(); strings.TrimSpace(got) != want {
		t.Fatalf("got %q", got)
	}
	doc.Undo()
	doc.Undo()
	if got := doc.Text().PlainText(); !strings.Contains(got, "正在写的这句") || strings.Contains(got, "远端") {
		t.Fatalf("undoing the merge must keep what was typed: %q", got)
	}
	doc.Undo()
	if got := doc.Text().Markdown(); strings.TrimSpace(got) != base {
		t.Fatalf("the undo history was lost: %q", got)
	}
}

func TestMergeMovesCaretInsideAChangedParagraph(t *testing.T) {
	base := "甲乙丙\n\n尾"
	doc := richtext.NewDocument(parse(base))
	doc.SetSelection(2, 2)
	mergeInto(doc, parse(base), parse("前缀甲乙丙\n\n尾"))
	if at, _ := doc.Selection(); at != 4 {
		t.Fatalf("caret at %d", at)
	}
}

func TestDiffIsAlwaysAValidScript(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	random := func() []string {
		out := make([]string, rng.Intn(14))
		for i := range out {
			out[i] = fmt.Sprint(rng.Intn(5))
		}
		return out
	}
	for range 5000 {
		a, b := random(), random()
		var got []string
		at := 0
		for _, h := range diff(a, b) {
			got = append(got, a[at:h.a0]...)
			got = append(got, b[h.b0:h.b1]...)
			at = h.a1
		}
		if got = append(got, a[at:]...); !slices.Equal(got, b) {
			t.Fatalf("%v → %v gave %v", a, b, got)
		}
		out := slices.Clone(a)
		for _, c := range slices.Backward(rebase(a, a, b)) {
			out = slices.Replace(out, c.at, c.end, b[c.from:c.to]...)
		}
		if !slices.Equal(out, b) {
			t.Fatalf("rebase %v → %v gave %v", a, b, out)
		}
	}
}

func TestComposeKeepsUntouchedSource(t *testing.T) {
	source := "---\ntags: [x]\n---\n\n* 星号\n* 列表\n\n<!-- 留言 -->\n\n---\n\n正文\n"
	doc := richtext.NewDocument(parse(source))
	if got := compose(source, doc.Text()); got != source {
		t.Fatalf("opening rewrote the note: %q", got)
	}
	doc.InsertText("，续写")
	want := strings.Replace(source, "正文", "正文，续写", 1)
	if got := compose(source, doc.Text()); got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
	if got := compose("", richtext.NewDocument(parse("")).Text()); got != "" {
		t.Fatalf("an empty note became %q", got)
	}
	if got := compose("旧\n", richtext.NewDocument(parse("")).Text()); got != "" {
		t.Fatalf("clearing left %q", got)
	}
}
