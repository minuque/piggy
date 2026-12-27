package transcript

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSyncBufferAppendsAndSlides(t *testing.T) {
	var full strings.Builder
	for i := range 400 {
		full.WriteString(strings.Repeat("x", i%17) + "line\r\n")
	}
	text := full.String()
	buf := editor.NewBuffer("")
	for _, next := range []string{text[:900], text[:1400], text[600:2000], text[4000:5500], "短", ""} {
		syncBuffer(buf, next)
		if want := strings.ReplaceAll(strings.ReplaceAll(next, "\r\n", "\n"), "\r", "\n"); buf.String() != want {
			t.Fatalf("buffer out of sync: got %d bytes, want %d", len(buf.String()), len(want))
		}
	}
}

func TestLiveToolKeepsItsCard(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	cases := []struct {
		name, tool string
		entry      func(text string) *session.ToolCallEntry
		shown      func() string
	}{
		{"bash", "bash", func(text string) *session.ToolCallEntry {
			return &session.ToolCallEntry{CallID: "c", ToolName: "bash", Variant: "command", Input: json.RawMessage(`{"command":"x"}`), Output: text, Running: true}
		}, func() string { return st.codeCache["c:bash:out"].state.Buffer.String() }},
		{"write", "write", func(text string) *session.ToolCallEntry {
			in, _ := json.Marshal(map[string]string{"path": "a.go", "content": text})
			return &session.ToolCallEntry{CallID: "c", ToolName: "write", Path: "a.go", Input: in, Running: true}
		}, func() string { return st.codeCache["c:write"].state.Buffer.String() }},
		{"edit", "edit", func(text string) *session.ToolCallEntry {
			in, _ := json.Marshal(map[string]string{"path": "a.go", "oldText": "a", "newText": text})
			return &session.ToolCallEntry{CallID: "c", ToolName: "edit", Path: "a.go", Input: in, Running: true}
		}, func() string { return st.diffCache["c:edit"].state.New.String() }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := ui.NewSignalFunc(tc.entry("one"), nil)
			builds := 0
			tt := ui.NewTester(func() {
				live := ui.NewMemoFunc(src.Get, sameToolEntry)
				card := ui.NewMemoFunc(src.Get, sameToolCard)
				ui.DynamicOn(card.Get, func(e *session.ToolCallEntry) {
					builds++
					viewToolCard(ts, st, nil, tc.name, e, live.Get)
				})
			}, 600, 400)
			defer tt.Close()
			tt.Frame()
			for _, text := range []string{"one\ntwo", "one\ntwo\nthree"} {
				src.Set(tc.entry(text))
				tt.Frame()
				if got := tc.shown(); got != text {
					t.Fatalf("shows %q, want %q", got, text)
				}
			}
			if builds != 1 {
				t.Fatalf("streaming rebuilt the card %d times", builds)
			}
		})
	}
}

func TestExpandedToolsStaySeparateAcrossSessions(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	pixel := func(c color.RGBA) string {
		img := image.NewRGBA(image.Rect(0, 0, 1, 1))
		img.Set(0, 0, c)
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(buf.Bytes())
	}
	images := map[string]string{"sA": pixel(color.RGBA{R: 255, A: 255}), "sB": pixel(color.RGBA{B: 255, A: 255})}
	for id, data := range images {
		input := json.RawMessage(`{"command":"x"}`)
		hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: id, Phase: "idle", Revision: 1, Transcript: []gateway.TranscriptItem{
			{ID: "u-" + id, Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "跑"}}},
			{ID: "a-" + id, Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c-" + id, ToolName: "bash", Input: input}}},
			{ID: "t-" + id, Role: "tool", ToolCallID: "c-" + id, ToolName: "bash", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "输出" + id}, {Type: "image", Data: data, MimeType: "image/png"}}},
		}})
		b := hub.Bucket(id)
		b.ExpandedTools["tools:1"], b.ExpandedTools["step:tools:1:tl:0"] = true, true
	}
	st := NewState(hub, nil)
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { View(ts, st, hub, func() float32 { return 100 }) }, 900, 600)
	defer tt.Close()
	for _, id := range []string{"sA", "sB", "sA"} {
		hub.ActiveSessionID = id
		st.ActivateSession(hub, id)
		hub.SyncActiveFromBucket()
		st.SyncRows(hub)
		tt.Advance(time.Second)
	}
	shown := make(map[string]bool)
	for _, ce := range st.codeCache {
		shown[ce.state.Buffer.String()] = true
	}
	if !shown["输出sA"] || !shown["输出sB"] {
		t.Errorf("sessions share one output editor: %v", shown)
	}
	if a, b := st.transcriptImage(images["sA"], "image/png"), st.transcriptImage(images["sB"], "image/png"); a.Key == b.Key {
		t.Errorf("different images share one source: %q", a.Key)
	}
}

func TestRetryActivityLabelCountsDownAndKeepsOnlyTheStatusCode(t *testing.T) {
	st := NewState(nil, nil)
	st.Activity.Set(&gateway.SessionActivity{
		Kind:         "retry",
		Attempt:      2,
		MaxAttempts:  5,
		RetryAt:      15_200,
		ErrorMessage: "429 Too Many Requests\nsecond line",
	})
	got := st.FormatActivityLabel(11_000)
	if !strings.Contains(got, "第 2/5 次") || !strings.Contains(got, "5s 后再试") || !strings.Contains(got, "429") || strings.Contains(got, "Too Many") {
		t.Fatalf("unexpected retry activity label: %q", got)
	}
}
