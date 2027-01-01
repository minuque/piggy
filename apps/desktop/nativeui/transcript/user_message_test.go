package transcript

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func makeTestPNGBase64(t *testing.T, w, h int, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

type stubImageClient struct {
	gateway.GatewayClient
	files map[string][]byte
}

func (c *stubImageClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *stubImageClient) OnDisconnect(func(error)) {}

func (c *stubImageClient) FetchBytes(_ context.Context, path string) ([]byte, string, error) {
	if data, ok := c.files[path]; ok {
		return data, "image/png", nil
	}
	return nil, "", fmt.Errorf("not found: %s", path)
}

func TestTranscriptURLImagesFetchRenderThumbnailAndOpenLightbox(t *testing.T) {
	pngBytes, err := base64.StdEncoding.DecodeString(makeTestPNGBase64(t, 20, 14, color.RGBA{R: 94, G: 106, B: 210, A: 255}))
	if err != nil {
		t.Fatalf("decode test png: %v", err)
	}
	imgURL := "/api/v1/platform/transcript/image?sessionId=s1&itemId=t1&index=1"

	client := &stubImageClient{files: map[string][]byte{imgURL: pngBytes}}
	hub := session.NewHub(client, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	ts := theme.NewThemeState()
	st := NewState(hub, nil)

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1",
		Transcript: []gateway.TranscriptItem{
			{
				ID:        "a1",
				Role:      "assistant",
				Timestamp: 1000,
				Content: []gateway.ContentPart{
					{Type: "toolCall", ToolCallID: "tc1", ToolName: "read", Input: json.RawMessage(`{"path":"C:/tmp/issue101.png"}`)},
				},
			},
			{
				ID:         "t1",
				Role:       "tool",
				ToolCallID: "tc1",
				ToolName:   "read",
				Status:     "complete",
				Timestamp:  1200,
				Content: []gateway.ContentPart{
					{Type: "text", Text: "Read image file [image/png]"},
					{Type: "image", Data: imgURL, MimeType: "image/png"},
				},
			},
		},
	})
	st.SyncRows(hub)

	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 0 })
		Dialogs(ts, st, hub)
	}, 1000, 800)
	clickWhenShown(t, tt, "预览 issue101.png")
	tt.Frame()
	if !st.LightboxOpen.Peek() {
		t.Fatalf("expected lightbox to open from collapsed group mini thumb")
	}
	expectText(t, tt, "issue101.png · 20 × 14")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	if err := tt.Click("读 1 次文件 <1s"); err != nil {
		t.Fatalf("expand tool summary: %v", err)
	}
	tt.Advance(800 * time.Millisecond)
	if err := tt.Click("read issue101.png"); err != nil {
		t.Fatalf("expand read image step: %v", err)
	}
	tt.Advance(800 * time.Millisecond)

	clickWhenShown(t, tt, "预览issue101.png 1")
	tt.Frame()
	if !st.LightboxOpen.Peek() {
		t.Fatalf("expected lightbox to open from fetched tool image thumbnail")
	}
}
