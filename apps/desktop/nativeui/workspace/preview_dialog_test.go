package workspace

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type stubPreviewClient struct {
	gateway.GatewayClient
	mu    sync.Mutex
	count int
}

func (c *stubPreviewClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *stubPreviewClient) OnDisconnect(func(error)) {}

func (c *stubPreviewClient) StageAttachment(context.Context, string, string, string, []byte) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
	return fmt.Sprintf("att-%d", c.count), nil
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out waiting for condition")
}

func TestPreviewDialogIndependentFromRightPanel(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.Cwd.Set("/repo")
	st.Open.Set(true)
	st.ActiveTab.Set(TabFiles)
	st.FileSelectedPath.Set("panel.go")
	st.OpenFiles.Set([]string{"panel.go"})
	st.File.Path.Set("panel.go")
	st.File.DisplayPath.Set("panel.go")
	st.File.SetText("package panel\n")

	st.Preview.File.runUI = func(fn func()) { fn() }
	st.Preview.File.readLocal = func(p string) (*gateway.FileTextResponse, string, error) {
		return &gateway.FileTextResponse{Content: "preview line 1\npreview line 2\n", Size: 30}, p, nil
	}

	outside := filepath.Join(t.TempDir(), "other.go")
	st.OpenFilePreview(nil, outside, 2, 2)
	waitFor(t, func() bool { return !st.Preview.File.Loading.Peek() && st.Preview.File.HasData.Peek() })

	if st.File.Path.Peek() != "panel.go" || st.File.Content.Peek() != "package panel\n" {
		t.Fatalf("right panel file viewer mutated: path=%q content=%q", st.File.Path.Peek(), st.File.Content.Peek())
	}
	if st.FileSelectedPath.Peek() != "panel.go" || len(st.OpenFiles.Peek()) != 1 {
		t.Fatalf("right panel tabs mutated: selected=%q open=%v", st.FileSelectedPath.Peek(), st.OpenFiles.Peek())
	}
	if st.Preview.Session.Peek() == 0 || st.Preview.Mode.Peek() != PreviewFile {
		t.Fatalf("preview dialog did not open in file mode: session=%d mode=%v", st.Preview.Session.Peek(), st.Preview.Mode.Peek())
	}
}

func TestPreviewDialogLineHighlightAndRescroll(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.Cwd.Set("/repo")
	var lines []string
	for i := 1; i <= 80; i++ {
		lines = append(lines, fmt.Sprintf("line %02d content", i))
	}
	content := strings.Join(lines, "\n") + "\n"

	st.Preview.File.Path.Set("main.go")
	st.Preview.File.DisplayPath.Set("main.go")
	st.Preview.File.SetText(content)
	st.Preview.File.RevealLine(40, 42)
	st.Preview.Mode.Set(PreviewFile)
	st.Preview.ensureOpen()

	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ViewPreviewDialog(ts, st, nil, PreviewActions{
			CopyText:        func(string) {},
			CiteFile:        func(string, bool) {},
			OpenInFilePanel: func(string, int, int, bool) {},
		})
	}, 1200, 800)
	defer tt.Close()
	tt.Advance(time.Second)

	if _, ok := tt.Find(locales.WorkspaceFileOpenInPanel()); !ok {
		t.Fatal("workspace file preview header must render open-in-panel button")
	}

	ed := st.Preview.File.CurrentEditor()
	if ed == nil {
		t.Fatal("preview editor not created")
	}
	if len(ed.LineBackgrounds) != 1 || ed.LineBackgrounds[0].First != 39 || ed.LineBackgrounds[0].Last != 41 {
		t.Fatalf("LineBackgrounds = %+v; want 39..41", ed.LineBackgrounds)
	}
	firstScroll := ed.ScrollY()
	if firstScroll <= 0 {
		t.Fatalf("expected editor to scroll to line 40, got scrollY=%v", firstScroll)
	}

	ed.SetScrollY(0)
	tt.Frame()
	if ed.ScrollY() != 0 {
		t.Fatalf("expected scroll reset to 0, got %v", ed.ScrollY())
	}

	st.OpenFilePreview(nil, "main.go", 40, 42)
	tt.Advance(time.Second)
	if ed.ScrollY() <= 0 {
		t.Fatalf("reopening same line must re-scroll, got scrollY=%v", ed.ScrollY())
	}
}

func TestResolvePreviewMarkdownLinkAndInPlaceSwitch(t *testing.T) {
	cwd := t.TempDir()
	docsDir := filepath.Join(cwd, "docs")
	srcDir := filepath.Join(cwd, "src")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}

	res := resolvePreviewMarkdownLink(cwd, "docs/guide.md", false, "./api.md")
	if res.target != "docs/api.md" || res.isDir || res.isWeb || res.blocked || res.anchor {
		t.Fatalf("relative sibling = %+v", res)
	}

	res = resolvePreviewMarkdownLink(cwd, "docs/guide.md", false, "../README.md#L10-L15")
	if res.target != "README.md" || res.line != 10 || res.endLine != 15 {
		t.Fatalf("parent link with range = %+v", res)
	}

	res = resolvePreviewMarkdownLink(cwd, "docs/guide.md", false, "../src")
	if res.target != "src" || !res.isDir {
		t.Fatalf("dir link = %+v", res)
	}

	res = resolvePreviewMarkdownLink(cwd, "docs/guide.md", false, "https://example.com/page")
	if !res.isWeb {
		t.Fatalf("web link = %+v", res)
	}

	res = resolvePreviewMarkdownLink(cwd, "docs/guide.md", false, "#section")
	if !res.anchor {
		t.Fatalf("anchor link = %+v", res)
	}

	res = resolvePreviewMarkdownLink(cwd, "docs/guide.md", false, `\\server\share\a.md`)
	if !res.blocked {
		t.Fatalf("unc link must be blocked = %+v", res)
	}

	st := NewState()
	st.Cwd.Set(cwd)
	st.Preview.File.runUI = func(fn func()) { fn() }
	st.Preview.File.readLocal = func(p string) (*gateway.FileTextResponse, string, error) {
		return &gateway.FileTextResponse{Content: "# " + filepath.Base(p), Size: 10}, p, nil
	}

	first := filepath.Join(docsDir, "first.md")
	second := filepath.Join(docsDir, "second.md")
	st.OpenAttachmentPreview(nil, nil, first)
	sessID := st.Preview.Session.Peek()
	if sessID == 0 || !st.Preview.Attachable.Peek() {
		t.Fatalf("expected open attachable preview, sess=%d attachable=%v", sessID, st.Preview.Attachable.Peek())
	}

	st.Preview.openFileInPlace(nil, cwd, second, 0, 0, false, nil)
	if st.Preview.Session.Peek() != sessID {
		t.Fatalf("in-place navigation must preserve dialog session: got %d want %d", st.Preview.Session.Peek(), sessID)
	}
	if st.Preview.Attachable.Peek() {
		t.Fatal("in-place navigation must clear Attachable")
	}
	if st.Preview.File.Path.Peek() != "docs/second.md" {
		t.Fatalf("got path=%q want docs/second.md", st.Preview.File.Path.Peek())
	}
}

func TestDiffPreviewDefaultsExpandedAndMinimalHeader(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.Cwd.Set("/repo")
	add, del := 2, 1
	st.GitDiff.Set(&gateway.GitDiff{
		Files: []gateway.GitDiffFile{{Path: "app.go", Added: &add, Deleted: &del}},
	})

	var oldLines, newLines []string
	for i := 1; i <= 60; i++ {
		oldLines = append(oldLines, fmt.Sprintf("line %d", i))
		if i == 30 {
			newLines = append(newLines, "line 30 changed", "line 30 added")
		} else {
			newLines = append(newLines, fmt.Sprintf("line %d", i))
		}
	}
	key := st.gitFileCacheKey("/repo", "", "", "app.go")
	st.gitFiles[key] = &gitFileEntry{
		resp: &gateway.GitFileDiffResponse{
			OldContent: strings.Join(oldLines, "\n") + "\n",
			NewContent: strings.Join(newLines, "\n") + "\n",
		},
	}

	st.Preview.DiffPath.Set("app.go")
	st.Preview.Mode.Set(PreviewDiff)
	st.Preview.ensureOpen()

	var openedGit string
	var cited []string
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ViewPreviewDialog(ts, st, nil, PreviewActions{
			CopyText:       func(string) {},
			CiteFile:       func(p string, _ bool) { cited = append(cited, p) },
			OpenInGitPanel: func(p string) { openedGit = p },
		})
	}, 1200, 800)
	defer tt.Close()
	tt.Advance(time.Second)

	d := st.Preview.CurrentDiffState()
	if d == nil {
		t.Fatal("diff preview state not created")
	}
	if !d.ExpandUnchanged {
		t.Fatal("diff preview must set ExpandUnchanged: true")
	}
	if d.FitContent {
		t.Fatal("diff preview must set FitContent: false")
	}
	if !tt.HasText("+2") || !tt.HasText("-1") {
		t.Fatal("diff preview header must show +add -del counts")
	}
	if _, ok := tt.Find(locales.CommonCopy()); ok {
		t.Fatal("diff preview header must not show copy button")
	}
	if !tt.HasText(locales.WorkspaceFileOpenInPanel()) {
		t.Fatal("diff preview header must display open-in-panel text on git panel button")
	}
	if err := tt.Click(locales.WorkspaceSplitDiff()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !st.Preview.DiffSplit.Peek() {
		t.Fatal("split button must toggle DiffSplit")
	}
	splitDiff := st.Preview.CurrentDiffState()
	if splitDiff == nil || splitDiff.Layout != editor.DiffSplit {
		t.Fatalf("expected split DiffState after toggle, got %+v", splitDiff)
	}
	if err := tt.Click(locales.WorkspaceFileCiteToInput()); err != nil {
		t.Fatal(err)
	}
	if len(cited) != 1 || cited[0] != "app.go" {
		t.Fatalf("cited = %v; want [app.go]", cited)
	}
	if err := tt.Click(locales.WorkspaceFileOpenInGitPanel()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if openedGit != "app.go" || st.Preview.Session.Peek() != 0 {
		t.Fatalf("open in git failed: openedGit=%q session=%d", openedGit, st.Preview.Session.Peek())
	}
}

func TestAttachmentPreviewReattachAndMissingState(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	dir := t.TempDir()
	existing := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(existing, []byte("hello attachment"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "gone.txt")

	uiCh := make(chan func(), 16)
	client := &stubPreviewClient{}
	hub := session.NewHub(client, "", session.HubHooks{RunUI: func(fn func()) { uiCh <- fn }})
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	drain := func() {
		for {
			select {
			case fn := <-uiCh:
				fn()
			default:
				return
			}
		}
	}

	st := NewState()
	st.Preview.File.runUI = func(fn func()) { uiCh <- fn }
	var toasts []string
	st.Preview.onAttachToast = func(kind, title string) { toasts = append(toasts, kind+":"+title) }

	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ViewPreviewDialog(ts, st, hub, PreviewActions{
			CanAttach: func(h *session.Hub) bool { return h != nil && h.ActiveSessionID != "" },
		})
	}, 1200, 800)
	defer tt.Close()

	st.OpenAttachmentPreview(hub, hub, existing)
	waitFor(t, func() bool {
		drain()
		return !st.Preview.File.Loading.Peek() && st.Preview.File.HasData.Peek()
	})
	tt.Advance(time.Second)

	if _, ok := tt.Find(locales.LightboxAddToChat()); !ok {
		t.Fatal("existing attachment preview must show add-to-chat button")
	}
	if err := tt.Click(locales.LightboxAddToChat()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		drain()
		return len(hub.Attachments) == 1 && len(toasts) == 1
	})
	if st.Preview.Session.Peek() == 0 {
		t.Fatal("adding attachment must not close preview dialog")
	}
	if !strings.HasPrefix(toasts[0], "success:") {
		t.Fatalf("expected success toast, got %v", toasts)
	}

	if err := tt.Click(locales.LightboxAddToChat()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		drain()
		return len(toasts) == 2
	})
	if len(hub.Attachments) != 1 || !strings.HasPrefix(toasts[1], "warning:") || !strings.Contains(toasts[1], locales.WorkspaceAttachmentAlreadyAttached()) {
		t.Fatalf("expected duplicate warning toast, attachments=%d toasts=%v", len(hub.Attachments), toasts)
	}

	st.OpenAttachmentPreview(hub, hub, missing)
	waitFor(t, func() bool {
		drain()
		return !st.Preview.File.Loading.Peek() && st.Preview.File.Error.Peek() != ""
	})
	tt.Advance(time.Second)

	if !tt.HasText(locales.WorkspaceAttachmentMissingTitle()) {
		t.Fatal("expired/deleted attachment must display clear missing empty state")
	}
	if _, ok := tt.Find(locales.LightboxAddToChat()); ok {
		t.Fatal("missing attachment must hide add-to-chat button")
	}
}

func TestPreviewDialogLayeredEscape(t *testing.T) {
	st := NewState()
	st.Preview.Mode.Set(PreviewFile)
	st.Preview.ensureOpen()
	st.Preview.File.noteOpen.Set(true)

	if st.Preview.handleDismiss(st) {
		t.Fatal("first dismiss must close note popover before dialog")
	}
	if st.Preview.File.noteOpen.Peek() {
		t.Fatal("note popover should be closed")
	}

	closedFind := false
	st.Preview.File.findOpen.Set(true)
	st.Preview.File.findClose = func() {
		closedFind = true
		st.Preview.File.findOpen.Set(false)
	}
	if st.Preview.handleDismiss(st) {
		t.Fatal("dismiss with open find bar must close find bar before dialog")
	}
	if !closedFind {
		t.Fatal("expected find bar close callback")
	}

	if !st.Preview.handleDismiss(st) {
		t.Fatal("final dismiss with no overlay open must close dialog")
	}
}

func TestOpenDirExpandsAncestors(t *testing.T) {
	st := NewState()
	cwd := t.TempDir()
	st.Cwd.Set(cwd)
	if !st.OpenDir(nil, "apps/desktop/nativeui") {
		t.Fatal("expected OpenDir to succeed for workspace directory")
	}
	if !st.Open.Peek() || st.ActiveTab.Peek() != TabFiles {
		t.Fatalf("expected files panel open, open=%v tab=%v", st.Open.Peek(), st.ActiveTab.Peek())
	}
	exp := st.FileTreeExpanded.Peek()
	for _, want := range []string{"apps", "apps/desktop", "apps/desktop/nativeui"} {
		if !exp.PeekHas(want) {
			t.Errorf("expected dir %q expanded", want)
		}
	}
	if st.FileTreeChosen.Peek() != "apps/desktop/nativeui" {
		t.Fatalf("chosen = %q; want apps/desktop/nativeui", st.FileTreeChosen.Peek())
	}
	if st.OpenDir(nil, filepath.Join(t.TempDir(), "outside")) {
		t.Fatal("outside directory must not open in workspace tree")
	}
}

func TestDiffPreviewShowsReactiveStatsWithoutGitDiffSummary(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.Cwd.Set("/repo")

	key := st.gitFileCacheKey("/repo", "", "", "app.go")
	st.gitFiles[key] = &gitFileEntry{
		resp: &gateway.GitFileDiffResponse{
			OldContent: "a\nb\nc\n",
			NewContent: "a\nb1\nb2\nc\n",
		},
	}

	st.Preview.DiffPath.Set("app.go")
	st.Preview.Mode.Set(PreviewDiff)
	st.Preview.ensureOpen()

	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ViewPreviewDialog(ts, st, nil, PreviewActions{})
	}, 1200, 800)
	defer tt.Close()
	tt.Advance(time.Second)

	if !tt.HasText("+2") || !tt.HasText("-1") {
		t.Fatal("diff preview header must compute reactive +add -del even when GitDiff summary is nil")
	}
}
