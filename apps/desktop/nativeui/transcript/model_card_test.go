package transcript

import (
	"encoding/base64"
	"encoding/json"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func generatedImageCard(t *testing.T, paths []string, inline []gateway.ContentPart) (*State, *ui.Tester) {
	t.Helper()
	queue := make(chan func(), 16)
	hub := session.NewHub(nil, "", session.HubHooks{RunUI: func(fn func()) { queue <- fn }})
	st := NewState(hub, nil)
	entry := &session.ToolCallEntry{ToolName: "generate_images", Target: "painter", Input: json.RawMessage(`{"prompt":"灯塔"}`), Images: inline, ImageFiles: paths}
	tt := ui.NewTester(func() {
		viewToolCard(theme.NewThemeState(), st, hub, "k", entry, func() *session.ToolCallEntry { return entry })
	}, 800, 400)
	t.Cleanup(tt.Close)
	tt.Frame()
	for range paths {
		select {
		case fn := <-queue:
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("the image file was not loaded")
		}
	}
	tt.Frame()
	tt.Frame()
	return st, tt
}

func TestGeneratedImagesOpenTheSavedFileInLightbox(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for i, name := range []string{"a.png", "b.png"} {
		data, _ := base64.StdEncoding.DecodeString(makeTestPNGBase64(t, 40+i, 20, color.RGBA{R: 200, A: 255}))
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	st, tt := generatedImageCard(t, paths, nil)
	if _, ok := tt.Find("灯塔"); !ok {
		t.Fatal("the prompt is missing")
	}
	if err := tt.Click("预览painter 2"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !st.LightboxOpen.Peek() || st.LightboxIndex.Peek() != 1 || len(st.LightboxImages.Peek()) != 2 {
		t.Fatalf("lightbox open=%v index=%d", st.LightboxOpen.Peek(), st.LightboxIndex.Peek())
	}
	if w, h := ui.ImageSize(st.LightboxImages.Peek()[1].Source); w != 41 || h != 20 {
		t.Fatalf("size = %v x %v", w, h)
	}
}

func TestGeneratedImagesFallBackToTheTranscriptCopy(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone.png")
	inline := []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: makeTestPNGBase64(t, 12, 8, color.RGBA{B: 200, A: 255})}}
	st, tt := generatedImageCard(t, []string{missing}, inline)
	if err := tt.Click("预览painter 1"); err != nil {
		t.Fatal(err)
	}
	if w, _ := ui.ImageSize(st.LightboxImages.Peek()[0].Source); w != 12 {
		t.Fatalf("width = %v", w)
	}
	_, bare := generatedImageCard(t, []string{missing}, nil)
	if err := bare.Click("预览painter 1"); err == nil {
		t.Fatal("a missing image must not leave a thumbnail")
	}
}
