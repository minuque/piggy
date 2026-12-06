package nativeui

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type AskRecordLine struct {
	Question string
	Chosen   string
	Others   []string
}

type ToolCallEntry struct {
	CallID     string
	ToolName   string
	Variant    string
	Verb       string
	LiveVerb   string
	Target     string
	Path       string
	Input      json.RawMessage
	Output     string
	IsError    bool
	Running    bool
	Truncated  bool
	ItemID     string
	Added      int
	Removed    int
	StartedAt  int64
	EndedAt    int64
	HasImages  bool
	ImageCount int
}

type ToolStep struct {
	Kind      string
	Thinking  string
	Streaming bool
	StartedAt int64
	EndedAt   int64
	Tool      *ToolCallEntry
}

type TimelineRow struct {
	ID           string
	Role         string
	Item         *TranscriptItem
	Text         string
	Streaming    bool
	IsError      bool
	Aborted      bool
	ErrorMessage string
	Timestamp    int64
	TurnStartAt  int64
	Steps        []ToolStep
	SummaryLabel string
	RunningLabel string
	ElapsedMs    int64
	Added        int
	Removed      int
	FailCount    int
	Live         bool
	AskLines     []AskRecordLine
	Images       []ContentPart
}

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
			return "正在运行"
		case "read":
			return "正在读"
		case "edit":
			return "正在编辑"
		case "search":
			return "正在搜索"
		default:
			return "正在执行 " + toolName
		}
	}
	switch variant {
	case "command":
		return "运行"
	case "read":
		return "读"
	case "edit":
		return "编辑"
	case "search":
		return "搜索"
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

func firstLine(s string) string {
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

func toolTarget(toolName, variant string, input json.RawMessage) (string, string) {
	m := parseJSONObject(input)
	if m == nil {
		return toolName, ""
	}
	if variant == "command" {
		cmd := firstLine(stringField(m, "command", "cmd", "script"))
		if cmd != "" {
			if len([]rune(cmd)) > 72 {
				cmd = string([]rune(cmd)[:72]) + "…"
			}
			return cmd, ""
		}
	}
	p := stringField(m, "path", "file_path", "filePath", "file", "target")
	if p != "" {
		return shortBasePath(p), p
	}
	if q := firstLine(stringField(m, "pattern", "query", "q", "url", "description")); q != "" {
		if len([]rune(q)) > 64 {
			q = string([]rune(q)[:64]) + "…"
		}
		return q, ""
	}
	return toolName, ""
}

func extractAskRecords(items []TranscriptItem) (map[string][]AskRecordLine, map[string]bool) {
	records := make(map[string][]AskRecordLine)
	foldedUsers := make(map[string]bool)
	callInputs := make(map[string]json.RawMessage)
	for _, item := range items {
		if item.Role != "assistant" {
			continue
		}
		for _, part := range item.Content {
			if part.Type == "toolCall" && part.ToolName == AskToolName {
				callInputs[part.ToolCallID] = part.Input
			}
		}
	}
	for i, item := range items {
		if item.Role != "tool" || item.ToolName != AskToolName || item.Status == "running" {
			continue
		}
		rawInput := callInputs[item.ToolCallID]
		if len(rawInput) == 0 {
			rawInput = item.Input
		}
		questions := parseAskQuestions(rawInput)
		var nextReply *TranscriptItem
		for j := i + 1; j < len(items); j++ {
			if items[j].Role != "system" {
				nextReply = &items[j]
				break
			}
		}
		var answers []AskAnswer
		if details := parseAskDetailAnswers(item.Details); len(details) > 0 {
			answers = details
		}
		if nextReply != nil && nextReply.Role == "user" {
			if parsed := parseAskReplyAnswers(joinTextParts(nextReply.Content), questions); len(parsed) > 0 {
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

func parseAskDetailAnswers(raw json.RawMessage) []AskAnswer {
	if len(raw) == 0 {
		return nil
	}
	var payload struct {
		Cancelled bool        `json:"cancelled"`
		Answers   []AskAnswer `json:"answers"`
	}
	if json.Unmarshal(raw, &payload) != nil || payload.Cancelled || len(payload.Answers) == 0 {
		return nil
	}
	return payload.Answers
}

func parseAskReplyAnswers(reply string, questions []BoardQuestion) []AskAnswer {
	lines := strings.Split(reply, "\n")
	if len(questions) == 0 || len(lines) != len(questions) {
		return nil
	}
	out := make([]AskAnswer, 0, len(questions))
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
				out = append(out, AskAnswer{QuestionIndex: idx, Question: q.Question, Kind: "multi", Selected: parts})
			} else {
				v := val
				out = append(out, AskAnswer{QuestionIndex: idx, Question: q.Question, Kind: "multi", Answer: &v})
			}
		} else if allOpt {
			v := val
			out = append(out, AskAnswer{QuestionIndex: idx, Question: q.Question, Kind: "option", Answer: &v})
		} else {
			v := val
			out = append(out, AskAnswer{QuestionIndex: idx, Question: q.Question, Kind: "custom", Answer: &v})
		}
	}
	return out
}

func formatToolSummaryLabel(steps []ToolStep, aborted, live bool) (string, string) {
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
			parts = append(parts, fmt.Sprintf("运行 %d 条命令", n))
		case "edit":
			parts = append(parts, fmt.Sprintf("编辑 %d 个文件", n))
		case "read":
			parts = append(parts, fmt.Sprintf("读 %d 次文件", n))
		case "search":
			parts = append(parts, fmt.Sprintf("搜索 %d 次", n))
		case "tool":
			parts = append(parts, fmt.Sprintf("调用 %d 次工具", n))
		}
	}
	var summary string
	if aborted {
		if len(parts) > 0 {
			summary = "已停止 · " + strings.Join(parts, "，")
		} else {
			summary = "已停止"
		}
	} else if len(parts) > 0 {
		summary = strings.Join(parts, "，")
	} else if hasThinking {
		if thinkingStreaming || live {
			summary = "正在思考"
		} else {
			summary = "思考过程"
		}
	} else if live {
		summary = "正在处理"
	} else {
		summary = "已完成步骤"
	}

	runningLabel := ""
	if len(runningTools) == 1 {
		rt := runningTools[0]
		runningLabel = strings.TrimSpace(rt.LiveVerb + " " + rt.Target)
	} else if len(runningTools) > 1 {
		runningLabel = fmt.Sprintf("正在并行执行 %d 项工具", len(runningTools))
	} else if thinkingStreaming {
		runningLabel = "正在思考…"
	}
	return summary, runningLabel
}

func buildTimelineRows(items []TranscriptItem, timings []TurnTiming, toolStartedAt map[string]int64, fullOutputs map[string]TranscriptItem, livePhase bool) []TimelineRow {
	if len(items) == 0 {
		return nil
	}
	timingByUser := make(map[string]TurnTiming, len(timings))
	for _, tm := range timings {
		timingByUser[tm.UserID] = tm
	}
	askRecs, foldedUsers := extractAskRecords(items)

	toolResults := make(map[string]TranscriptItem)
	describedCalls := make(map[string]bool)
	for _, it := range items {
		if it.Role == "tool" && it.ToolCallID != "" {
			if full, ok := fullOutputs[it.ID]; ok {
				toolResults[it.ToolCallID] = full
			} else {
				toolResults[it.ToolCallID] = it
			}
		} else if it.Role == "assistant" {
			for _, part := range it.Content {
				if part.Type == "toolCall" && part.ToolCallID != "" {
					describedCalls[part.ToolCallID] = true
				}
			}
		}
	}

	rows := make([]TimelineRow, 0, len(items))
	var pendingSteps []ToolStep
	var pendingStart int64
	var pendingEnd int64
	var pendingAborted bool
	var pendingError bool
	groupSeq := 0
	var currentTurnStart int64

	noteTime := func(start, end int64) {
		if start > 0 && (pendingStart == 0 || start < pendingStart) {
			pendingStart = start
		}
		if end > 0 && end > pendingEnd {
			pendingEnd = end
		}
	}

	flushTools := func(live bool) {
		if len(pendingSteps) == 0 {
			return
		}
		groupSeq++
		added, removed, fails := 0, 0, 0
		anyRunning := false
		for i := range pendingSteps {
			st := &pendingSteps[i]
			if st.Kind == "thinking" && st.Streaming {
				anyRunning = true
			}
			if st.Tool != nil {
				if st.Tool.Running {
					anyRunning = true
				}
				if st.Tool.IsError {
					fails++
				} else {
					added += st.Tool.Added
					removed += st.Tool.Removed
				}
			}
		}
		isLive := live || anyRunning
		summary, runningLabel := formatToolSummaryLabel(pendingSteps, pendingAborted, isLive)
		var elapsed int64
		if pendingStart > 0 && pendingEnd >= pendingStart {
			elapsed = pendingEnd - pendingStart
		}
		rows = append(rows, TimelineRow{
			ID:           fmt.Sprintf("tools:%d", groupSeq),
			Role:         "tools",
			Steps:        pendingSteps,
			SummaryLabel: summary,
			RunningLabel: runningLabel,
			ElapsedMs:    elapsed,
			Added:        added,
			Removed:      removed,
			FailCount:    fails,
			Aborted:      pendingAborted,
			IsError:      pendingError || fails > 0,
			Live:         isLive,
			Timestamp:    pendingStart,
		})
		pendingSteps = nil
		pendingStart = 0
		pendingEnd = 0
		pendingAborted = false
		pendingError = false
	}

	renderedCalls := make(map[string]bool)
	for i := range items {
		it := items[i]
		switch it.Role {
		case "user":
			flushTools(false)
			if foldedUsers[it.ID] {
				continue
			}
			if tm, ok := timingByUser[it.ID]; ok && tm.StartedAt > 0 {
				currentTurnStart = tm.StartedAt
			} else if it.Timestamp > 0 {
				currentTurnStart = it.Timestamp
			}
			var imgs []ContentPart
			for _, p := range it.Content {
				if p.Type == "image" && p.Data != "" {
					imgs = append(imgs, p)
				}
			}
			itemCopy := it
			rows = append(rows, TimelineRow{
				ID:        it.ID,
				Role:      "user",
				Item:      &itemCopy,
				Text:      joinTextParts(it.Content),
				Timestamp: it.Timestamp,
				Images:    imgs,
			})

		case "assistant":
			var textBuf strings.Builder
			textPartSeq := 0
			emittedAssistant := false
			flushText := func(final bool) {
				text := textBuf.String()
				if text == "" && !(final && !emittedAssistant && (it.Status == "streaming" || it.Status == "error" || it.Status == "aborted")) {
					return
				}
				flushTools(false)
				itemCopy := it
				rowID := it.ID
				if textPartSeq > 0 {
					rowID = fmt.Sprintf("%s:p%d", it.ID, textPartSeq)
				}
				textPartSeq++
				emittedAssistant = true
				rows = append(rows, TimelineRow{
					ID:           rowID,
					Role:         "assistant",
					Item:         &itemCopy,
					Text:         text,
					Streaming:    final && it.Status == "streaming",
					IsError:      final && it.Status == "error",
					Aborted:      final && it.Status == "aborted",
					ErrorMessage: it.ErrorMessage,
					Timestamp:    it.Timestamp,
					TurnStartAt:  currentTurnStart,
				})
				textBuf.Reset()
			}
			for _, part := range it.Content {
				switch part.Type {
				case "thinking":
					if strings.TrimSpace(part.Thinking) == "" {
						continue
					}
					flushText(false)
					pendingSteps = append(pendingSteps, ToolStep{
						Kind:      "thinking",
						Thinking:  part.Thinking,
						Streaming: it.Status == "streaming",
						StartedAt: it.Timestamp,
					})
					noteTime(it.Timestamp, it.Timestamp)
				case "toolCall":
					flushText(false)
					if part.ToolName == AskToolName {
						flushTools(false)
						if lines, ok := askRecs[part.ToolCallID]; ok {
							rows = append(rows, TimelineRow{
								ID:        "ask:" + part.ToolCallID,
								Role:      "ask",
								AskLines:  lines,
								Timestamp: it.Timestamp,
							})
						}
						renderedCalls[part.ToolCallID] = true
						continue
					}
					renderedCalls[part.ToolCallID] = true
					res, hasRes := toolResults[part.ToolCallID]
					variant := toolVariant(part.ToolName)
					target, path := toolTarget(part.ToolName, variant, part.Input)
					added, removed := toolLineChange(part.ToolName, part.Input)
					running := !hasRes || res.Status == "running"
					if it.Status == "aborted" || it.Status == "error" {
						running = false
					}
					started := it.Timestamp
					if ts, ok := toolStartedAt[part.ToolCallID]; ok && ts > 0 {
						started = ts
					}
					ended := int64(0)
					if hasRes && res.Status != "running" {
						ended = res.Timestamp
					}
					noteTime(started, ended)
					outText := ""
					imgCount := 0
					if hasRes {
						outText = joinTextParts(res.Content)
						for _, cp := range res.Content {
							if cp.Type == "image" {
								imgCount++
							}
						}
					}
					entry := &ToolCallEntry{
						CallID:     part.ToolCallID,
						ToolName:   part.ToolName,
						Variant:    variant,
						Verb:       toolVerb(variant, part.ToolName, false),
						LiveVerb:   toolVerb(variant, part.ToolName, true),
						Target:     target,
						Path:       path,
						Input:      part.Input,
						Output:     outText,
						IsError:    hasRes && (res.IsError || res.Status == "error"),
						Running:    running,
						Truncated:  hasRes && res.Truncated,
						ItemID:     res.ID,
						Added:      added,
						Removed:    removed,
						StartedAt:  started,
						EndedAt:    ended,
						HasImages:  imgCount > 0,
						ImageCount: imgCount,
					}
					if entry.IsError {
						pendingError = true
					}
					pendingSteps = append(pendingSteps, ToolStep{
						Kind:      "tool",
						StartedAt: started,
						EndedAt:   ended,
						Tool:      entry,
					})
				case "text":
					if part.Text != "" {
						if textBuf.Len() > 0 {
							textBuf.WriteByte('\n')
						}
						textBuf.WriteString(part.Text)
					}
				}
			}
			if it.Status == "aborted" {
				pendingAborted = true
			} else if it.Status == "error" {
				pendingError = true
			}
			flushText(true)

		case "tool":
			if it.ToolName == AskToolName {
				if !renderedCalls[it.ToolCallID] {
					flushTools(false)
					if lines, ok := askRecs[it.ToolCallID]; ok {
						rows = append(rows, TimelineRow{
							ID:        "ask:" + it.ToolCallID,
							Role:      "ask",
							AskLines:  lines,
							Timestamp: it.Timestamp,
						})
					}
					renderedCalls[it.ToolCallID] = true
				}
				continue
			}
			if describedCalls[it.ToolCallID] || renderedCalls[it.ToolCallID] {
				continue
			}
			renderedCalls[it.ToolCallID] = true
			res := it
			if full, ok := fullOutputs[it.ID]; ok {
				res = full
			}
			variant := toolVariant(res.ToolName)
			target, path := toolTarget(res.ToolName, variant, res.Input)
			added, removed := toolLineChange(res.ToolName, res.Input)
			started := res.Timestamp
			if ts, ok := toolStartedAt[res.ToolCallID]; ok && ts > 0 {
				started = ts
			}
			noteTime(started, res.Timestamp)
			entry := &ToolCallEntry{
				CallID:    res.ToolCallID,
				ToolName:  res.ToolName,
				Variant:   variant,
				Verb:      toolVerb(variant, res.ToolName, false),
				LiveVerb:  toolVerb(variant, res.ToolName, true),
				Target:    target,
				Path:      path,
				Input:     res.Input,
				Output:    joinTextParts(res.Content),
				IsError:   res.IsError || res.Status == "error",
				Running:   res.Status == "running",
				Truncated: res.Truncated,
				ItemID:    res.ID,
				Added:     added,
				Removed:   removed,
				StartedAt: started,
				EndedAt:   res.Timestamp,
			}
			pendingSteps = append(pendingSteps, ToolStep{
				Kind:      "tool",
				StartedAt: started,
				EndedAt:   res.Timestamp,
				Tool:      entry,
			})

		case "system":
			flushTools(false)
			msg := formatSystemEvent(it.Event)
			if msg != "" {
				itemCopy := it
				rows = append(rows, TimelineRow{
					ID:        it.ID,
					Role:      "system",
					Item:      &itemCopy,
					Text:      msg,
					Timestamp: it.Timestamp,
				})
			}

		case "task":
			flushTools(false)
			if it.Task != nil {
				itemCopy := it
				rows = append(rows, TimelineRow{
					ID:        it.ID,
					Role:      "task",
					Item:      &itemCopy,
					Timestamp: it.Timestamp,
				})
			}
		}
	}
	flushTools(livePhase)
	return rows
}

func formatRelativeTime(tsMs int64, now time.Time) string {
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
		return "刚刚"
	case diff < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(diff.Minutes()))
	case diff < 24*time.Hour:
		return fmt.Sprintf("%d 小时前", int(diff.Hours()))
	case diff < 48*time.Hour:
		return "昨天 " + t.Format("15:04")
	default:
		return t.Format("01-02 15:04")
	}
}

func formatDurationShort(ms int64) string {
	if ms < 1000 {
		return "1s"
	}
	sec := ms / 1000
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	minPart := sec / 60
	rem := sec % 60
	if rem == 0 {
		return fmt.Sprintf("%dm", minPart)
	}
	return fmt.Sprintf("%dm%ds", minPart, rem)
}
