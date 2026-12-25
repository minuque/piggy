package workspace

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func outline(nodes []*GitTreeNode, depth int) []string {
	var out []string
	for _, n := range nodes {
		out = append(out, strings.Repeat(" ", depth)+n.Name+"="+n.Key)
		out = append(out, outline(n.Children, depth+1)...)
	}
	return out
}

func TestGitTreeCompactsWhatTheQueryLeaves(t *testing.T) {
	diff := &gateway.GitDiff{}
	for _, p := range []string{"README.md", "apps/web/src/b.ts", "apps/web/src/A.ts", "apps/web/test/c.ts", "Zed/one.go", `win\dir\x.go`} {
		diff.Files = append(diff.Files, gateway.GitDiffFile{Path: p})
	}
	x := newGitIndex(diff)
	for query, want := range map[string][]string{
		"": {
			"apps/web=d:apps/web", " src=d:apps/web/src", "  A.ts=f:apps/web/src/A.ts", "  b.ts=f:apps/web/src/b.ts", " test=d:apps/web/test", "  c.ts=f:apps/web/test/c.ts",
			"win/dir=d:win/dir", ` x.go=f:win\dir\x.go`, "Zed=d:Zed", " one.go=f:Zed/one.go", "README.md=f:README.md",
		},
		" SRC ":  {"apps/web/src=d:apps/web/src", " A.ts=f:apps/web/src/A.ts", " b.ts=f:apps/web/src/b.ts"},
		"readme": {"README.md=f:README.md"},
		"none":   nil,
	} {
		if got := outline(x.roots(query), 0); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", query, got, want)
		}
	}
	if got := x.files("src"); len(got) != 2 || got[0].Path != "apps/web/src/b.ts" {
		t.Errorf("files keep the diff's order: %+v", got)
	}
}

func openWorkspace(t *testing.T, tab Tab) (*State, *ui.Tester) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.Cwd.Set("/w/piggy")
	st.Open.Set(true)
	st.ActiveTab.Set(tab)
	st.GitRepo.Set(true)
	ts := theme.NewThemeState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	tt := ui.NewTester(func() { Body(ts, st, hub, Actions{}) }, 1200, 800)
	tt.Advance(time.Second)
	return st, tt
}

func TestFileRailFollowsItsSignals(t *testing.T) {
	st, tt := openWorkspace(t, TabFiles)
	show := func(step, want string, visible bool) {
		t.Helper()
		tt.Advance(time.Second)
		if got := strings.Contains(strings.Join(tt.Texts(), "\n"), want); got != visible {
			t.Fatalf("%s: %q visible=%v, want %v", step, want, got, visible)
		}
	}
	bump := func() { st.FileTreeRev.Set(st.FileTreeRev.Peek() + 1) }
	st.setDir(".", []gateway.DirectoryEntry{{Name: "src", Kind: "directory"}, {Name: "go.mod", Kind: "file"}})
	bump()
	show("root loaded", "go.mod", true)
	st.FileTreeExpanded.Peek().Add("src")
	show("expanded before loading", "main.go", false)
	st.setDir("src", []gateway.DirectoryEntry{{Name: "main.go", Kind: "file"}})
	bump()
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "main.go") {
		t.Fatal("first async expand should render child row on the first frame without waiting")
	}
	show("directory loaded", "main.go", true)
	st.FileTreeExpanded.Set(ui.NewSet[string]())
	show("expansion replaced", "main.go", false)
	st.FileFilter.Set("util")
	show("searching", "go.mod", false)
	st.FileFilterEntries.Set([]gateway.FileSearchEntry{{Path: "lib/util.go", Kind: "file"}})
	show("results arrive", "util.go", true)
}

func TestGitRailFollowsItsSignals(t *testing.T) {
	st, tt := openWorkspace(t, TabGit)
	diff := &gateway.GitDiff{Files: []gateway.GitDiffFile{{Path: "lib/alpha.go"}, {Path: "beta.go"}}}
	st.seedGitTreeExpansion(diff)
	st.GitDiff.Set(diff)
	tt.Advance(time.Second)
	if text := strings.Join(tt.Texts(), "\n"); strings.Count(text, "alpha.go") < 2 {
		t.Fatalf("tree and feed should both show the file: %q", text)
	}
	st.GitSearchQuery.Set("beta")
	tt.Advance(time.Second)
	if text := strings.Join(tt.Texts(), "\n"); strings.Contains(text, "alpha.go") || strings.Count(text, "beta.go") < 2 {
		t.Fatalf("tree and feed should both filter: %q", text)
	}
	next := &gateway.GitDiff{Files: []gateway.GitDiffFile{{Path: "beta2.go"}}}
	st.GitDiff.Set(next)
	tt.Advance(time.Second)
	if text := strings.Join(tt.Texts(), "\n"); strings.Count(text, "beta2.go") < 2 {
		t.Fatalf("tree and feed should both follow a new diff: %q", text)
	}
}
