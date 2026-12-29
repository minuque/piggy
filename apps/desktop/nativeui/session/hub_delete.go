package session

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const deleteTimeout = 2 * time.Minute

func sessionDeleteError(err error) string {
	var httpErr *gateway.HTTPError
	if !errors.As(err, &httpErr) {
		return err.Error()
	}
	var body struct {
		Message string `json:"message"`
	}
	if json.Unmarshal([]byte(httpErr.Body), &body) == nil && body.Message != "" {
		return body.Message
	}
	return err.Error()
}

func sessionFilesRefused(err error) bool {
	var httpErr *gateway.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Status != http.StatusConflict {
		return false
	}
	var body struct {
		Code string `json:"code"`
	}
	return json.Unmarshal([]byte(httpErr.Body), &body) == nil && body.Code == "SESSION_FILES"
}

type DeleteOutcome struct {
	Deleted      []string
	Failed       int
	Reason       string
	FilesRefused bool
}

func (h *Hub) SessionRemoval(ids []string, done func(gateway.SessionRemoval)) {
	if h.Client == nil || len(ids) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		removal, err := h.Client.SessionRemoval(ctx, ids)
		if err != nil {
			return
		}
		h.RunUI(func() { done(removal) })
	}()
}

func (h *Hub) DeleteSessions(ids []string, discardFiles bool, done func(DeleteOutcome)) {
	var drafts, saved []string
	for _, id := range ids {
		switch {
		case id == "":
		case IsDraftSessionID(id):
			drafts = append(drafts, id)
		default:
			saved = append(saved, id)
		}
	}
	for _, id := range drafts {
		h.DiscardDraft(id)
	}
	finish := func(out DeleteOutcome) {
		out.Deleted = append(drafts, out.Deleted...)
		if done != nil {
			done(out)
		}
	}
	if len(saved) == 0 || h.Client == nil {
		finish(DeleteOutcome{Failed: len(saved)})
		return
	}
	attached := h.detachFamilies(saved)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), deleteTimeout)
		defer cancel()
		resp, err := h.deleteOnGateway(ctx, saved, attached, discardFiles)
		if err != nil {
			for _, a := range attached {
				a.hub.restoreAttachment(a.id, a.after)
			}
			h.RunUI(func() {
				finish(DeleteOutcome{Failed: len(saved), Reason: sessionDeleteError(err), FilesRefused: sessionFilesRefused(err)})
			})
			return
		}
		out := DeleteOutcome{Deleted: resp.Deleted}
		for _, failure := range resp.Failed {
			out.Failed++
			out.Reason = failure.Message
			for _, a := range attached {
				if a.root == failure.ID {
					a.hub.restoreAttachment(a.id, a.after)
				}
			}
		}
		h.RunUI(func() {
			h.forgetSessions(resp.Deleted)
			finish(out)
			h.emitSessionsChanged()
		})
	}()
}

type detachedSession struct {
	hub   *Hub
	root  string
	id    string
	after string
}

func (h *Hub) detachFamilies(ids []string) []detachedSession {
	var out []detachedSession
	detach := func(hub *Hub, root, id string) {
		if b := hub.PeekBucket(id); b != nil && b.Attached {
			b.Attached = false
			out = append(out, detachedSession{hub: hub, root: root, id: id, after: b.historyAnchor()})
		}
	}
	var visit func(root, id string)
	visit = func(root, id string) {
		detach(h, root, id)
		if h.side != nil {
			detach(h.side, root, id)
		}
		for _, sub := range h.SubagentsOf(id) {
			visit(root, sub.ID)
		}
		if h.side == nil {
			return
		}
		for _, side := range h.SideChatsOf(id) {
			detach(h.side, root, side.ID)
		}
	}
	for _, id := range ids {
		visit(id, id)
	}
	return out
}

func (h *Hub) deleteOnGateway(ctx context.Context, ids []string, attached []detachedSession, discardFiles bool) (*gateway.DeleteSessionsResponse, error) {
	for _, a := range attached {
		if err := h.Client.DetachSession(ctx, a.id); err != nil && !isNotAttachedError(err) {
			return nil, err
		}
	}
	return h.Client.DeleteSessions(ctx, ids, discardFiles)
}

func (h *Hub) forgetSessions(ids []string) {
	gone := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		gone[id] = struct{}{}
		delete(h.Archives, id)
		delete(h.Cards, id)
		delete(h.Buckets, id)
		delete(h.savedDrafts, id)
		delete(h.Finished, id)
		delete(h.activeSideChat, id)
	}
	for parentID, sideID := range h.activeSideChat {
		if _, ok := gone[sideID]; ok {
			delete(h.activeSideChat, parentID)
		}
	}
	deleted := func(s gateway.SessionMetadata) bool {
		_, ok := gone[s.ID]
		return ok
	}
	h.Sessions = slices.DeleteFunc(h.Sessions, deleted)
	h.Subagents = slices.DeleteFunc(h.Subagents, deleted)
	h.SideChats = slices.DeleteFunc(h.SideChats, deleted)
	if h.side != nil {
		h.side.forgetSessions(ids)
	}
	h.scheduleComposerPersist()
	if _, ok := gone[h.ActiveSessionID]; ok {
		h.ActiveSessionID = ""
		h.SyncActiveFromBucket()
		h.SyncWatchedSession()
		h.emitComposerReset()
		h.emitTimelineChanged()
		h.emitStateChanged()
	}
	h.SyncCloseGuard()
}

func (h *Hub) ProjectSessionCount(cwd string) int {
	key := CanonicalProjectKey(cwd)
	if key == "" {
		return 0
	}
	count := 0
	for _, s := range h.Sessions {
		if CanonicalProjectKey(s.ProjectDir()) == key {
			count++
		}
	}
	for _, d := range h.Drafts {
		if CanonicalProjectKey(d.Cwd) == key {
			count++
		}
	}
	return count
}

func (h *Hub) DeleteProjectSessions(cwd string, onDone func(deletedIDs []string, failed int)) {
	key := CanonicalProjectKey(cwd)
	var ids []string
	skipped := 0
	if key != "" {
		for _, s := range h.AllSessions() {
			switch {
			case CanonicalProjectKey(s.ProjectDir()) != key:
			case h.CanDeleteSession(s.ID):
				ids = append(ids, s.ID)
			default:
				skipped++
			}
		}
	}
	h.DeleteSessions(ids, false, func(out DeleteOutcome) {
		if onDone != nil {
			onDone(out.Deleted, out.Failed+skipped)
		}
	})
}

func (h *Hub) restoreAttachment(sessionID, after string) {
	if h.Client == nil || sessionID == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		snap, err := h.Client.AttachSession(ctx, sessionID, after)
		if err != nil {
			return
		}
		h.RunUI(func() {
			b := h.PeekBucket(sessionID)
			if b == nil {
				return
			}
			b.Attached = true
			h.ApplySessionSnapshot(*snap)
			h.SyncWatchedSession()
			h.emitSessionsChanged()
			h.emitStateChanged()
		})
	}()
}
