package session

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
)

const fileChipPrefix = "piggy-file:"

var reMarkdownEscape = regexp.MustCompile("\\\\([!-/:-@\\[-`{-~])")

type FileChip struct{ Path string }

type LinkChip struct {
	Kind  string
	Label string
	URL   string
}

func NewFileChip(relPath string, dir bool) (FileChip, bool) {
	p := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(relPath), "\\", "/"), "./")
	if dir && p != "" && !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return FileChip{Path: p}, p != ""
}

func (f FileChip) Href() string { return fileChipPrefix + url.PathEscape(f.Path) }

func (f FileChip) ChipLabel() string { return mentionBaseName(f.Path) }

func (f FileChip) IsDir() bool { return isDirectoryMentionPath(f.Path) }

func (f FileChip) token() string {
	if part, n := mentionAt("@"+f.Path, 0); n == len(f.Path)+1 && part.Path == f.Path {
		return "@" + f.Path
	}
	var quoted strings.Builder
	enc := json.NewEncoder(&quoted)
	enc.SetEscapeHTML(false)
	if enc.Encode(f.Path) != nil {
		return "@" + f.Path
	}
	return "@" + strings.TrimSpace(quoted.String())
}

func (l LinkChip) Href() string { return l.URL }

func (l LinkChip) ChipLabel() string { return l.Label }

type draftMention struct {
	start, end int
	chip       FileChip
}

func draftMentions(text string) []draftMention {
	var out []draftMention
	fence := ""
	offset := 0
	for line := range strings.Lines(text) {
		trimmed := strings.TrimSpace(line)
		switch {
		case fence != "":
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		case strings.HasPrefix(trimmed, "```"):
			fence = "```"
		case strings.HasPrefix(trimmed, "~~~"):
			fence = "~~~"
		default:
			out = append(out, lineMentions(line, offset)...)
		}
		offset += len(line)
	}
	return out
}

func lineMentions(line string, offset int) []draftMention {
	var out []draftMention
	for i := 0; i < len(line); {
		switch {
		case line[i] == '\\':
			i += 2
		case line[i] == '`':
			i = codeSpanEnd(line, i)
		case line[i] == '@' && precededByStartOrSpace(line, i):
			part, n := mentionAt(line, i)
			if n == 0 {
				i++
				continue
			}
			p := part.Path
			if line[i+1] != '"' {
				p = reMarkdownEscape.ReplaceAllString(p, "$1")
			}
			out = append(out, draftMention{offset + i, offset + i + n, FileChip{Path: p}})
			i += n
		default:
			i++
		}
	}
	return out
}
