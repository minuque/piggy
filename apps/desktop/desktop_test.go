package main

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/minuque/piggy/apps/desktop/resources"
)

func TestValidationHelpers(t *testing.T) {
	if !validateExternalURL("https://example.com") || validateExternalURL("file:///etc/passwd") {
		t.Fatal("unexpected external URL validation result")
	}
}

func TestDerivedAppIconPNG(t *testing.T) {
	appIconPNG := resources.AppIconPNG()
	pngSig := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	if !bytes.HasPrefix(appIconPNG, pngSig) {
		t.Fatalf("expected derived appIconPNG to be a valid PNG (%d bytes)", len(appIconPNG))
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(appIconPNG))
	if err != nil {
		t.Fatalf("decode app icon: %v", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		t.Fatalf("unexpected icon size %dx%d", cfg.Width, cfg.Height)
	}
}
