package session

import (
	"encoding/json"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

type RetryAttempt struct {
	Timestamp    int64
	ErrorMessage string
}

func foldRetryArcs(rows []TimelineRow, retrying, answered bool) []TimelineRow {
	out := rows[:0]
	for i := 0; i < len(rows); {
		r := rows[i]
		if r.Role != "assistant" || !r.IsError {
			out = append(out, r)
			i++
			continue
		}
		j := i
		var attempts []RetryAttempt
		for j < len(rows) && rows[j].Role == "assistant" && rows[j].IsError {
			attempts = append(attempts, RetryAttempt{Timestamp: rows[j].Timestamp, ErrorMessage: rows[j].ErrorMessage})
			j++
		}
		segEnd := j
		for segEnd < len(rows) && rows[segEnd].Role != "user" {
			segEnd++
		}
		recovered := answered && segEnd == len(rows)
		for k := j; k < segEnd; k++ {
			if rows[k].Role == "tools" || (rows[k].Role == "assistant" && !rows[k].IsError && !rows[k].Aborted) {
				recovered = true
				break
			}
		}
		count := len(attempts)
		summary := SummarizeModelError(attempts[count-1].ErrorMessage)
		merged := TimelineRow{
			ID:          r.ID,
			Role:        "retry",
			Timestamp:   r.Timestamp,
			TurnStartAt: r.TurnStartAt,
			Attempts:    attempts,
			Count:       count,
		}
		switch {
		case recovered:
			merged.EventKind = "retry_recovered"
			merged.EventTitle = locales.RetryRecovered(count)
			merged.EventDetail = summary
			out = append(out, merged)
		case retrying && j == len(rows):
		default:
			merged.EventKind = "retry_failed"
			merged.EventTitle = locales.ModelError()
			switch {
			case count > 1 && summary != "":
				merged.EventDetail = locales.RetryFailed(count-1) + " · " + summary
			case count > 1:
				merged.EventDetail = locales.RetryFailed(count - 1)
			default:
				merged.EventDetail = summary
			}
			out = append(out, merged)
		}
		i = j
	}
	return out
}

func SummarizeModelError(msg string) string {
	line := FirstLine(strings.TrimSpace(msg))
	if line == "" {
		return ""
	}
	code := ""
	for i := 0; i < len(line) && line[i] >= '0' && line[i] <= '9'; i++ {
		code = line[:i+1]
	}
	if len(code) != 3 {
		return truncateRunes(line, 80)
	}
	if phrase := modelErrorPhrase(code); phrase != "" {
		return code + " · " + phrase
	}
	if message := jsonErrorMessage(line); message != "" && len([]rune(message)) <= 48 {
		return code + " · " + message
	}
	return code
}

func modelErrorPhrase(code string) string {
	switch code {
	case "429":
		return locales.ModelErrRateLimited()
	case "529":
		return locales.ModelErrOverloaded()
	case "401":
		return locales.ModelErrAuth()
	case "403":
		return locales.ModelErrForbidden()
	case "404":
		return locales.ModelErrNotFound()
	case "408":
		return locales.ModelErrTimeout()
	case "500", "502", "503", "504":
		return locales.ModelErrUnavailable()
	}
	return ""
}

func jsonErrorMessage(line string) string {
	start := strings.IndexByte(line, '{')
	if start < 0 {
		return ""
	}
	var payload struct {
		Message string `json:"message"`
	}
	if json.Unmarshal([]byte(line[start:]), &payload) != nil {
		return ""
	}
	return strings.TrimSpace(payload.Message)
}

func truncateRunes(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}
