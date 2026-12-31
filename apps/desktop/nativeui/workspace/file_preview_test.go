package workspace

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestClassifyFilePreviewByExtension(t *testing.T) {
	cases := []struct {
		path        string
		kind        FilePreviewKind
		previewable bool
	}{
		{"a.png", PreviewKindImage, false},
		{"b.JPEG", PreviewKindImage, false},
		{"c.gif", PreviewKindImage, false},
		{"d.webp", PreviewKindImage, false},
		{"e.bmp", PreviewKindImage, false},
		{"f.tif", PreviewKindImage, false},
		{"g.tiff", PreviewKindImage, false},
		{"icon.svg", PreviewKindSVG, true},
		{"data.csv", PreviewKindTable, true},
		{"data.TSV", PreviewKindTable, true},
		{"flow.mmd", PreviewKindMermaid, true},
		{"arch.mermaid", PreviewKindMermaid, true},
		{"README.md", PreviewKindMarkdown, true},
		{"index.html", PreviewKindHTML, false},
		{"page.htm", PreviewKindHTML, false},
		{"voice.MP3", PreviewKindAudio, false},
		{"clip.mp4", PreviewKindVideo, false},
		{"main.go", PreviewKindText, false},
	}
	for _, tc := range cases {
		if got := classifyFilePreview(tc.path); got != tc.kind {
			t.Errorf("classifyFilePreview(%q) = %v, want %v", tc.path, got, tc.kind)
		}
		if got := isPreviewablePath(tc.path); got != tc.previewable {
			t.Errorf("isPreviewablePath(%q) = %v, want %v", tc.path, got, tc.previewable)
		}
	}
}

func TestParseDelimitedTableLimitsAndFallback(t *testing.T) {
	ok := parseDelimitedTable("name,age\nalice,30\nbob,25\n", ',')
	if ok.Fallback || len(ok.Headers) != 2 || len(ok.Rows) != 2 {
		t.Fatalf("valid csv = %+v", ok)
	}
	tsv := parseDelimitedTable("a\tb\n1\t2\n", '\t')
	if tsv.Fallback || len(tsv.Headers) != 2 || tsv.Rows[0].cells[1] != "2" {
		t.Fatalf("valid tsv = %+v", tsv)
	}

	var manyRows strings.Builder
	manyRows.WriteString("id,val\n")
	for i := range MaxCSVRows {
		fmt.Fprintf(&manyRows, "%d,x\n", i)
	}
	overRows := parseDelimitedTable(manyRows.String(), ',')
	if !overRows.Fallback || overRows.FallbackReason != locales.WorkspaceCsvFallbackBanner(MaxCSVRows, MaxCSVCols) {
		t.Fatalf("over rows must fallback: %+v", overRows)
	}

	var manyCols []string
	for i := range MaxCSVCols + 1 {
		manyCols = append(manyCols, fmt.Sprintf("c%d", i))
	}
	overCols := parseDelimitedTable(strings.Join(manyCols, ",")+"\n", ',')
	if !overCols.Fallback || overCols.FallbackReason != locales.WorkspaceCsvFallbackBanner(MaxCSVRows, MaxCSVCols) {
		t.Fatalf("over cols must fallback: %+v", overCols)
	}
}

func TestFileViewerHTMLAlwaysSourceAndSVGPreviewsDespiteBinaryFlag(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	ts := theme.NewThemeState()

	v := NewFileViewerState()
	v.Path.Set("page.html")
	v.DisplayPath.Set("page.html")
	v.SetText("<h1>HelloHTML</h1>")
	tt := ui.NewTester(func() {
		ViewFileViewer(ts, v, FileViewerOptions{KeyPrefix: "t", ShowHeader: true})
	}, 900, 600)
	defer tt.Close()
	tt.Advance(time.Second)

	if v.CurrentEditor() == nil {
		t.Fatal("html file must always render in source editor")
	}
	if _, ok := tt.Find(locales.WorkspaceFileSource()); ok {
		t.Fatal("html file must not show preview/source toggle")
	}

	svgContent := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40"><rect width="40" height="40" fill="#ff0000"/></svg>`
	v.Path.Set("logo.svg")
	v.DisplayPath.Set("logo.svg")
	v.SourceMode.Set(false)
	v.SetResponse(&gateway.FileTextResponse{Content: svgContent, Size: int64(len(svgContent)), Binary: true})
	tt.Advance(time.Second)

	if tt.HasText(locales.WorkspaceDiffBinary()) {
		t.Fatal("svg with content must preview even when Binary flag is true")
	}
	if _, ok := tt.Find(locales.WorkspaceFileSource()); !ok {
		t.Fatal("svg preview must offer source toggle")
	}
}

func TestFileViewerCSVFallbackBannerAndImageInfoBar(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	ts := theme.NewThemeState()

	var cols []string
	for i := range MaxCSVCols + 1 {
		cols = append(cols, fmt.Sprintf("k%d", i))
	}
	v := NewFileViewerState()
	v.Path.Set("wide.csv")
	v.DisplayPath.Set("wide.csv")
	v.SetText(strings.Join(cols, ",") + "\n")

	tt := ui.NewTester(func() {
		ViewFileViewer(ts, v, FileViewerOptions{KeyPrefix: "t", ShowHeader: true})
	}, 900, 600)
	defer tt.Close()
	tt.Advance(time.Second)

	if !tt.HasText(locales.WorkspaceCsvFallbackBanner(MaxCSVRows, MaxCSVCols)) {
		t.Fatal("oversized csv must display fallback banner")
	}
	if v.CurrentEditor() == nil {
		t.Fatal("oversized csv must fall back to source editor")
	}

	bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 120, 80)))
	v.Clear()
	v.Path.Set("photo.png")
	v.DisplayPath.Set("photo.png")
	v.ImageSrc.Set(bmp)
	v.ImageMeta.Set(kit.PreviewImageMeta{Format: "PNG", Width: 120, Height: 80, Size: 2048})
	v.HasData.Set(true)
	tt.Advance(time.Second)

	if !tt.HasText("PNG · 120 × 80 · 2.0 KB") {
		t.Fatal("image preview must display format, dimensions, and size")
	}
}

func TestPreviewDiffBodyRefreshesWhenTargetSwitches(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.Cwd.Set("/repo")
	st.gitFiles[st.gitFileCacheKey("/repo", "", "", "a.go")] = &gitFileEntry{
		resp: &gateway.GitFileDiffResponse{OldContent: "alpha old\n", NewContent: "alpha new\n"},
	}
	st.gitFiles[st.gitFileCacheKey("/repo", "", "", "b.go")] = &gitFileEntry{
		resp: &gateway.GitFileDiffResponse{OldContent: "beta old\n", NewContent: "beta new\n"},
	}

	st.Preview.DiffPath.Set("a.go")
	st.Preview.Mode.Set(PreviewDiff)
	st.Preview.ensureOpen()

	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		ViewPreviewDialog(ts, st, nil, PreviewActions{})
	}, 1000, 700)
	defer tt.Close()
	tt.Advance(time.Second)

	first := st.Preview.CurrentDiffState()
	if first == nil || !strings.Contains(first.New.String(), "alpha new") {
		t.Fatalf("expected a.go diff loaded, got %v", first)
	}

	st.Preview.DiffPath.Set("b.go")
	st.GitFileCacheRev.Set(st.GitFileCacheRev.Peek() + 1)
	tt.Advance(time.Second)

	second := st.Preview.CurrentDiffState()
	if second == nil || !strings.Contains(second.New.String(), "beta new") {
		t.Fatalf("expected b.go diff after switching target, got %v", second)
	}
}
