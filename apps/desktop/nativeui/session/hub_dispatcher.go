package session

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const dispatchTimeout = 2 * time.Minute

type AttentionGroup int

const (
	AttentionWaiting AttentionGroup = iota
	AttentionFailed
	AttentionDone
	AttentionRunning
)

type AttentionRow struct {
	TaskID    string
	SessionID string
	Title     string
	Group     AttentionGroup
	Stopped   bool
	Detail    string
	Workspace string
	Worktree  bool
	Files     int
	Untracked int
	Added     int
	Deleted   int
	Unmerged  bool
	Dirty     bool
	Mergeable bool
	Busy      bool
	UpdatedAt int64
}

func (r AttentionRow) Dismissible() bool {
	return r.Group != AttentionWaiting && r.Group != AttentionRunning && (!r.Worktree || r.Group == AttentionFailed)
}

func (h *Hub) IsDispatcher(id string) bool {
	return h.Dispatcher != nil && id != "" && h.Dispatcher.ID == id
}

func (h *Hub) applyDispatches(records []gateway.DispatchRecord) {
	h.Dispatches = records
	h.emitSessionsChanged()
}

func (h *Hub) attentionRow(r gateway.DispatchRecord) AttentionRow {
	row := AttentionRow{
		TaskID:    r.ID,
		Title:     r.Title,
		Group:     AttentionDone,
		Detail:    PlainLine(r.Summary),
		Workspace: WorkspaceLabel(r.Strategy, h.projectPath(cmp.Or(r.ProjectCwd, r.Cwd))),
		Worktree:  r.WorktreePath != "" && !r.Cleaned,
		Busy:      h.dispatchBusy[r.ID],
		UpdatedAt: r.UpdatedAt,
	}
	if _, ok := h.SessionByID(r.ChildSessionID); ok {
		row.SessionID = r.ChildSessionID
	}
	switch r.Status {
	case gateway.DispatchWaiting:
		row.Group = AttentionWaiting
	case gateway.DispatchRunning:
		row.Group = AttentionRunning
	case gateway.DispatchFailed:
		row.Group, row.Detail = AttentionFailed, FirstLine(cmp.Or(r.Error, r.Summary))
	case gateway.DispatchStopped:
		row.Stopped = true
		switch r.Interrupted {
		case gateway.InterruptedQuestion:
			row.Detail = locales.DispatchQuestionCut()
		case gateway.InterruptedTurn:
			row.Detail = locales.DispatchTurnCut()
		}
	}
	if d := r.DiffStats; d != nil && row.Worktree {
		row.Files, row.Added, row.Deleted, row.Untracked = d.Files, d.Insertions, d.Deletions, d.Untracked
		row.Unmerged = d.Dirty || d.AheadCommits > 0
		row.Dirty = d.Dirty
		row.Mergeable = !d.Dirty && d.AheadCommits > 0
	}
	return row
}

func (h *Hub) projectPath(cwd string) string {
	key := CanonicalProjectKey(cwd)
	for _, s := range h.Sessions {
		if dir := s.ProjectDir(); key != "" && CanonicalProjectKey(dir) == key && dir != cwd {
			return dir
		}
	}
	return cwd
}

func (h *Hub) dispatchFailed(sessionID string) bool {
	return slices.ContainsFunc(h.Dispatches, func(r gateway.DispatchRecord) bool {
		return r.ChildSessionID == sessionID && r.Status == gateway.DispatchFailed
	})
}

func (h *Hub) AttentionRows() []AttentionRow {
	var rows []AttentionRow
	for _, r := range h.Dispatches {
		if !r.Closed() {
			rows = append(rows, h.attentionRow(r))
		}
	}
	slices.SortStableFunc(rows, func(a, b AttentionRow) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(b.UpdatedAt, a.UpdatedAt), cmp.Compare(a.TaskID, b.TaskID))
	})
	return rows
}

func (h *Hub) DispatchSession(subject DispatchSubject) string {
	id := subject.SessionID
	if id == "" {
		for _, r := range h.Dispatches {
			if r.ID == subject.TaskID {
				id = r.ChildSessionID
			}
		}
	}
	return h.PeerSession(PeerSubject{SessionID: id})
}

func (h *Hub) OpenDispatcher() {
	if h.Client == nil {
		return
	}
	seq := h.SwitchSeq
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		meta, err := h.Client.OpenDispatcher(ctx)
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrDispatcherOpen(ErrorText(err.Error())))
				return
			}
			h.Dispatcher = meta
			if h.SwitchSeq == seq {
				h.SelectSession(meta.ID)
			}
			h.emitSessionsChanged()
		})
	}()
}

func (h *Hub) runDispatch(taskID string, run func(context.Context) ([]gateway.DispatchRecord, error), done func(error)) {
	h.runDispatches([]string{taskID}, run, done)
}

func (h *Hub) runDispatches(taskIDs []string, run func(context.Context) ([]gateway.DispatchRecord, error), done func(error)) {
	if h.Client == nil || len(taskIDs) == 0 || slices.ContainsFunc(taskIDs, func(id string) bool { return h.dispatchBusy[id] }) {
		return
	}
	if h.dispatchBusy == nil {
		h.dispatchBusy = make(map[string]bool)
	}
	for _, id := range taskIDs {
		h.dispatchBusy[id] = true
	}
	h.emitSessionsChanged()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), dispatchTimeout)
		defer cancel()
		records, err := run(ctx)
		h.RunUI(func() {
			for _, id := range taskIDs {
				delete(h.dispatchBusy, id)
			}
			if err == nil {
				h.Dispatches = records
			}
			done(err)
			h.emitSessionsChanged()
		})
	}()
}

func (h *Hub) RefreshDispatches() {
	if h.Client == nil || h.dispatchRefreshing {
		return
	}
	h.dispatchRefreshing = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), dispatchTimeout)
		defer cancel()
		records, err := h.Client.RefreshDispatches(ctx)
		h.RunUI(func() {
			h.dispatchRefreshing = false
			if err != nil {
				h.Notify("error", locales.ErrDispatchRefresh(ErrorText(err.Error())))
				return
			}
			h.applyDispatches(records)
		})
	}()
}

func (h *Hub) PrepareCleanup(taskID string, confirm func(AttentionRow)) {
	h.runDispatch(taskID, func(ctx context.Context) ([]gateway.DispatchRecord, error) {
		return h.Client.RefreshDispatches(ctx)
	}, func(err error) {
		if err != nil {
			h.Notify("error", locales.ErrDispatchCleanup(ErrorText(err.Error())))
			return
		}
		rows := h.AttentionRows()
		i := slices.IndexFunc(rows, func(r AttentionRow) bool { return r.TaskID == taskID })
		switch {
		case i < 0 || !rows[i].Worktree || rows[i].Group == AttentionRunning || rows[i].Group == AttentionWaiting:
		case rows[i].Unmerged:
			confirm(rows[i])
		default:
			h.CleanupDispatch(rows[i], false)
		}
	})
}

func (h *Hub) AckDispatches(taskIDs ...string) {
	h.runDispatches(taskIDs, func(ctx context.Context) ([]gateway.DispatchRecord, error) {
		return h.Client.AckDispatches(ctx, taskIDs)
	}, func(err error) {
		if err != nil {
			h.Notify("error", locales.ErrDispatchAck(ErrorText(err.Error())))
		}
	})
}

func (h *Hub) CommitDispatch(row AttentionRow) {
	if row.SessionID == "" {
		return
	}
	requestID := newStoreID("commit")
	h.runDispatch(row.TaskID, func(ctx context.Context) ([]gateway.DispatchRecord, error) {
		snap, err := h.runAttachedSessionCommand(ctx, row.SessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.FollowUp(ctx, row.SessionID, locales.DispatchCommitMessage(), "", requestID)
		})
		if err != nil {
			return nil, err
		}
		if snap != nil {
			h.RunUI(func() { h.ApplySessionSnapshot(*snap) })
		}
		return h.Client.RefreshDispatches(ctx)
	}, func(err error) {
		if err != nil {
			h.Notify("error", locales.ErrDispatchCommit(ErrorText(err.Error())))
			return
		}
		h.Notify("success", locales.DispatchCommitSent(row.Title))
	})
}

func (h *Hub) MergeDispatch(taskID, title string) {
	h.runDispatch(taskID, func(ctx context.Context) ([]gateway.DispatchRecord, error) {
		return h.Client.MergeDispatch(ctx, taskID)
	}, func(err error) {
		if err != nil {
			h.Notify("error", locales.ErrDispatchMerge(ErrorText(err.Error())))
			return
		}
		h.Notify("success", locales.DispatchMerged(title))
	})
}

func (h *Hub) CleanupDispatch(row AttentionRow, force bool) {
	if h.Client == nil || h.dispatchBusy[row.TaskID] {
		return
	}
	id := row.SessionID
	b := h.PeekBucket(id)
	attached := b != nil && b.Attached
	if attached {
		b.Attached = false
	}
	h.runDispatch(row.TaskID, func(ctx context.Context) ([]gateway.DispatchRecord, error) {
		if attached {
			if err := h.Client.DetachSession(ctx, id); err != nil {
				return nil, err
			}
		}
		return h.Client.CleanupDispatch(ctx, row.TaskID, force)
	}, func(err error) {
		if err != nil {
			h.Notify("error", locales.ErrDispatchCleanup(ErrorText(err.Error())))
			if attached {
				h.ReattachAfterConnect(id)
			}
			return
		}
		if id != "" && id == h.ActiveSessionID {
			h.leaveCleanedSession(row.TaskID)
		}
	})
}

func (h *Hub) leaveCleanedSession(taskID string) {
	if h.Dispatcher != nil {
		h.SelectSession(h.Dispatcher.ID)
		return
	}
	project := ""
	for _, r := range h.Dispatches {
		if r.ID == taskID {
			project = h.projectPath(r.ProjectCwd)
		}
	}
	h.OpenDraftSession(cmp.Or(project, h.DefaultCwd))
}

func (h *Hub) ActiveReadonly() bool {
	return h.Transcript != nil && h.Transcript.Snapshot.ID == h.ActiveSessionID &&
		h.Transcript.Snapshot.Readonly && !h.IsDispatcher(h.ActiveSessionID)
}

func (h *Hub) CanMoveToWorktree(id string) bool {
	s, ok := h.SessionByID(id)
	if !ok || s.Subagent || s.Ephemeral || s.Dispatcher {
		return false
	}
	key := CanonicalProjectKey(s.Cwd)
	for cwd := range h.WorkspaceGit {
		if CanonicalProjectKey(cwd) == key {
			return true
		}
	}
	return false
}

func (h *Hub) MakeSessionWritable(id string) {
	if h.Client == nil || id == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, id, func() (*gateway.SessionSnapshot, error) {
			return h.Client.SetSessionAccess(ctx, id, gateway.AccessWrite)
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrSessionAccess(ErrorText(err.Error())))
				return
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
		})
	}()
}

func (h *Hub) MoveSessionToWorktree(id string) {
	if h.Client == nil || id == "" {
		return
	}
	seq := h.SwitchSeq
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), dispatchTimeout)
		defer cancel()
		moved, err := h.Client.HandoffWorktree(ctx, id)
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrSessionWorktree(ErrorText(err.Error())))
				return
			}
			if moved.DirtySource {
				h.Notify("info", locales.SessionMovedDirty())
			}
			if h.SwitchSeq == seq {
				h.SelectSession(moved.SessionID)
			}
		})
	}()
}
