package resources

import (
	"bytes"
	"os"
	"testing"
)

func TestAppIconPNGMatchesDerived(t *testing.T) {
	committed, err := os.ReadFile("icon.png")
	if err != nil {
		t.Fatalf("read committed icon.png: %v", err)
	}
	derived := AppIconPNG()
	if len(derived) == 0 {
		t.Fatal("derived app icon png is empty")
	}
	if !bytes.Equal(committed, derived) {
		t.Fatalf("committed icon.png differs from the png derived from icon.svg: regenerate with `go run ./cmd/genappicon` in apps/desktop")
	}
}
