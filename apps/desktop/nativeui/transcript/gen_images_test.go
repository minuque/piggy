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
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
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

func TestGeneratedImageRevealsInPlaceAndTheTimerLeaves(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	redURL := solidPNGDataURL(color.RGBA{R: 220, G: 30, B: 40, A: 255})

	const slotKey = "draw:0"
	slot := &RowSlot{
		ID: "tools:1",
		Row: ui.NewSignalFunc(session.TimelineRow{
			ID:         "tools:1",
			Live:       true,
			ImageSlots: []*session.ImageSlot{{Key: slotKey, State: session.ImageSlotWaiting, Start: 60_000}},
		}, nil),
	}

	st.ClockSig.Set(67_000)
	tt := ui.NewTester(func() {
		ui.Box().Style().Children(func() {
			viewGeneratedImagesBox(ts, st, slot)
		})
	}, 640, 240)
	defer tt.Close()

	expectText(t, tt, locales.ToolImagesGenerating())
	expectText(t, tt, "0:07")

	for range 12 {
		tt.Advance(25 * time.Millisecond)
	}
	frame := tt.Image()
	shades := map[color.RGBA]bool{}
	for y := range int(kit.MediaH) {
		for x := range int(kit.MediaW) {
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
	center := func() color.RGBA { return tt.Image().RGBAAt(int(kit.MediaH/2), int(kit.MediaH/2)) }
	midPx := center()

	for range 30 {
		tt.Advance(25 * time.Millisecond)
		if !tt.Animating() {
			break
		}
	}
	finalRect, found := tt.Find(label)
	if !found || finalRect.X != 0 || finalRect.Y != 0 || finalRect.W != kit.MediaH || finalRect.H != kit.MediaH {
		t.Fatalf("a lone square image must be %v on a side with no inset: final rect=%+v", kit.MediaH, finalRect)
	}
	if tt.HasText(locales.ToolImagesGenerating()) || tt.HasText("0:07") {
		t.Fatalf("title and timer must leave with the wait, got %v", tt.Texts())
	}
	endPx := center()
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

func TestSeveralImagesWrapAtOneHeight(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	var images []gateway.ContentPart
	for range 5 {
		images = append(images, gateway.ContentPart{Type: "image", MimeType: "image/png", Data: solidPNGDataURL(color.RGBA{R: 220, G: 30, B: 40, A: 255})})
	}
	entry := &session.ToolCallEntry{ToolName: "generate_images", Images: images}
	slot := &RowSlot{ID: "tools:1", Row: ui.NewSignalFunc(session.TimelineRow{
		ID:         "tools:1",
		ImageSlots: []*session.ImageSlot{{Key: "draw:0", State: session.ImageSlotReady, Source: entry}},
	}, nil)}
	tt := ui.NewTester(func() { viewGeneratedImagesBox(ts, st, slot) }, 400, 300)
	defer tt.Close()
	last := locales.ImagePreviewIndex(entry.ToolName, 5)
	allShown := func() bool {
		for i := range images {
			if _, ok := tt.Find(locales.ImagePreviewIndex(entry.ToolName, i+1)); !ok {
				return false
			}
		}
		return true
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Advance(50 * time.Millisecond)
		if r, ok := tt.Find(last); ok && allShown() && !tt.Animating() {
			want := ui.Rect{X: genImageManyH + theme.Space2, Y: genImageManyH + theme.Space2, W: genImageManyH, H: genImageManyH}
			if r != want {
				t.Fatalf("fifth image at %+v, want %+v", r, want)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the fifth image never showed")
}

func TestSpeechAndVideoWaitAndFailInPlace(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.ClockSig.Set(100_000)
	row := func(state session.ImageSlotState, err string) session.TimelineRow {
		return session.TimelineRow{ID: "tools:1", ImageSlots: []*session.ImageSlot{
			{Key: "a:0", Kind: session.MediaSpeech, State: state, Start: 97_000, Err: err},
			{Key: "v:0", Kind: session.MediaVideo, State: state, Start: 25_000},
		}}
	}
	slot := &RowSlot{ID: "tools:1", Row: ui.NewSignalFunc(row(session.ImageSlotWaiting, ""), nil)}
	tt := ui.NewTester(func() { viewGeneratedImagesBox(ts, st, slot) }, 340, 320)
	defer tt.Close()
	for _, text := range []string{locales.ToolSpeechGenerating(), "0:03", locales.ToolVideoGenerating(), "1:15"} {
		expectText(t, tt, text)
	}
	slot.Row.Set(row(session.ImageSlotFailed, "no credit"))
	tt.Frame()
	expectText(t, tt, "no credit")
	expectText(t, tt, locales.ToolVideoNotGenerated())
	if tt.HasText("1:15") {
		t.Fatal("the timer must leave once the video failed")
	}
}
