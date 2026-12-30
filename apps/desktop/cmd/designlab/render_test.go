package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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

func TestExecuteRenderPlanInteractiveStepsAndFilmstrip(t *testing.T) {
	dir := t.TempDir()
	baseImg := filepath.Join(dir, "dialogs-base.png")
	openImg := filepath.Join(dir, "dialogs-open.png")
	afterImg := filepath.Join(dir, "dialogs-after.png")
	stripImg := filepath.Join(dir, "dialogs-strip.png")

	results, err := executeRenderPlan(renderPlan{
		Scale:      2,
		FreezeTime: true,
		Jobs: []renderJob{
			{ID: "base", Page: "dialogs", Theme: "light", Bare: true, Width: 960, Height: 640, Out: baseImg},
			{
				ID:     "open",
				Page:   "dialogs",
				Theme:  "light",
				Bare:   true,
				Width:  960,
				Height: 640,
				Steps: []renderStep{
					{Action: "click-text", Value: "普通确认"},
					{Action: "wait-text", Value: "切换到新分支？"},
				},
				Out: openImg,
			},
			{ID: "after", Page: "dialogs", Theme: "light", Bare: true, Width: 960, Height: 640, Out: afterImg},
			{
				ID:     "strip",
				Page:   "dialogs",
				Theme:  "dark",
				Bare:   true,
				Width:  960,
				Height: 640,
				Steps:  []renderStep{{Action: "click-text", Value: "普通确认"}},
				Frames: []int{0, 80, 160},
				Out:    stripImg,
			},
		},
	})
	if err != nil {
		t.Fatalf("executeRenderPlan failed: %v", err)
	}
	if len(results) != 4 {
		t.Fatalf("results=%d want=4", len(results))
	}

	baseBytes, err := os.ReadFile(baseImg)
	if err != nil {
		t.Fatal(err)
	}
	openBytes, err := os.ReadFile(openImg)
	if err != nil {
		t.Fatal(err)
	}
	afterBytes, err := os.ReadFile(afterImg)
	if err != nil {
		t.Fatal(err)
	}
	if string(baseBytes) == string(openBytes) {
		t.Fatalf("click-text 未触发界面变化，base 与 open 像素完全相同")
	}
	if string(baseBytes) != string(afterBytes) {
		t.Fatalf("上一个交互 job 的状态泄漏到了下一个静态 job")
	}

	wantStripW := 960*2*3 + 2*2
	if results[3].Width != wantStripW || results[3].Height != 640*2 {
		t.Fatalf("filmstrip size=%dx%d want=%dx%d", results[3].Width, results[3].Height, wantStripW, 640*2)
	}
}

func TestPlayBarResetsState(t *testing.T) {
	prevBare, prevPlay, prevPrefix := labBare, labPlay, labTitlePrefix
	labBare, labPlay, labTitlePrefix = true, true, "After"
	t.Cleanup(func() {
		labBare, labPlay, labTitlePrefix = prevBare, prevPlay, prevPrefix
	})

	sh, tt := openLab(t, "dialogs")
	if !tt.HasText("重置") || !tt.HasText("After") {
		t.Fatalf("试玩微条未渲染，texts=%v", tt.Texts())
	}
	if err := tt.Click("普通确认"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("切换到新分支？") {
		t.Fatalf("点击后未打开确认弹框")
	}
	tt.Key(0, ui.KeyEscape)
	sh.reset()
	tt.Advance(300 * time.Millisecond)
	if sh.resetSeq.Peek() != 1 {
		t.Fatalf("resetSeq=%d want=1", sh.resetSeq.Peek())
	}
}
