//go:build bench

package benchprobe

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestFlushFrameEmitsReadySpansOnce(t *testing.T) {
	var buf bytes.Buffer
	mu.Lock()
	prev := out
	out = &buf
	clear(starts)
	clear(ready)
	mu.Unlock()
	defer func() {
		mu.Lock()
		out = prev
		clear(starts)
		clear(ready)
		mu.Unlock()
	}()

	Start("switch")
	FlushFrame()
	if buf.Len() != 0 {
		t.Fatalf("expected no output before End, got %q", buf.String())
	}

	time.Sleep(2 * time.Millisecond)
	End("switch")
	MarkFrame("stream.typing")
	FlushFrame()

	got := buf.String()
	if !strings.Contains(got, "piggy-bench: span switch ") {
		t.Fatalf("missing switch span: %q", got)
	}
	if !strings.Contains(got, "piggy-bench: span stream.typing ") {
		t.Fatalf("missing stream.typing span: %q", got)
	}

	buf.Reset()
	FlushFrame()
	if buf.Len() != 0 {
		t.Fatalf("expected spans to be consumed on first FlushFrame, got %q", buf.String())
	}
}
