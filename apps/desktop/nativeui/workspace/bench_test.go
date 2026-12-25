package workspace

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func benchWorkspace(b *testing.B, tab Tab) (*State, *session.Hub, *ui.Tester) {
	b.Helper()
	b.Setenv("PIGGY_HOME", b.TempDir())
	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Cwd.Set("/w/piggy")
	st.Open.Set(true)
	st.ActiveTab.Set(tab)
	st.GitRepo.Set(true)
	ts := theme.NewThemeState()
	return st, hub, ui.NewTester(func() { Body(ts, st, hub, Actions{}) }, 1200, 800)
}

func benchDiff(files int) *gateway.GitDiff {
	one := 1
	diff := &gateway.GitDiff{Branch: "main"}
	for i := range files {
		diff.Files = append(diff.Files, gateway.GitDiffFile{Path: fmt.Sprintf("packages/mod-%02d/src/dir-%d/file-%04d.ts", i%50, i%7, i), Added: &one, Deleted: &one})
	}
	return diff
}

func BenchmarkGitSearchKeystroke(b *testing.B) {
	st, _, tt := benchWorkspace(b, TabGit)
	diff := benchDiff(3000)
	st.seedGitTreeExpansion(diff.Files)
	st.GitDiff.Set(diff)
	tt.Advance(time.Second)
	queries := []string{"f", "fi", "file-00", "file-1"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		st.GitSearchQuery.Set(queries[i%len(queries)])
		tt.Frame()
		i++
	}
}

func BenchmarkGitDiffArrives(b *testing.B) {
	st, _, tt := benchWorkspace(b, TabGit)
	diff := benchDiff(3000)
	b.ReportAllocs()
	for b.Loop() {
		st.seedGitTreeExpansion(diff.Files)
		st.GitDiff.Set(diff)
		tt.Frame()
	}
}

func BenchmarkGitIdleFrame(b *testing.B) {
	st, _, tt := benchWorkspace(b, TabGit)
	diff := benchDiff(3000)
	st.seedGitTreeExpansion(diff.Files)
	st.GitDiff.Set(diff)
	tt.Advance(time.Second)
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func benchDirs(st *State, dirs, files int) {
	root := make([]gateway.DirectoryEntry, 0, dirs)
	for d := range dirs {
		name := fmt.Sprintf("dir-%03d", d)
		root = append(root, gateway.DirectoryEntry{Name: name, Kind: "directory"})
		entries := make([]gateway.DirectoryEntry, 0, files)
		for f := range files {
			entries = append(entries, gateway.DirectoryEntry{Name: fmt.Sprintf("file-%03d.go", f), Kind: "file"})
		}
		st.dirCache[name] = entries
	}
	st.dirCache["."] = root
}

func BenchmarkFileTreeDirLoaded(b *testing.B) {
	st, _, tt := benchWorkspace(b, TabFiles)
	benchDirs(st, 100, 100)
	st.FileTreeExpanded.Peek().Add("dir-000")
	tt.Advance(time.Second)
	b.ReportAllocs()
	for b.Loop() {
		st.FileTreeRev.Set(st.FileTreeRev.Peek() + 1)
		tt.Frame()
	}
}
