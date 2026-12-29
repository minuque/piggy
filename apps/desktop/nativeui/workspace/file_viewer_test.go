package workspace

import (
	"os"
	"path/filepath"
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

func TestFileViewerDiscardsStaleResponse(t *testing.T) {
	v := NewFileViewerState()
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	secondDone := make(chan struct{})

	v.readLocal = func(p string) (*gateway.FileTextResponse, string, error) {
		if filepath.Base(p) == "first.txt" {
			close(firstStarted)
			<-releaseFirst
			return &gateway.FileTextResponse{Content: "STALE", Size: 5}, p, nil
		}
		defer close(secondDone)
		return &gateway.FileTextResponse{Content: "FRESH", Size: 5}, p, nil
	}
	v.runUI = func(fn func()) { fn() }

	firstPath := filepath.Join(t.TempDir(), "first.txt")
	secondPath := filepath.Join(t.TempDir(), "second.txt")

	v.Open(nil, "", firstPath, 0, 0)
	<-firstStarted
	v.Open(nil, "", secondPath, 0, 0)
	<-secondDone
	close(releaseFirst)
	time.Sleep(50 * time.Millisecond)

	if v.Loading.Peek() {
		t.Fatal("viewer must not stay loading")
	}
	if v.Content.Peek() != "FRESH" || v.Path.Peek() != secondPath {
		t.Fatalf("got path=%q content=%q, want %q FRESH", v.Path.Peek(), v.Content.Peek(), secondPath)
	}
}

func TestFileViewerInstancesAreIndependent(t *testing.T) {
	a := NewFileViewerState()
	b := NewFileViewerState()
	a.Path.Set("a.md")
	a.SetText("# A")
	a.SourceMode.Set(true)

	b.Path.Set("b.go")
	b.SetText("package b")
	b.SourceMode.Set(false)
	b.IsOutside.Set(true)

	if a.Path.Peek() != "a.md" || a.Content.Peek() != "# A" || !a.SourceMode.Peek() || a.IsOutside.Peek() {
		t.Fatalf("viewer a mutated: path=%q content=%q src=%v out=%v", a.Path.Peek(), a.Content.Peek(), a.SourceMode.Peek(), a.IsOutside.Peek())
	}
	if b.Path.Peek() != "b.go" || b.Content.Peek() != "package b" || b.SourceMode.Peek() || !b.IsOutside.Peek() {
		t.Fatalf("viewer b mutated: path=%q content=%q src=%v out=%v", b.Path.Peek(), b.Content.Peek(), b.SourceMode.Peek(), b.IsOutside.Peek())
	}
}

func TestFileViewerOutsideLocalReadAndSecurity(t *testing.T) {
	dir := t.TempDir()
	textFile := filepath.Join(dir, "hello world.txt")
	if err := os.WriteFile(textFile, []byte("outside content"), 0o644); err != nil {
		t.Fatal(err)
	}
	binFile := filepath.Join(dir, "data.bin")
	if err := os.WriteFile(binFile, []byte{0x00, 0x01, 0x02}, 0o644); err != nil {
		t.Fatal(err)
	}
	bigFile := filepath.Join(dir, "big.txt")
	if err := os.WriteFile(bigFile, make([]byte, maxLocalFileBytes+1), 0o644); err != nil {
		t.Fatal(err)
	}

	v := NewFileViewerState()
	done := make(chan struct{}, 1)
	v.runUI = func(fn func()) {
		fn()
		select {
		case done <- struct{}{}:
		default:
		}
	}

	v.Open(nil, "", textFile, 0, 0)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("timeout reading local text file")
	}
	if !v.IsOutside.Peek() || v.Error.Peek() != "" || v.Content.Peek() != "outside content" {
		t.Fatalf("outside text read: outside=%v err=%q content=%q", v.IsOutside.Peek(), v.Error.Peek(), v.Content.Peek())
	}

	v.Open(nil, "", binFile, 0, 0)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("timeout reading binary file")
	}
	if !v.Binary.Peek() {
		t.Fatal("binary file must set Binary")
	}

	v.Open(nil, "", bigFile, 0, 0)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("timeout reading oversized file")
	}
	if !v.TooLarge.Peek() {
		t.Fatal("oversized file must set TooLarge")
	}

	for _, bad := range []string{`\\server\share\a.txt`, `//server/share/a.txt`} {
		v.Open(nil, "", bad, 0, 0)
		if !v.IsOutside.Peek() || v.Error.Peek() == "" || v.HasData.Peek() {
			t.Fatalf("network path %q was not blocked: outside=%v err=%q hasData=%v", bad, v.IsOutside.Peek(), v.Error.Peek(), v.HasData.Peek())
		}
	}
}

func TestFileViewerOutsideViewDisablesOpenInPanelAndQuote(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	v := NewFileViewerState()
	v.Path.Set("/outside/note.go")
	v.DisplayPath.Set("/outside/note.go")
	v.IsOutside.Set(true)
	v.SetText("alpha\nbeta\ngamma\n")
	store := newCommentStore()
	var quoted int
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ViewFileViewer(ts, v, FileViewerOptions{
			KeyPrefix:     "dlg",
			ShowHeader:    true,
			OnOpenInPanel: func(string, int) {},
			CiteCode:      func(session.CodeQuote, kit.CiteDest) { quoted++ },
			Comments:      &store,
			CommentScope:  fileCommentScope("", "/outside/note.go"),
		})
	}, 900, 600)
	defer tt.Close()
	tt.Advance(time.Second)

	if !tt.HasText(locales.WorkspaceFileOutsideReadonly()) {
		t.Fatal("missing outside readonly tag")
	}
	if _, ok := tt.Find(locales.WorkspaceFileOpenInPanel()); ok {
		t.Fatal("outside file must hide open-in-panel button")
	}
	ed := v.CurrentEditor()
	if ed == nil || ed.GutterMarkColumn || ed.OnGutterClick != nil || ed.OnGutterMarkClick != nil {
		t.Fatal("outside file must disable gutter commenting")
	}
	ed.Select(0, 5)
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.Find(locales.CiteChat()); ok || quoted != 0 {
		t.Fatal("outside file must disable selection code quote")
	}
}

func TestFileViewerDefaultsToPreviewWithoutRememberingSource(t *testing.T) {
	v := NewFileViewerState()
	v.Open(nil, "/w/piggy", "README.md", 0, 0)
	if v.SourceMode.Peek() {
		t.Fatal("markdown must default to preview when line == 0")
	}
	v.SourceMode.Set(true)
	v.Open(nil, "/w/piggy", "README.md", 0, 0)
	if v.SourceMode.Peek() {
		t.Fatal("reopening markdown with line == 0 must reset to preview")
	}
	v.Open(nil, "/w/piggy", "README.md", 5, 8)
	if !v.SourceMode.Peek() || v.TargetLine.Peek() != 5 || v.TargetEndLine.Peek() != 8 {
		t.Fatalf("line open got src=%v line=%d end=%d", v.SourceMode.Peek(), v.TargetLine.Peek(), v.TargetEndLine.Peek())
	}
}

func TestSyncWorkspacePreservesScopedComments(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.SyncWorkspace(hub, "/repo/a")

	scopeA := fileCommentScope("/repo/a", "main.go")
	st.addFileComment(scopeA, 2, "fmt.Println()", "check log")
	st.draft = &commentDraft{
		lineComment: lineComment{id: 99, scope: scopeA, start: 4, end: 4, code: "return nil"},
		text:        ui.NewSignal("unfinished"),
	}

	st.SyncWorkspace(hub, "/repo/b")
	scopeB := fileCommentScope("/repo/b", "main.go")
	if len(st.commentsAtLine(scopeB, 2)) != 0 || len(st.fileGutterMarks(scopeB)) != 0 {
		t.Fatal("comments leaked into another workspace scope")
	}

	st.SyncWorkspace(hub, "/repo/a")
	got := st.commentsAtLine(scopeA, 2)
	if len(got) != 1 || got[0].body != "check log" {
		t.Fatalf("scope A comments lost: %+v", got)
	}
	if st.draft == nil || st.draft.scope != scopeA || st.draft.text.Peek() != "unfinished" {
		t.Fatalf("scope A draft lost: %+v", st.draft)
	}
}

func TestFileGutterLineCommentSubmitsCodeQuoteAndDeletes(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Cwd.Set("/w/piggy")
	st.Open.Set(true)
	st.ActiveTab.Set(TabFiles)
	relPath := "src/my dir/hello world.go"
	st.FileSelectedPath.Set(relPath)
	st.File.Path.Set(relPath)
	st.File.DisplayPath.Set(relPath)
	st.File.SetText("package main\nfunc hi() {}\n")

	var got []cited
	actions := Actions{
		CiteCode: func(q session.CodeQuote, d kit.CiteDest) { got = append(got, cited{q, d}) },
		Side:     kit.SideCite{Available: func() bool { return true }},
	}
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { Body(ts, st, hub, actions) }, 1200, 800)
	defer tt.Close()
	tt.Advance(time.Second)

	ed := st.File.CurrentEditor()
	if ed == nil || !ed.GutterMarkColumn || ed.OnGutterClick == nil || ed.OnGutterMarkClick == nil {
		t.Fatal("workspace file editor must enable gutter commenting")
	}
	if ed.GutterMarkHint.Color.IsSet() || ed.GutterMarkHint.Tooltip != "" {
		t.Fatalf("editor must not use info gutter hint: %+v", ed.GutterMarkHint)
	}

	rect, ok := ed.Rect(ed.Buffer.Offset(editor.Pos{Line: 1, Col: 0}))
	if !ok {
		t.Fatal("line 2 rect not available")
	}
	st.File.updateGutterHover(ed, 10, rect.Y+rect.H/2)
	tt.Frame()
	if st.File.gutterHover.Peek().line != 1 {
		t.Fatalf("expected gutter hover line 1, got %+v", st.File.gutterHover.Peek())
	}
	if err := tt.Click(locales.LineCommentPlaceholder()); err != nil {
		t.Fatalf("gutter add button click failed: %v", err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.Find(locales.LineCommentPlaceholder()); !ok {
		t.Fatal("gutter button click must open note editor popover")
	}
	tt.Type("这里要改")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Advance(time.Second)

	if len(got) != 1 {
		t.Fatalf("cited %d times", len(got))
	}
	q := got[0].quote
	if q.Path != relPath || q.StartLine != 2 || q.EndLine != 2 || q.Text != "func hi() {}" || q.Comment != "这里要改" {
		t.Fatalf("quote = %+v", q)
	}
	link := session.DraftChipLink(q)
	_, chips := session.SplitDraftChips(link)
	if len(chips) != 1 || chips[0] != session.DraftChip(q) {
		t.Fatalf("spaced path code quote did not round-trip: %q %+v", link, chips)
	}
	if len(ed.GutterMarks) != 1 || ed.GutterMarks[0].Line != 1 {
		t.Fatalf("gutter marks not updated: %+v", ed.GutterMarks)
	}
	if !tt.HasText(locales.CiteAdded()) {
		t.Fatal("expected CiteAdded toast")
	}
	if st.FileSelectedPath.Peek() != relPath {
		t.Fatal("viewer must remain open after commenting")
	}

	ed.OnGutterMarkClick(1)
	tt.Advance(time.Second)
	if !tt.HasText("这里要改") {
		t.Fatal("reopening gutter mark must show existing comment")
	}
	if err := tt.Click(locales.LineCommentDelete()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if len(ed.GutterMarks) != 0 {
		t.Fatalf("deleting comment must clear gutter mark: %+v", ed.GutterMarks)
	}
}
