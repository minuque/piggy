package session

import "slices"

type StopRequest struct {
	Owner string
	Items []WorkItem
}

func (h *Hub) RequestStop(owner string, items ...WorkItem) {
	if len(items) == 0 {
		return
	}
	req := StopRequest{Owner: owner, Items: items}
	if h.Hooks.ConfirmStop != nil {
		h.Hooks.ConfirmStop(req)
		return
	}
	h.StopWork(req)
}

func (h *Hub) StopWork(req StopRequest) {
	for _, it := range req.Items {
		switch it.Kind {
		case WorkSubagent, WorkDispatch:
			h.StopBackgroundSession(it.SessionID)
		case WorkTerminal:
			if h.Hooks.StopTerminal != nil {
				h.Hooks.StopTerminal(req.Owner, it.TerminalID)
			}
		case WorkBashTask:
			h.StopTask(req.Owner, it.TaskID)
		}
	}
}

func (h *Hub) PendingStop(req StopRequest) StopRequest {
	pending := StopRequest{Owner: req.Owner}
	for _, it := range req.Items {
		if h.workRunning(req.Owner, it) {
			pending.Items = append(pending.Items, it)
		}
	}
	return pending
}

func (h *Hub) workRunning(owner string, it WorkItem) bool {
	switch it.Kind {
	case WorkTerminal:
		return h.Hooks.ListTerminals != nil && slices.ContainsFunc(h.Hooks.ListTerminals(owner), func(t TerminalSnapshot) bool {
			return t.ID == it.TerminalID && t.Status == "running"
		})
	case WorkBashTask:
		b := h.PeekBucket(owner)
		if b == nil || b.Transcript == nil {
			return true
		}
		for _, t := range b.Transcript.Snapshot.Tasks {
			if t.ID == it.TaskID {
				return t.Status == "running" || t.Status == "queued"
			}
		}
		return false
	default:
		return h.IsSessionRunning(it.SessionID)
	}
}
