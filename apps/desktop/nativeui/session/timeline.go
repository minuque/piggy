package session

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type ToolCallEntry struct {
	CallID     string
	ToolName   string
	Variant    string
	LiveVerb   string
	Target     string
	Path       string
	Input      json.RawMessage
	Details    json.RawMessage
	Output     string
	IsError    bool
	Running    bool
	Writing    bool
	Truncated  bool
	ItemID     string
	Added      int
	Removed    int
	StartedAt  int64
	EndedAt    int64
	Images     []gateway.ContentPart
	ImageFiles []string
	ImageCall  *ImageCall
	Genui      *GenuiCard
	Drawing    DrawingStage
	cutShort   bool
	args       map[string]any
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
	ModelSwitch  *ModelSwitchEvent
	Genui        *GenuiCard
	ImageSlots   []*ImageSlot
	LiveStep     LiveStep
}

func JoinTextParts(parts []gateway.ContentPart) string {
	first, more := "", []string(nil)
	for i := range parts {
		switch {
		case parts[i].Type != "text" || parts[i].Text == "":
		case first == "":
			first = parts[i].Text
		default:
			more = append(more, parts[i].Text)
		}
	}
	if more == nil {
		return first
	}
	return first + "\n" + strings.Join(more, "\n")
}

func BuildTimelineRows(items []gateway.TranscriptItem, toolStartedAt map[string]int64, fullOutputs map[string]gateway.TranscriptItem, livePhase, externalTurn, retrying bool) []TimelineRow {
	var t Timeline
	t.build(timelineInput{
		items:         items,
		toolStartedAt: toolStartedAt,
		fullOutputs:   fullOutputs,
		livePhase:     livePhase,
		externalTurn:  externalTurn,
		retrying:      retrying,
	}, 0)
	return t.rows
}

type turnCarry struct {
	lastUser  int
	groupSeq  int
	turnStart int64
}

type rowBuilder struct {
	turnCarry
	in            *timelineInput
	memo          *timelineMemo
	askRecs       map[string]AskRecord
	foldedUsers   map[string]bool
	toolResults   map[string]*gateway.TranscriptItem
	describedCall map[string]bool
	renderedCalls map[string]bool
	lastAssistant int

	rows        []TimelineRow
	steps       []ToolStep
	images      []*ImageSlot
	imageJobs   []openImageJob
	start       int64
	end         int64
	aborted     bool
	failed      bool
	interrupted bool
	liveTurn    bool
}

func (b *rowBuilder) scan(from int) {
	items := b.in.items
	b.askRecs, b.foldedUsers = extractAskRecords(items[from:])
	b.toolResults = make(map[string]*gateway.TranscriptItem)
	b.describedCall = make(map[string]bool)
	b.renderedCalls = make(map[string]bool)
	b.lastAssistant = -1
	for i := from; i < len(items); i++ {
		it := &items[i]
		switch it.Role {
		case "user":
			b.lastUser = i
		case "tool":
			if it.ToolCallID != "" {
				b.toolResults[it.ToolCallID] = b.fullOutput(it)
			}
		case "assistant":
			b.lastAssistant = i
			for k := range it.Content {
				if part := &it.Content[k]; part.Type == "toolCall" && part.ToolCallID != "" {
					b.describedCall[part.ToolCallID] = true
				}
			}
		}
	}
}

func (b *rowBuilder) fullOutput(it *gateway.TranscriptItem) *gateway.TranscriptItem {
	if full, ok := b.in.fullOutputs[it.ID]; ok {
		return &full
	}
	return it
}

func (b *rowBuilder) canRun(idx int) bool {
	return b.in.livePhase && idx >= b.lastAssistant
}

func (b *rowBuilder) orphaned(idx int) bool {
	return !b.canRun(idx) && !(b.in.externalTurn && idx > b.lastUser)
}

func (b *rowBuilder) inLiveTurn(idx int) bool {
	return b.in.livePhase && idx > b.lastUser
}

func (b *rowBuilder) addStep(step ToolStep) {
	if step.StartedAt > 0 && (b.start == 0 || step.StartedAt < b.start) {
		b.start = step.StartedAt
	}
	b.end = max(b.end, step.EndedAt)
	b.steps = append(b.steps, step)
}

func (b *rowBuilder) flushTools(live bool) {
	defer b.resetGroup()
	if len(b.steps) == 0 {
		return
	}
	b.groupSeq++
	added, removed, fails := 0, 0, 0
	isLive := live
	for i := range b.steps {
		st := &b.steps[i]
		if st.Kind == "thinking" && st.Streaming {
			isLive = true
		}
		if st.Tool == nil {
			continue
		}
		if st.Tool.Running {
			isLive = true
		}
		if st.Tool.IsError {
			fails++
		} else {
			added += st.Tool.Added
			removed += st.Tool.Removed
		}
	}
	summary := formatToolSummaryLabel(b.steps, b.aborted, b.interrupted && !b.liveTurn && !isLive, isLive)
	var elapsed int64
	if b.start > 0 && b.end >= b.start {
		elapsed = b.end - b.start
	}
	b.rows = append(b.rows, TimelineRow{
		ID:           "tools:" + strconv.Itoa(b.groupSeq),
		Role:         "tools",
		Steps:        b.steps,
		SummaryLabel: summary,
		ElapsedMs:    elapsed,
		Added:        added,
		Removed:      removed,
		FailCount:    fails,
		Aborted:      b.aborted,
		IsError:      b.failed || fails > 0,
		Live:         isLive,
		Timestamp:    b.start,
		TurnStartAt:  b.turnStart,
		ImageSlots:   b.images,
		LiveStep:     b.liveStep(),
	})
}

func (b *rowBuilder) resetGroup() {
	b.steps, b.images = nil, nil
	b.start, b.end = 0, 0
	b.aborted, b.interrupted, b.liveTurn, b.failed = false, false, false, false
}

func (b *rowBuilder) add(i int) {
	it := &b.in.items[i]
	switch it.Role {
	case "user":
		b.addUser(it)
	case "assistant":
		b.addAssistant(i, it)
	case "tool":
		b.addTool(i, it)
	case "system":
		b.flushTools(false)
		if row, ok := buildSystemTimelineRow(*it); ok {
			b.rows = appendSystemRow(b.rows, row)
		}
	case "shell":
		b.flushTools(false)
		item := *it
		b.rows = append(b.rows, TimelineRow{
			ID:        it.ID,
			Role:      "shell",
			Item:      &item,
			Streaming: it.Status == "running",
			Timestamp: it.Timestamp,
		})
	case "task":
		b.flushTools(false)
		if it.Task != nil {
			item := *it
			b.rows = append(b.rows, TimelineRow{
				ID:        it.ID,
				Role:      "task",
				Item:      &item,
				Timestamp: it.Timestamp,
			})
		}
	}
}

func (b *rowBuilder) addUser(it *gateway.TranscriptItem) {
	b.flushTools(false)
	if b.foldedUsers[it.ID] {
		return
	}
	b.dropImageJobs()
	if it.Timestamp > 0 {
		b.turnStart = it.Timestamp
	}
	images := collectImages(it.Content)
	parsed := b.memo.user(it, len(images))
	item := *it
	b.rows = append(b.rows, TimelineRow{
		ID:        it.ID,
		Role:      "user",
		Item:      &item,
		Text:      parsed.CopyText,
		Timestamp: it.Timestamp,
		Images:    images,
		UserMsg:   parsed,
	})
}

func (b *rowBuilder) addAssistant(i int, it *gateway.TranscriptItem) {
	text := ""
	textRows := 0
	flushText := func(final bool) {
		if text == "" && !(final && textRows == 0 && (it.Status == "error" || it.Status == "aborted")) {
			return
		}
		b.flushTools(false)
		item := *it
		rowID := it.ID
		if textRows > 0 {
			rowID = it.ID + ":p" + strconv.Itoa(textRows)
		}
		textRows++
		b.rows = append(b.rows, TimelineRow{
			ID:           rowID,
			Role:         "assistant",
			Item:         &item,
			Text:         text,
			Streaming:    final && it.Status == "streaming",
			IsError:      final && it.Status == "error",
			Aborted:      final && it.Status == "aborted",
			ErrorMessage: it.ErrorMessage,
			Timestamp:    it.Timestamp,
			TurnStartAt:  b.turnStart,
		})
		text = ""
	}
	completedAt := it.CompletedAt
	if completedAt > 0 {
		for k := range it.Content {
			if part := &it.Content[k]; part.Type == "toolCall" && part.ToolCallID != "" {
				if res, ok := b.toolResults[part.ToolCallID]; ok && res.Status != "running" && res.Timestamp > 0 && res.Timestamp < completedAt {
					completedAt = res.Timestamp
				}
			}
		}
	}
	for k := range it.Content {
		part := &it.Content[k]
		switch part.Type {
		case "thinking":
			if strings.TrimSpace(part.Thinking) == "" && !part.Redacted {
				continue
			}
			flushText(false)
			if b.in.hideThinking {
				continue
			}
			streaming := it.Status == "streaming" && i == len(b.in.items)-1 && !hasLaterContentPart(it.Content, k)
			var ended int64
			if !streaming && completedAt > 0 && completedAt >= it.Timestamp {
				ended = max(completedAt, it.Timestamp+1)
			}
			b.addStep(ToolStep{
				Kind:      "thinking",
				Thinking:  part.Thinking,
				Redacted:  part.Redacted,
				Streaming: streaming,
				StartedAt: it.Timestamp,
				EndedAt:   ended,
			})
		case "toolCall":
			flushText(false)
			b.renderedCalls[part.ToolCallID] = true
			b.addCall(i, it, part, completedAt)
		case "text":
			if part.Text == "" {
				continue
			}
			if text == "" {
				text = part.Text
			} else {
				text += "\n" + part.Text
			}
		}
	}
	if it.Status == "aborted" {
		b.aborted = true
	} else if it.Status == "error" {
		b.failed = true
	}
	flushText(true)
}

func (b *rowBuilder) addCall(i int, it *gateway.TranscriptItem, part *gateway.ContentPart, completedAt int64) {
	call := toolCall{id: part.ToolCallID, name: part.ToolName, input: part.Input}
	res := b.toolResults[part.ToolCallID]
	pending := res == nil || res.Status == "running"
	unresolved := pending && it.Status != "aborted" && it.Status != "error"
	call.running = unresolved && b.canRun(i)
	call.cutShort = pending && (!unresolved || b.orphaned(i))
	call.writing = call.running && res == nil && it.Status == "streaming" && part == &it.Content[len(it.Content)-1]
	if b.inLiveTurn(i) {
		b.liveTurn = true
	}
	if unresolved && b.orphaned(i) {
		b.interrupted = true
	}
	call.started = it.Timestamp
	if res != nil {
		call.setResult(res)
		if res.Status != "running" {
			call.ended = res.Timestamp
		}
	}
	if ts := b.in.toolStartedAt[part.ToolCallID]; ts > 0 {
		call.started = ts
	} else if completedAt > 0 && (call.ended == 0 || call.ended >= completedAt) {
		call.started = completedAt
	}
	if call.ended > 0 && call.ended == call.started {
		call.ended++
	}
	entry := b.memo.tool(call)
	if entry.IsError {
		b.failed = true
	}
	b.addEntry(entry, it.Timestamp)
}

func (b *rowBuilder) addTool(i int, it *gateway.TranscriptItem) {
	if b.describedCall[it.ToolCallID] || b.renderedCalls[it.ToolCallID] {
		return
	}
	b.renderedCalls[it.ToolCallID] = true
	res := b.fullOutput(it)
	call := toolCall{id: res.ToolCallID, name: res.ToolName, input: res.Input, started: res.Timestamp, ended: res.Timestamp}
	call.setResult(res)
	call.running = res.Status == "running" && b.canRun(i)
	call.cutShort = res.Status == "running" && b.orphaned(i)
	if ts := b.in.toolStartedAt[res.ToolCallID]; ts > 0 {
		call.started = ts
	}
	if b.inLiveTurn(i) {
		b.liveTurn = true
	}
	if res.Status == "running" && b.orphaned(i) {
		b.interrupted = true
	}
	b.addEntry(b.memo.tool(call), res.Timestamp)
}

func (b *rowBuilder) addEntry(entry *ToolCallEntry, at int64) {
	b.addStep(ToolStep{Kind: "tool", StartedAt: entry.StartedAt, EndedAt: entry.EndedAt, Tool: entry})
	b.trackDrawing(entry)
	b.trackImages(entry)
	if rec, ok := b.askRecs[entry.CallID]; ok {
		b.flushTools(false)
		b.rows = append(b.rows, rec.row(entry.CallID, at))
	}
	if entry.Genui != nil {
		b.flushTools(false)
		b.rows = append(b.rows, entry.Genui.row(at))
	}
}

func finishRows(rows []TimelineRow, retrying, answered bool) []TimelineRow {
	seenAssistant := answered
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
	return foldRetryArcs(filterThinkingOnlySwitches(rows), retrying, answered)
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
