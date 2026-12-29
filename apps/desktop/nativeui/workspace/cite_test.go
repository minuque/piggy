package workspace

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type cited struct {
	quote session.CodeQuote
	dest  kit.CiteDest
}

func citeWorkspace(t *testing.T, tab Tab) (*State, *ui.Tester, *[]cited) {
	t.Helper()
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Cwd.Set("/w/piggy")
	st.Open.Set(true)
	st.ActiveTab.Set(tab)
	st.GitRepo.Set(true)
	var got []cited
	actions := Actions{
		CiteCode: func(q session.CodeQuote, d kit.CiteDest) { got = append(got, cited{q, d}) },
		Side:     kit.SideCite{Available: func() bool { return true }},
	}
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { Body(ts, st, hub, actions) }, 1200, 800)
	t.Cleanup(tt.Close)
	return st, tt, &got
}

func openDiff(st *State, tt *ui.Tester) *editor.DiffState {
	st.GitDiff.Set(&gateway.GitDiff{Branch: "main", Files: []gateway.GitDiffFile{{Path: "a.txt"}}})
	key := st.gitFileCacheKey("/w/piggy", "", "", "a.txt")
	st.gitFiles[key] = &gitFileEntry{resp: &gateway.GitFileDiffResponse{OldContent: "one\ntwo\n", NewContent: "one\nTWO\nthree\n"}}
	st.GitExpanded.Peek().Add("a.txt")
	st.GitFileCacheRev.Set(st.GitFileCacheRev.Peek() + 1)
	tt.Advance(time.Second)
	return st.gitFiles[key].diff
}

func TestDiffLineCommentSubmitsAndStays(t *testing.T) {
	st, tt, got := citeWorkspace(t, TabGit)
	d := openDiff(st, tt)
	if d == nil || !d.LineSelection {
		t.Fatal("the diff must take line selections")
	}
	d.OnGutterButton(editor.DiffLineRange{Side: editor.DiffNew, Start: 1, End: 1})
	tt.Advance(time.Second)
	if _, ok := tt.Find(locales.LineCommentPlaceholder()); !ok {
		t.Fatal("the gutter button must open a comment under the line")
	}
	tt.Type("改一下")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Advance(time.Second)
	if len(*got) != 1 {
		t.Fatalf("cited %d times", len(*got))
	}
	q := (*got)[0].quote
	if q.Path != "a.txt" || q.StartLine != 2 || q.EndLine != 2 || q.Text != "TWO" || q.DiffSide != "new" || q.Comment != "改一下" || (*got)[0].dest.Side {
		t.Fatalf("quote = %+v", (*got)[0])
	}
	if !tt.HasText("改一下") || st.draft != nil {
		t.Fatal("the submitted comment must stay under its line")
	}
	if err := tt.Click(locales.LineCommentDelete()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if len(st.comments) != 0 {
		t.Fatal("delete must drop the comment")
	}
}

func TestDiffLineCommentEscapeCancels(t *testing.T) {
	st, tt, got := citeWorkspace(t, TabGit)
	d := openDiff(st, tt)
	d.OnGutterButton(editor.DiffLineRange{Side: editor.DiffOld, Start: 1, End: 1})
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.draft != nil || len(*got) != 0 {
		t.Fatal("escape must cancel the draft")
	}
}

func TestDiffSelectionCites(t *testing.T) {
	st, tt, got := citeWorkspace(t, TabGit)
	d := openDiff(st, tt)
	r := editor.DiffLineRange{Side: editor.DiffOld, Start: 0, End: 1}
	d.SetSelectedLines(r, true)
	d.OnLineSelection(r)
	tt.Advance(time.Second)
	if err := tt.Click(locales.CiteChat()); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(locales.SideChat()); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 2 {
		t.Fatalf("cited %d times", len(*got))
	}
	q := (*got)[0].quote
	if q.StartLine != 1 || q.EndLine != 2 || q.Text != "one\ntwo" || q.DiffSide != "old" || !(*got)[1].dest.Side {
		t.Fatalf("quotes = %+v", *got)
	}
}

func TestFileSelectionBecomesCodeQuote(t *testing.T) {
	st, tt, got := citeWorkspace(t, TabFiles)
	st.FileSelectedPath.Set("a.go")
	st.File.Path.Set("a.go")
	st.File.DisplayPath.Set("a.go")
	st.File.SetText("first\nsecond\nthird\n")
	tt.Advance(time.Second)
	if _, ok := tt.Find(locales.CiteChat()); ok {
		t.Fatal("no selection, no cite actions")
	}
	st.File.CurrentEditor().Select(6, 13)
	tt.Frame()
	tt.Advance(time.Second)
	if err := tt.Click(locales.CiteChat()); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 {
		t.Fatalf("cited %d times", len(*got))
	}
	q := (*got)[0].quote
	if q.Path != "a.go" || q.StartLine != 2 || q.EndLine != 2 || q.Text != "second\n" || q.DiffSide != "" {
		t.Fatalf("quote = %+v", q)
	}
}
