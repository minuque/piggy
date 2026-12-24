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
	if pane.Status == "stopped" && pane.closed {
		if prev, ok := s.retained.get(pane.SessionID, pane.ID); ok && prev.Status == "stopped" && prev.Output != "" && raw == "" {
			return
		}
	}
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

func (s *State) findLivePaneLocked(sessionID, termID string) *Pane {
	for sid, list := range s.panes {
		if sessionID != "" && sid != sessionID {
			continue
		}
		for _, p := range list {
			if p.ID == termID {
				return p
			}
		}
	}
	return nil
}

func paneMetaLocked(p *Pane) RetainedOutput {
	rec := RetainedOutput{
		ID:        p.ID,
		SessionID: p.SessionID,
		Title:     p.Title,
		Command:   p.Command,
		Status:    p.Status,
		Ports:     slices.Clone(p.Ports),
		Closed:    p.closed,
	}
	if p.ExitCode != nil {
		v := *p.ExitCode
		rec.ExitCode = &v
	}
	return rec
}

func (s *State) MetaOf(sessionID, termID string) (RetainedOutput, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if live := s.findLivePaneLocked(sessionID, termID); live != nil {
		return paneMetaLocked(live), true
	}
	rec, ok := s.retained.get(sessionID, termID)
	if !ok {
		return RetainedOutput{}, false
	}
	rec.Output = ""
	return rec, true
}

func (s *State) MetasOf(sessionID string) []RetainedOutput {
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.panes[sessionID]
	out := make([]RetainedOutput, 0, len(list))
	for _, p := range list {
		out = append(out, paneMetaLocked(p))
	}
	return out
}

func (s *State) SnapshotOf(sessionID, termID string) (RetainedOutput, bool) {
	s.mu.Lock()
	live := s.findLivePaneLocked(sessionID, termID)
	if live == nil {
		rec, ok := s.retained.get(sessionID, termID)
		s.mu.Unlock()
		return rec, ok
	}
	term := live.Term
	rec := paneMetaLocked(live)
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
		out = append(out, paneMetaLocked(p))
	}
	s.mu.Unlock()
	for i, p := range list {
		if p.Term != nil {
			out[i].Output = trimRetainedOutput(p.Term.Text(), retainedMaxLines, min(outputMaxChars, retainedMaxBytes))
		}
	}
	return out
}

func (s *State) markUserClosedLocked(p *Pane, raw string) {
	wasExited := p.Status == "exited"
	p.closed = true
	if wasExited {
		if prev, ok := s.retained.get(p.SessionID, p.ID); ok && prev.Status == "exited" {
			if raw == "" {
				raw = prev.Output
			}
			prev.Output = raw
			prev.Closed = true
			s.retained.save(prev)
			return
		}
		s.saveRetainedLocked(p, raw, true)
		return
	}
	p.Status = "stopped"
	p.ExitCode = nil
	p.Ports = nil
	s.saveRetainedLocked(p, raw, true)
}

func beginPaneCloseLocked(p *Pane) {
	p.closed = true
	if p.Status != "exited" {
		p.Status = "stopped"
		p.ExitCode = nil
		p.Ports = nil
	}
	select {
	case <-p.stopScan:
	default:
		close(p.stopScan)
	}
}

func (s *State) retainAndClosePane(p *Pane) {
	raw := ""
	if p.Term != nil {
		raw = p.Term.Text()
	}
	s.mu.Lock()
	s.markUserClosedLocked(p, raw)
	s.mu.Unlock()
	if p.Term != nil {
		_ = p.Term.Close()
	}
}

func (s *State) closeScanLocked(p *Pane) {
	select {
	case <-p.stopScan:
	default:
		close(p.stopScan)
	}
}
