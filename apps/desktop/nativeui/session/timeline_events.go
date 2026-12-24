package session

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func formatTokenCountShort(n int) string {
	if n <= 0 {
		return ""
	}
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM tokens", float64(n)/1_000_000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fk tokens", float64(n)/1000)
	}
	return fmt.Sprintf("%d tokens", n)
}

func cloneModelRef(m *gateway.ModelRef) *gateway.ModelRef {
	if m == nil {
		return nil
	}
	cp := *m
	return &cp
}

func sameModelRef(a, b *gateway.ModelRef) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Provider == b.Provider && a.ID == b.ID
}

func formatModelLabel(m *gateway.ModelRef) string {
	if m == nil {
		return ""
	}
	if m.ID != "" {
		return m.ID
	}
	return m.Provider
}

func parsePreviousModel(raw json.RawMessage) *gateway.ModelRef {
	if len(raw) == 0 {
		return nil
	}
	var m gateway.ModelRef
	if json.Unmarshal(raw, &m) == nil && (m.Provider != "" || m.ID != "") {
		return &m
	}
	return nil
}

func parsePreviousString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	return ""
}

func collectImages(parts []gateway.ContentPart) []gateway.ContentPart {
	var imgs []gateway.ContentPart
	for _, p := range parts {
		if p.Type == "image" && p.Data != "" {
			imgs = append(imgs, p)
		}
	}
	return imgs
}

func buildSystemTimelineRow(it gateway.TranscriptItem) (TimelineRow, bool) {
	ev := it.Event
	if ev == nil {
		return TimelineRow{}, false
	}
	itemCopy := it
	row := TimelineRow{
		ID:        it.ID,
		Item:      &itemCopy,
		EventKind: ev.Kind,
		Timestamp: it.Timestamp,
	}
	switch ev.Kind {
	case "model_change":
		cur := formatModelLabel(ev.Model)
		if cur == "" {
			return TimelineRow{}, false
		}
		prevRef := parsePreviousModel(ev.Previous)
		prev := formatModelLabel(prevRef)
		row.Role = "event"
		row.EventTitle = locales.EventModelChange()
		if prev != "" && prev != cur {
			row.EventDetail = prev + " → " + cur
		} else {
			row.EventDetail = cur
		}
		row.ModelSwitch = &ModelSwitchEvent{
			From: ModelSetting{Model: prevRef},
			To:   ModelSetting{Model: cloneModelRef(ev.Model)},
		}
		return row, true

	case "thinking_level_change":
		cur := strings.TrimSpace(ev.ThinkingLevel)
		if cur == "" {
			return TimelineRow{}, false
		}
		prev := parsePreviousString(ev.Previous)
		row.Role = "event"
		row.EventTitle = locales.EventThinking()
		if prev != "" && prev != cur {
			row.EventDetail = prev + " → " + cur
		} else {
			row.EventDetail = cur
		}
		row.ModelSwitch = &ModelSwitchEvent{
			From: ModelSetting{Model: cloneModelRef(ev.Model), ThinkingLevel: prev},
			To:   ModelSetting{Model: cloneModelRef(ev.Model), ThinkingLevel: cur},
		}
		return row, true

	case "compaction":
		row.Role = "event"
		row.EventTitle = locales.EventCompacted()
		row.EventDetail = formatTokenCountShort(ev.TokensBefore)
		row.EventBody = strings.TrimSpace(ev.Summary)
		return row, true

	case "context_handoff":
		row.Role = "event"
		row.EventTitle = locales.EventContextHandoff()
		row.EventDetail = formatTokenCountShort(ev.TokensBefore)
		row.EventBody = strings.TrimSpace(ev.Summary)
		return row, true

	case "branch_summary":
		row.Role = "event"
		row.EventTitle = locales.EventBranchSummary()
		row.EventBody = strings.TrimSpace(ev.Summary)
		if row.EventBody != "" {
			row.EventDetail = FirstLine(row.EventBody)
		}
		return row, true

	case "compaction_failed":
		row.Role = "event"
		row.EventLevel = "error"
		row.EventTitle = locales.EventCompactFailed()
		row.EventBody = strings.TrimSpace(ev.ErrorMessage)
		if row.EventBody != "" {
			row.EventDetail = FirstLine(row.EventBody)
		}
		return row, true

	case "queued_send_failed":
		row.Role = "event"
		row.EventLevel = "error"
		row.EventTitle = locales.EventQueuedSendFailed()
		row.EventBody = strings.TrimSpace(ev.ErrorMessage)
		if row.EventBody != "" {
			row.EventDetail = FirstLine(row.EventBody)
		}
		return row, true

	case "extension_notice":
		msg := strings.TrimSpace(ev.Message)
		if msg == "" {
			return TimelineRow{}, false
		}
		level := ev.Level
		if level != "info" && level != "warning" && level != "error" {
			level = "info"
		}
		row.Role = "extension"
		if level != "info" {
			row.Role = "alert"
		}
		row.EventKind = "extension_notice"
		row.EventLevel = level
		row.EventTitle = locales.EventExtNotice()
		if level == "error" {
			row.EventTitle = locales.EventExtError()
		}
		row.EventDetail = FirstLine(msg)
		row.EventBody = msg
		return row, true

	case "command":
		cmd := strings.TrimSpace(ev.Command)
		if cmd == "" {
			return TimelineRow{}, false
		}
		row.Role = "event"
		row.EventKind = "command"
		row.EventTitle = cmd
		return row, true

	case "extension_message":
		if ev.CustomType == SubagentCustomType {
			describeSubagentMessage(&row, ev)
			return row, true
		}
		if ev.CustomType == PeerCustomType {
			describePeerMessage(&row, ev)
			return row, true
		}
		if ev.CustomType == DispatchCustomType {
			describeDispatchReport(&row, ev)
			return row, true
		}
		body := strings.TrimSpace(JoinTextParts(ev.Content))
		imgs := collectImages(ev.Content)
		if ev.Card == nil && body == "" && len(imgs) == 0 && strings.TrimSpace(ev.CustomType) == "" {
			return TimelineRow{}, false
		}
		title := strings.TrimSpace(ev.CustomType)
		if title == "" && ev.Card != nil {
			title = strings.TrimSpace(ev.Card.Title)
		}
		if title == "" {
			title = locales.EventExtMessage()
		}
		row.Role = "extension"
		row.EventTitle = title
		if body != "" {
			row.EventDetail = FirstLine(body)
		} else if len(imgs) > 0 {
			row.EventDetail = locales.EventImages(len(imgs))
		}
		row.EventBody = body
		row.Images = imgs
		row.ExtCard = ev.Card
		return row, true
	}
	return TimelineRow{}, false
}

func isModelSwitchRow(row TimelineRow) bool {
	return row.Role == "event" && row.EventBody == "" && row.ModelSwitch != nil
}

func appendSystemRow(rows []TimelineRow, next TimelineRow) []TimelineRow {
	if len(rows) > 0 && isModelSwitchRow(next) && isModelSwitchRow(rows[len(rows)-1]) {
		last := &rows[len(rows)-1]
		if last.EventKind == "thinking_level_change" && next.EventKind == "model_change" {
			*last = next
			return rows
		}
		prev := last.ModelSwitch
		cur := next.ModelSwitch
		merged := ModelSwitchEvent{
			From: prev.From,
			To:   prev.To,
		}
		if next.EventKind == "model_change" {
			if prev.From.Model != nil {
				merged.From.Model = prev.From.Model
			}
			if cur.To.Model != nil {
				merged.To.Model = cur.To.Model
			}
		} else {
			if cur.From.ThinkingLevel != "" && merged.From.ThinkingLevel == "" {
				merged.From.ThinkingLevel = cur.From.ThinkingLevel
			}
			if cur.To.ThinkingLevel != "" {
				merged.To.ThinkingLevel = cur.To.ThinkingLevel
			}
		}
		if last.EventKind == "thinking_level_change" && next.EventKind == "thinking_level_change" {
			merged.From = prev.From
			merged.To = cur.To
		}
		modelChanged := merged.From.Model != nil && merged.To.Model != nil && !sameModelRef(merged.From.Model, merged.To.Model)
		thinkingChanged := merged.From.ThinkingLevel != "" && merged.To.ThinkingLevel != "" && merged.From.ThinkingLevel != merged.To.ThinkingLevel
		if !modelChanged && !thinkingChanged {
			return rows[:len(rows)-1]
		}
		if last.EventKind == "thinking_level_change" && next.EventKind == "thinking_level_change" {
			last.EventKind = "thinking_level_change"
		} else {
			last.EventKind = "setting_change"
		}
		last.ModelSwitch = &merged
		last.EventDetail = strings.TrimSpace(last.EventTitle+" "+last.EventDetail) + " · " + strings.TrimSpace(next.EventTitle+" "+next.EventDetail)
		last.EventTitle = ""
		last.Timestamp = next.Timestamp
		return rows
	}
	if len(rows) > 0 {
		last := &rows[len(rows)-1]
		if mergeableNoticeRow(*last) && sameNoticeRow(*last, next) {
			last.Count = noticeCount(*last) + 1
			if next.EventBody != "" {
				if last.EventBody != "" {
					last.EventBody += "\n\n"
				}
				last.EventBody += next.EventBody
			}
			last.Timestamp = next.Timestamp
			return rows
		}
	}
	return append(rows, next)
}

func noticeCount(row TimelineRow) int {
	if row.Count > 0 {
		return row.Count
	}
	return 1
}

func mergeableNoticeRow(row TimelineRow) bool {
	if row.Role == "alert" {
		return true
	}
	return row.Role == "event" && row.EventLevel == "error"
}

func sameNoticeRow(a, b TimelineRow) bool {
	return a.Role == b.Role && a.EventKind == b.EventKind && a.EventLevel == b.EventLevel && a.EventTitle == b.EventTitle
}

func filterThinkingOnlySwitches(rows []TimelineRow) []TimelineRow {
	out := rows[:0]
	for _, r := range rows {
		if r.Role == "event" && r.ModelSwitch != nil {
			ms := r.ModelSwitch
			modelChanged := ms.From.Model != nil && ms.To.Model != nil && !sameModelRef(ms.From.Model, ms.To.Model)
			if r.EventKind == "thinking_level_change" || (r.EventKind == "setting_change" && !modelChanged) {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}
