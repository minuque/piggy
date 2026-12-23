package terminalpanel

import (
	"fmt"
	"strings"
)

var namedKeys = map[string]string{
	"enter":      "\r",
	"return":     "\r",
	"escape":     "\x1b",
	"esc":        "\x1b",
	"tab":        "\t",
	"space":      " ",
	"bspace":     "\x7f",
	"backspace":  "\x7f",
	"delete":     "\x1b[3~",
	"del":        "\x1b[3~",
	"up":         "\x1b[A",
	"arrowup":    "\x1b[A",
	"down":       "\x1b[B",
	"arrowdown":  "\x1b[B",
	"right":      "\x1b[C",
	"arrowright": "\x1b[C",
	"left":       "\x1b[D",
	"arrowleft":  "\x1b[D",
	"home":       "\x1b[H",
	"end":        "\x1b[F",
	"pageup":     "\x1b[5~",
	"pagedown":   "\x1b[6~",
}

var controlPrefixes = []string{"c-", "ctrl-", "ctrl+", "control-", "control+", "^"}

func encodeKey(key string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(key))
	if seq, ok := namedKeys[name]; ok {
		return seq, nil
	}
	for _, prefix := range controlPrefixes {
		if letter, ok := strings.CutPrefix(name, prefix); ok && len(letter) == 1 && letter[0] >= 'a' && letter[0] <= 'z' {
			return string(rune(letter[0] - 'a' + 1)), nil
		}
	}
	return "", fmt.Errorf("Unknown key %q. Use Enter, Escape, Tab, Space, Backspace, Delete, Up, Down, Left, Right, Home, End, PageUp, PageDown or C-<letter>; pass plain text in text", key)
}

func encodeInput(data string, keys []string, enter bool) (string, error) {
	var b strings.Builder
	b.WriteString(data)
	for _, key := range keys {
		seq, err := encodeKey(key)
		if err != nil {
			return "", err
		}
		b.WriteString(seq)
	}
	if enter {
		b.WriteByte('\r')
	}
	return b.String(), nil
}
