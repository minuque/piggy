package transcript

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestStreamingThinkingWithoutTurnPhaseKeepsClockRunning(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	nowMs := time.Now().UnixMilli()

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1",
		Transcript: []gateway.TranscriptItem{
			{
				ID:        "u1",
				Role:      "user",
				Timestamp: nowMs - 4000,
				Content:   []gateway.ContentPart{{Type: "text", Text: "你好"}},
			},
			{
				ID:        "a1",
				Role:      "assistant",
				Status:    "streaming",
				Timestamp: nowMs - 3000,
				Content:   []gateway.ContentPart{{Type: "thinking", Thinking: "让我想想"}},
			},
		},
	})
	st.SyncRows(hub)

	if hub.CurrentPhase() == "turn" {
		t.Fatalf("expected an idle phase so the elapsed clock must follow the live row")
	}
	if !st.ClockRunning.Peek() {
		t.Fatalf("expected the clock to run for a live thinking row after the turn phase is gone")
	}

	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 0 })
	}, 900, 700)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("正在思考…") {
		t.Fatalf("expected the thinking row to render live, got %q", tt.Texts())
	}

	st.ClockSig.Set(nowMs + 9000)
	tt.Frame()
	if !tt.HasText("12s") {
		t.Fatalf("expected the live elapsed to follow the clock, got %q", tt.Texts())
	}
}

func TestCompactionElapsedStartsFromActivityStart(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	nowMs := time.Now().UnixMilli()

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Phase:    "compaction",
		Activity: &gateway.SessionActivity{Kind: "compaction", Reason: "threshold", StartedAt: nowMs - 2000},
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Timestamp: nowMs - 30000, Content: []gateway.ContentPart{{Type: "text", Text: "你好"}}},
		},
	})
	st.SyncRows(hub)
	st.ClockSig.Set(nowMs)

	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 0 })
	}, 900, 700)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("正在压缩上下文（threshold） 2s") {
		t.Fatalf("expected compaction elapsed from activity start, got %q", tt.Texts())
	}

	st.ClockSig.Set(nowMs + 3000)
	tt.Frame()
	if !tt.HasText("正在压缩上下文（threshold） 5s") {
		t.Fatalf("expected compaction timer ticking from zero, got %q", tt.Texts())
	}
}

func TestExtWorkingMessageDrivesTurnTailAndYieldsToSystemActivity(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	nowMs := time.Now().UnixMilli()

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:    "s1",
		Phase: "idle",
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Timestamp: nowMs - 2000, Content: []gateway.ContentPart{{Type: "text", Text: "/pr-check"}}},
		},
		ExtensionUI: &gateway.ExtensionUISnapshot{
			WorkingMessage: "正在跑预检单测…",
		},
	})
	st.SyncRows(hub)

	if !st.ClockRunning.Peek() {
		t.Fatalf("expected clock running while ExtWorkingMessage is active")
	}
	if got := st.FormatActivityLabel(nowMs); got != "正在跑预检单测…" {
		t.Fatalf("label = %q, want 正在跑预检单测…", got)
	}

	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 0 })
	}, 900, 700)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("正在跑预检单测…") {
		t.Fatalf("expected ExtWorkingMessage rendered in turn tail, got %q", tt.Texts())
	}

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Phase:    "compaction",
		Activity: &gateway.SessionActivity{Kind: "compaction", Reason: "overflow"},
		ExtensionUI: &gateway.ExtensionUISnapshot{
			WorkingMessage: "正在跑预检单测…",
		},
	})
	st.SyncRows(hub)
	if got := st.FormatActivityLabel(nowMs); got != "正在压缩上下文（overflow）" {
		t.Fatalf("system activity should take precedence, got %q", got)
	}

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "idle"})
	st.SyncRows(hub)
	if st.ClockRunning.Peek() {
		t.Fatalf("expected clock stopped after ExtWorkingMessage cleared")
	}
}
