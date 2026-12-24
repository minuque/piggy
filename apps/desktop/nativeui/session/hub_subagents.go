package session

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type SubagentGroup int

const (
	SubagentFailed SubagentGroup = iota
	SubagentRunning
	SubagentDone
	SubagentArchived
)

type SubagentRow struct {
	ID        string
	Name      string
	Model     string
	Group     SubagentGroup
	Stopped   bool
	Error     string
	UpdatedAt int64
}

func (h *Hub) subagent(id string) (gateway.SessionMetadata, bool) {
	i := slices.IndexFunc(h.Subagents, func(s gateway.SessionMetadata) bool { return s.ID == id })
	if i < 0 {
		return gateway.SessionMetadata{}, false
	}
	return h.Subagents[i], true
}

func (h *Hub) IsSubagent(id string) bool {
	_, ok := h.subagent(id)
	return ok
}

func (h *Hub) SubagentsOf(parentID string) []gateway.SessionMetadata {
	var out []gateway.SessionMetadata
	for _, s := range h.Subagents {
		if s.ParentSessionID == parentID {
			out = append(out, s)
		}
	}
	return out
}

func (h *Hub) SubagentName(s gateway.SessionMetadata) string {
	if s.SubagentInfo != nil && s.SubagentInfo.Name != "" {
		return s.SubagentInfo.Name
	}
	return h.SessionTitle(s)
}

func (h *Hub) isArchived(id string) bool {
	_, ok := h.Archives[id]
	return ok
}

func (h *Hub) ActiveSubagent() (name string, archived, ok bool) {
	s, ok := h.subagent(h.ActiveSessionID)
	if !ok {
		return "", false, false
	}
	return h.SubagentName(s), h.isArchived(s.ID), true
}

func (h *Hub) ParentOf(id string) (gateway.SessionMetadata, bool) {
	s, ok := h.SessionByID(id)
	switch {
	case ok && s.Subagent && s.ParentSessionID != "":
		return h.SessionByID(s.ParentSessionID)
	case ok && s.DispatchedBy != "" && h.IsDispatcher(s.DispatchedBy):
		return *h.Dispatcher, true
	}
	return gateway.SessionMetadata{}, false
}

func (h *Hub) SubagentFor(sessionID string, subject SubagentSubject) string {
	if subject.SessionID != "" {
		if h.IsSubagent(subject.SessionID) {
			return subject.SessionID
		}
		return ""
	}
	if subject.Name == "" {
		return ""
	}
	if s, ok := h.subagent(sessionID); ok {
		sessionID = s.ParentSessionID
	}
	found := ""
	for _, s := range h.SubagentsOf(sessionID) {
		if h.SubagentName(s) != subject.Name {
			continue
		}
		if !h.isArchived(s.ID) {
			return s.ID
		}
		found = cmp.Or(found, s.ID)
	}
	return found
}

func (h *Hub) subagentRow(s gateway.SessionMetadata, main gateway.ModelRef) SubagentRow {
	row := SubagentRow{ID: s.ID, Name: h.SubagentName(s), Group: SubagentDone, UpdatedAt: sessionSortTime(s)}
	info := s.SubagentInfo
	if info == nil {
		info = &gateway.SubagentInfo{}
	}
	if info.Model != nil && main.ID != "" && *info.Model != main {
		row.Model = h.modelName(info.Model)
	}
	if h.IsSessionRunning(s.ID) {
		row.Group = SubagentRunning
		return row
	}
	row.Stopped = info.Outcome == "stopped"
	if info.Outcome == "failed" {
		row.Group, row.Error = SubagentFailed, info.Error
	}
	if h.isArchived(s.ID) {
		row.Group = SubagentArchived
	}
	return row
}

func (h *Hub) ActiveSubagentRows() []SubagentRow {
	main, _, _ := h.ActiveModel()
	var rows []SubagentRow
	for _, s := range h.SubagentsOf(h.ActiveSessionID) {
		rows = append(rows, h.subagentRow(s, main))
	}
	slices.SortStableFunc(rows, func(a, b SubagentRow) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(b.UpdatedAt, a.UpdatedAt), cmp.Compare(a.ID, b.ID))
	})
	return rows
}

func (h *Hub) upsertSubagent(s gateway.SessionMetadata) {
	if i := slices.IndexFunc(h.Subagents, func(have gateway.SessionMetadata) bool { return have.ID == s.ID }); i >= 0 {
		h.Subagents[i] = s
	} else {
		h.Subagents = append(h.Subagents, s)
	}
	h.emitSessionsChanged()
	if s.ID == h.ActiveSessionID {
		h.emitStateChanged()
	}
}

func (h *Hub) StopBackgroundSession(id string) {
	if h.Client == nil || !h.IsSessionRunning(id) {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := h.runAttachedSessionCommand(ctx, id, func() (*gateway.SessionSnapshot, error) {
			snap, _, err := h.Client.Abort(ctx, id, "")
			return snap, err
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrStop(err.Error()))
			}
			h.RetireBackgroundSession(id)
		})
	}()
}

func (h *Hub) ArchiveSubagents(ids []string) {
	h.patchSubagentArchives(ids, nil, func() {
		if h.Hooks.OnActionNotice != nil {
			h.Hooks.OnActionNotice("success", locales.SessionArchived(), locales.CommonUndo(), func() { h.RestoreSubagents(ids) })
		}
	})
}

func (h *Hub) RestoreSubagents(ids []string) {
	h.patchSubagentArchives(nil, ids, nil)
}

func (h *Hub) patchSubagentArchives(archive, unarchive []string, done func()) {
	if h.Client == nil || len(archive)+len(unarchive) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		next, err := h.Client.PatchSessionArchives(ctx, archive, unarchive)
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrArchive(err.Error()))
				return
			}
			if next != nil {
				h.Archives = next
			}
			h.emitSessionsChanged()
			if done != nil {
				done()
			}
		})
	}()
}
