package transcript

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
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
					Text: "/review 请检查 @apps/desktop/main.go 参考 https://github.com/egoist/mygo/pull/7",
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

	if _, ok := tt.Find("main.go"); !ok {
		t.Fatalf("expected mention chip main.go")
	}
	if _, ok := tt.Find("/review"); !ok {
		t.Fatalf("expected command chip /review")
	}
	if _, ok := tt.Find("egoist/mygo#7"); !ok {
		t.Fatalf("expected shortened github link chip egoist/mygo#7")
	}
	if _, ok := tt.Find("2 分钟前"); !ok {
		t.Fatalf("expected user message relative timestamp")
	}
	if shortRect, ok := tt.Find("u-short"); ok && shortRect.W > 500 {
		t.Fatalf("short user bubble unexpectedly wide: %.1f", shortRect.W)
	}
	if err := tt.Click("egoist/mygo#7"); err != nil {
		t.Fatalf("click link chip: %v", err)
	}
	if openedURL != "https://github.com/egoist/mygo/pull/7" {
		t.Fatalf("expected external url callback, got %q", openedURL)
	}

	collapsedToggle, ok := tt.Find("展开")
	if !ok {
		t.Fatalf("expected expand toggle on 20-line user message")
	}
	collapsedTop := collapsedToggle.Y

	if err := tt.Click("展开"); err != nil {
		t.Fatalf("click expand toggle: %v", err)
	}
	tt.Frame()
	tt.Frame()

	expandedToggle, ok := tt.Find("收起")
	if !ok {
		t.Fatalf("expected collapse toggle after expanding")
	}
	if !hub.ExpandedTools["user:u-long"] {
		t.Fatalf("expected expanded state persisted on hub")
	}
	if expandedToggle.Y <= collapsedTop+40 {
		t.Fatalf("expected expanded user bubble to grow taller: before=%.1f after=%.1f", collapsedTop, expandedToggle.Y)
	}
	st.ScrollToEnd()
	tt.Frame()
	if err := tt.Click("收起"); err != nil {
		t.Fatalf("click collapse toggle (rect=%+v): %v", expandedToggle, err)
	}
	tt.Frame()
	if _, ok := tt.Find("展开"); !ok {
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

	if err := tt.Click("下一张"); err != nil {
		t.Fatalf("click lightbox next button: %v", err)
	}
	tt.Frame()
	if st.LightboxIndex.Peek() != 1 {
		t.Fatalf("expected lightbox index 1 after next, got %d", st.LightboxIndex.Peek())
	}
	if _, ok := tt.Find("图片 · 24 × 18 · 2 / 2"); !ok {
		t.Fatalf("expected updated lightbox caption for image 2")
	}

	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if st.LightboxIndex.Peek() != 0 {
		t.Fatalf("expected KeyLeft to step back to index 0, got %d", st.LightboxIndex.Peek())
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
}
