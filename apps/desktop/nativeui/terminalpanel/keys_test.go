package terminalpanel

import (
	"strings"
	"testing"
)

func TestEncodeInput(t *testing.T) {
	for want, keys := range map[string][]string{
		"\r":      {"Enter", "enter", "RETURN"},
		"\x1b":    {"Escape", "esc", "ESC"},
		"\t":      {"Tab", "tab"},
		" ":       {"Space", "space"},
		"\x7f":    {"BSpace", "backspace", "Backspace"},
		"\x03":    {"C-c", "c-C", "ctrl+c", "Ctrl+C", "Ctrl-C", "control-c", "^C", " C-c "},
		"\x04":    {"C-d", "ctrl-d"},
		"\x1a":    {"C-z"},
		"\x1b[A":  {"Up", "up", "ArrowUp"},
		"\x1b[B":  {"Down", "down"},
		"\x1b[C":  {"Right", "right"},
		"\x1b[D":  {"Left", "left"},
		"\x1b[3~": {"Delete", "del"},
	} {
		for _, key := range keys {
			if got, err := encodeInput("", []string{key}, false); err != nil || got != want {
				t.Errorf("%s: got %q %v, want %q", key, got, err, want)
			}
		}
	}
	if got, err := encodeInput("npm test", []string{"Tab"}, true); err != nil || got != "npm test\t\r" {
		t.Errorf("order: got %q %v", got, err)
	}
}

func TestUnknownKeysAreRejected(t *testing.T) {
	for _, key := range []string{"npm test", "C-", "C-1", "ctrl+shift+c", "F99", "y", ""} {
		got, err := encodeInput("text", []string{"Enter", key}, true)
		if err == nil || got != "" || !strings.Contains(err.Error(), "Unknown key") {
			t.Errorf("%q: got %q %v", key, got, err)
		}
	}
}
