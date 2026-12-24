package session

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type ToolCallEntry struct {
	CallID     string
	ToolName   string
	Variant    string
	Verb       string
	LiveVerb   string
	Target     string
	Path       string
	Input      json.RawMessage
	Details    json.RawMessage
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
	Images     []gateway.ContentPart
	ImageFiles []string
}

type ToolStep struct {
	Kind      string
	Thinking  string
	Redacted  bool
	Streaming bool
	StartedAt int64
	EndedAt   int64
	Tool      *ToolCallEntry
}

type ModelSetting struct {
	Model         *gateway.ModelRef
	ThinkingLevel string
}

type ModelSwitchEvent struct {
	From ModelSetting
	To   ModelSetting
}

type TimelineRow struct {
	ID           string
	Role         string
	Item         *gateway.TranscriptItem
	Text         string
	Streaming    bool
	IsError      bool
	Aborted      bool
	ErrorMessage string
	Attempts     []RetryAttempt
	Count        int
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
	LastInTurn   bool
	AskLines     []AskRecordLine
	AskFiles     []AttachedFile
	AskDeclined  bool
	Images       []gateway.ContentPart
	UserMsg      *ParsedUserMessage
	EventKind    string
	EventLevel   string
	EventTitle   string
	EventDetail  string
	EventBody    string
	ExtCard      *gateway.PiggyUICard
	Subagent     *SubagentSubject
	Peer         *PeerSubject
	Dispatch     *DispatchSubject
	ModelSwitch  *ModelSwitchEvent
	Queued       *gateway.QueuedMessage
	QueueIndex   int
	QueueCount   int
	QueueOpen    bool
	QueueEditing bool
}

func QueueTimelineRows(queue []gateway.QueuedMessage) []TimelineRow {
	if len(queue) == 0 {
		return nil
	}
	count := 0
	for _, q := range queue {
		if q.Kind == "follow_up" {
			count++
		}
	}
	rows := make([]TimelineRow, 0, len(queue))
	index := 0
	for i := range queue {
		q := queue[i]
		row := TimelineRow{ID: "queued:" + q.ID, Role: "queued", Queued: &q, Text: q.Text, QueueCount: count}
		if q.Kind == "follow_up" {
			index++
			row.QueueIndex = index
		}
		rows = append(rows, row)
	}
	return rows
}

func SameQueuedRow(a, b TimelineRow) bool {
	if a.Queued == nil || b.Queued == nil {
		return a.Queued == b.Queued
	}
	if a.QueueIndex != b.QueueIndex || a.QueueCount != b.QueueCount || a.QueueEditing != b.QueueEditing ||
		a.Queued.Kind != b.Queued.Kind || a.Queued.Text != b.Queued.Text || a.Queued.Held != b.Queued.Held ||
		len(a.Queued.Attachments) != len(b.Queued.Attachments) {
		return false
	}
	for i := range a.Queued.Attachments {
		if a.Queued.Attachments[i] != b.Queued.Attachments[i] {
			return false
		}
	}
	return true
}

func JoinTextParts(parts []gateway.ContentPart) string {
	var b strings.Builder
	for _, p := range parts {
		if p.Type == "text" && p.Text != "" {
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(p.Text)
		}
	}
	return b.String()
}

func FormatSystemEvent(ev *gateway.SystemEvent) string {
	row, ok := buildSystemTimelineRow(gateway.TranscriptItem{Event: ev})
	if !ok {
		return ""
	}
	if row.EventTitle != "" && row.EventDetail != "" {
		return row.EventTitle + "：" + row.EventDetail
	}
	if row.EventTitle != "" {
		return row.EventTitle
	}
	return row.EventDetail
}

func BuildTimelineRows(items []gateway.TranscriptItem, timings []gateway.TurnTiming, toolStartedAt map[string]int64, fullOutputs map[string]gateway.TranscriptItem, livePhase, externalTurn, retrying bool) []TimelineRow {
	if len(items) == 0 {
		return nil
	}
	timingByUser := make(map[string]gateway.TurnTiming, len(timings))
	for _, tm := range timings {
		timingByUser[tm.UserID] = tm
	}
	askRecs, foldedUsers := extractAskRecords(items)
	lastAssistant, lastUser := -1, -1
	for i := len(items) - 1; i >= 0 && (lastAssistant < 0 || lastUser < 0); i-- {
		switch {
		case items[i].Role == "assistant" && lastAssistant < 0:
			lastAssistant = i
		case items[i].Role == "user" && lastUser < 0:
			lastUser = i
		}
	}
	canRun := func(idx int) bool { return livePhase && idx >= lastAssistant }
	orphaned := func(idx int) bool { return !canRun(idx) && !(externalTurn && idx > lastUser) }
	inLiveTurn := func(idx int) bool { return livePhase && idx > lastUser }

	toolResults := make(map[string]gateway.TranscriptItem)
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
	var pendingInterrupted bool
	var pendingLiveTurn bool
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
		summary, runningLabel := formatToolSummaryLabel(pendingSteps, pendingAborted, pendingInterrupted && !pendingLiveTurn && !isLive, isLive)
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
			TurnStartAt:  currentTurnStart,
		})
		pendingSteps = nil
		pendingStart = 0
		pendingEnd = 0
		pendingAborted = false
		pendingInterrupted = false
		pendingLiveTurn = false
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
			var imgs []gateway.ContentPart
			for _, p := range it.Content {
				if p.Type == "image" && p.Data != "" {
					imgs = append(imgs, p)
				}
			}
			itemCopy := it
			parsedUser := ParseUserMessage(JoinTextParts(it.Content), len(imgs))
			rows = append(rows, TimelineRow{
				ID:        it.ID,
				Role:      "user",
				Item:      &itemCopy,
				Text:      parsedUser.CopyText,
				Timestamp: it.Timestamp,
				Images:    imgs,
				UserMsg:   &parsedUser,
			})

		case "assistant":
			var textBuf strings.Builder
			textPartSeq := 0
			emittedAssistant := false
			flushText := func(final bool) {
				text := textBuf.String()
				if text == "" && !(final && !emittedAssistant && (it.Status == "error" || it.Status == "aborted")) {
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
			msgCompletedAt := it.CompletedAt
			if msgCompletedAt > 0 {
				for _, part := range it.Content {
					if part.Type == "toolCall" && part.ToolCallID != "" {
						if res, ok := toolResults[part.ToolCallID]; ok && res.Status != "running" && res.Timestamp > 0 && res.Timestamp < msgCompletedAt {
							msgCompletedAt = res.Timestamp
						}
					}
				}
			}
			for partIdx, part := range it.Content {
				switch part.Type {
				case "thinking":
					if strings.TrimSpace(part.Thinking) == "" && !part.Redacted {
						continue
					}
					flushText(false)
					streaming := it.Status == "streaming" && i == len(items)-1 && !hasLaterContentPart(it.Content, partIdx)
					started := it.Timestamp
					var ended int64
					if !streaming && msgCompletedAt > 0 && msgCompletedAt >= started {
						ended = max(msgCompletedAt, started+1)
					}
					pendingSteps = append(pendingSteps, ToolStep{
						Kind:      "thinking",
						Thinking:  part.Thinking,
						Redacted:  part.Redacted,
						Streaming: streaming,
						StartedAt: started,
						EndedAt:   ended,
					})
					noteTime(started, ended)
				case "toolCall":
					flushText(false)
					renderedCalls[part.ToolCallID] = true
					res, hasRes := toolResults[part.ToolCallID]
					variant := toolVariant(part.ToolName)
					target, path := toolTarget(variant, part.Input)
					added, removed := toolLineChange(part.ToolName, part.Input)
					unresolved := (!hasRes || res.Status == "running") && it.Status != "aborted" && it.Status != "error"
					running := unresolved && canRun(i)
					if inLiveTurn(i) {
						pendingLiveTurn = true
					}
					if unresolved && orphaned(i) {
						pendingInterrupted = true
					}
					ended := int64(0)
					if hasRes && res.Status != "running" {
						ended = res.Timestamp
					}
					started := it.Timestamp
					if ts, ok := toolStartedAt[part.ToolCallID]; ok && ts > 0 {
						started = ts
					} else if msgCompletedAt > 0 && (ended == 0 || ended >= msgCompletedAt) {
						started = msgCompletedAt
					}
					if ended > 0 && started > 0 && ended == started {
						ended = started + 1
					}
					noteTime(started, ended)
					outText := ""
					var imgs []gateway.ContentPart
					var details json.RawMessage
					if hasRes {
						details = res.Details
						outText = JoinTextParts(res.Content)
						imgs = collectImages(res.Content)
					}
					entry := describeTool(&ToolCallEntry{
						CallID:     part.ToolCallID,
						ToolName:   part.ToolName,
						Variant:    variant,
						Verb:       toolVerb(variant, part.ToolName, false),
						LiveVerb:   toolVerb(variant, part.ToolName, true),
						Target:     target,
						Path:       path,
						Input:      part.Input,
						Details:    details,
						Output:     outText,
						IsError:    hasRes && (res.IsError || res.Status == "error"),
						Running:    running,
						Truncated:  hasRes && res.Truncated,
						ItemID:     res.ID,
						Added:      added,
						Removed:    removed,
						StartedAt:  started,
						EndedAt:    ended,
						HasImages:  len(imgs) > 0,
						ImageCount: len(imgs),
						Images:     imgs,
					})
					if entry.IsError {
						pendingError = true
					}
					pendingSteps = append(pendingSteps, ToolStep{
						Kind:      "tool",
						StartedAt: started,
						EndedAt:   ended,
						Tool:      entry,
					})
					if rec, ok := askRecs[part.ToolCallID]; ok {
						flushTools(false)
						rows = append(rows, rec.row(part.ToolCallID, it.Timestamp))
					}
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
			if describedCalls[it.ToolCallID] || renderedCalls[it.ToolCallID] {
				continue
			}
			renderedCalls[it.ToolCallID] = true
			res := it
			if full, ok := fullOutputs[it.ID]; ok {
				res = full
			}
			variant := toolVariant(res.ToolName)
			target, path := toolTarget(variant, res.Input)
			added, removed := toolLineChange(res.ToolName, res.Input)
			started := res.Timestamp
			if ts, ok := toolStartedAt[res.ToolCallID]; ok && ts > 0 {
				started = ts
			}
			noteTime(started, res.Timestamp)
			if inLiveTurn(i) {
				pendingLiveTurn = true
			}
			if res.Status == "running" && orphaned(i) {
				pendingInterrupted = true
			}
			imgs := collectImages(res.Content)
			entry := describeTool(&ToolCallEntry{
				CallID:     res.ToolCallID,
				ToolName:   res.ToolName,
				Variant:    variant,
				Verb:       toolVerb(variant, res.ToolName, false),
				LiveVerb:   toolVerb(variant, res.ToolName, true),
				Target:     target,
				Path:       path,
				Input:      res.Input,
				Details:    res.Details,
				Output:     JoinTextParts(res.Content),
				IsError:    res.IsError || res.Status == "error",
				Running:    res.Status == "running" && canRun(i),
				Truncated:  res.Truncated,
				ItemID:     res.ID,
				Added:      added,
				Removed:    removed,
				StartedAt:  started,
				EndedAt:    res.Timestamp,
				HasImages:  len(imgs) > 0,
				ImageCount: len(imgs),
				Images:     imgs,
			})
			pendingSteps = append(pendingSteps, ToolStep{
				Kind:      "tool",
				StartedAt: started,
				EndedAt:   res.Timestamp,
				Tool:      entry,
			})
			if rec, ok := askRecs[res.ToolCallID]; ok {
				flushTools(false)
				rows = append(rows, rec.row(res.ToolCallID, res.Timestamp))
			}

		case "system":
			flushTools(false)
			if sysRow, ok := buildSystemTimelineRow(it); ok {
				rows = appendSystemRow(rows, sysRow)
			}

		case "shell":
			flushTools(false)
			itemCopy := it
			rows = append(rows, TimelineRow{
				ID:        it.ID,
				Role:      "shell",
				Item:      &itemCopy,
				Streaming: it.Status == "running",
				Timestamp: it.Timestamp,
			})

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
	seenAssistant := false
	for i := len(rows) - 1; i >= 0; i-- {
		switch rows[i].Role {
		case "user":
			seenAssistant = false
		case "assistant":
			if !seenAssistant {
				rows[i].LastInTurn = true
				seenAssistant = true
			}
		}
	}
	return foldRetryArcs(filterThinkingOnlySwitches(rows), retrying)
}

func hasLaterContentPart(parts []gateway.ContentPart, idx int) bool {
	for j := idx + 1; j < len(parts); j++ {
		p := parts[j]
		switch p.Type {
		case "toolCall":
			return true
		case "text":
			if p.Text != "" {
				return true
			}
		case "thinking":
			if strings.TrimSpace(p.Thinking) != "" || p.Redacted {
				return true
			}
		}
	}
	return false
}
