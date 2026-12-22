package session

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type TranscriptState struct {
	Snapshot        gateway.SessionSnapshot
	history         []gateway.TranscriptItem
	progressItems   map[string]gateway.TranscriptItem
	progressOrder   []string
	toolCallBuffers map[string]string
	replacedIDs     map[string]string
	disconnected    bool
}

func NewTranscriptState(snapshot gateway.SessionSnapshot) *TranscriptState {
	return &TranscriptState{
		Snapshot:        snapshot,
		progressItems:   make(map[string]gateway.TranscriptItem),
		toolCallBuffers: make(map[string]string),
		replacedIDs:     make(map[string]string),
	}
}

func (s *TranscriptState) SetHistory(items []gateway.TranscriptItem) {
	s.history = append([]gateway.TranscriptItem(nil), items...)
}

func (s *TranscriptState) Stale(snapshot gateway.SessionSnapshot) bool {
	return s.Snapshot.ID == snapshot.ID && snapshot.Revision < s.Snapshot.Revision
}

func (s *TranscriptState) Disconnect() {
	s.Snapshot.Revision = 0
	s.disconnected = true
}

func (s *TranscriptState) PrependHistory(items []gateway.TranscriptItem) {
	s.history = append(slices.Clone(items), s.history...)
}

func (s *TranscriptState) ApplySnapshot(snapshot gateway.SessionSnapshot) {
	if s.Stale(snapshot) {
		return
	}
	sameSession := s.Snapshot.ID == snapshot.ID
	if sameSession {
		s.history = s.persistedItems()
	} else {
		s.history = nil
		s.replacedIDs = make(map[string]string)
	}
	s.Snapshot = snapshot
	s.progressItems = make(map[string]gateway.TranscriptItem)
	s.progressOrder = nil
	s.toolCallBuffers = make(map[string]string)
}

func (s *TranscriptState) setProgressItem(item gateway.TranscriptItem, replaces string) {
	if replaces != "" && replaces != item.ID {
		delete(s.progressItems, replaces)
		s.replacedIDs[replaces] = item.ID
		_, exists := s.progressItems[item.ID]
		if exists {
			filtered := s.progressOrder[:0]
			for _, id := range s.progressOrder {
				if id != replaces {
					filtered = append(filtered, id)
				}
			}
			s.progressOrder = filtered
		} else {
			replaced := false
			for i, id := range s.progressOrder {
				if id == replaces {
					s.progressOrder[i] = item.ID
					replaced = true
					break
				}
			}
			if !replaced {
				s.progressOrder = append(s.progressOrder, item.ID)
			}
		}
	} else if _, exists := s.progressItems[item.ID]; !exists {
		s.progressOrder = append(s.progressOrder, item.ID)
	}
	s.progressItems[item.ID] = item
}

func parsePartialJSON(raw string) json.RawMessage {
	if json.Valid([]byte(raw)) {
		return json.RawMessage(raw)
	}
	encoded, _ := json.Marshal(raw)
	return json.RawMessage(encoded)
}

func (s *TranscriptState) ApplyProgress(progress gateway.TranscriptProgress) {
	switch progress.Type {
	case "item_started", "item_updated":
		if progress.Item != nil {
			s.setProgressItem(*progress.Item, "")
		}
		return
	case "item_finished":
		if progress.Item == nil {
			return
		}
		prefixes := make([]string, 0, 2)
		if progress.Item.ID != "" {
			prefixes = append(prefixes, progress.Item.ID+":")
		}
		if progress.Replaces != "" {
			prefixes = append(prefixes, progress.Replaces+":")
		}
		for key := range s.toolCallBuffers {
			for _, p := range prefixes {
				if strings.HasPrefix(key, p) {
					delete(s.toolCallBuffers, key)
					break
				}
			}
		}
		s.setProgressItem(*progress.Item, progress.Replaces)
		return
	case "assistant_delta":
		item, ok := s.progressItems[progress.MessageID]
		if !ok {
			for _, existing := range s.Snapshot.Transcript {
				if existing.ID == progress.MessageID {
					item = existing
					ok = true
					break
				}
			}
		}
		if !ok || item.Role != "assistant" {
			return
		}
		if progress.ContentIndex < 0 || progress.ContentIndex >= len(item.Content) {
			return
		}
		parts := make([]gateway.ContentPart, len(item.Content))
		copy(parts, item.Content)
		part := parts[progress.ContentIndex]
		switch {
		case progress.Kind == "text" && part.Type == "text":
			part.Text += progress.Delta
		case progress.Kind == "thinking" && part.Type == "thinking":
			part.Thinking += progress.Delta
		case progress.Kind == "toolCall" && part.Type == "toolCall":
			key := progress.MessageID + ":" + itoa(progress.ContentIndex)
			existing, found := s.toolCallBuffers[key]
			if !found && len(part.Input) > 0 {
				var str string
				if json.Unmarshal(part.Input, &str) == nil {
					existing = str
				}
			}
			buf := existing + progress.Delta
			s.toolCallBuffers[key] = buf
			part.Input = parsePartialJSON(buf)
		default:
			return
		}
		parts[progress.ContentIndex] = part
		item.Content = parts
		s.setProgressItem(item, "")
	}
}

func (s *TranscriptState) ReplacedFrom(id string) string {
	for old, next := range s.replacedIDs {
		if next == id {
			return old
		}
	}
	return ""
}

func (s *TranscriptState) persistedItems() []gateway.TranscriptItem {
	result, _ := s.mergeItems(0)
	return result
}

func (s *TranscriptState) mergeItems(extra int) ([]gateway.TranscriptItem, map[string]int) {
	total := len(s.history) + len(s.Snapshot.Transcript) + len(s.progressOrder) + extra
	result := make([]gateway.TranscriptItem, 0, total)
	indexByID := make(map[string]int, total)
	upsert := func(item gateway.TranscriptItem) {
		if targetID, ok := s.replacedIDs[item.ID]; ok {
			if updated, found := s.progressItems[targetID]; found {
				item = updated
			}
		} else if updated, found := s.progressItems[item.ID]; found {
			item = updated
		}
		if idx, exists := indexByID[item.ID]; exists {
			result[idx] = item
			return
		}
		indexByID[item.ID] = len(result)
		result = append(result, item)
	}
	for _, item := range s.history {
		upsert(item)
	}
	for _, item := range s.Snapshot.Transcript {
		upsert(item)
	}
	for _, id := range s.progressOrder {
		if item, ok := s.progressItems[id]; ok {
			upsert(item)
		}
	}
	return result, indexByID
}

func (s *TranscriptState) Items() []gateway.TranscriptItem {
	result, indexByID := s.mergeItems(len(s.Snapshot.Notices))
	for _, notice := range s.Snapshot.Notices {
		if _, exists := indexByID[notice.ID]; exists {
			continue
		}
		insertAt := len(result)
		if notice.Timestamp > 0 {
			for i, existing := range result {
				if existing.Timestamp > 0 && existing.Timestamp > notice.Timestamp {
					insertAt = i
					break
				}
			}
		}
		result = append(result, gateway.TranscriptItem{})
		copy(result[insertAt+1:], result[insertAt:])
		result[insertAt] = notice
		indexByID[notice.ID] = insertAt
	}
	return result
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
