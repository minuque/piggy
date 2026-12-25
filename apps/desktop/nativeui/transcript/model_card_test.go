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
	hub := session.NewHub(nil, "", session.HubHooks{})
	st := NewState(hub, nil)
	entry := &session.ToolCallEntry{ToolName: "generate_images", Target: "painter", Input: json.RawMessage(`{"prompt":"灯塔"}`), Images: inline, ImageFiles: paths}
	tt := ui.NewTester(func() {
		ts := theme.NewThemeState()
		viewToolCard(ts, st, hub, "k", entry, func() *session.ToolCallEntry { return entry })
		viewImageLightbox(ts, st)
	}, 800, 400)
	t.Cleanup(tt.Close)
	return st, tt
}

func eventually(t *testing.T, tt *ui.Tester, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		tt.Frame()
		if ok() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s; texts=%v", what, tt.Texts())
		}
	}
}

func clickWhenShown(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	eventually(t, tt, "no "+label, func() bool { return tt.Click(label) == nil })
}

func expectText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	eventually(t, tt, "no "+text, func() bool {
		_, ok := tt.Find(text)
		return ok
	})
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
	clickWhenShown(t, tt, "预览painter 2")
	tt.Frame()
	if !st.LightboxOpen.Peek() || st.LightboxIndex.Peek() != 1 || len(st.LightboxImages.Peek()) != 2 {
		t.Fatalf("lightbox open=%v index=%d", st.LightboxOpen.Peek(), st.LightboxIndex.Peek())
	}
	expectText(t, tt, "painter · 41 × 20 · 2 / 2")
}

func TestGeneratedImagesFallBackToTheTranscriptCopy(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone.png")
	inline := []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: makeTestPNGBase64(t, 12, 8, color.RGBA{B: 200, A: 255})}}
	_, tt := generatedImageCard(t, []string{missing}, inline)
	clickWhenShown(t, tt, "预览painter 1")
	expectText(t, tt, "painter · 12 × 8")
	_, bare := generatedImageCard(t, []string{missing}, nil)
	for range 50 {
		bare.Frame()
		time.Sleep(time.Millisecond)
	}
	if err := bare.Click("预览painter 1"); err == nil {
		t.Fatal("a missing image must not leave a thumbnail")
	}
}
