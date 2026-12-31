package session

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type toolCall struct {
	id        string
	name      string
	input     json.RawMessage
	details   json.RawMessage
	content   []gateway.ContentPart
	itemID    string
	isError   bool
	running   bool
	writing   bool
	cutShort  bool
	truncated bool
	started   int64
	ended     int64
}

func (c *toolCall) setResult(res *gateway.TranscriptItem) {
	c.details = res.Details
	c.content = res.Content
	c.itemID = res.ID
	c.isError = res.IsError || res.Status == "error"
	c.truncated = res.Truncated
}

func sameSlice[T any](a, b []T) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

func (c *toolCall) sameArgs(o *toolCall) bool {
	return c.name == o.name && sameSlice(c.input, o.input)
}

func (c *toolCall) same(o *toolCall) bool {
	return c.sameArgs(o) && c.id == o.id && sameSlice(c.details, o.details) && sameSlice(c.content, o.content) &&
		c.itemID == o.itemID && c.isError == o.isError && c.running == o.running && c.writing == o.writing && c.cutShort == o.cutShort && c.truncated == o.truncated &&
		c.started == o.started && c.ended == o.ended
}

type toolMemo struct {
	call   toolCall
	entry  *ToolCallEntry
	target string
	path   string
	added  int
	lost   int
}

type userMemo struct {
	content []gateway.ContentPart
	parsed  *ParsedUserMessage
}

type timelineMemo struct {
	locale   string
	tools    map[string]toolMemo
	users    map[string]userMemo
	oldTools map[string]toolMemo
	oldUsers map[string]userMemo
}

func (m *timelineMemo) begin(locale string, full bool) {
	if m.locale != locale {
		*m = timelineMemo{locale: locale}
	}
	if full || m.tools == nil {
		m.oldTools, m.oldUsers = m.tools, m.users
		m.tools, m.users = make(map[string]toolMemo), make(map[string]userMemo)
	}
}

func (m *timelineMemo) end() {
	m.oldTools, m.oldUsers = nil, nil
}

func recall[T any](cur, old map[string]T, key string) (T, bool) {
	if v, ok := cur[key]; ok {
		return v, true
	}
	v, ok := old[key]
	return v, ok
}

func (m *timelineMemo) user(it *gateway.TranscriptItem, images int) *ParsedUserMessage {
	memo, ok := recall(m.users, m.oldUsers, it.ID)
	if !ok || !sameSlice(memo.content, it.Content) {
		parsed := ParseUserMessage(JoinTextParts(it.Content), images)
		memo = userMemo{content: it.Content, parsed: &parsed}
	}
	m.users[it.ID] = memo
	return memo.parsed
}

func (m *timelineMemo) tool(call toolCall) *ToolCallEntry {
	memo, ok := recall(m.tools, m.oldTools, call.id)
	if ok && memo.call.same(&call) {
		m.tools[call.id] = memo
		return memo.entry
	}
	variant := toolVariant(call.name)
	var args map[string]any
	if !ok || !memo.call.sameArgs(&call) {
		args = parseJSONObject(call.input)
		memo.target, memo.path = toolTarget(variant, args)
		memo.added, memo.lost = toolLineChange(call.name, args)
	} else if call.running {
		args = memo.entry.args
	}
	images := collectImages(call.content)
	memo.call = call
	memo.entry = describeTool(&ToolCallEntry{
		CallID:    call.id,
		ToolName:  call.name,
		Variant:   variant,
		LiveVerb:  liveToolVerb(variant, call.name),
		Target:    memo.target,
		Path:      memo.path,
		Input:     call.input,
		Details:   call.details,
		Output:    JoinTextParts(call.content),
		IsError:   call.isError,
		Running:   call.running,
		Writing:   call.writing && variant != "edit",
		Truncated: call.truncated,
		ItemID:    call.itemID,
		Added:     memo.added,
		Removed:   memo.lost,
		StartedAt: call.started,
		EndedAt:   call.ended,
		Images:    images,
		cutShort:  call.cutShort,
	})
	if call.running {
		memo.entry.args = args
	}
	m.tools[call.id] = memo
	return memo.entry
}

func (e *ToolCallEntry) Args() map[string]any {
	if e.args == nil {
		e.args = parseJSONObject(e.Input)
	}
	return e.args
}

type timelineInput struct {
	locale        string
	items         []gateway.TranscriptItem
	toolStartedAt map[string]int64
	callSeenAt    map[string]int64
	fullOutputs   map[string]gateway.TranscriptItem
	outputsRev    uint64
	livePhase     bool
	externalTurn  bool
	retrying      bool
	hideThinking  bool
}

type timelineKey struct {
	locale       string
	outputsRev   uint64
	toolStarts   int
	livePhase    bool
	externalTurn bool
	retrying     bool
	hideThinking bool
}

type Timeline struct {
	state *TranscriptState
	rev   uint64
	items []gateway.TranscriptItem
	key   timelineKey
	memo  timelineMemo

	rows    []TimelineRow
	settled int
	cut     int
	midTurn bool
	calls   map[string]bool
	carry   turnCarry
}

func (t *Timeline) Sync(h *Hub, locale string) (rows []TimelineRow, kept int) {
	in := timelineInput{locale: locale, items: h.TranscriptItems, livePhase: h.CurrentPhase() == "turn", externalTurn: h.ActiveExternalTurn(), hideThinking: h.HideThinkingBlock}
	in.retrying = h.CurrentPhase() == "retry"
	if h.Transcript != nil && h.Transcript.Snapshot.Activity != nil && h.Transcript.Snapshot.Activity.Kind == "retry" {
		in.retrying = true
	}
	if b := h.PeekBucket(h.ActiveSessionID); b != nil {
		in.toolStartedAt, in.callSeenAt, in.fullOutputs, in.outputsRev = b.ToolStartedAt, b.CallSeenAt, b.FullToolOutputs, b.outputsRev
	}
	var state *TranscriptState
	if h.Transcript.owns(in.items) {
		state = h.Transcript
	}
	unchanged := 0
	switch {
	case state != t.state:
	case state != nil:
		unchanged = state.unchangedSince(t.rev)
	case sameSlice(in.items, t.items):
		unchanged = len(in.items)
	}
	t.state = state
	if state != nil {
		t.rev = state.rev
	}
	kept = t.build(in, unchanged)
	return t.rows, kept
}

func (t *Timeline) build(in timelineInput, unchanged int) int {
	key := timelineKey{
		locale:       in.locale,
		outputsRev:   in.outputsRev,
		toolStarts:   len(in.toolStartedAt),
		livePhase:    in.livePhase,
		externalTurn: in.externalTurn,
		retrying:     in.retrying,
		hideThinking: in.hideThinking,
	}
	if unchanged == len(in.items) && len(in.items) == len(t.items) && key == t.key && t.items != nil {
		t.items = in.items
		return len(t.rows)
	}
	reuse := t.cut > 0 && unchanged > t.cut &&
		key.locale == t.key.locale && key.outputsRev == t.key.outputsRev && key.hideThinking == t.key.hideThinking && t.standsAlone(in, t.cut) &&
		(!t.midTurn || key.livePhase == t.key.livePhase && key.externalTurn == t.key.externalTurn && !hasUser(in.items[t.cut:]))
	if !reuse {
		t.cut, t.midTurn, t.settled, t.carry = 0, false, 0, turnCarry{lastUser: -1}
		t.calls = make(map[string]bool)
	}
	t.items, t.key = in.items, key

	kept := t.settled
	t.memo.begin(key.locale, !reuse)
	b := rowBuilder{in: &in, memo: &t.memo, turnCarry: t.carry}
	b.scan(t.cut)
	cut := b.nextCut(t.cut)
	t.noteCalls(in.items[t.cut:cut])
	if !t.standsAlone(in, cut) {
		cut = t.cut
	}
	rows := slices.Grow(t.rows[:kept], len(in.items)-t.cut)
	for i := t.cut; i < len(in.items); i++ {
		if i == cut && cut > t.cut && len(b.imageJobs) > 0 && in.items[cut].Role != "user" {
			t.forgetCalls(in.items[t.cut:cut])
			cut = t.cut
		}
		if i == cut && cut > t.cut {
			b.flushTools(false)
			t.cut, t.midTurn = cut, in.items[cut].Role == "assistant"
			rows = append(rows, finishRows(b.rows, false, t.midTurn)...)
			t.settled, t.carry = len(rows), b.turnCarry
			b.rows = nil
		}
		b.add(i)
	}
	b.flushTools(in.livePhase)
	if !in.livePhase && !in.externalTurn && !in.retrying {
		b.dropImageJobs()
	}
	rows = append(rows, finishRows(b.rows, in.retrying, false)...)
	if len(rows) < len(t.rows) {
		clear(t.rows[len(rows):])
	}
	t.rows = rows
	t.memo.end()
	return kept
}

func (t *Timeline) standsAlone(in timelineInput, cut int) bool {
	answered := !in.livePhase
	for i := cut; i < len(in.items); i++ {
		it := &in.items[i]
		switch it.Role {
		case "tool":
			if t.calls[it.ToolCallID] {
				return false
			}
		case "assistant":
			answered = true
			for k := range it.Content {
				if it.Content[k].Type == "toolCall" && t.calls[it.Content[k].ToolCallID] {
					return false
				}
			}
		}
	}
	return answered
}

func (t *Timeline) noteCalls(items []gateway.TranscriptItem) {
	eachCallID(items, func(id string) { t.calls[id] = true })
}

func (t *Timeline) forgetCalls(items []gateway.TranscriptItem) {
	eachCallID(items, func(id string) { delete(t.calls, id) })
}

func eachCallID(items []gateway.TranscriptItem, visit func(id string)) {
	for i := range items {
		switch items[i].Role {
		case "tool":
			visit(items[i].ToolCallID)
		case "assistant":
			for _, part := range items[i].Content {
				if part.Type == "toolCall" {
					visit(part.ToolCallID)
				}
			}
		}
	}
}

func hasUser(items []gateway.TranscriptItem) bool {
	return slices.ContainsFunc(items, func(it gateway.TranscriptItem) bool { return it.Role == "user" })
}

func opensWithText(it *gateway.TranscriptItem) bool {
	for i := range it.Content {
		switch part := &it.Content[i]; part.Type {
		case "text":
			if part.Text != "" {
				return true
			}
		case "toolCall":
			return false
		case "thinking":
			if part.Redacted || strings.TrimSpace(part.Thinking) != "" {
				return false
			}
		}
	}
	return false
}

func (b *rowBuilder) nextCut(from int) int {
	answered := !b.in.livePhase
	for i := len(b.in.items) - 1; i > from; i-- {
		it := &b.in.items[i]
		switch it.Role {
		case "assistant":
			answered = true
			if i > b.lastUser && it.Status == "complete" && opensWithText(it) {
				return i
			}
		case "user":
			if answered && !b.foldedUsers[it.ID] {
				return i
			}
		}
	}
	return from
}
