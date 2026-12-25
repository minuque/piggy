package main

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type replyScript struct {
	thinking string
	text     string
	tool     *toolStep
	followUp string
	pace     time.Duration
}

type toolStep struct {
	name   string
	input  string
	output string
	isErr  bool
}

func (c *labClient) startTurn(sessionID, message string, atts []gateway.QueuedAttachment) (*gateway.SessionSnapshot, error) {
	return c.startScriptedTurn(sessionID, message, defaultReply(message), atts...)
}

func (c *labClient) startScriptedTurn(sessionID, message string, script replyScript, atts ...gateway.QueuedAttachment) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	if s.abort != nil {
		close(s.abort)
	}
	abort := make(chan struct{})
	s.abort = abort
	s.live = append(s.live, labUserItem(sessionID, c.nextID("u"), message, atts))
	s.phase = "turn"
	s.suggestion = nil
	s.activity = nil
	s.meta.UpdatedAt = time.Now().UnixMilli()
	snap := c.snapshotLocked(s)
	c.mu.Unlock()
	go c.runReply(sessionID, abort, script)
	return &snap, nil
}

func (c *labClient) runReply(sessionID string, abort chan struct{}, script replyScript) {
	if script.pace == 0 {
		script.pace = 35 * time.Millisecond
	}
	first, ok := c.streamAssistant(sessionID, abort, script, script.thinking, script.text, script.tool)
	finals := []gateway.TranscriptItem{first}
	if ok && script.tool != nil {
		res, done := c.runTool(sessionID, abort, first, *script.tool, script.pace)
		finals = append(finals, res)
		ok = done
		if ok && script.followUp != "" {
			var follow gateway.TranscriptItem
			follow, ok = c.streamAssistant(sessionID, abort, script, "", script.followUp, nil)
			finals = append(finals, follow)
		}
	}
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return
	}
	if s.abort == abort {
		s.abort = nil
	}
	s.history = append(s.history, s.live...)
	s.history = append(s.history, finals...)
	s.live = nil
	s.phase = "idle"
	s.activity = nil
	var next *gateway.QueuedMessage
	if ok && len(s.queue) > 0 {
		next = &s.queue[0]
		s.queue = s.queue[1:]
	}
	c.mu.Unlock()
	if next != nil {
		_, _ = c.startTurn(sessionID, next.Text, next.Attachments)
		c.emitSnapshot(sessionID)
		return
	}
	c.emitSnapshot(sessionID)
	if ok {
		c.suggestNext(sessionID)
	}
}

func (c *labClient) streamAssistant(sessionID string, abort chan struct{}, script replyScript, thinking, text string, tool *toolStep) (gateway.TranscriptItem, bool) {
	c.mu.Lock()
	id := c.nextID("a")
	c.mu.Unlock()
	now := time.Now().UnixMilli()
	model := labModels[0].ref()
	item := gateway.TranscriptItem{ID: id, Role: "assistant", Status: "streaming", Model: &model, Timestamp: now}
	thinkIdx, textIdx := -1, -1
	if thinking != "" {
		thinkIdx = len(item.Content)
		item.Content = append(item.Content, gateway.ContentPart{Type: "thinking"})
	}
	if text != "" {
		textIdx = len(item.Content)
		item.Content = append(item.Content, gateway.ContentPart{Type: "text"})
	}
	started := item
	c.emitProgress(sessionID, gateway.TranscriptProgress{Type: "item_started", Item: &started})
	stream := func(idx int, kind, body string) bool {
		for _, chunk := range chunks(body) {
			select {
			case <-abort:
				return false
			case <-time.After(script.pace):
			}
			if kind == "thinking" {
				item.Content[idx].Thinking += chunk
			} else {
				item.Content[idx].Text += chunk
			}
			c.emitProgress(sessionID, gateway.TranscriptProgress{Type: "assistant_delta", MessageID: id, ContentIndex: idx, Kind: kind, Delta: chunk})
		}
		return true
	}
	ok := true
	if thinkIdx >= 0 {
		ok = stream(thinkIdx, "thinking", thinking)
	}
	if ok && textIdx >= 0 {
		ok = stream(textIdx, "text", text)
	}
	if ok && tool != nil {
		item.Content = append(item.Content, gateway.ContentPart{Type: "toolCall", ToolCallID: id + ":tool", ToolName: tool.name, Input: json.RawMessage(tool.input)})
		item.StopReason = "toolUse"
	}
	item.Status = "complete"
	item.CompletedAt = time.Now().UnixMilli()
	item.Usage = &gateway.Usage{Input: 3200, Output: 860, CacheRead: 12000, TotalTokens: 16060, Cost: gateway.UsageCost{Total: 0.031}}
	if !ok {
		item.Status = "aborted"
		item.StopReason = "aborted"
	}
	done := item
	c.emitProgress(sessionID, gateway.TranscriptProgress{Type: "item_finished", Item: &done})
	return item, ok
}

func (c *labClient) runTool(sessionID string, abort chan struct{}, call gateway.TranscriptItem, step toolStep, pace time.Duration) (gateway.TranscriptItem, bool) {
	res := gateway.TranscriptItem{
		ID:         call.ID + ":result",
		Role:       "tool",
		ToolCallID: call.ID + ":tool",
		ToolName:   step.name,
		Input:      json.RawMessage(step.input),
		Status:     "running",
		Timestamp:  time.Now().UnixMilli(),
	}
	running := res
	c.emitProgress(sessionID, gateway.TranscriptProgress{Type: "item_started", Item: &running})
	ok := true
	select {
	case <-abort:
		ok = false
	case <-time.After(pace * 40):
	}
	res.Status = "complete"
	res.IsError = step.isErr || !ok
	res.Content = []gateway.ContentPart{{Type: "text", Text: step.output}}
	if !ok {
		res.Content = []gateway.ContentPart{{Type: "text", Text: "已中止"}}
	}
	res.Timestamp = time.Now().UnixMilli()
	done := res
	c.emitProgress(sessionID, gateway.TranscriptProgress{Type: "item_finished", Item: &done})
	return res, ok
}

func chunks(s string) []string {
	var out []string
	r := []rune(s)
	for len(r) > 0 {
		n := min(len(r), 6)
		if i := strings.IndexAny(string(r[:n]), "\n"); i >= 0 {
			n = len([]rune(string(r[:n])[:i+1]))
		}
		out = append(out, string(r[:n]))
		r = r[n:]
	}
	return out
}

func defaultReply(message string) replyScript {
	return replyScript{
		thinking: "用户发来：「" + firstLine(message) + "」。先看看工作区里相关文件，再给出结论。",
		text:     "我先查一下仓库里的相关代码。",
		tool: &toolStep{
			name:   "bash",
			input:  `{"command":"rg -n \"NewWorkbench\" apps/desktop"}`,
			output: "apps/desktop/main.go:272:\twb := nativeui.NewWorkbench(nativeui.WorkbenchOptions{\napps/desktop/nativeui/app.go:71:func NewWorkbench(opts WorkbenchOptions) *Workbench {",
		},
		followUp: "找到了两处调用。\n\n- `main.go` 负责创建窗口并注入真实网关客户端\n- `nativeui/app.go` 定义 `Workbench`，界面状态都挂在它下面\n\n在 design-lab 里，同一个 `Workbench` 接的是内存里的假客户端，所以这条回复是脚本生成的。",
	}
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return s
}
