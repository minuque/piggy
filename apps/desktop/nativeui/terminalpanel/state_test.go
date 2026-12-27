package terminalpanel

import (
	"testing"
)

func TestTailLines(t *testing.T) {
	raw := "line1  \r\nline2\r\nline3\r\n\r\n  \n"
	got := tailLines(raw, 2)
	want := "line2\nline3"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
