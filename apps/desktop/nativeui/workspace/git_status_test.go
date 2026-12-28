package workspace

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestDecorationMarksFilesAndEveryParentFolder(t *testing.T) {
	d := decorationOf(&gateway.GitDiff{Files: []gateway.GitDiffFile{
		{Path: "a/b/new.go", Untracked: true},
		{Path: "a/old.go"},
		{Path: "c/only.go", Untracked: true},
	}})
	for path, want := range map[string]gitStatus{"a/b/new.go": gitUntracked, "a/old.go": gitModified, "x.go": gitClean} {
		if d.files[path] != want {
			t.Errorf("file %q = %v, want %v", path, d.files[path], want)
		}
	}
	for dir, want := range map[string]gitStatus{"a": gitModified, "a/b": gitUntracked, "c": gitUntracked, ".": gitClean} {
		if d.dirs[dir] != want {
			t.Errorf("dir %q = %v, want %v", dir, d.dirs[dir], want)
		}
	}
}

func TestToggleAllGitFilesExpandsUntilEveryShownCardIsOpen(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.GitDiff.Set(&gateway.GitDiff{Files: []gateway.GitDiffFile{{Path: "a.go"}, {Path: "b.go"}, {Path: "c.txt"}}})
	st.GitSearchQuery.Set(".go")
	st.GitExpanded.Peek().Add("a.go")
	if st.allGitFilesExpanded() {
		t.Fatal("one card is still closed")
	}
	st.ToggleAllGitFiles(nil)
	exp := st.GitExpanded.Peek()
	if !exp.PeekHas("b.go") || exp.PeekHas("c.txt") || !st.allGitFilesExpanded() {
		t.Fatal("expanding covers exactly the filtered files")
	}
	st.ToggleAllGitFiles(nil)
	if st.GitExpanded.Peek().PeekHas("a.go") || st.allGitFilesExpanded() {
		t.Fatal("every card open means the next toggle folds them")
	}
}

func TestGitSearchOpensOnDemandAndPullsOutTheTree(t *testing.T) {
	st, tt, _ := citeWorkspace(t, TabGit)
	openDiff(st, tt)
	field := func() bool {
		_, ok := tt.Find(locales.WorkspaceSearch())
		return ok
	}
	if field() {
		t.Fatal("the search field starts folded away")
	}
	st.TreeOpen.Set(false)
	st.toggleGitSearch()
	tt.Advance(time.Second)
	if !st.TreeOpen.Peek() || !field() {
		t.Fatal("searching must unfold the tree and show the field")
	}
	tt.Type("zz")
	tt.Advance(time.Second)
	if st.GitSearchQuery.Peek() != "zz" {
		t.Fatalf("the field takes focus, query = %q", st.GitSearchQuery.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.GitSearchQuery.Peek() != "" || !field() {
		t.Fatal("the first Escape only clears")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if field() {
		t.Fatal("Escape on an empty field folds it")
	}
}
