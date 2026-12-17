package platform

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestScaleIconPNG(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 96, 96))
	for y := range 96 {
		for x := range 96 {
			src.SetNRGBA(x, y, color.NRGBA{R: 200, G: 80, B: 40, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	scaled := ScaleIconPNG(raw, 48)
	cfg, err := png.DecodeConfig(bytes.NewReader(scaled))
	if err != nil {
		t.Fatalf("decode scaled PNG: %v", err)
	}
	if cfg.Width != 48 || cfg.Height != 48 {
		t.Fatalf("expected 48x48 scaled icon, got %dx%d", cfg.Width, cfg.Height)
	}
	if got := ScaleIconPNG(raw, 96); !bytes.Equal(got, raw) {
		t.Fatal("expected same-size icon to be returned unchanged")
	}
	if got := ScaleIconPNG(nil, 48); len(got) != 0 {
		t.Fatal("expected empty icon to stay empty")
	}
}
