package terminalpanel

import "strings"

var namedKeys = map[string]string{
	"Enter":  "\r",
	"Escape": "\x1b",
	"Tab":    "\t",
	"BSpace": "\x7f",
	"Up":     "\x1b[A",
	"Down":   "\x1b[B",
	"Right":  "\x1b[C",
	"Left":   "\x1b[D",
	"Space":  " ",
}

func encodeKey(key string) string {
	if seq, ok := namedKeys[key]; ok {
		return seq
	}
	if letter, ok := strings.CutPrefix(key, "C-"); ok && len(letter) == 1 {
		if c := letter[0] | 0x20; c >= 'a' && c <= 'z' {
			return string(rune(c - 'a' + 1))
		}
	}
	return key
}

func encodeInput(data string, keys []string, enter bool) string {
	var b strings.Builder
	b.WriteString(data)
	for _, key := range keys {
		b.WriteString(encodeKey(key))
	}
	if enter {
		b.WriteByte('\r')
	}
	return b.String()
}
