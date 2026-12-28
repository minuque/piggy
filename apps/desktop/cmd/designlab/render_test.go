package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestExecuteRenderPlanDirectAndAutoCrop(t *testing.T) {
	dir := t.TempDir()
	btnLight := filepath.Join(dir, "buttons-light.png")
	btnDark := filepath.Join(dir, "buttons-dark.png")
	tagPart := filepath.Join(dir, "tags-diff.png")
	tokens := filepath.Join(dir, "tokens.png")

	results, err := executeRenderPlan(renderPlan{
		Scale:      2,
		FreezeTime: true,
		Jobs: []renderJob{
			{ID: "buttons", Page: "buttons", Theme: "light", Bare: true, Out: btnLight},
			{ID: "buttons", Page: "buttons", Theme: "dark", Bare: true, Out: btnDark},
			{ID: "tags", Page: "tags", Theme: "light", Bare: true, Part: "diff", Out: tagPart},
			{ID: "tokens", Page: "tokens", Theme: "dark", Bare: true, Out: tokens},
		},
	})
	if err != nil {
		t.Fatalf("executeRenderPlan failed: %v", err)
	}
	if len(results) != 4 {
		t.Fatalf("results=%d want=4", len(results))
	}
	if results[0].Width != 1920 || results[1].Width != 1920 {
		t.Fatalf("buttons width got %d / %d want 1920", results[0].Width, results[1].Width)
	}
	if results[0].Height <= results[2].Height {
		t.Fatalf("4-part buttons height %d should exceed 1-part tags height %d", results[0].Height, results[2].Height)
	}
	if results[2].Height >= 900 {
		t.Fatalf("1-part tags height %d should stay tightly cropped", results[2].Height)
	}
	if results[3].Title != "颜色" {
		t.Fatalf("alias tokens title=%q want=颜色", results[3].Title)
	}

	checkPNG := func(path string, wantW, wantH int) {
		t.Helper()
		f, err := os.Open(path)
		if err != nil {
			t.Fatalf("open %s: %v", path, err)
		}
		defer f.Close()
		cfg, err := png.DecodeConfig(f)
		if err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		if cfg.Width != wantW || cfg.Height != wantH {
			t.Fatalf("%s size=%dx%d want=%dx%d", path, cfg.Width, cfg.Height, wantW, wantH)
		}
	}
	checkPNG(btnLight, results[0].Width, results[0].Height)
	checkPNG(btnDark, results[1].Width, results[1].Height)
	checkPNG(tagPart, results[2].Width, results[2].Height)
	checkPNG(tokens, results[3].Width, results[3].Height)
}
