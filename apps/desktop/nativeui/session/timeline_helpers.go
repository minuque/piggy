package session

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func toolGroupKey(toolName string) string {
	name := strings.ToLower(strings.TrimSpace(toolName))
	switch name {
	case "read", "read_file":
		return "read"
	case "write", "write_file":
		return "write"
	case "edit", "edit_file":
		return "edit"
	case "bash", "sh", "shell", "powershell", "cmd", "run_command", "exec":
		return "command"
	case "grep", "find", "ls", "glob", "search":
		return "search"
	default:
		return "tool"
	}
}

func toolVariant(toolName string) string {
	k := toolGroupKey(toolName)
	if k == "write" {
		return "edit"
	}
	return k
}

func toolVerb(variant, toolName string, live bool) string {
	if live {
		switch variant {
		case "command":
			return locales.ToolRunning()
		case "read":
			return locales.ToolReading()
		case "edit":
			return locales.ToolEditing()
		case "search":
			return locales.ToolSearching()
		default:
			return locales.ToolRunningNamed(toolName)
		}
	}
	switch variant {
	case "command":
		return locales.ToolRan()
	case "read":
		return locales.ToolRead()
	case "edit":
		return locales.ToolEdited()
	case "search":
		return locales.ToolSearched()
	default:
		return toolName
	}
}

func parseJSONObject(raw json.RawMessage) map[string]any {
	if len(raw) == 0 {
		return nil
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) == nil {
		return m
	}
	return nil
}

func stringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	return ""
}

func FirstLine(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.IndexAny(s, "\r\n"); idx >= 0 {
		return strings.TrimSpace(s[:idx])
	}
	return s
}

func shortBasePath(p string) string {
	cleaned := strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
	parts := strings.Split(strings.Trim(cleaned, "/"), "/")
	if len(parts) == 0 {
		return p
	}
	last := parts[len(parts)-1]
	if last == "" {
		return filepath.Base(p)
	}
	return last
}

func splitNonEmptyLines(text string) []string {
	if text == "" {
		return nil
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func diffLineCount(oldText, newText string) (int, int) {
	oldLines := splitNonEmptyLines(oldText)
	newLines := splitNonEmptyLines(newText)
	start := 0
	shared := min(len(oldLines), len(newLines))
	for start < shared && oldLines[start] == newLines[start] {
		start++
	}
	end := 0
	for end < len(oldLines)-start && end < len(newLines)-start &&
		oldLines[len(oldLines)-1-end] == newLines[len(newLines)-1-end] {
		end++
	}
	return len(newLines) - start - end, len(oldLines) - start - end
}

func toolLineChange(toolName string, input json.RawMessage) (int, int) {
	m := parseJSONObject(input)
	if m == nil {
		return 0, 0
	}
	name := strings.ToLower(strings.TrimSpace(toolName))
	if name == "write" || name == "write_file" {
		if content, ok := m["content"].(string); ok {
			return len(splitNonEmptyLines(content)), 0
		}
		return 0, 0
	}
	if name == "edit" || name == "edit_file" {
		added, removed := 0, 0
		if oldStr, ok := m["oldText"].(string); ok {
			if newStr, ok2 := m["newText"].(string); ok2 {
				a, r := diffLineCount(oldStr, newStr)
				added += a
				removed += r
			}
		}
		if rawEdits, ok := m["edits"].([]any); ok {
			for _, entry := range rawEdits {
				if em, ok := entry.(map[string]any); ok {
					oldStr, _ := em["oldText"].(string)
					newStr, _ := em["newText"].(string)
					if oldStr != "" || newStr != "" {
						a, r := diffLineCount(oldStr, newStr)
						added += a
						removed += r
					}
				}
			}
		}
		return added, removed
	}
	return 0, 0
}

func intField(m map[string]any, keys ...string) (int, bool) {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch n := v.(type) {
		case float64:
			return int(n), true
		case int:
			return n, true
		}
	}
	return 0, false
}

func readRangeSuffix(m map[string]any) string {
	offset, hasOffset := intField(m, "offset", "start_line", "startLine")
	limit, hasLimit := intField(m, "limit")
	endLine, hasEnd := intField(m, "end_line", "endLine")
	if !hasOffset && !hasLimit && !hasEnd {
		return ""
	}
	start := offset
	if start <= 0 {
		start = 1
	}
	if hasEnd && endLine >= start {
		return fmt.Sprintf(" (%d-%d)", start, endLine)
	}
	if hasLimit && limit > 0 {
		return fmt.Sprintf(" (%d-%d)", start, start+limit-1)
	}
	if hasOffset && offset > 0 {
		return fmt.Sprintf(" (%d-)", offset)
	}
	return ""
}

func toolTarget(variant string, input json.RawMessage) (string, string) {
	m := parseJSONObject(input)
	if m == nil {
		return "", ""
	}
	if variant == "command" {
		cmd := FirstLine(stringField(m, "command", "cmd", "script"))
		if cmd != "" {
			if runes := []rune(cmd); len(runes) > 512 {
				cmd = string(runes[:512]) + "…"
			}
			return cmd, ""
		}
	}
	p := stringField(m, "path", "file_path", "filePath", "file", "target")
	if p != "" {
		base := shortBasePath(p)
		if variant == "read" {
			base += readRangeSuffix(m)
		}
		return base, p
	}
	if q := FirstLine(stringField(m, "pattern", "query", "q", "url", "description")); q != "" {
		if runes := []rune(q); len(runes) > 512 {
			q = string(runes[:512]) + "…"
		}
		return q, ""
	}
	return "", ""
}

func extractAskRecords(items []gateway.TranscriptItem) (map[string][]AskRecordLine, map[string]bool) {
	records := make(map[string][]AskRecordLine)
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
		var answers []gateway.AskAnswer
		if details := parseAskDetailAnswers(item.Details); len(details) > 0 {
			answers = details
		}
		if nextReply != nil && nextReply.Role == "user" {
			if parsed := parseAskReplyAnswers(JoinTextParts(nextReply.Content), questions); len(parsed) > 0 {
				foldedUsers[nextReply.ID] = true
				if len(answers) == 0 {
					answers = parsed
				}
			}
		}
		if len(answers) == 0 {
			continue
		}
		lines := make([]AskRecordLine, 0, len(answers))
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
			chosenParts := make([]string, 0, len(picked)+1)
			chosenParts = append(chosenParts, picked...)
			if typed != "" {
				chosenParts = append(chosenParts, typed)
			}
			chosen := strings.Join(chosenParts, "、")
			if chosen == "" {
				continue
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
			lines = append(lines, AskRecordLine{
				Question: qText,
				Chosen:   chosen,
				Others:   others,
			})
		}
		if len(lines) > 0 {
			records[item.ToolCallID] = lines
		}
	}
	return records, foldedUsers
}

func parseAskDetailAnswers(raw json.RawMessage) []gateway.AskAnswer {
	if len(raw) == 0 {
		return nil
	}
	var payload struct {
		Cancelled bool                `json:"cancelled"`
		Answers   []gateway.AskAnswer `json:"answers"`
	}
	if json.Unmarshal(raw, &payload) != nil || payload.Cancelled || len(payload.Answers) == 0 {
		return nil
	}
	return payload.Answers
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

func formatToolSummaryLabel(steps []ToolStep, aborted, interrupted, live bool) (string, string) {
	counts := map[string]int{}
	var runningTools []*ToolCallEntry
	hasThinking := false
	thinkingStreaming := false
	for i := range steps {
		st := &steps[i]
		if st.Kind == "thinking" {
			hasThinking = true
			if st.Streaming {
				thinkingStreaming = true
			}
			continue
		}
		if st.Tool == nil {
			continue
		}
		counts[st.Tool.Variant]++
		if st.Tool.Running {
			runningTools = append(runningTools, st.Tool)
		}
	}
	order := []string{"command", "edit", "read", "search", "tool"}
	parts := make([]string, 0, 5)
	for _, key := range order {
		n := counts[key]
		if n == 0 {
			continue
		}
		switch key {
		case "command":
			parts = append(parts, locales.SummaryCommands(n))
		case "edit":
			parts = append(parts, locales.SummaryEdits(n))
		case "read":
			parts = append(parts, locales.SummaryReads(n))
		case "search":
			parts = append(parts, locales.SummarySearches(n))
		case "tool":
			parts = append(parts, locales.SummaryTools(n))
		}
	}
	var summary string
	if aborted {
		if len(parts) > 0 {
			summary = locales.StoppedWith(strings.Join(parts, locales.ListSeparator()))
		} else {
			summary = locales.Stopped()
		}
	} else if interrupted {
		if len(parts) > 0 {
			summary = locales.InterruptedWith(strings.Join(parts, locales.ListSeparator()))
		} else {
			summary = locales.Interrupted()
		}
	} else if len(parts) > 0 {
		summary = upperFirst(strings.Join(parts, locales.ListSeparator()))
	} else if hasThinking {
		if thinkingStreaming || live {
			summary = locales.ThinkingNow()
		} else {
			summary = locales.ThinkingDone()
		}
	} else if live {
		summary = locales.Processing()
	} else {
		summary = locales.StepsDone()
	}

	runningLabel := ""
	if len(runningTools) == 1 {
		rt := runningTools[0]
		runningLabel = strings.TrimSpace(rt.LiveVerb + " " + rt.Target)
	} else if len(runningTools) > 1 {
		runningLabel = locales.ToolsParallel(len(runningTools))
	} else if thinkingStreaming {
		runningLabel = locales.ThinkingInProgress()
	}
	return summary, runningLabel
}

func FormatRelativeTime(tsMs int64, now time.Time) string {
	if tsMs <= 0 {
		return ""
	}
	t := time.UnixMilli(tsMs)
	diff := now.Sub(t)
	if diff < 0 {
		diff = 0
	}
	switch {
	case diff < 45*time.Second:
		return locales.TimeJustNow()
	case diff < time.Hour:
		return locales.MinutesAgo(int(diff.Minutes()))
	case diff < 24*time.Hour:
		return locales.HoursAgo(int(diff.Hours()))
	case diff < 48*time.Hour:
		return locales.YesterdayAt(t.Format("15:04"))
	default:
		return t.Format("01-02 15:04")
	}
}

func FormatDurationShort(ms int64) string {
	if ms < 1000 {
		return "<1s"
	}
	sec := ms / 1000
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	h, m, s := sec/3600, sec/60%60, sec%60
	switch {
	case h == 0 && s == 0:
		return fmt.Sprintf("%dm", m)
	case h == 0:
		return fmt.Sprintf("%dm%ds", m, s)
	case m == 0 && s == 0:
		return fmt.Sprintf("%dh", h)
	case s == 0:
		return fmt.Sprintf("%dh%dm", h, m)
	}
	return fmt.Sprintf("%dh%dm%ds", h, m, s)
}

func upperFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func FilterHiddenThinking(rows []TimelineRow) []TimelineRow {
	out := make([]TimelineRow, 0, len(rows))
	for _, r := range rows {
		if r.Role != "tools" {
			out = append(out, r)
			continue
		}
		kept := make([]ToolStep, 0, len(r.Steps))
		for _, step := range r.Steps {
			if step.Kind == "thought" {
				continue
			}
			kept = append(kept, step)
		}
		if len(kept) == 0 {
			continue
		}
		r.Steps = kept
		out = append(out, r)
	}
	return out
}
