package kit

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestIsPathWithinWindowsShortPathNonExistentChild(t *testing.T) {
	base := filepath.Join(t.TempDir(), "long-workspace-folder-name")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	shortBase, err := windowsShortPath(base)
	if err != nil || shortBase == base {
		t.Skipf("short path unavailable: %q (%v)", shortBase, err)
	}
	missing := filepath.Join(shortBase, "src", "App.go")
	if !IsPathWithin(missing, shortBase) {
		t.Fatalf("expected non-existent child %q under 8.3 short path %q to be within workspace", missing, shortBase)
	}
	if !IsPathWithin(missing, base) {
		t.Fatalf("expected 8.3 short child %q to be within long base %q", missing, base)
	}
	if rel, ok := RelPathWithin(missing, shortBase); !ok || rel != "src/App.go" {
		t.Fatalf("RelPathWithin(%q, %q) = (%q, %v); want (src/App.go, true)", missing, shortBase, rel, ok)
	}
	if rel, ok := RelPathWithin(missing, base); !ok || rel != "src/App.go" {
		t.Fatalf("RelPathWithin(%q, %q) = (%q, %v); want (src/App.go, true)", missing, base, rel, ok)
	}
}

func windowsShortPath(p string) (string, error) {
	ptr, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return "", err
	}
	buf := make([]uint16, len(p)+64)
	n, err := windows.GetShortPathName(ptr, &buf[0], uint32(len(buf)))
	if err != nil {
		return "", err
	}
	if int(n) > len(buf) {
		buf = make([]uint16, n)
		n, err = windows.GetShortPathName(ptr, &buf[0], uint32(len(buf)))
		if err != nil {
			return "", err
		}
	}
	return windows.UTF16ToString(buf[:n]), nil
}
