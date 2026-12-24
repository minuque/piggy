package terminalpanel

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	retainedMaxLines = 80
	retainedMaxCount = 32
	retainedMaxBytes = 256 * 1024
)

type RetainedOutput struct {
	ID        string
	SessionID string
	Title     string
	Command   string
	Status    string
	ExitCode  *int
	Ports     []int
	Output    string
	Closed    bool
	UpdatedAt int64
}

type retainedStore struct {
	entries    []RetainedOutput
	totalBytes int
}

func trimRetainedOutput(raw string, maxLines, maxBytes int) string {
	text := tailLines(raw, maxLines)
	if maxBytes <= 0 || len(text) <= maxBytes {
		return text
	}
	cut := len(text) - maxBytes
	for cut < len(text) && !utf8.RuneStart(text[cut]) {
		cut++
	}
	if nl := strings.IndexByte(text[cut:], '\n'); nl >= 0 && nl < len(text)-cut-1 {
		cut += nl + 1
	}
	return text[cut:]
}

func (r *retainedStore) save(rec RetainedOutput) {
	rec.Output = trimRetainedOutput(rec.Output, retainedMaxLines, min(outputMaxChars, retainedMaxBytes))
	if rec.ExitCode != nil {
		v := *rec.ExitCode
		rec.ExitCode = &v
	}
	rec.Ports = slices.Clone(rec.Ports)
	if rec.UpdatedAt == 0 {
		rec.UpdatedAt = time.Now().UnixMilli()
	}
	if i := slices.IndexFunc(r.entries, func(it RetainedOutput) bool { return it.ID == rec.ID }); i >= 0 {
		r.totalBytes -= len(r.entries[i].Output)
		r.entries = slices.Delete(r.entries, i, i+1)
	}
	r.entries = append(r.entries, rec)
	r.totalBytes += len(rec.Output)
	for len(r.entries) > retainedMaxCount || r.totalBytes > retainedMaxBytes {
		r.totalBytes -= len(r.entries[0].Output)
		r.entries = slices.Delete(r.entries, 0, 1)
	}
}

func (r *retainedStore) get(sessionID, termID string) (RetainedOutput, bool) {
	for i := len(r.entries) - 1; i >= 0; i-- {
		it := r.entries[i]
		if it.ID == termID && (sessionID == "" || it.SessionID == sessionID) {
			if it.ExitCode != nil {
				v := *it.ExitCode
				it.ExitCode = &v
			}
			it.Ports = slices.Clone(it.Ports)
			return it, true
		}
	}
	return RetainedOutput{}, false
}

func (s *State) saveRetainedLocked(pane *Pane, raw string, closed bool) {
	var code *int
	if pane.ExitCode != nil {
		v := *pane.ExitCode
		code = &v
	}
	s.retained.save(RetainedOutput{
		ID:        pane.ID,
		SessionID: pane.SessionID,
		Title:     pane.Title,
		Command:   pane.Command,
		Status:    pane.Status,
		ExitCode:  code,
		Ports:     slices.Clone(pane.Ports),
		Output:    raw,
		Closed:    closed,
		UpdatedAt: time.Now().UnixMilli(),
	})
}

func (s *State) SnapshotOf(sessionID, termID string) (RetainedOutput, bool) {
	s.mu.Lock()
	var live *Pane
	for sid, list := range s.panes {
		if sessionID != "" && sid != sessionID {
			continue
		}
		for _, p := range list {
			if p.ID == termID {
				live = p
				break
			}
		}
		if live != nil {
			break
		}
	}
	if live == nil {
		rec, ok := s.retained.get(sessionID, termID)
		s.mu.Unlock()
		return rec, ok
	}
	term := live.Term
	rec := RetainedOutput{
		ID:        live.ID,
		SessionID: live.SessionID,
		Title:     live.Title,
		Command:   live.Command,
		Status:    live.Status,
		Ports:     slices.Clone(live.Ports),
		Closed:    live.closed,
	}
	if live.ExitCode != nil {
		v := *live.ExitCode
		rec.ExitCode = &v
	}
	s.mu.Unlock()
	if term != nil {
		rec.Output = trimRetainedOutput(term.Text(), retainedMaxLines, min(outputMaxChars, retainedMaxBytes))
	}
	return rec, true
}

func (s *State) SnapshotsOf(sessionID string) []RetainedOutput {
	_ = s.Rev.Get()
	s.mu.Lock()
	list := slices.Clone(s.panes[sessionID])
	out := make([]RetainedOutput, 0, len(list))
	for _, p := range list {
		var code *int
		if p.ExitCode != nil {
			v := *p.ExitCode
			code = &v
		}
		out = append(out, RetainedOutput{
			ID:        p.ID,
			SessionID: p.SessionID,
			Title:     p.Title,
			Command:   p.Command,
			Status:    p.Status,
			ExitCode:  code,
			Ports:     slices.Clone(p.Ports),
			Closed:    p.closed,
		})
	}
	s.mu.Unlock()
	for i, p := range list {
		if p.Term != nil {
			out[i].Output = trimRetainedOutput(p.Term.Text(), retainedMaxLines, min(outputMaxChars, retainedMaxBytes))
		}
	}
	return out
}
