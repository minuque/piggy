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
	return doc, mergeInto(doc, newRevision(parse(base)), newRevision(parse(theirs)))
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
	mergeInto(doc, newRevision(parse(base)), newRevision(parse("# 今天\n\n远端加的\n\n第一段改了\n\n正在写\n\n- [ ] 末尾")))
	if got := caret(); got != "正在写的这句" {
		t.Fatalf("caret moved: %q", got)
	}
	doc.InsertText("+")
	want := "# 今天\n\n远端加的\n\n第一段改了\n\n正在写的这句+\n\n- [ ] 末尾"
	if got := doc.Text().Markdown(); strings.TrimSpace(got) != want {
		t.Fatalf("got %q", got)
	}
	for _, step := range []struct {
		run  func()
		want string
	}{{doc.Undo, "正在写的这句"}, {doc.Undo, "正在写"}, {doc.Undo, "正在写"}, {doc.Redo, "正在写的这句"}, {doc.Redo, "正在写的这句+"}} {
		step.run()
		want := "# 今天\n\n远端加的\n\n第一段改了\n\n" + step.want + "\n\n- [ ] 末尾"
		if got := strings.TrimSpace(doc.Text().Markdown()); got != want || caret() != step.want {
			t.Fatalf("got %q caret after %q, want %q", got, caret(), want)
		}
	}
}

func sameText(a, b richtext.Text) bool {
	return slices.EqualFunc(paragraphs(a), paragraphs(b), sameParagraph)
}

func markdownOf(doc *richtext.Document) string { return strings.TrimSpace(doc.Text().Markdown()) }

func TestUndoNeverTakesBackTheirWriting(t *testing.T) {
	doc := richtext.NewDocument(parse("甲\n\n乙"))
	doc.InsertText("一")
	doc.BreakUndoCoalescing()
	saved := doc.Text()
	doc.InsertText("二")
	doc.BreakUndoCoalescing()
	doc.InsertText("三")
	doc.Undo()
	if conflict := mergeInto(doc, newRevision(saved), newRevision(parse("甲改\n\n乙一\n\n代理"))); conflict {
		t.Fatal("different paragraphs do not conflict")
	}
	at := func(step, want string) {
		t.Helper()
		if got := markdownOf(doc); got != want {
			t.Fatalf("%s: got %q, want %q", step, got, want)
		}
	}
	at("merged", "甲改\n\n乙一二\n\n代理")
	doc.Undo()
	at("undo unsaved", "甲改\n\n乙一\n\n代理")
	doc.Undo()
	at("undo saved", "甲改\n\n乙\n\n代理")
	if doc.CanUndo() {
		t.Fatal("the merge must not be a step of undo")
	}
	for range 3 {
		doc.Redo()
	}
	at("redo", "甲改\n\n乙一二三\n\n代理")
	if doc.CanRedo() {
		t.Fatal("an extra step was left to redo")
	}
}

func TestUndoAfterAConflictKeepsTheirParagraph(t *testing.T) {
	doc := richtext.NewDocument(parse("甲"))
	doc.InsertText("一")
	doc.BreakUndoCoalescing()
	saved := doc.Text()
	doc.InsertText("我的")
	if !mergeInto(doc, newRevision(saved), newRevision(parse("甲一它的"))) || markdownOf(doc) != "甲一我的\n\n甲一它的" {
		t.Fatalf("got %q", markdownOf(doc))
	}
	for doc.CanUndo() {
		doc.Undo()
		if got := markdownOf(doc); got != "甲一它的" {
			t.Fatalf("undo gave %q", got)
		}
	}
	doc.Redo()
	if got := markdownOf(doc); got != "甲一我的\n\n甲一它的" {
		t.Fatalf("redo gave %q", got)
	}
}

func TestReplayedHistoryIsExact(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	words := []string{"甲", "b ", " ", "\n", "丙丁\n", "**", "x\n\ny"}
	for round := range 300 {
		doc := richtext.NewDocument(parse("# 题\n\n- [ ] 一\n- [x] 二\n\n正文 **粗** 尾\n\n```\nx\n```\n\n末"))
		saved, savedAt := doc.Text(), rng.Intn(12)
		for i := range 12 {
			n := doc.Text().Len()
			doc.SetSelection(rng.Intn(n+1), rng.Intn(n+1))
			switch rng.Intn(5) {
			case 0:
				doc.ToggleBold()
			case 1:
				doc.ToggleList(richtext.Bullets)
			case 2:
				doc.InsertText("")
			default:
				doc.InsertText(words[rng.Intn(len(words))])
			}
			if i == savedAt {
				saved = doc.Text()
			}
		}
		for range rng.Intn(5) {
			doc.Undo()
		}
		walk := func(step func(), can func() bool) (texts []richtext.Text) {
			for can() {
				step()
				texts = append(texts, doc.Text())
			}
			return texts
		}
		now, sel := doc.Text(), selectionOf(doc)
		history, current := editHistory(doc)
		replayHistory(doc, history, current)
		if !sameText(doc.Text(), now) || selectionOf(doc) != sel {
			t.Fatalf("round %d: the text or the selection changed", round)
		}
		var back, ahead []richtext.Text
		for i, r := range history[1:] {
			switch from := history[i].text; {
			case sameText(from, r.text):
			case i < current:
				back = append(back, from)
			default:
				ahead = append(ahead, r.text)
			}
		}
		slices.Reverse(back)
		redone := walk(doc.Redo, doc.CanRedo)
		for range redone {
			doc.Undo()
		}
		if undone := walk(doc.Undo, doc.CanUndo); !slices.EqualFunc(undone, back, sameText) || !slices.EqualFunc(redone, ahead, sameText) {
			t.Fatalf("round %d: %d steps of undo, want %d; %d of redo, want %d", round, len(undone), len(back), len(redone), len(ahead))
		}
		walk(doc.Redo, doc.CanRedo)

		theirs := saved.Replace(saved.Len(), saved.Len(), richtext.NewText("\n代理写的"))
		mergeInto(doc, newRevision(saved), newRevision(theirs))
		walk(doc.Undo, doc.CanUndo)
		if !strings.Contains(doc.Text().PlainText(), "代理写的") {
			t.Fatalf("round %d: undo took their paragraph: %q", round, doc.Text().Markdown())
		}
		walk(doc.Redo, doc.CanRedo)
		if !strings.Contains(doc.Text().PlainText(), "代理写的") {
			t.Fatalf("round %d: redo lost their paragraph: %q", round, doc.Text().Markdown())
		}
	}
}

func TestMergeMovesCaretInsideAChangedParagraph(t *testing.T) {
	base := "甲乙丙\n\n尾"
	doc := richtext.NewDocument(parse(base))
	doc.SetSelection(2, 2)
	mergeInto(doc, newRevision(parse(base)), newRevision(parse("前缀甲乙丙\n\n尾")))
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
