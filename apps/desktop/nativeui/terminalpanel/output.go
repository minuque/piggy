package terminalpanel

import (
	"strings"
	"unicode/utf8"
)

const (
	cursorAnchorBytes = 4096
	outputMaxChars    = 16_000
	captureDefault    = 80
	captureMax        = 400
)

type readCursor struct {
	offset int
	anchor string
}

func cursorAt(text string) readCursor {
	n := min(len(text), cursorAnchorBytes)
	return readCursor{offset: len(text), anchor: strings.Clone(text[len(text)-n:])}
}

func (c readCursor) since(text string) string {
	if c.offset == 0 {
		return text
	}
	start := c.offset - len(c.anchor)
	if len(text) >= c.offset && text[start:c.offset] == c.anchor {
		return text[c.offset:]
	}
	if start > 0 {
		if i := strings.LastIndex(text, c.anchor); i >= 0 {
			return text[i+len(c.anchor):]
		}
		if line := strings.LastIndexByte(c.anchor, '\n') + 1; line > 0 {
			if i := strings.LastIndex(text, c.anchor[:line]); i >= 0 {
				return text[i+line:]
			}
		}
	}
	if len(text) > start {
		rest := text[start:]
		shared := commonPrefix(c.anchor, rest)
		if shared == len(rest) {
			return ""
		}
		if line := strings.LastIndexByte(rest[:shared], '\n') + 1; line > 0 {
			return rest[line:]
		}
	}
	return text
}

func commonPrefix(a, b string) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

func normalizeOutput(raw string) string {
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	if strings.Contains(text, " \n") || strings.Contains(text, "\t\n") {
		lines := strings.Split(text, "\n")
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " \t")
		}
		text = strings.Join(lines, "\n")
	}
	return strings.TrimRight(text, " \t\n")
}

func tailLines(raw string, maxLines int) string {
	text := normalizeOutput(raw)
	end := len(text)
	for range maxLines {
		end = strings.LastIndexByte(text[:end], '\n')
		if end < 0 {
			return text
		}
	}
	return text[end+1:]
}

func capOutput(text string) (string, int) {
	text = strings.TrimPrefix(text, "\n")
	if len(text) <= outputMaxChars {
		return text, 0
	}
	skipped := utf8.RuneCountInString(text) - outputMaxChars
	if skipped <= 0 {
		return text, 0
	}
	cut := 0
	for range skipped {
		_, size := utf8.DecodeRuneInString(text[cut:])
		cut += size
	}
	if line := strings.IndexByte(text[cut-1:], '\n'); line > 0 && line < (len(text)-cut)/2 {
		skipped += utf8.RuneCountInString(text[cut : cut+line])
		cut += line
	}
	return text[cut:], skipped
}
