package main

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const labDispatcherID = "s-dispatcher"

func dispatcherSession() *labSession {
	taskCall, taskRes := toolPair("dp-task", "dispatch_task", ts(70), map[string]any{"title": "重写登录页", "prompt": "把登录页改成原生表单，保留现有校验。", "cwd": labCwdMain, "isolate": true}, "Dispatched task t-merge.", false)
	taskRes.Details = json.RawMessage(`{"subject":{"taskId":"t-merge","sessionId":"s-dp-merge","title":"重写登录页","status":"dispatched","strategy":"git-worktree"}}`)
	busyCall, busyRes := toolPair("dp-busy", "dispatch_task", ts(71), map[string]any{"title": "整理临时目录", "prompt": "删掉过期文件。", "cwd": labCwdOther}, "The folder is in use.", false)
	busyRes.Details = json.RawMessage(`{"subject":{"title":"整理临时目录","status":"blocked"}}`)
	listCall, listRes := toolPair("dp-list", "dispatch_list", ts(72), map[string]any{}, "5 tasks", false)
	listRes.Details = json.RawMessage(`{"subject":{"count":5}}`)
	readCall, readRes := toolPair("dp-daily-read", "daily_read", ts(72), map[string]any{}, "# 今天", false)
	readRes.Details = json.RawMessage(`{"subject":{"date":"` + labDayAgo(0) + `","exists":true,"comments":2}}`)
	editCall, editRes := toolPair("dp-daily-edit", "daily_edit", ts(73), map[string]any{"mode": "append", "text": "- [ ] 合入登录页"}, "Edited.", false)
	editRes.Details = json.RawMessage(`{"subject":{"date":"` + labDayAgo(0) + `","mode":"append","status":"saved"}}`)
	heldCall, heldRes := toolPair("dp-daily-held", "daily_edit", ts(73), map[string]any{"mode": "replace", "oldText": "结论", "newText": "决定"}, "Not edited (human_editing_paragraph)", false)
	heldRes.Details = json.RawMessage(`{"subject":{"date":"` + labDayAgo(0) + `","mode":"replace","status":"human_editing_paragraph"}}`)
	s := &labSession{
		meta: meta(labDispatcherID, "Dispatcher", "", 3),
		history: []gateway.TranscriptItem{
			userAt("dp-u1", ts(70), "登录页重写一下，顺便清理临时目录"),
			assistantAt("dp-a1", ts(70), taskCall, busyCall, listCall, readCall, editCall, heldCall),
			taskRes, busyRes, listRes, readRes, editRes, heldRes,
			systemAt("dp-e1", ts(74), gateway.SystemEvent{
				Kind: "extension_message", CustomType: "piggy.dispatch",
				Content: []gateway.ContentPart{text("<sender kind=\"dispatch\" task=\"t-merge\" session=\"s-dp-merge\" name=\"重写登录页\" state=\"completed\">\n登录页已改成原生表单，校验保持不变。\n</sender>")},
				Subject: json.RawMessage(`{"taskId":"t-merge","sessionId":"s-dp-merge","title":"重写登录页","status":"completed"}`),
			}),
			assistantAt("dp-a2", ts(75), text("登录页已完成，等你合入。")),
		},
	}
	s.meta.Dispatcher = true
	return s
}

func dispatchedSession(id, title, answer string, minutesAgo int) *labSession {
	s := &labSession{
		meta: meta(id, title, labCwdMain, minutesAgo),
		history: []gateway.TranscriptItem{
			userAt(id+"-u1", ts(70), title),
			assistantAt(id+"-a1", ts(73), text(answer)),
		},
	}
	s.meta.DispatchedBy = labDispatcherID
	return s
}

func dispatchSessions() []*labSession {
	review := dispatchedSession("s-dp-review", "审查网关日志", "日志没有泄露令牌。", 5)
	review.readonly = true
	running := dispatchedSession("s-dp-run", "升级依赖", "正在读 changelog。", 2)
	running.phase = "turn"
	return []*labSession{
		dispatcherSession(),
		dispatchedSession("s-dp-merge", "重写登录页", "登录页已改成原生表单。", 4),
		dispatchedSession("s-dp-fail", "跑完整 e2e", "启动用例时断开。", 6),
		review,
		running,
	}
}

func labDispatches() []gateway.DispatchRecord {
	now := time.Now().UnixMilli()
	own := labModels[0].ref()
	alt := labModels[2].ref()
	return []gateway.DispatchRecord{
		{ID: "t-ask", ChildSessionID: "s-ask", Title: "选择缓存方案", Strategy: "shared-readonly", Status: gateway.DispatchWaiting, Model: &own, ThinkingLevel: "medium", UpdatedAt: now - 60_000},
		{ID: "t-fail", ChildSessionID: "s-dp-fail", Title: "跑完整 e2e", Strategy: "shared-readonly", Status: gateway.DispatchFailed, Error: "429 rate limited: retry after 60s", Model: &own, ThinkingLevel: "high", UpdatedAt: now - 360_000},
		{ID: "t-merge", ChildSessionID: "s-dp-merge", Title: "重写登录页", Strategy: "git-worktree", WorktreePath: `C:\.piggy-worktrees\login`, Status: gateway.DispatchCompleted, Summary: "登录页已改成原生表单，校验保持不变。", DiffStats: &gateway.DispatchDiffStats{Files: 6, Insertions: 182, Deletions: 47, AheadCommits: 2}, Model: &own, ThinkingLevel: "high", UpdatedAt: now - 240_000},
		{ID: "t-review", ChildSessionID: "s-dp-review", Title: "审查网关日志", Strategy: "shared-readonly", Status: gateway.DispatchCompleted, Summary: "日志没有泄露令牌。", Model: &alt, ThinkingLevel: "low", UpdatedAt: now - 300_000},
		{ID: "t-run", ChildSessionID: "s-dp-run", Title: "升级依赖", Strategy: "git-worktree", WorktreePath: `C:\.piggy-worktrees\deps`, Status: gateway.DispatchRunning, Model: &own, ThinkingLevel: "medium", Progress: &gateway.RunProgress{Steps: []gateway.RunProgressStep{{Tool: "read", Target: "package.json", At: now - 15_000}, {Tool: "bash", Target: "pnpm outdated", At: now - 3_000}}}, UpdatedAt: now - 120_000},
	}
}

func (c *labClient) OpenDispatcher(context.Context) (*gateway.SessionMetadata, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.byID[labDispatcherID]
	if !ok {
		s = &labSession{meta: meta(labDispatcherID, "Dispatcher", "", 0), phase: "idle", model: labModels[0].ref(), thinking: "medium"}
		s.meta.Dispatcher = true
		c.byID[labDispatcherID] = s
		c.world.sessions = append(c.world.sessions, s)
	}
	out := s.meta
	return &out, nil
}

func (c *labClient) updateDispatch(id string, change func(*gateway.DispatchRecord)) ([]gateway.DispatchRecord, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := slices.Clone(c.world.dispatches)
	i := slices.IndexFunc(next, func(r gateway.DispatchRecord) bool { return r.ID == id })
	if i < 0 {
		return nil, fmt.Errorf("task %s not found", id)
	}
	change(&next[i])
	c.world.dispatches = next
	return next, nil
}

func (c *labClient) RefreshDispatches(context.Context) ([]gateway.DispatchRecord, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.world.dispatches, nil
}

func (c *labClient) AckDispatches(_ context.Context, ids []string) (records []gateway.DispatchRecord, err error) {
	for _, id := range ids {
		if records, err = c.updateDispatch(id, func(r *gateway.DispatchRecord) { r.Acknowledged = true }); err != nil {
			return nil, err
		}
	}
	return records, nil
}

func (c *labClient) MergeDispatch(_ context.Context, id string) ([]gateway.DispatchRecord, error) {
	return c.updateDispatch(id, func(r *gateway.DispatchRecord) { r.DiffStats = &gateway.DispatchDiffStats{} })
}

func (c *labClient) CleanupDispatch(_ context.Context, id string, _ bool) ([]gateway.DispatchRecord, error) {
	return c.updateDispatch(id, func(r *gateway.DispatchRecord) { r.Cleaned, r.DiffStats = true, nil })
}

func (c *labClient) SetSessionAccess(_ context.Context, id, access string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(id)
	if err != nil {
		return nil, err
	}
	s.readonly = access == gateway.AccessReadonly
	snap := c.snapshotLocked(s)
	return &snap, nil
}

func (c *labClient) HandoffWorktree(_ context.Context, id string) (*gateway.WorktreeHandoff, error) {
	return &gateway.WorktreeHandoff{SessionID: id, Cwd: labCwdOther, WorktreePath: labCwdOther}, nil
}
