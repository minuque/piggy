package kit

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNormalizeLocalPathRejectsNetworkAndNUL(t *testing.T) {
	blocked := []string{
		"",
		"   ",
		`\\server\share\a.png`,
		`//server/share/a.png`,
		`\\?\UNC\server\share\a.png`,
		`//?/UNC/server/share/a.png`,
		`\\.\pipe\piggy`,
		`file://server/share/a.png`,
		`file://10.0.0.1/c$/a.png`,
		`file:////server/share/a.png`,
		`file:///\\server\share\a.png`,
		`file:///%2f/server/share/a.png`,
		`file:///%5c%5cserver%5cshare/a.png`,
		`file:%2f%2fserver/share/a.png`,
		`%2f%2fserver/share/a.png`,
		`%2F%2Fserver/share/a.png`,
		`%252f%252fserver/share/a.png`,
		`%5c%5cserver%5cshare%5ca.png`,
		`%255c%255cserver%5cshare/a.png`,
		"src/a.go\x00.png",
		"src/a.go%00.png",
		"file:///tmp/a%00.png",
		`%2f%2fserver/%ZZ`,
		`https://example.com/a.png`,
		`smb://server/share/a.png`,
		`mailto:a@b.com`,
	}
	for _, raw := range blocked {
		if got, ok := NormalizeLocalPath(raw); ok {
			t.Errorf("NormalizeLocalPath(%q) = %q, true; want rejected", raw, got)
		}
	}
}

func TestNormalizeLocalPathAcceptsLocalTildeAndSpaces(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no user home dir")
	}
	got, ok := NormalizeLocalPath("~/My Docs/notes.md")
	if !ok {
		t.Fatal("expected tilde path with space to normalize")
	}
	want := filepath.Clean(filepath.Join(home, "My Docs", "notes.md"))
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	got, ok = NormalizeLocalPath("docs/my%20notes.md")
	if !ok || !strings.HasSuffix(filepath.ToSlash(got), "docs/my notes.md") {
		t.Fatalf("got %q, %v; want docs/my notes.md", got, ok)
	}

	got, ok = NormalizeLocalPath("docs/100% done.txt")
	if !ok || !strings.HasSuffix(filepath.ToSlash(got), "docs/100% done.txt") {
		t.Fatalf("literal percent failed: %q, %v", got, ok)
	}

	got, ok = NormalizeLocalPath("file://localhost/tmp/my%20file.txt")
	if !ok || !strings.HasSuffix(filepath.ToSlash(got), "tmp/my file.txt") {
		t.Fatalf("file://localhost failed: %q, %v", got, ok)
	}

	if runtime.GOOS == "windows" {
		got, ok = NormalizeLocalPath("file:///C:/Users/me/My%20Docs/a.go")
		if !ok || got != `C:\Users\me\My Docs\a.go` {
			t.Fatalf("windows file URL got %q, %v", got, ok)
		}
	}
}

func TestIsPathWithinBlocksTraversalAndSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	insideFile := filepath.Join(root, "sub", "a.png")
	if err := os.MkdirAll(filepath.Dir(insideFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(insideFile, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outside, "secret.png")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	if !IsPathWithin(insideFile, root) {
		t.Fatal("expected inside file to be allowed")
	}
	if IsPathWithin(outsideFile, root) {
		t.Fatal("expected outside file to be rejected")
	}
	if IsPathWithin(filepath.Join(root, "..", "escape.png"), root) {
		t.Fatal("expected traversal path to be rejected")
	}
	if IsPathWithin(`\\server\share\a.png`, root) {
		t.Fatal("expected UNC path to be rejected")
	}

	linkPath := filepath.Join(root, "escape-link.png")
	if err := os.Symlink(outsideFile, linkPath); err == nil {
		if IsPathWithin(linkPath, root) {
			t.Fatal("expected symlink escaping root to be rejected")
		}
	}

	brokenEscape := filepath.Join(root, "broken-escape-link.png")
	if err := os.Symlink(filepath.Join(outside, "missing.png"), brokenEscape); err == nil {
		if IsPathWithin(brokenEscape, root) {
			t.Fatal("expected broken symlink escaping root to be rejected")
		}
	}

	missingInside := filepath.Join(root, "newdir", "App.go")
	if rel, ok := RelPathWithin(missingInside, root); !ok || rel != "newdir/App.go" {
		t.Fatalf("RelPathWithin(missingInside, root) = (%q, %v); want (newdir/App.go, true)", rel, ok)
	}

	aliasDir := filepath.Join(t.TempDir(), "ws-alias")
	if err := os.Symlink(root, aliasDir); err == nil {
		aliasedMissing := filepath.Join(aliasDir, "src", "App.go")
		if rel, ok := RelPathWithin(aliasedMissing, aliasDir); !ok || rel != "src/App.go" {
			t.Fatalf("RelPathWithin(aliasedMissing, aliasDir) = (%q, %v); want (src/App.go, true)", rel, ok)
		}
		if rel, ok := RelPathWithin(aliasedMissing, root); !ok || rel != "src/App.go" {
			t.Fatalf("RelPathWithin(aliasedMissing, root) = (%q, %v); want (src/App.go, true)", rel, ok)
		}
	}
}

func TestCanOpenExternallyWhitelist(t *testing.T) {
	allowed := []string{
		"report.pdf",
		"sheet.xlsx",
		"notes.md",
		"photo.png",
		"clip.mp4",
		"audio.mp3",
		"main.go",
		"view.tsx",
		"config.json",
		"README.TXT",
		"~/My Docs/guide.pdf",
	}
	for _, p := range allowed {
		if !CanOpenExternally(p) {
			t.Errorf("CanOpenExternally(%q) = false; want true", p)
		}
	}

	denied := []string{
		"app.exe",
		"run.bat",
		"run.cmd",
		"script.ps1",
		"macro.vbs",
		"shortcut.lnk",
		"dialog.hta",
		"setup.msi",
		"saver.scr",
		"payload.js",
		"payload.mjs",
		"payload.py",
		"payload.sh",
		"page.html",
		"page.htm",
		"vector.svg",
		"drop.exe.",
		"drop.bat ",
		"noext",
		"unknown.bin",
		`\\server\share\report.pdf`,
		`file://evil/share/report.pdf`,
		`%2f%2fserver/share/report.pdf`,
	}
	for _, p := range denied {
		if CanOpenExternally(p) {
			t.Errorf("CanOpenExternally(%q) = true; want false", p)
		}
	}
}
