package terminalpanel

import (
	"fmt"
	"strings"
	"testing"
)

func TestRetainedOutputKeepsLast80Lines(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 150; i++ {
		if i > 1 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "line %d", i)
	}
	var store retainedStore
	store.save(RetainedOutput{ID: "t1", SessionID: "s1", Output: b.String()})
	got, ok := store.get("s1", "t1")
	if !ok {
		t.Fatal("expected retained output")
	}
	lines := strings.Split(got.Output, "\n")
	if len(lines) != 80 {
		t.Fatalf("got %d lines, want 80", len(lines))
	}
	if lines[0] != "line 71" || lines[79] != "line 150" {
		t.Fatalf("got range %q..%q, want line 71..line 150", lines[0], lines[79])
	}
}

func TestRetainedOutputBoundsCountAndTotalBytes(t *testing.T) {
	var store retainedStore
	chunk := strings.Repeat("a", 15000)
	for i := range 40 {
		store.save(RetainedOutput{ID: fmt.Sprintf("t-%d", i), SessionID: "s1", Output: chunk})
	}
	if len(store.entries) > retainedMaxCount {
		t.Fatalf("entry count %d exceeds cap %d", len(store.entries), retainedMaxCount)
	}
	if store.totalBytes > retainedMaxBytes {
		t.Fatalf("total bytes %d exceeds cap %d", store.totalBytes, retainedMaxBytes)
	}
	if _, ok := store.get("s1", "t-0"); ok {
		t.Fatal("expected oldest entry to be evicted")
	}
	if _, ok := store.get("s1", "t-39"); !ok {
		t.Fatal("expected newest entry to remain")
	}
}

func TestSnapshotOfFallsBackToRetainedAfterPaneExit(t *testing.T) {
	st := NewState()
	code := 0
	pane := &Pane{
		ID:        "term-1",
		SessionID: "s1",
		Title:     "dev",
		Command:   "pnpm dev",
		Status:    "exited",
		ExitCode:  &code,
	}
	st.mu.Lock()
	st.saveRetainedLocked(pane, "first\nsecond\nthird", true)
	st.mu.Unlock()

	got, ok := st.SnapshotOf("s1", "term-1")
	if !ok {
		t.Fatal("expected fallback snapshot")
	}
	if got.Output != "first\nsecond\nthird" || !got.Closed || got.Command != "pnpm dev" {
		t.Fatalf("unexpected snapshot: %+v", got)
	}
	if got.ExitCode == nil || *got.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %+v", got.ExitCode)
	}
}

func TestTerminalCloseAndExitOrdering(t *testing.T) {
	t.Run("close running then late nonzero exit stays stopped and keeps output", func(t *testing.T) {
		st := NewState()
		pane := &Pane{ID: "t1", SessionID: "s1", Title: "dev", Command: "pnpm dev", Status: "running", stopScan: make(chan struct{})}
		st.mu.Lock()
		st.panes["s1"] = []*Pane{pane}
		st.markUserClosedLocked(pane, "ready on :5173\nline 2")
		st.panes["s1"] = nil
		st.mu.Unlock()

		st.handlePaneExit(pane, 137)

		got, ok := st.SnapshotOf("s1", "t1")
		if !ok {
			t.Fatal("expected retained snapshot")
		}
		if got.Status != "stopped" || !got.Closed || got.ExitCode != nil {
			t.Fatalf("expected stopped with nil exit code, got %+v", got)
		}
		if got.Output != "ready on :5173\nline 2" {
			t.Fatalf("late exit overwrote output: %q", got.Output)
		}
	})

	t.Run("exit zero then close keeps exited done state", func(t *testing.T) {
		st := NewState()
		pane := &Pane{ID: "t2", SessionID: "s1", Title: "build", Command: "go build", Status: "running", stopScan: make(chan struct{})}
		st.mu.Lock()
		st.panes["s1"] = []*Pane{pane}
		st.mu.Unlock()

		st.handlePaneExit(pane, 0)
		st.mu.Lock()
		st.saveRetainedLocked(pane, "build ok", false)
		st.mu.Unlock()
		st.CloseTab("s1", "t2")

		got, ok := st.SnapshotOf("s1", "t2")
		if !ok {
			t.Fatal("expected retained snapshot")
		}
		if got.Status != "exited" || got.ExitCode == nil || *got.ExitCode != 0 {
			t.Fatalf("expected exited 0, got %+v", got)
		}
		if got.Output != "build ok" {
			t.Fatalf("close lost exited output: %q", got.Output)
		}
	})

	t.Run("exit nonzero then close keeps failed exit code", func(t *testing.T) {
		st := NewState()
		pane := &Pane{ID: "t3", SessionID: "s1", Title: "test", Command: "go test", Status: "running", stopScan: make(chan struct{})}
		st.mu.Lock()
		st.panes["s1"] = []*Pane{pane}
		st.mu.Unlock()

		st.handlePaneExit(pane, 2)
		st.mu.Lock()
		st.saveRetainedLocked(pane, "FAIL TestFoo", false)
		st.mu.Unlock()
		st.CloseTab("s1", "t3")

		got, ok := st.SnapshotOf("s1", "t3")
		if !ok {
			t.Fatal("expected retained snapshot")
		}
		if got.Status != "exited" || got.ExitCode == nil || *got.ExitCode != 2 {
			t.Fatalf("expected exited 2, got %+v", got)
		}
		if got.Output != "FAIL TestFoo" {
			t.Fatalf("close lost failed output: %q", got.Output)
		}
	})

	t.Run("MetaOf omits output", func(t *testing.T) {
		st := NewState()
		st.mu.Lock()
		st.retained.save(RetainedOutput{ID: "t4", SessionID: "s1", Title: "dev", Status: "stopped", Output: "secret long scrollback"})
		st.mu.Unlock()
		meta, ok := st.MetaOf("s1", "t4")
		if !ok || meta.Output != "" {
			t.Fatalf("expected MetaOf without output, got ok=%v meta=%+v", ok, meta)
		}
	})
}
