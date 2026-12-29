package transcript

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func openDiffMenuLabels(t *testing.T, build func(m *ui.Menu)) []string {
	t.Helper()
	candidates := []string{
		locales.TurnSummaryPreviewDiff(),
		locales.WorkspaceFileOpenInGitPanel(),
		locales.TurnSummaryViewFullFile(),
		locales.CommonCopyPath(),
		locales.WorkspaceFileCiteToInput(),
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
	var got []string
	for _, label := range candidates {
		if _, ok := tt.Find(label); ok {
			got = append(got, label)
		}
	}
	return got
}

func TestResolveDiffSummaryFileRoute(t *testing.T) {
	cwd := t.TempDir()
	outside := filepath.Join(t.TempDir(), "notes.txt")

	r := resolveDiffSummaryFileRoute(cwd, "src/app.go", true)
	if !r.inWorkspace || !r.openDiff || r.relPath != "src/app.go" || r.blocked {
		t.Fatalf("workspace git route = %+v", r)
	}
	r = resolveDiffSummaryFileRoute(cwd, "src/app.go", false)
	if !r.inWorkspace || r.openDiff || r.relPath != "src/app.go" {
		t.Fatalf("workspace non-git route = %+v", r)
	}
	r = resolveDiffSummaryFileRoute(cwd, outside, true)
	if r.inWorkspace || r.openDiff || r.blocked || r.path != outside {
		t.Fatalf("outside route = %+v", r)
	}
	r = resolveDiffSummaryFileRoute(cwd, "../escape.txt", true)
	if r.inWorkspace || r.openDiff || r.blocked {
		t.Fatalf("escape route = %+v", r)
	}
	r = resolveDiffSummaryFileRoute(cwd, `\\server\share\a.go`, true)
	if !r.blocked {
		t.Fatalf("unc path must be blocked: %+v", r)
	}
}

func TestDiffSummaryCardGroupsAndRoutes(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	cwd := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.md")
	hub := session.NewHub(nil, cwd, session.HubHooks{})
	hub.ActiveSessionID = "s1"
	hub.Sessions = []gateway.SessionMetadata{{ID: "s1", Cwd: cwd}}
	st := NewState(hub, nil)
	gitRepo := true
	st.IsGitRepo = func() bool { return gitRepo }

	var diffOpened, fileOpened []string
	boardOpened := 0
	st.OnOpenDiffPreview = func(p string) { diffOpened = append(diffOpened, p) }
	st.OnOpenFileRange = func(p string, _, _ int) { fileOpened = append(fileOpened, p) }
	st.OnOpenBoard = func() { boardOpened++ }

	card := &gateway.PiggyUICard{
		Version: 1,
		Kind:    "diff_summary",
		Title:   "本轮改动",
		Files: []gateway.PiggyUIDiffFile{
			{Path: "src/main.go", Add: 5, Del: 2},
			{Path: outside, Add: 1, Del: 0},
		},
		Artifacts: []gateway.PiggyUITurnArtifact{
			{Kind: "file", Label: "设计文档", Target: "docs/plan.md"},
			{Kind: "image", Label: "效果图", Target: "out/render.png"},
			{Kind: "board", Label: "架构画板", Target: "board"},
		},
	}

	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		viewDiffSummaryCard(ts, st, hub, "s1", card)
	}, 900, 700)
	defer tt.Close()
	tt.Advance(time.Second)

	if !tt.HasText(locales.TurnSummaryFilesGroup()) || !tt.HasText(locales.TurnSummaryArtifactsGroup()) {
		t.Fatal("expected group labels when both files and artifacts exist")
	}
	for _, forbidden := range []string{"工作区外", "弹框预览", "灯箱", "画板面板"} {
		if tt.HasText(forbidden) {
			t.Fatalf("unexpected redundant badge text %q", forbidden)
		}
	}

	if err := tt.Click("src/main.go"); err != nil {
		t.Fatal(err)
	}
	if len(diffOpened) != 1 || diffOpened[0] != "src/main.go" {
		t.Fatalf("workspace git file click: diffOpened=%v fileOpened=%v", diffOpened, fileOpened)
	}

	gitRepo = false
	if err := tt.Click("src/main.go"); err != nil {
		t.Fatal(err)
	}
	if len(fileOpened) != 1 || fileOpened[0] != "src/main.go" {
		t.Fatalf("non-git file click: fileOpened=%v", fileOpened)
	}

	if err := tt.Click(outside); err != nil {
		t.Fatal(err)
	}
	if len(fileOpened) != 2 || fileOpened[1] != outside {
		t.Fatalf("outside file click: fileOpened=%v", fileOpened)
	}

	if err := tt.Click("设计文档"); err != nil {
		t.Fatal(err)
	}
	if len(fileOpened) != 3 || fileOpened[2] != "docs/plan.md" {
		t.Fatalf("file artifact click: fileOpened=%v", fileOpened)
	}

	if err := tt.Click("效果图"); err != nil {
		t.Fatal(err)
	}
	imgs := st.LightboxImages.Peek()
	if !st.LightboxOpen.Peek() || len(imgs) != 1 || !imgs[0].Attachable {
		t.Fatalf("image artifact click: open=%v imgs=%+v", st.LightboxOpen.Peek(), imgs)
	}

	if err := tt.Click("架构画板"); err != nil {
		t.Fatal(err)
	}
	if boardOpened != 1 {
		t.Fatalf("board artifact click: boardOpened=%d", boardOpened)
	}

	st.OnOpenGitPanel = func(string) {}
	st.OnCiteFile = func(string, bool) {}

	gitRepo = true
	gitLabels := openDiffMenuLabels(t, func(m *ui.Menu) { st.diffSummaryFileMenu(m, "src/main.go") })
	for _, want := range []string{
		locales.TurnSummaryPreviewDiff(),
		locales.WorkspaceFileOpenInGitPanel(),
		locales.TurnSummaryViewFullFile(),
		locales.CommonCopyPath(),
		locales.WorkspaceFileCiteToInput(),
	} {
		if !containsLabel(gitLabels, want) {
			t.Fatalf("workspace git menu missing %q: %v", want, gitLabels)
		}
	}

	gitRepo = false
	noGitLabels := openDiffMenuLabels(t, func(m *ui.Menu) { st.diffSummaryFileMenu(m, "src/main.go") })
	for _, forbidden := range []string{locales.TurnSummaryPreviewDiff(), locales.WorkspaceFileOpenInGitPanel()} {
		if containsLabel(noGitLabels, forbidden) {
			t.Fatalf("non-git menu must not contain %q: %v", forbidden, noGitLabels)
		}
	}
	for _, want := range []string{locales.TurnSummaryViewFullFile(), locales.CommonCopyPath(), locales.WorkspaceFileCiteToInput()} {
		if !containsLabel(noGitLabels, want) {
			t.Fatalf("non-git menu missing %q: %v", want, noGitLabels)
		}
	}

	outLabels := openDiffMenuLabels(t, func(m *ui.Menu) { st.diffSummaryFileMenu(m, outside) })
	for _, forbidden := range []string{locales.TurnSummaryPreviewDiff(), locales.WorkspaceFileOpenInGitPanel(), locales.WorkspaceFileCiteToInput()} {
		if containsLabel(outLabels, forbidden) {
			t.Fatalf("outside menu must not contain %q: %v", forbidden, outLabels)
		}
	}
	for _, want := range []string{locales.TurnSummaryViewFullFile(), locales.CommonCopyPath()} {
		if !containsLabel(outLabels, want) {
			t.Fatalf("outside menu missing %q: %v", want, outLabels)
		}
	}
}

func TestDiffSummaryCardHidesGroupHeadersForSingleGroup(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState(session.NewHub(nil, t.TempDir(), session.HubHooks{}), nil)
	ts := theme.NewThemeState()
	onlyFiles := &gateway.PiggyUICard{
		Version: 1,
		Kind:    "diff_summary",
		Title:   "仅代码改动",
		Files:   []gateway.PiggyUIDiffFile{{Path: "a.go", Add: 1, Del: 1}},
	}
	tt := ui.NewTester(func() {
		viewDiffSummaryCard(ts, st, st.hub, "single", onlyFiles)
	}, 900, 600)
	defer tt.Close()
	tt.Advance(time.Second)

	if tt.HasText(locales.TurnSummaryFilesGroup()) || tt.HasText(locales.TurnSummaryArtifactsGroup()) {
		t.Fatal("single group card must not display group headers")
	}
}

func TestDiffSummaryCardCollapsibleGroupsAndAutoCollapse(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, t.TempDir(), session.HubHooks{})
	st := NewState(hub, nil)
	ts := theme.NewThemeState()

	files := make([]gateway.PiggyUIDiffFile, 0, 8)
	for i := 1; i <= 8; i++ {
		files = append(files, gateway.PiggyUIDiffFile{
			Path: filepath.ToSlash(filepath.Join("pkg", "mod", string(rune('a'+i-1))+".go")),
			Add:  i * 2,
			Del:  i,
		})
	}
	card := &gateway.PiggyUICard{
		Version: 1,
		Kind:    "diff_summary",
		Title:   "本轮产物",
		Files:   files,
		Artifacts: []gateway.PiggyUITurnArtifact{
			{Kind: "file", Label: "docs/a.csv", Target: "docs/a.csv"},
			{Kind: "board", Label: "会话画板", Target: "board"},
		},
	}

	tt := ui.NewTester(func() {
		viewDiffSummaryCard(ts, st, hub, "many", card)
	}, 900, 700)
	defer tt.Close()
	tt.Advance(time.Second)

	if !tt.HasText(locales.TurnSummaryFilesGroup()) || !tt.HasText("8") {
		t.Fatal("expected collapsible files group header with count")
	}
	if !tt.HasText("+72") || !tt.HasText("-36") {
		t.Fatal("expected aggregated +add -del on files group header")
	}
	if tt.HasText("a.go") {
		t.Fatal("files group exceeding threshold must start collapsed")
	}
	if !tt.HasText("a.csv") {
		t.Fatal("small artifacts group must start expanded")
	}

	if err := tt.Click(locales.TurnSummaryFilesGroup()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("a.go") || !tt.HasText("pkg/mod") {
		t.Fatal("clicking files group header must expand rows with filename and directory")
	}

	if err := tt.Click(locales.TurnSummaryArtifactsGroup()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if tt.HasText("a.csv") {
		t.Fatal("clicking artifacts group header must collapse rows")
	}
}
