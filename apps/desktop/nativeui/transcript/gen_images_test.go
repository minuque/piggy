package transcript

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func solidPNGDataURL(col color.RGBA) string {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			img.SetRGBA(x, y, col)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestCollectGeneratedImagesAsyncPollingLifecycle(t *testing.T) {
	genRunning := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generate_image",
		Running:         true,
		StartedAt:       1000,
		GeneratedImages: true,
	}
	items := collectGeneratedImages(session.TimelineRow{
		ID:    "tools:1",
		Live:  true,
		Steps: []session.ToolStep{{Kind: "tool", Tool: genRunning}},
	})
	if len(items) != 1 || items[0].kind != genImageRunning || items[0].startedAt != 1000 {
		t.Fatalf("step 1 (running): got %+v", items)
	}
	stableKey := items[0].key

	genPending := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generate_image",
		Running:         false,
		StartedAt:       1000,
		Output:          `{"id":"job-1","status":"pending"}`,
		GeneratedImages: true,
	}
	items = collectGeneratedImages(session.TimelineRow{
		ID:    "tools:1",
		Live:  true,
		Steps: []session.ToolStep{{Kind: "tool", Tool: genPending}},
	})
	if len(items) != 1 || items[0].kind != genImageRunning || items[0].key != stableKey || items[0].startedAt != 1000 {
		t.Fatalf("step 2 (gap after async start): card vanished or reset: %+v", items)
	}

	poll1Running := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generation_result",
		Input:           json.RawMessage(`{"id":"job-1"}`),
		Running:         true,
		StartedAt:       21000,
		GeneratedImages: true,
	}
	items = collectGeneratedImages(session.TimelineRow{
		ID:   "tools:1",
		Live: true,
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: genPending},
			{Kind: "tool", Tool: poll1Running},
		},
	})
	if len(items) != 1 || items[0].kind != genImageRunning || items[0].key != stableKey || items[0].startedAt != 1000 {
		t.Fatalf("step 3 (poll 1 running): duplicated or reset: %+v", items)
	}

	poll1Pending := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generation_result",
		Input:           json.RawMessage(`{"id":"job-1"}`),
		Running:         false,
		StartedAt:       21000,
		Output:          `Still generating (id: job-1)`,
		GeneratedImages: true,
	}
	items = collectGeneratedImages(session.TimelineRow{
		ID:   "tools:1",
		Live: true,
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: genPending},
			{Kind: "tool", Tool: poll1Pending},
		},
	})
	if len(items) != 1 || items[0].kind != genImageRunning || items[0].key != stableKey || items[0].startedAt != 1000 {
		t.Fatalf("step 4 (gap after poll 1): vanished or reset: %+v", items)
	}

	poll2Done := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generation_result",
		Input:           json.RawMessage(`{"id":"job-1"}`),
		Running:         false,
		StartedAt:       42000,
		ImageFiles:      []string{`C:\out\done.png`},
		GeneratedImages: true,
	}
	items = collectGeneratedImages(session.TimelineRow{
		ID:   "tools:1",
		Live: false,
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: genPending},
			{Kind: "tool", Tool: poll1Pending},
			{Kind: "tool", Tool: poll2Done},
		},
	})
	if len(items) != 1 || items[0].kind != genImageReady || items[0].key != stableKey || items[0].spec.File != `C:\out\done.png` {
		t.Fatalf("step 5 (poll 2 done): got %+v, want ready with key %q", items, stableKey)
	}
}

func TestCollectGeneratedImagesParallelAndAbortedAndVideo(t *testing.T) {
	gen1 := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generate_image",
		StartedAt:       1000,
		Output:          `{"id":"j1","status":"pending"}`,
		GeneratedImages: true,
	}
	gen2 := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generate_image",
		StartedAt:       1500,
		Output:          `{"id":"j2","status":"pending"}`,
		GeneratedImages: true,
	}
	poll2Done := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generation_result",
		Input:           json.RawMessage(`{"id":"j2"}`),
		ImageFiles:      []string{`C:\out\two.png`},
		GeneratedImages: true,
	}

	items := collectGeneratedImages(session.TimelineRow{
		ID:   "tools:2",
		Live: true,
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: gen1},
			{Kind: "tool", Tool: gen2},
			{Kind: "tool", Tool: poll2Done},
		},
	})
	if len(items) != 2 {
		t.Fatalf("parallel jobs len = %d, want 2: %+v", len(items), items)
	}
	if items[0].kind != genImageRunning || items[0].key != "tools:2:tl:0:0" {
		t.Fatalf("slot 0 = %+v, want running tools:2:tl:0:0", items[0])
	}
	if items[1].kind != genImageReady || items[1].key != "tools:2:tl:1:0" || items[1].spec.File != `C:\out\two.png` {
		t.Fatalf("slot 1 = %+v, want ready tools:2:tl:1:0", items[1])
	}

	stopped := collectGeneratedImages(session.TimelineRow{
		ID:   "tools:2",
		Live: false,
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: gen1},
		},
	})
	if len(stopped) != 0 {
		t.Fatalf("unresolved pending slot after turn ended must disappear, got %+v", stopped)
	}

	vidStart := &session.ToolCallEntry{
		ToolName: "mcp__magpie__magpie_image__generate_video",
		Output:   `{"id":"vid-1","status":"pending"}`,
	}
	vidPoll := &session.ToolCallEntry{
		ToolName:        "mcp__magpie__magpie_image__generation_result",
		Input:           json.RawMessage(`{"id":"vid-1"}`),
		Running:         true,
		GeneratedImages: true,
	}
	vidItems := collectGeneratedImages(session.TimelineRow{
		ID:   "tools:3",
		Live: true,
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: vidStart},
			{Kind: "tool", Tool: vidPoll},
		},
	})
	if len(vidItems) != 0 {
		t.Fatalf("video generation_result must not show image card, got %+v", vidItems)
	}
}

func TestCollectScreenshotRetryKeepsOneWaitingSlot(t *testing.T) {
	shot := func(running bool, files ...string) session.ToolStep {
		return session.ToolStep{Kind: "tool", Tool: &session.ToolCallEntry{
			ToolName: "codemode", Running: running, ScreenshotImage: true,
			GeneratedImages: running || len(files) > 0, ImageFiles: files,
		}}
	}
	other := session.ToolStep{Kind: "tool", Tool: &session.ToolCallEntry{ToolName: "edit", Running: true}}
	collect := func(live bool, steps ...session.ToolStep) []genImageItem {
		return collectGeneratedImages(session.TimelineRow{ID: "tools:4", Live: live, Steps: steps})
	}
	const key = "tools:4:tl:0:0"

	for name, steps := range map[string][]session.ToolStep{
		"running":       {shot(true)},
		"failed":        {shot(false)},
		"retry running": {shot(false), shot(true)},
	} {
		items := collect(true, steps...)
		if len(items) != 1 || items[0].kind != genImageRunning || items[0].key != key {
			t.Fatalf("%s: got %+v, want one waiting slot %q", name, items, key)
		}
	}
	items := collect(true, shot(false), shot(false, `C:\out\shot.png`))
	if len(items) != 1 || items[0].kind != genImageReady || items[0].key != key {
		t.Fatalf("retry done: got %+v, want ready slot %q", items, key)
	}
	if items := collect(true, shot(false), other); len(items) != 0 {
		t.Fatalf("failed screenshot must release its slot once another tool runs, got %+v", items)
	}
	if items := collect(false, shot(false)); len(items) != 0 {
		t.Fatalf("failed screenshot must disappear after the turn ends, got %+v", items)
	}
	if items := collect(true, shot(false, `C:\out\a.png`), shot(true)); len(items) != 2 || items[0].kind != genImageReady || items[1].kind != genImageRunning {
		t.Fatalf("new screenshot must not replace a finished one, got %+v", items)
	}
}

func TestGeneratedImagesNoOuterBorderAndSmoothRevealTransition(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	redURL := solidPNGDataURL(color.RGBA{R: 220, G: 30, B: 40, A: 255})

	runningEntry := &session.ToolCallEntry{
		ToolName:        "generate_images",
		Running:         true,
		StartedAt:       1000,
		GeneratedImages: true,
	}
	slot := &RowSlot{
		ID: "tools:1",
		Row: ui.NewSignalFunc(session.TimelineRow{
			ID:    "tools:1",
			Live:  true,
			Steps: []session.ToolStep{{Kind: "tool", Tool: runningEntry}},
		}, nil),
	}

	tt := ui.NewTester(func() {
		ui.Box().Style().Children(func() {
			viewGeneratedImagesBox(ts, st, slot)
		})
	}, 320, 160)
	defer tt.Close()

	if texts := tt.Texts(); len(texts) != 0 {
		t.Fatalf("running wait tile must not render top-right timer badge, got texts=%v", texts)
	}

	for range 12 {
		tt.Advance(25 * time.Millisecond)
	}
	frame := tt.Image()
	shades := map[color.RGBA]bool{}
	for y := range int(genImageTileH) {
		for x := range int(genImageTileW) {
			shades[frame.RGBAAt(x, y)] = true
		}
	}
	if len(shades) < 8 {
		t.Fatalf("running tile must draw the halftone waiting canvas, got %d distinct colors", len(shades))
	}

	doneEntry := &session.ToolCallEntry{
		ToolName:        "generate_images",
		Running:         false,
		StartedAt:       1000,
		Images:          []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: redURL}},
		GeneratedImages: true,
	}
	slot.Row.Set(session.TimelineRow{
		ID:    "tools:1",
		Live:  false,
		Steps: []session.ToolStep{{Kind: "tool", Tool: doneEntry}},
	})
	tt.Frame()

	label := locales.ImagePreviewIndex(doneEntry.ToolName, 1)
	var btnRect ui.Rect
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if r, found := tt.Find(label); found {
			btnRect = r
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if btnRect.W <= 0 || btnRect.H <= 0 {
		t.Fatalf("ready image button %q did not appear", label)
	}
	if !tt.Animating() {
		t.Fatal("expected reveal transition animation when image appears in place of waiting canvas")
	}

	tt.Advance(60 * time.Millisecond)
	midPx := tt.Image().RGBAAt(int(genImageTileW/2), int(genImageTileH/2))

	for range 30 {
		tt.Advance(25 * time.Millisecond)
		if !tt.Animating() {
			break
		}
	}
	finalRect, found := tt.Find(label)
	if !found || finalRect.X != 0 || finalRect.Y != 0 || finalRect.W != genImageTileW || finalRect.H != genImageTileH {
		t.Fatalf("outer gen-images container must have no padding/border inset: final rect=%+v", finalRect)
	}
	endPx := tt.Image().RGBAAt(int(genImageTileW/2), int(genImageTileH/2))
	if endPx.R < 200 || endPx.G > 60 {
		t.Fatalf("final image pixel = %+v, want opaque red image", endPx)
	}
	if midPx == endPx {
		t.Fatalf("mid-transition pixel %+v already identical to final %+v; expected gradual fade-in", midPx, endPx)
	}
}
