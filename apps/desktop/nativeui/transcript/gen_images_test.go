package transcript

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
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

func TestGeneratedImagesNoOuterBorderAndSmoothRevealTransition(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	redURL := solidPNGDataURL(color.RGBA{R: 220, G: 30, B: 40, A: 255})

	const slotKey = "draw:0"
	slot := &RowSlot{
		ID: "tools:1",
		Row: ui.NewSignalFunc(session.TimelineRow{
			ID:         "tools:1",
			Live:       true,
			ImageSlots: []*session.ImageSlot{{Key: slotKey, State: session.ImageSlotWaiting}},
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
		ToolName: "generate_images",
		Images:   []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: redURL}},
	}
	slot.Row.Set(session.TimelineRow{
		ID:         "tools:1",
		ImageSlots: []*session.ImageSlot{{Key: slotKey, State: session.ImageSlotReady, Source: doneEntry}},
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

func TestUnreadableGeneratedImageSaysSo(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	slot := &RowSlot{ID: "tools:1", Row: ui.NewSignalFunc(session.TimelineRow{
		ID: "tools:1",
		ImageSlots: []*session.ImageSlot{{
			Key:    "draw:0",
			State:  session.ImageSlotReady,
			Files:  []string{filepath.Join(t.TempDir(), "gone.png")},
			Source: &session.ToolCallEntry{ToolName: "generate_image"},
		}},
	}, nil)}
	tt := ui.NewTester(func() { viewGeneratedImagesBox(ts, st, slot) }, 320, 160)
	defer tt.Close()
	expectText(t, tt, locales.ReasonImageFile())
}
