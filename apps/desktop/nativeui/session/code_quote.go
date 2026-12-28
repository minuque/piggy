package session

import (
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

const (
	codeQuoteMax = 8000
	codePathMax  = 1000
)

var (
	reCodeUnsafePath = regexp.MustCompile(`^(?:[/\\]|[A-Za-z]:)|(?:^|[/\\])\.\.(?:[/\\]|$)|[\r\n]`)
	reCodeLine       = regexp.MustCompile(`^[1-9]\d*$`)
)

type CodeQuote struct {
	Path      string
	StartLine int
	EndLine   int
	Text      string
	Label     string
	DiffSide  string
	Comment   string
}

func utf16Len(s string) int { return len(utf16.Encode([]rune(s))) }

func clipUTF16(s string, limit int) string {
	units := utf16.Encode([]rune(s))
	if len(units) <= limit {
		return s
	}
	end := limit
	if units[end-1] >= 0xD800 && units[end-1] < 0xDC00 {
		end--
	}
	return string(utf16.Decode(units[:end]))
}

func codeLabel(filePath string, start, end int) string {
	lines := strconv.Itoa(start)
	if end != start {
		lines += "-" + strconv.Itoa(end)
	}
	return sanitizeContextLabel(path.Base(filePath)+":"+lines, "code")
}

func NewCodeQuote(filePath string, start, end int, text, diffSide, comment string) (CodeQuote, bool) {
	filePath = strings.ReplaceAll(filePath, "\\", "/")
	text = clipUTF16(text, codeQuoteMax)
	comment = clipUTF16(strings.TrimSpace(comment), replyCommentMax)
	return checkedCodeQuote(filePath, start, end, text, diffSide, comment)
}

func checkedCodeQuote(filePath string, start, end int, text, diffSide, comment string) (CodeQuote, bool) {
	if filePath == "" || utf16Len(filePath) > codePathMax || reCodeUnsafePath.MatchString(filePath) ||
		start < 1 || end < start || strings.TrimSpace(text) == "" || utf16Len(text) > codeQuoteMax ||
		diffSide != "" && diffSide != "old" && diffSide != "new" || utf16Len(comment) > replyCommentMax {
		return CodeQuote{}, false
	}
	filePath = strings.ReplaceAll(filePath, "\\", "/")
	return CodeQuote{
		Path:      filePath,
		StartLine: start,
		EndLine:   end,
		Text:      text,
		Label:     codeLabel(filePath, start, end),
		DiffSide:  diffSide,
		Comment:   strings.TrimSpace(comment),
	}, true
}

func parseCodeFields(filePath, start, end, text, diffSide, comment string) (CodeQuote, bool) {
	if !reCodeLine.MatchString(start) || !reCodeLine.MatchString(end) {
		return CodeQuote{}, false
	}
	from, errFrom := strconv.Atoi(start)
	to, errTo := strconv.Atoi(end)
	if errFrom != nil || errTo != nil {
		return CodeQuote{}, false
	}
	return checkedCodeQuote(filePath, from, to, text, diffSide, comment)
}

func parseCodeQuery(query, label string) (CodeQuote, bool) {
	params, err := url.ParseQuery(query)
	if err != nil {
		return CodeQuote{}, false
	}
	for key, values := range params {
		switch key {
		case "path", "start", "end", "text", "side", "comment":
		default:
			return CodeQuote{}, false
		}
		if len(values) != 1 {
			return CodeQuote{}, false
		}
	}
	if side, ok := params["side"]; ok && side[0] == "" {
		return CodeQuote{}, false
	}
	q, ok := parseCodeFields(params.Get("path"), params.Get("start"), params.Get("end"), params.Get("text"), params.Get("side"), params.Get("comment"))
	if ok {
		q.Label = sanitizeContextLabel(label, q.Label)
	}
	return q, ok
}

func (q CodeQuote) Href() string {
	params := url.Values{
		"path":  {q.Path},
		"start": {strconv.Itoa(q.StartLine)},
		"end":   {strconv.Itoa(q.EndLine)},
		"text":  {q.Text},
	}
	if q.DiffSide != "" {
		params.Set("side", q.DiffSide)
	}
	if q.Comment != "" {
		params.Set("comment", q.Comment)
	}
	return contextHrefPrefix + "code?" + params.Encode()
}

func (q CodeQuote) ChipLabel() string { return q.Label }

func parseCodeEnvelope(lines []string) (CodeQuote, bool) {
	codeAt, commentAt := -1, -1
	fields := map[string]string{}
	for i, line := range lines {
		if codeAt < 0 {
			if line == "code:" {
				codeAt = i
			} else if key, value, ok := strings.Cut(line, ": "); ok {
				if _, seen := fields[key]; !seen {
					fields[key] = value
				}
			}
		} else if line == "comment:" {
			commentAt = i
			break
		}
	}
	if codeAt < 0 {
		return CodeQuote{}, false
	}
	block := func(rows []string) string { return unescapeContextPayload(dedentTwoSpaces(rows)) }
	end, comment := len(lines), ""
	if commentAt >= 0 {
		end, comment = commentAt, block(lines[commentAt+1:])
	}
	start, stop, _ := strings.Cut(fields["range"], "-")
	return parseCodeFields(unescapeContextPayload(fields["path"]), start, stop, block(lines[codeAt+1:end]), fields["diffSide"], comment)
}
