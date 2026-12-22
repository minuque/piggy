package telemetry

import (
	"testing"
	"time"
)

func TestFormatText(t *testing.T) {
	cases := []struct {
		usage Usage
		ok    bool
		lag   time.Duration
		want  string
	}{
		{Usage{CPU: 3.14, Memory: 412 << 20}, true, 4 * time.Millisecond, "CPU 3.1% · RAM 412MB · UI 4ms"},
		{Usage{CPU: -1, Memory: 1536 << 20}, true, 0, "RAM 1.50GB · UI 0ms"},
		{Usage{}, false, 12 * time.Millisecond, "UI 12ms"},
	}
	for _, c := range cases {
		if got := formatText(c.usage, c.ok, c.lag); got != c.want {
			t.Fatalf("got %q, want %q", got, c.want)
		}
	}
}
