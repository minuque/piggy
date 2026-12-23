package kit

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestDecodeDataURLSVG(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 40" width="120" height="40"><rect x="4" y="4" width="112" height="32" rx="6" fill="#6e79d6"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(raw))
	src, err := DecodeDataURL(uri)
	if err != nil {
		t.Fatalf("DecodeDataURL failed: %v", err)
	}
	if src == nil {
		t.Fatal("DecodeDataURL returned nil image source")
	}
}

func TestDecodeImageFileRejectsUnsafeFiles(t *testing.T) {
	dir := t.TempDir()
	big := filepath.Join(dir, "big.png")
	if err := os.WriteFile(big, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, imageFileMaxBytes+1); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"", "a.png", dir, big, filepath.Join(dir, "missing.png"), `\\127.0.0.1\share\a.png`} {
		if _, err := decodeImageFile(path); err == nil {
			t.Fatalf("%q was accepted", path)
		}
	}
}
