package session

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type PendingExtensionDialog struct {
	SessionID string
	Request   gateway.ExtensionUIRequest
}

type BoardOption struct {
	Label       string
	Description string
}

type BoardQuestion struct {
	Header      string
	Question    string
	Message     string
	Options     []BoardOption
	Multiple    bool
	Reply       string
	Placeholder string
	Prefill     string
}

type Board struct {
	Source    string
	ID        string
	Method    string
	Questions []BoardQuestion
}

type BoardAnswer struct {
	Picked []string
	Text   string
}

func (a BoardAnswer) Answered() bool {
	return len(a.Picked) > 0 || strings.TrimSpace(a.Text) != ""
}

func ExtensionBoard(req gateway.ExtensionUIRequest) *Board {
	switch req.Method {
	case "select":
		opts := make([]BoardOption, 0, len(req.Options))
		for _, label := range req.Options {
			opts = append(opts, BoardOption{Label: label})
		}
		return &Board{
			Source: "extension",
			ID:     req.ID,
			Method: req.Method,
			Questions: []BoardQuestion{{
				Header:   req.Title,
				Question: req.Title,
				Options:  opts,
				Reply:    "none",
			}},
		}
	case "confirm":
		return &Board{
			Source: "extension",
			ID:     req.ID,
			Method: req.Method,
			Questions: []BoardQuestion{{
				Header:   req.Title,
				Question: req.Title,
				Message:  req.Message,
				Options:  []BoardOption{{Label: locales.BoardDeny()}, {Label: locales.BoardAllow()}},
				Reply:    "none",
			}},
		}
	case "input":
		return &Board{
			Source: "extension",
			ID:     req.ID,
			Method: req.Method,
			Questions: []BoardQuestion{{
				Header:      req.Title,
				Question:    req.Title,
				Reply:       "line",
				Placeholder: req.Placeholder,
			}},
		}
	case "editor":
		return &Board{
			Source: "extension",
			ID:     req.ID,
			Method: req.Method,
			Questions: []BoardQuestion{{
				Header:   req.Title,
				Question: req.Title,
				Reply:    "multiline",
				Prefill:  req.Prefill,
			}},
		}
	default:
		return nil
	}
}

type askInputPayload struct {
	Questions []struct {
		Header      string `json:"header"`
		Question    string `json:"question"`
		MultiSelect bool   `json:"multiSelect"`
		AllowCustom *bool  `json:"allowCustom"`
		Options     []struct {
			Label       string `json:"label"`
			Description string `json:"description"`
		} `json:"options"`
	} `json:"questions"`
}

func findAskInput(items []gateway.TranscriptItem, before int, toolCallID string) json.RawMessage {
	for i := before - 1; i >= 0; i-- {
		if items[i].Role != "assistant" {
			continue
		}
		for _, part := range items[i].Content {
			if part.Type == "toolCall" && part.ToolCallID == toolCallID {
				return part.Input
			}
		}
	}
	return nil
}

func parseAskQuestions(raw json.RawMessage) []BoardQuestion {
	if len(raw) == 0 {
		return nil
	}
	var payload askInputPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil
	}
	questions := make([]BoardQuestion, 0, len(payload.Questions))
	for _, q := range payload.Questions {
		if strings.TrimSpace(q.Question) == "" {
			continue
		}
		opts := make([]BoardOption, 0, len(q.Options))
		for _, o := range q.Options {
			if o.Label == "" {
				continue
			}
			opts = append(opts, BoardOption{Label: o.Label, Description: o.Description})
		}
		header := q.Header
		if header == "" {
			header = q.Question
		}
		reply := "free"
		if q.AllowCustom != nil && !*q.AllowCustom {
			reply = "none"
		}
		questions = append(questions, BoardQuestion{
			Header:   header,
			Question: q.Question,
			Options:  opts,
			Multiple: q.MultiSelect,
			Reply:    reply,
		})
	}
	return questions
}

func AskBoard(items []gateway.TranscriptItem) *Board {
	index := -1
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].Role == "tool" && items[i].ToolName == gateway.AskToolName {
			index = i
			break
		}
	}
	if index < 0 {
		return nil
	}
	for _, tail := range items[index+1:] {
		if tail.Role != "system" {
			return nil
		}
	}
	call := items[index]
	if answers, declined := parseAskDetails(call.Details); declined || len(answers) > 0 {
		return nil
	}
	raw := findAskInput(items, index, call.ToolCallID)
	if len(raw) == 0 {
		raw = call.Input
	}
	questions := parseAskQuestions(raw)
	if len(questions) == 0 {
		return nil
	}
	return &Board{
		Source:    "ask",
		ID:        call.ToolCallID,
		Questions: questions,
	}
}

func ToggleOption(ans BoardAnswer, label string, multiple bool) BoardAnswer {
	if !multiple {
		return BoardAnswer{Picked: []string{label}, Text: ""}
	}
	next := slices.Clone(ans.Picked)
	if idx := slices.Index(next, label); idx >= 0 {
		next = slices.Delete(next, idx, idx+1)
	} else {
		next = append(next, label)
	}
	return BoardAnswer{Picked: next, Text: ans.Text}
}

func AllAnswered(answers []BoardAnswer) bool {
	if len(answers) == 0 {
		return false
	}
	for _, ans := range answers {
		if !ans.Answered() {
			return false
		}
	}
	return true
}

func NextUnanswered(answers []BoardAnswer, from int) int {
	total := len(answers)
	for step := 1; step <= total; step++ {
		idx := (from + step) % total
		if !answers[idx].Answered() {
			return idx
		}
	}
	return -1
}

func FormatAskAnswers(questions []BoardQuestion, answers []BoardAnswer, files [][]string) string {
	lines := make([]string, 0, len(questions))
	for i, q := range questions {
		var ans BoardAnswer
		if i < len(answers) {
			ans = answers[i]
		}
		vals := slices.Clone(ans.Picked)
		if typed := strings.TrimSpace(ans.Text); typed != "" {
			if !q.Multiple {
				vals = nil
			}
			vals = append(vals, typed)
		}
		line := q.Header + "：" + strings.Join(vals, "、")
		if i < len(files) {
			for _, name := range files[i] {
				line += " " + name
			}
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func BuildAskAnswers(questions []BoardQuestion, answers []BoardAnswer) []gateway.AskAnswer {
	out := make([]gateway.AskAnswer, 0, len(questions))
	for i, q := range questions {
		var ans BoardAnswer
		if i < len(answers) {
			ans = answers[i]
		}
		typed := strings.TrimSpace(ans.Text)
		entry := gateway.AskAnswer{
			QuestionIndex: i,
			Question:      q.Question,
		}
		switch {
		case q.Multiple:
			entry.Kind = "multi"
			entry.Selected = slices.Clone(ans.Picked)
			if typed != "" {
				t := typed
				entry.Answer = &t
			}
		case typed != "":
			entry.Kind = "custom"
			t := typed
			entry.Answer = &t
		default:
			entry.Kind = "option"
			if len(ans.Picked) > 0 {
				v := ans.Picked[0]
				entry.Answer = &v
			}
		}
		out = append(out, entry)
	}
	return out
}
