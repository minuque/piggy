package transcript

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func TestOnLinkLeavesAnchorsToMarkdown(t *testing.T) {
	var opened []string
	st := &State{openExternal: func(url string) { opened = append(opened, url) }}
	if st.onLink("#usage") || len(opened) != 0 {
		t.Fatalf("anchor should fall through, opened %v", opened)
	}
	if !st.onLink("https://example.com") || len(opened) != 1 {
		t.Fatalf("external link should be handled, opened %v", opened)
	}
}

func TestOnLinkRoutesLocalFilesDirsAndBlocksUnsafe(t *testing.T) {
	cwd := t.TempDir()
	subDir := filepath.Join(cwd, "src")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	filePath := filepath.Join(subDir, "my file.go")
	if err := os.WriteFile(filePath, []byte("package src\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var openedFiles []string
	var openedLines []int
	var openedPaths []string
	var openedExternal []string
	st := &State{
		OnOpenFile: func(path string, line int) {
			openedFiles = append(openedFiles, path)
			openedLines = append(openedLines, line)
		},
		OpenPath:     func(path string) { openedPaths = append(openedPaths, path) },
		openExternal: func(url string) { openedExternal = append(openedExternal, url) },
	}

	target, ok := parseMarkdownLocalLink("src/a.go:12", cwd)
	if !ok || target.line != 12 || target.isDir || !strings.HasSuffix(filepath.ToSlash(target.path), "src/a.go") {
		t.Fatalf("relative link with line = %+v, %v", target, ok)
	}

	target, ok = parseMarkdownLocalLink("src/my%20file.go:3-8", cwd)
	if !ok || target.line != 3 || target.endLine != 8 || target.path != filePath {
		t.Fatalf("space link with range = %+v, %v", target, ok)
	}

	target, ok = parseMarkdownLocalLink("docs/DESIGN.md#L10-L20", cwd)
	if !ok || target.line != 10 || target.endLine != 20 {
		t.Fatalf("hash line range = %+v, %v", target, ok)
	}

	target, ok = parseMarkdownLocalLink("~/notes/todo.md:5", cwd)
	if !ok || target.line != 5 || !filepath.IsAbs(target.path) {
		t.Fatalf("tilde link = %+v, %v", target, ok)
	}

	target, ok = parseMarkdownLocalLink("src/", cwd)
	if !ok || !target.isDir {
		t.Fatalf("dir link = %+v, %v", target, ok)
	}

	if _, ok := parseMarkdownLocalLink("example.com/path", cwd); ok {
		t.Fatal("hostname path should not resolve as local file")
	}
	if _, ok := parseMarkdownLocalLink("localhost:3000", cwd); ok {
		t.Fatal("localhost:3000 should not resolve as local file")
	}

	if !st.onLink("src/a.go:12") || len(openedFiles) != 1 || openedLines[0] != 12 || len(openedExternal) != 0 {
		t.Fatalf("local file link misrouted: files=%v lines=%v ext=%v", openedFiles, openedLines, openedExternal)
	}
	if !st.onLink("src/") || len(openedPaths) != 1 || len(openedExternal) != 0 {
		t.Fatalf("local dir link misrouted: paths=%v ext=%v", openedPaths, openedExternal)
	}

	for _, bad := range []string{
		`\\server\share\a.go`,
		`//server/share/a.go`,
		`file://evil/share/a.go`,
		`%2f%2fserver/share/a.go`,
		`%5c%5cserver%5cshare%5ca.go`,
		"src/a.go%00.go",
	} {
		if !st.onLink(bad) {
			t.Errorf("blocked path %q should be swallowed", bad)
		}
	}
	if len(openedExternal) != 0 || len(openedFiles) != 1 || len(openedPaths) != 1 {
		t.Fatalf("blocked paths triggered callbacks: files=%v paths=%v ext=%v", openedFiles, openedPaths, openedExternal)
	}
}

func TestLoadMarkdownImageFromRootsRestrictsScopeAndSize(t *testing.T) {
	cwd := t.TempDir()
	attDir := t.TempDir()
	outside := t.TempDir()

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	pngBytes := buf.Bytes()

	cwdImg := filepath.Join(cwd, "ok.png")
	attImg := filepath.Join(attDir, "att.png")
	outsideImg := filepath.Join(outside, "secret.png")
	bigImg := filepath.Join(cwd, "big.png")

	for _, p := range []string{cwdImg, attImg, outsideImg} {
		if err := os.WriteFile(p, pngBytes, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(bigImg, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(bigImg, kit.ImageFileMaxBytes+1); err != nil {
		t.Fatal(err)
	}

	if src, err := loadMarkdownImageFromRoots("ok.png", cwd, []string{attDir}); err != nil || src == nil {
		t.Fatalf("cwd image failed: %v", err)
	}
	if src, err := loadMarkdownImageFromRoots(attImg, cwd, []string{attDir}); err != nil || src == nil {
		t.Fatalf("attachment dir image failed: %v", err)
	}
	if _, err := loadMarkdownImageFromRoots(outsideImg, cwd, []string{attDir}); err == nil {
		t.Fatal("outside image should be rejected")
	}
	if _, err := loadMarkdownImageFromRoots("../"+filepath.Base(outside)+"/secret.png", cwd, []string{attDir}); err == nil {
		t.Fatal("traversal image should be rejected")
	}
	if _, err := loadMarkdownImageFromRoots(bigImg, cwd, []string{attDir}); err == nil {
		t.Fatal("oversized image should be rejected")
	}
	for _, bad := range []string{`\\server\share\a.png`, `file://host/share/a.png`, `%2f%2fserver/share/a.png`} {
		if _, err := loadMarkdownImageFromRoots(bad, cwd, []string{attDir}); err == nil {
			t.Fatalf("unsafe image %q should be rejected", bad)
		}
	}
	escapeLink := filepath.Join(cwd, "escape.png")
	if err := os.Symlink(outsideImg, escapeLink); err == nil {
		if _, err := loadMarkdownImageFromRoots("escape.png", cwd, []string{attDir}); err == nil {
			t.Fatal("symlink escaping cwd should be rejected")
		}
	}
}
