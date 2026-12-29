package transcript

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func openMenuLabels(t *testing.T, build func(m *ui.Menu)) []string {
	t.Helper()
	var got []string
	candidates := []string{
		locales.WorkspaceFilePreview(),
		locales.WorkspaceFileOpenInPanel(),
		locales.WorkspaceFileOpenWithSystem(),
		locales.RevealInFolder(),
		locales.WorkspaceFileCopyRelativePath(),
		locales.WorkspaceFileCopyFullPath(),
		locales.WorkspaceFileCiteToInput(),
		locales.LightboxAddToChat(),
		locales.CommonCopyPath(),
	}
	tt := ui.NewTester(func() {
		ui.Current().SetMenuPresentation(ui.PopoverMenus)
		ui.Text("target").ContextMenu(func(m *ui.Menu) {
			kit.StyleMenu(m)
			build(m)
		})
	}, 600, 400)
	defer tt.Close()
	tt.Frame()
	if err := tt.RightClick("target"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, label := range candidates {
		if _, ok := tt.Find(label); ok {
			got = append(got, label)
		}
	}
	return got
}

func containsLabel(labels []string, target string) bool {
	for _, l := range labels {
		if l == target {
			return true
		}
	}
	return false
}

func TestFileAndDirAndAttachmentContextMenus(t *testing.T) {
	cwd := t.TempDir()
	outside := t.TempDir()
	subDir := filepath.Join(cwd, "src")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	wsFile := filepath.Join(subDir, "main.go")
	extBlocked := filepath.Join(outside, "run.sh")
	existingAtt := filepath.Join(outside, "doc.txt")
	missingAtt := filepath.Join(outside, "gone.txt")
	for _, p := range []string{wsFile, extBlocked, existingAtt} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	hub := session.NewHub(nil, cwd, session.HubHooks{})
	hub.ActiveSessionID = "s1"
	hub.Sessions = []gateway.SessionMetadata{{ID: "s1", Cwd: cwd}}
	st := &State{
		hub:              hub,
		OnOpenFile:       func(string, int) {},
		OnOpenFileRange:  func(string, int, int) {},
		OnOpenFilePanel:  func(string, int) {},
		OnOpenDir:        func(string) {},
		OnOpenAttachment: func(string) {},
		OnAttachFile:     func(string) {},
		OnCiteFile:       func(string, bool) {},
		OpenPath:         func(string) {},
		RevealPath:       func(string) {},
	}

	wsFileMenu := openMenuLabels(t, func(m *ui.Menu) { st.linkMenu(m, "src/main.go") })
	for _, want := range []string{
		locales.WorkspaceFilePreview(),
		locales.WorkspaceFileOpenInPanel(),
		locales.WorkspaceFileOpenWithSystem(),
		locales.RevealInFolder(),
		locales.WorkspaceFileCopyRelativePath(),
		locales.WorkspaceFileCopyFullPath(),
		locales.WorkspaceFileCiteToInput(),
	} {
		if !containsLabel(wsFileMenu, want) {
			t.Errorf("workspace .go menu missing %q; got %v", want, wsFileMenu)
		}
	}

	outsideMenu := openMenuLabels(t, func(m *ui.Menu) { st.linkMenu(m, extBlocked) })
	for _, want := range []string{
		locales.WorkspaceFilePreview(),
		locales.RevealInFolder(),
		locales.WorkspaceFileCopyFullPath(),
	} {
		if !containsLabel(outsideMenu, want) {
			t.Errorf("outside .sh menu missing %q; got %v", want, outsideMenu)
		}
	}
	for _, forbid := range []string{
		locales.WorkspaceFileOpenInPanel(),
		locales.WorkspaceFileOpenWithSystem(),
		locales.WorkspaceFileCopyRelativePath(),
		locales.WorkspaceFileCiteToInput(),
	} {
		if containsLabel(outsideMenu, forbid) {
			t.Errorf("outside .sh menu must hide %q; got %v", forbid, outsideMenu)
		}
	}

	wsDirMenu := openMenuLabels(t, func(m *ui.Menu) { st.linkMenu(m, "src/") })
	for _, want := range []string{
		locales.WorkspaceFileOpenInPanel(),
		locales.RevealInFolder(),
		locales.WorkspaceFileCopyRelativePath(),
		locales.WorkspaceFileCopyFullPath(),
	} {
		if !containsLabel(wsDirMenu, want) {
			t.Errorf("workspace dir menu missing %q; got %v", want, wsDirMenu)
		}
	}

	attMenu := openMenuLabels(t, func(m *ui.Menu) { st.attachmentMenu(m, existingAtt) })
	for _, want := range []string{
		locales.WorkspaceFilePreview(),
		locales.LightboxAddToChat(),
		locales.CommonCopyPath(),
	} {
		if !containsLabel(attMenu, want) {
			t.Errorf("existing attachment menu missing %q; got %v", want, attMenu)
		}
	}

	missingMenu := openMenuLabels(t, func(m *ui.Menu) { st.attachmentMenu(m, missingAtt) })
	for _, want := range []string{
		locales.WorkspaceFilePreview(),
		locales.CommonCopyPath(),
	} {
		if !containsLabel(missingMenu, want) {
			t.Errorf("missing attachment menu missing %q; got %v", want, missingMenu)
		}
	}
	if containsLabel(missingMenu, locales.LightboxAddToChat()) {
		t.Errorf("missing attachment menu must hide add-to-chat; got %v", missingMenu)
	}
}

func TestOpenPartLinkRoutesAttachmentDirAndFileRange(t *testing.T) {
	cwd := t.TempDir()
	var gotAtt, gotDir, gotFile string
	var gotStart, gotEnd int
	hub := session.NewHub(nil, cwd, session.HubHooks{})
	hub.ActiveSessionID = "s1"
	hub.Sessions = []gateway.SessionMetadata{{ID: "s1", Cwd: cwd}}
	st := &State{
		hub:              hub,
		OnOpenAttachment: func(p string) { gotAtt = p },
		OnOpenDir:        func(p string) { gotDir = p },
		OnOpenFileRange:  func(p string, start, end int) { gotFile, gotStart, gotEnd = p, start, end },
	}

	if !st.openPartLink(userPartDest("attachment", "/tmp/report.pdf")) || gotAtt != "/tmp/report.pdf" {
		t.Fatalf("attachment route got %q", gotAtt)
	}
	if !st.openPartLink(userPartDest("dir", "docs/")) || !filepath.IsAbs(gotDir) {
		t.Fatalf("dir route got %q", gotDir)
	}
	if !st.openPartLink(userPartDest("file", "src/app.go:12-18")) || gotStart != 12 || gotEnd != 18 || gotFile == "" {
		t.Fatalf("file range route got file=%q start=%d end=%d", gotFile, gotStart, gotEnd)
	}
}

func TestOpenLocalHTMLRoutesToBuiltinBrowserAndLineRangeToPreview(t *testing.T) {
	cwd := t.TempDir()
	htmlPath := filepath.Join(cwd, "christmas.html")
	if err := os.WriteFile(htmlPath, []byte("<h1>Merry Christmas</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	var gotURL, gotFile string
	var gotLine int
	hub := session.NewHub(nil, cwd, session.HubHooks{})
	hub.ActiveSessionID = "s1"
	hub.Sessions = []gateway.SessionMetadata{{ID: "s1", Cwd: cwd}}
	st := &State{
		hub:             hub,
		OpenURL:         func(u string) { gotURL = u },
		OnOpenFileRange: func(p string, start, _ int) { gotFile, gotLine = p, start },
	}

	if !st.openPartLink(userPartDest("file", "christmas.html")) {
		t.Fatal("christmas.html link was not handled")
	}
	if !strings.HasPrefix(gotURL, "file:///") || !strings.HasSuffix(gotURL, "/christmas.html") {
		t.Fatalf("expected builtin browser file URL, got %q", gotURL)
	}
	if gotFile != "" {
		t.Fatalf("plain html click must not open code preview, got %q", gotFile)
	}

	gotURL = ""
	if !st.openPartLink(userPartDest("file", "christmas.html:12")) {
		t.Fatal("christmas.html:12 link was not handled")
	}
	if gotURL != "" || gotLine != 12 || gotFile == "" {
		t.Fatalf("html with line must open code preview: url=%q file=%q line=%d", gotURL, gotFile, gotLine)
	}
}
