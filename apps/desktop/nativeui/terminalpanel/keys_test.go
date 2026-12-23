package terminalpanel

import "testing"

func TestEncodeInput(t *testing.T) {
	keys := map[string]string{
		"Enter": "\r", "C-c": "\x03", "C-d": "\x04", "C-z": "\x1a", "C-l": "\x0c",
		"Escape": "\x1b", "Tab": "\t", "BSpace": "\x7f", "Space": " ",
		"Up": "\x1b[A", "Down": "\x1b[B", "Right": "\x1b[C", "Left": "\x1b[D",
		"enter": "enter", "C-": "C-", "C-1": "C-1", "npm test": "npm test",
	}
	for key, want := range keys {
		if got := encodeInput("", []string{key}, false); got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
	if got := encodeInput("a", []string{"b", "Tab"}, true); got != "ab\t\r" {
		t.Errorf("order: got %q", got)
	}
}
