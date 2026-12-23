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
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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

func TestUserMessageRichChipsCollapseAndMetaRow(t *testing.T) {
	ts := theme.NewThemeState()
	var openedURL string
	st := NewState(nil, func(u string) { openedURL = u })
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"

	var longLines []string
	for i := 1; i <= 20; i++ {
		longLines = append(longLines, fmt.Sprintf("第 %d 行长文本内容，用于测试超过十二行后的自动折叠能力。", i))
	}
	longText := strings.Join(longLines, "\n")
	nowMs := time.Now().Add(-2 * time.Minute).UnixMilli()

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1",
		Transcript: []gateway.TranscriptItem{
			{
				ID:        "u-short",
				Role:      "user",
				Timestamp: nowMs,
				Content: []gateway.ContentPart{{
					Type: "text",
					Text: "/review 请检查 @apps/desktop/main.go 的 **粗体** 和 a_b_c\n\nhttps://github.com/egoist/mygo/pull/7",
				}},
			},
			{
				ID:        "u-long",
				Role:      "user",
				Timestamp: nowMs,
				Content:   []gateway.ContentPart{{Type: "text", Text: longText}},
			},
		},
	})
	st.SyncRows(hub)

	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 0 })
	}, 1000, 900)
	tt.Frame()
	tt.Frame()

	if !tt.HasText("/review 请检查 \uFFFC\u2060main.go 的 粗体 和 a_b_c") {
		t.Fatalf("expected rendered markdown with mention and command, got %q", tt.Texts())
	}
	linkRect, ok := tt.Find("\uFFFC\u2060egoist/mygo#7")
	if !ok {
		t.Fatalf("expected shortened github link egoist/mygo#7")
	}
	if _, ok := tt.Find("2 分钟前"); !ok {
		t.Fatalf("expected user message relative timestamp")
	}
	tt.ClickAt(ui.Point{X: linkRect.X + 8, Y: linkRect.Y + linkRect.H/2})
	if openedURL != "https://github.com/egoist/mygo/pull/7" {
		t.Fatalf("expected external url callback, got %q", openedURL)
	}

	_, ok = tt.Find("显示全部")
	if !ok {
		t.Fatalf("expected expand toggle on 20-line user message")
	}
	bubbleSpan := func(toggle string) float32 {
		head, ok := tt.Find(longText)
		tail, ok2 := tt.Find(toggle)
		if !ok || !ok2 {
			t.Fatalf("expected long user bubble head and %q toggle, got %q", toggle, tt.Texts())
		}
		return tail.Y - head.Y
	}
	collapsedSpan := bubbleSpan("显示全部")
	if err := tt.Hover("显示全部"); err != nil {
		t.Fatalf("hover expand toggle: %v", err)
	}
	if got := tt.Cursor(); got != style.CursorPointer {
		t.Fatalf("expand toggle should show a pointer cursor, got %v", got)
	}

	if err := tt.Click("显示全部"); err != nil {
		t.Fatalf("click expand toggle: %v", err)
	}
	if !tt.Animating() {
		t.Fatalf("expected user bubble expansion to animate")
	}
	tt.Advance(250 * time.Millisecond)

	expandedToggle, ok := tt.Find("收起")
	if !ok {
		t.Fatalf("expected collapse toggle after expanding")
	}
	if !hub.ExpandedTools["user:u-long"] {
		t.Fatalf("expected expanded state persisted on hub")
	}
	if expandedSpan := bubbleSpan("收起"); expandedSpan <= collapsedSpan+40 {
		t.Fatalf("expected expanded user bubble to grow taller: before=%.1f after=%.1f", collapsedSpan, expandedSpan)
	}
	st.ScrollToEnd()
	tt.Frame()
	if err := tt.Click("收起"); err != nil {
		t.Fatalf("click collapse toggle (rect=%+v): %v", expandedToggle, err)
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("显示全部"); !ok {
		t.Fatalf("expected expand toggle after collapsing back")
	}
}

func TestImageLightboxOpenNavigateAndClose(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"

	img1 := makeTestPNGBase64(t, 16, 12, color.RGBA{R: 94, G: 106, B: 210, A: 255})
	img2 := makeTestPNGBase64(t, 24, 18, color.RGBA{R: 8, G: 145, B: 178, A: 255})

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1",
		Transcript: []gateway.TranscriptItem{
			{
				ID:        "u-img",
				Role:      "user",
				Timestamp: time.Now().UnixMilli(),
				Content: []gateway.ContentPart{
					{Type: "text", Text: "看看这两张截图"},
					{Type: "image", Data: img1, MimeType: "image/png"},
					{Type: "image", Data: img2, MimeType: "image/png"},
				},
			},
		},
	})
	st.SyncRows(hub)

	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 0 })
	}, 1000, 800)
	tt.Frame()

	if err := tt.Click("预览图片 1"); err != nil {
		t.Fatalf("click first image thumbnail: %v", err)
	}
	tt.Frame()

	if !st.LightboxOpen.Peek() || st.LightboxIndex.Peek() != 0 {
		t.Fatalf("expected lightbox open at index 0, got open=%v idx=%d", st.LightboxOpen.Peek(), st.LightboxIndex.Peek())
	}
	if _, ok := tt.Find("图片 · 16 × 12 · 1 / 2"); !ok {
		t.Fatalf("expected lightbox caption with natural dimensions and 1 / 2 counter")
	}
	if closeRect, ok := tt.Find("关闭预览"); !ok || closeRect.Y < 48 {
		t.Fatalf("expected close button safely below title bar (>=48px), got ok=%v rect=%+v", ok, closeRect)
	}
	if _, ok := tt.Find("100%"); !ok {
		t.Fatalf("expected initial 100%% zoom indicator for small image")
	}
	if err := tt.Click("放大"); err != nil {
		t.Fatalf("click zoom in: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("125%"); !ok {
		t.Fatalf("expected 125%% zoom after zoom in")
	}
	if err := tt.Click("重置缩放"); err != nil {
		t.Fatalf("click zoom reset: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("100%"); !ok {
		t.Fatalf("expected 100%% after zoom reset")
	}

	if err := tt.Click("切换到第 2 张"); err != nil {
		t.Fatalf("click filmstrip second thumb: %v", err)
	}
	tt.Frame()
	if st.LightboxIndex.Peek() != 1 {
		t.Fatalf("expected lightbox index 1 after filmstrip click, got %d", st.LightboxIndex.Peek())
	}
	if _, ok := tt.Find("图片 · 24 × 18 · 2 / 2"); !ok {
		t.Fatalf("expected updated lightbox caption for image 2")
	}

	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if st.LightboxIndex.Peek() != 0 {
		t.Fatalf("expected KeyLeft to step back to index 0, got %d", st.LightboxIndex.Peek())
	}

	if err := tt.Click("下一张"); err != nil {
		t.Fatalf("click lightbox next button: %v", err)
	}
	tt.Frame()
	if st.LightboxIndex.Peek() != 1 {
		t.Fatalf("expected lightbox index 1 after next, got %d", st.LightboxIndex.Peek())
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if st.LightboxOpen.Peek() {
		t.Fatalf("expected KeyEscape to close lightbox")
	}

	if err := tt.Click("预览图片 2"); err != nil {
		t.Fatalf("click second image thumbnail: %v", err)
	}
	tt.Frame()
	if !st.LightboxOpen.Peek() || st.LightboxIndex.Peek() != 1 {
		t.Fatalf("expected lightbox to open at index 1, got open=%v idx=%d", st.LightboxOpen.Peek(), st.LightboxIndex.Peek())
	}

	if err := tt.Click("关闭预览"); err != nil {
		t.Fatalf("click lightbox close button: %v", err)
	}
	tt.Frame()
	if st.LightboxOpen.Peek() {
		t.Fatalf("expected lightbox to close")
	}

	if err := tt.Click("预览图片 1"); err != nil {
		t.Fatalf("click first image thumbnail again: %v", err)
	}
	tt.Advance(time.Second)
	zoom, ok := tt.AccessNamed("重置缩放")
	if !ok {
		t.Fatalf("expected the lightbox toolbar")
	}
	tt.ClickAt(ui.Point{X: zoom.Bounds.X - 2, Y: zoom.Bounds.Y + zoom.Bounds.H/2})
	tt.Frame()
	if !st.LightboxOpen.Peek() {
		t.Fatalf("a click on the toolbar must not close the lightbox")
	}
	tt.ClickAt(ui.Point{X: 6, Y: 400})
	tt.Frame()
	if st.LightboxOpen.Peek() {
		t.Fatalf("a click on the dark edge must close the lightbox")
	}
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

	uiQueue := make(chan func(), 8)
	client := &stubImageClient{files: map[string][]byte{imgURL: pngBytes}}
	hub := session.NewHub(client, "", session.HubHooks{
		RunUI: func(fn func()) { uiQueue <- fn },
	})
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
	}, 1000, 800)
	tt.Frame()

	select {
	case fn := <-uiQueue:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for async /api/v1/platform/transcript/image fetch")
	}
	for drained := false; !drained; {
		select {
		case fn := <-uiQueue:
			fn()
		default:
			drained = true
		}
	}
	tt.Frame()
	tt.Frame()

	if err := tt.Click("预览 issue101.png"); err != nil {
		t.Fatalf("expected collapsed tool group right-side mini thumb to open lightbox directly: %v", err)
	}
	tt.Frame()
	if !st.LightboxOpen.Peek() {
		t.Fatalf("expected lightbox to open from collapsed group mini thumb")
	}
	if _, ok := tt.Find("issue101.png · 20 × 14"); !ok {
		t.Fatalf("expected lightbox caption with natural size 20 × 14")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	if err := tt.Click("读 1 次文件 <1s"); err != nil {
		t.Fatalf("expand tool summary: %v", err)
	}
	tt.Advance(800 * time.Millisecond)
	if err := tt.Click("读 issue101.png"); err != nil {
		t.Fatalf("expand read image step: %v", err)
	}
	tt.Advance(800 * time.Millisecond)

	if err := tt.Click("预览issue101.png 1"); err != nil {
		t.Fatalf("expected fetched image thumbnail inside card to render and be clickable: %v", err)
	}
	tt.Frame()
	if !st.LightboxOpen.Peek() {
		t.Fatalf("expected lightbox to open from fetched tool image thumbnail")
	}
}
