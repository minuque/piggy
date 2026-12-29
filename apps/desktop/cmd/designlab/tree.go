package main

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (c *labClient) ForkSession(_ context.Context, sessionID, entryID string) (*gateway.SessionSnapshot, string, error) {
	c.mu.Lock()
	src, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, "", err
	}
	history := slices.Clone(src.history)
	editorText := ""
	if entryID != "" {
		if i := slices.IndexFunc(history, func(it gateway.TranscriptItem) bool { return it.ID == entryID }); i >= 0 {
			if history[i].Role == "user" {
				editorText = labItemText(history[i])
				history = history[:i]
			} else {
				history = history[:i+1]
			}
		}
	}
	now := labNow().UnixMilli()
	s := &labSession{
		meta: gateway.SessionMetadata{
			ID:              c.nextID("fork"),
			CreatedAt:       now,
			UpdatedAt:       now,
			Cwd:             src.meta.Cwd,
			SessionName:     src.meta.SessionName,
			ParentSessionID: src.meta.ID,
		},
		history:  history,
		phase:    "idle",
		model:    src.model,
		thinking: src.thinking,
	}
	c.world.sessions = append([]*labSession{s}, c.world.sessions...)
	c.byID[s.meta.ID] = s
	snap := c.snapshotLocked(s)
	page := historyPage(s)
	metas := make([]gateway.SessionMetadata, 0, len(c.world.sessions))
	for _, x := range c.world.sessions {
		metas = append(metas, x.meta)
	}
	running := c.runningLocked()
	c.mu.Unlock()
	c.emit(gateway.ServerEvent{Type: "session_history", SessionID: s.meta.ID, Page: page})
	raw, _ := json.Marshal(gateway.ServerSnapshot{ServerID: "design-lab", ProtocolVersion: gateway.ProtocolVersion, Revision: int(now), Sessions: metas, RunningSessions: running})
	go c.emit(gateway.ServerEvent{Type: "server_snapshot", Snapshot: raw})
	return &snap, editorText, nil
}

func labTreeKind(it gateway.TranscriptItem) string {
	switch it.Role {
	case "user", "assistant":
		return it.Role
	case "tool":
		return "tool"
	case "shell":
		return "bash"
	case "system":
		if it.Event == nil {
			return "other"
		}
		switch it.Event.Kind {
		case "compaction", "context_handoff":
			return "compaction"
		case "branch_summary":
			return "branch_summary"
		case "model_change":
			return "model"
		case "thinking_level_change":
			return "thinking"
		case "extension_message", "extension_notice":
			return "custom"
		case "command":
			return "other"
		}
	}
	return "other"
}

func labItemText(it gateway.TranscriptItem) string {
	if it.Role == "tool" {
		return it.ToolName
	}
	if it.Role == "shell" {
		return it.Command
	}
	if it.Role == "system" && it.Event != nil {
		switch {
		case it.Event.Summary != "":
			return it.Event.Summary
		case it.Event.Command != "":
			return it.Event.Command
		case it.Event.Message != "":
			return it.Event.Message
		case it.Event.Model != nil:
			return it.Event.Model.ID
		case it.Event.ThinkingLevel != "":
			return it.Event.ThinkingLevel
		case it.Event.CustomType != "":
			return it.Event.CustomType
		}
	}
	var parts []string
	for _, p := range it.Content {
		if p.Type == "text" && p.Text != "" {
			parts = append(parts, p.Text)
		}
	}
	return strings.Join(parts, " ")
}

func (c *labClient) SessionTree(_ context.Context, sessionID string) (*gateway.SessionTreeView, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(sessionID)
	if err != nil {
		return nil, err
	}
	view := &gateway.SessionTreeView{}
	parent := ""
	for _, it := range s.history {
		view.Nodes = append(view.Nodes, gateway.SessionTreeNode{ID: it.ID, ParentID: parent, Kind: labTreeKind(it), Text: labItemText(it), Timestamp: it.Timestamp})
		parent = it.ID
	}
	view.LeafID = parent
	if len(view.Nodes) >= 4 {
		anchor := view.Nodes[len(view.Nodes)/2]
		branchAt := anchor.Timestamp + 15_000
		branchUserID := sessionID + "-alt-u1"
		branchAsstID := sessionID + "-alt-a1"
		view.Nodes = append(view.Nodes,
			gateway.SessionTreeNode{ID: branchUserID, ParentID: anchor.ID, Kind: "user", Text: "换一个更精简的方案试试", Label: "备选方案", Timestamp: branchAt},
			gateway.SessionTreeNode{ID: branchAsstID, ParentID: branchUserID, Kind: "assistant", Text: "可以从单文件拆分开始，降低维护成本。", Timestamp: branchAt + 20_000},
		)
	}
	return view, nil
}

func (c *labClient) NavigateTree(_ context.Context, sessionID, entryID string, _ bool) (*gateway.SessionSnapshot, string, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, "", err
	}
	editorText := ""
	if i := slices.IndexFunc(s.history, func(it gateway.TranscriptItem) bool { return it.ID == entryID }); i >= 0 {
		end := i + 1
		if s.history[i].Role == "user" {
			editorText = labItemText(s.history[i])
			end = i
		}
		s.history = slices.Clone(s.history[:end])
	}
	snap := c.snapshotLocked(s)
	c.mu.Unlock()
	return &snap, editorText, nil
}

func (c *labClient) Shell(_ context.Context, sessionID, line string, excludeFromContext bool) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	s, err := c.session(sessionID)
	if err != nil {
		c.mu.Unlock()
		return nil, err
	}
	exitCode := 0
	item := gateway.TranscriptItem{
		ID:                 c.nextID("shell"),
		Role:               "shell",
		Command:            line,
		Output:             "$ " + line + "\n",
		Status:             "complete",
		ExitCode:           &exitCode,
		ExcludeFromContext: excludeFromContext,
		Timestamp:          labNow().UnixMilli(),
	}
	s.history = append(s.history, item)
	snap := c.snapshotLocked(s)
	c.mu.Unlock()
	c.emitProgress(sessionID, gateway.TranscriptProgress{Type: "item_finished", Item: &item})
	return &snap, nil
}

func (c *labClient) CreateSideChat(_ context.Context, sessionID, _ string, model *gateway.ModelRef, thinkingLevel string) (*gateway.SessionSnapshot, *gateway.SessionMetadata, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	src, err := c.session(sessionID)
	if err != nil {
		return nil, nil, err
	}
	now := labNow().UnixMilli()
	forkEntryID := ""
	if n := len(src.history); n > 0 {
		forkEntryID = src.history[n-1].ID
	}
	s := &labSession{
		meta: gateway.SessionMetadata{
			ID:                  c.nextID("side"),
			CreatedAt:           now,
			UpdatedAt:           now,
			Cwd:                 src.meta.Cwd,
			SideChat:            true,
			SideChatParentID:    src.meta.ID,
			SideChatForkEntryID: forkEntryID,
		},
		phase:    "idle",
		model:    src.model,
		thinking: thinkingLevel,
	}
	if model != nil {
		s.model = *model
	}
	c.world.sessions = append(c.world.sessions, s)
	c.byID[s.meta.ID] = s
	snap, meta := c.snapshotLocked(s), s.meta
	return &snap, &meta, nil
}
