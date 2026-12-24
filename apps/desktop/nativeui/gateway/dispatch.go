package gateway

import (
	"context"
	"errors"
)

const (
	DispatchRunning   = "running"
	DispatchWaiting   = "waiting_ask"
	DispatchCompleted = "completed"
	DispatchFailed    = "failed"
	DispatchStopped   = "stopped"

	InterruptedQuestion = "question"
	InterruptedTurn     = "turn"

	StrategyScratch    = "scratch"
	StrategyReadonly   = "shared-readonly"
	StrategyShared     = "shared-rw"
	StrategySerialized = "non-git-serialized"
	StrategyWorktree   = "git-worktree"

	AccessReadonly = "readonly"
	AccessWrite    = "write"
)

type DispatchDiffStats struct {
	Files        int  `json:"files"`
	Insertions   int  `json:"insertions"`
	Deletions    int  `json:"deletions"`
	Dirty        bool `json:"dirty"`
	AheadCommits int  `json:"aheadCommits"`
	Untracked    int  `json:"untracked,omitempty"`
}

type DispatchRecord struct {
	ID             string             `json:"id"`
	ChildSessionID string             `json:"childSessionId"`
	Title          string             `json:"title"`
	Strategy       string             `json:"strategy"`
	Cwd            string             `json:"cwd,omitempty"`
	ProjectCwd     string             `json:"projectCwd,omitempty"`
	WorktreePath   string             `json:"worktreePath,omitempty"`
	Status         string             `json:"status"`
	Summary        string             `json:"summary,omitempty"`
	Error          string             `json:"error,omitempty"`
	Interrupted    string             `json:"interrupted,omitempty"`
	DiffStats      *DispatchDiffStats `json:"diffStats,omitempty"`
	Acknowledged   bool               `json:"acknowledged,omitempty"`
	Cleaned        bool               `json:"cleaned,omitempty"`
	Model          *ModelRef          `json:"model,omitempty"`
	ThinkingLevel  string             `json:"thinkingLevel,omitempty"`
	Progress       *RunProgress       `json:"progress,omitempty"`
	Prompt         string             `json:"prompt,omitempty"`
	Question       string             `json:"question,omitempty"`
	UpdatedAt      int64              `json:"updatedAt"`
}

func (r DispatchRecord) Active() bool {
	return r.Status == DispatchRunning || r.Status == DispatchWaiting
}

func (r DispatchRecord) Closed() bool {
	return !r.Active() && (r.Acknowledged || r.Cleaned)
}

type WorktreeHandoff struct {
	SessionID    string `json:"sessionId"`
	Cwd          string `json:"cwd"`
	WorktreePath string `json:"worktreePath"`
	DirtySource  bool   `json:"dirtySource"`
}

func (c *WSGatewayClient) OpenDispatcher(ctx context.Context) (*SessionMetadata, error) {
	res, err := c.request(ctx, map[string]any{"command": "open_dispatcher"})
	if err != nil {
		return nil, err
	}
	if res == nil || res.Dispatcher == nil {
		return nil, errors.New("empty dispatcher session")
	}
	return res.Dispatcher, nil
}

func (c *WSGatewayClient) dispatchCommand(ctx context.Context, cmd map[string]any) ([]DispatchRecord, error) {
	res, err := c.request(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, errors.New("empty dispatch ledger")
	}
	return res.Records, nil
}

func (c *WSGatewayClient) RefreshDispatches(ctx context.Context) ([]DispatchRecord, error) {
	return c.dispatchCommand(ctx, map[string]any{"command": "dispatch_refresh"})
}

func (c *WSGatewayClient) AckDispatches(ctx context.Context, taskIDs []string) ([]DispatchRecord, error) {
	return c.dispatchCommand(ctx, map[string]any{"command": "dispatch_ack", "taskIds": taskIDs})
}

func (c *WSGatewayClient) MergeDispatch(ctx context.Context, taskID string) ([]DispatchRecord, error) {
	return c.dispatchCommand(ctx, map[string]any{"command": "dispatch_merge", "taskId": taskID})
}

func (c *WSGatewayClient) CleanupDispatch(ctx context.Context, taskID string, force bool) ([]DispatchRecord, error) {
	return c.dispatchCommand(ctx, map[string]any{"command": "dispatch_cleanup", "taskId": taskID, "force": force})
}

func (c *WSGatewayClient) SetSessionAccess(ctx context.Context, sessionID, access string) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, map[string]any{"command": "set_session_access", "sessionId": sessionID, "access": access})
}

func (c *WSGatewayClient) HandoffWorktree(ctx context.Context, sessionID string) (*WorktreeHandoff, error) {
	res, err := c.request(ctx, map[string]any{"command": "handoff_session_worktree", "sessionId": sessionID})
	if err != nil {
		return nil, err
	}
	if res == nil || res.Handoff == nil {
		return nil, errors.New("empty worktree handoff")
	}
	return res.Handoff, nil
}
