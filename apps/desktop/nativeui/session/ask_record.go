package session

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type AskRecordLine struct {
	Question string
	Picked   []string
	Custom   string
	Others   []string
}

func (l AskRecordLine) Answered() bool {
	return len(l.Picked) > 0 || l.Custom != ""
}

type AskRecord struct {
	Lines    []AskRecordLine
	Files    []AttachedFile
	Images   []gateway.ContentPart
	Declined bool
}

func (r AskRecord) row(callID string, ts int64) TimelineRow {
	return TimelineRow{
		ID:          "ask:" + callID,
		Role:        "ask",
		AskLines:    r.Lines,
		AskFiles:    r.Files,
		AskDeclined: r.Declined,
		Images:      r.Images,
		Timestamp:   ts,
	}
}

func extractAskRecords(items []gateway.TranscriptItem) (map[string]AskRecord, map[string]bool) {
	records := make(map[string]AskRecord)
	foldedUsers := make(map[string]bool)
	callInputs := make(map[string]json.RawMessage)
	for _, item := range items {
		if item.Role != "assistant" {
			continue
		}
		for _, part := range item.Content {
			if part.Type == "toolCall" && part.ToolName == gateway.AskToolName {
				callInputs[part.ToolCallID] = part.Input
			}
		}
	}
	for i, item := range items {
		if item.Role != "tool" || item.ToolName != gateway.AskToolName || item.Status == "running" {
			continue
		}
		rawInput := callInputs[item.ToolCallID]
		if len(rawInput) == 0 {
			rawInput = item.Input
		}
		questions := parseAskQuestions(rawInput)
		var nextReply *gateway.TranscriptItem
		for j := i + 1; j < len(items); j++ {
			if items[j].Role != "system" {
				nextReply = &items[j]
				break
			}
		}
		answers, declined := parseAskDetails(item.Details)
		if declined {
			rec := AskRecord{Declined: true}
			for _, q := range questions {
				others := make([]string, 0, len(q.Options))
				for _, opt := range q.Options {
					others = append(others, opt.Label)
				}
				rec.Lines = append(rec.Lines, AskRecordLine{Question: q.Question, Others: others})
			}
			records[item.ToolCallID] = rec
			continue
		}
		var rec AskRecord
		folded := ""
		if nextReply != nil && nextReply.Role == "user" {
			var images []gateway.ContentPart
			for _, p := range nextReply.Content {
				if p.Type == "image" && p.Data != "" {
					images = append(images, p)
				}
			}
			reply := ParseUserMessage(JoinTextParts(nextReply.Content), len(images))
			if parsed := parseAskReplyAnswers(strings.TrimSpace(reply.CopyText), questions); len(parsed) > 0 {
				folded = nextReply.ID
				if len(answers) == 0 {
					answers = parsed
				}
				for _, part := range reply.Parts {
					if part.Kind == UserPartAttachment {
						rec.Files = append(rec.Files, AttachedFile{Name: part.Label, Path: part.Path})
					}
				}
				rec.Files = append(rec.Files, reply.ExtraFiles...)
				rec.Images = images
			}
		}
		if len(answers) == 0 {
			continue
		}
		for _, ans := range answers {
			var asked *BoardQuestion
			if ans.QuestionIndex >= 0 && ans.QuestionIndex < len(questions) {
				asked = &questions[ans.QuestionIndex]
			}
			var picked []string
			switch ans.Kind {
			case "multi":
				picked = ans.Selected
			case "option":
				if ans.Answer != nil && *ans.Answer != "" {
					picked = []string{*ans.Answer}
				}
			}
			typed := ""
			if ans.Kind != "option" && ans.Answer != nil {
				typed = *ans.Answer
			}
			qText := ans.Question
			var others []string
			if asked != nil {
				if asked.Question != "" {
					qText = asked.Question
				}
				for _, opt := range asked.Options {
					if !slices.Contains(picked, opt.Label) {
						others = append(others, opt.Label)
					}
				}
			}
			rec.Lines = append(rec.Lines, AskRecordLine{
				Question: qText,
				Picked:   picked,
				Custom:   typed,
				Others:   others,
			})
		}
		if !slices.ContainsFunc(rec.Lines, AskRecordLine.Answered) && len(rec.Files) == 0 && len(rec.Images) == 0 {
			continue
		}
		records[item.ToolCallID] = rec
		if folded != "" {
			foldedUsers[folded] = true
		}
	}
	return records, foldedUsers
}

func parseAskDetails(raw json.RawMessage) ([]gateway.AskAnswer, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	var payload struct {
		Cancelled bool                `json:"cancelled"`
		Answers   []gateway.AskAnswer `json:"answers"`
	}
	if json.Unmarshal(raw, &payload) != nil {
		return nil, false
	}
	if payload.Cancelled {
		return nil, true
	}
	return payload.Answers, false
}

func parseAskReplyAnswers(reply string, questions []BoardQuestion) []gateway.AskAnswer {
	lines := strings.Split(reply, "\n")
	if len(questions) == 0 || len(lines) != len(questions) {
		return nil
	}
	out := make([]gateway.AskAnswer, 0, len(questions))
	for idx, q := range questions {
		header := q.Header
		if header == "" {
			header = q.Question
		}
		prefix := header + "："
		if !strings.HasPrefix(lines[idx], prefix) {
			return nil
		}
		val := strings.TrimPrefix(lines[idx], prefix)
		labels := make([]string, 0, len(q.Options))
		for _, opt := range q.Options {
			labels = append(labels, opt.Label)
		}
		parts := strings.Split(val, "、")
		allOpt := len(parts) > 0
		for _, p := range parts {
			if !slices.Contains(labels, p) {
				allOpt = false
				break
			}
		}
		if q.Multiple {
			if allOpt {
				out = append(out, gateway.AskAnswer{QuestionIndex: idx, Question: q.Question, Kind: "multi", Selected: parts})
			} else {
				v := val
				out = append(out, gateway.AskAnswer{QuestionIndex: idx, Question: q.Question, Kind: "multi", Answer: &v})
			}
		} else if allOpt {
			v := val
			out = append(out, gateway.AskAnswer{QuestionIndex: idx, Question: q.Question, Kind: "option", Answer: &v})
		} else {
			v := val
			out = append(out, gateway.AskAnswer{QuestionIndex: idx, Question: q.Question, Kind: "custom", Answer: &v})
		}
	}
	return out
}
