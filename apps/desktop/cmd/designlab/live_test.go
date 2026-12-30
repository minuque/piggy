package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"strings"
	"testing"
)

func decodeLiveMessages(t *testing.T, buf *bytes.Buffer) []liveMessage {
	t.Helper()
	var msgs []liveMessage
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var msg liveMessage
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			t.Fatalf("decode liveMessage: %v", err)
		}
		msgs = append(msgs, msg)
	}
	return msgs
}

func decodeFramePNG(t *testing.T, b64 string) (int, int) {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatalf("decode base64 png: %v", err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode png config: %v", err)
	}
	return cfg.Width, cfg.Height
}

func TestLiveSessionComponentAndWorkbench(t *testing.T) {
	var out bytes.Buffer
	ls := newLiveSession(json.NewEncoder(&out))
	t.Cleanup(ls.close)

	ls.handle(liveCommand{
		Type:     "open",
		Scenario: "dialogs",
		Bare:     true,
		Theme:    "light",
		Width:    960,
		Height:   540,
		Scale:    2,
	})
	msgs := decodeLiveMessages(t, &out)
	if len(msgs) != 1 || msgs[0].Type != "frame" {
		t.Fatalf("expected initial frame, got %+v", msgs)
	}
	w, h := decodeFramePNG(t, msgs[0].PNG)
	if w != 1920 || h != 1080 {
		t.Fatalf("initial frame size=%dx%d want=1920x1080", w, h)
	}
	initialPNG := msgs[0].PNG

	r, ok := ls.tt.Find("普通确认")
	if !ok {
		t.Fatalf("button 普通确认 not found")
	}
	pt := r.Center()
	out.Reset()
	ls.handle(liveCommand{Type: "pointerDown", X: pt.X, Y: pt.Y, Button: 0, Clicks: 1})
	ls.handle(liveCommand{Type: "pointerUp", X: pt.X, Y: pt.Y, Button: 0})
	ls.tt.Advance(300_000_000)
	if !ls.tt.HasText("切换到新分支？") {
		t.Fatalf("expected confirm dialog to open after pointer click")
	}
	clickMsgs := decodeLiveMessages(t, &out)
	if len(clickMsgs) == 0 || clickMsgs[len(clickMsgs)-1].PNG == initialPNG {
		t.Fatalf("expected frame pixels to change after clicking dialog button")
	}

	out.Reset()
	ls.handle(liveCommand{Type: "key", Key: "Escape"})
	ls.tt.Advance(300_000_000)
	if ls.tt.HasText("切换到新分支？") {
		t.Fatalf("expected confirm dialog to close on Escape")
	}

	out.Reset()
	ls.handle(liveCommand{Type: "theme", Theme: "dark"})
	darkMsgs := decodeLiveMessages(t, &out)
	if len(darkMsgs) != 1 || darkMsgs[0].PNG == initialPNG {
		t.Fatalf("expected theme switch to produce new dark frame")
	}

	out.Reset()
	ls.handle(liveCommand{
		Type:     "open",
		Scenario: "full",
		Theme:    "dark",
		Width:    1440,
		Height:   900,
		Scale:    1,
		Steps:    []renderStep{{Action: "press", Value: "open-usage"}},
	})
	wbMsgs := decodeLiveMessages(t, &out)
	if len(wbMsgs) != 1 || wbMsgs[0].Type != "frame" {
		t.Fatalf("expected workbench frame, got %+v", wbMsgs)
	}
	wbW, wbH := decodeFramePNG(t, wbMsgs[0].PNG)
	if wbW != 1440 || wbH != 900 {
		t.Fatalf("workbench frame size=%dx%d want=1440x900", wbW, wbH)
	}
	if !ls.tt.HasText("用量统计") {
		t.Fatalf("expected usage dialog to be open in workbench live session")
	}
}
