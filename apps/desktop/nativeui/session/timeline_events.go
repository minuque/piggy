package session

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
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

func formatModelLabel(m *gateway.ModelRef) string {
	if m == nil {
		return ""
	}
	if m.Provider != "" && m.ID != "" {
		return m.Provider + "/" + m.ID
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
		prev := formatModelLabel(parsePreviousModel(ev.Previous))
		row.Role = "event"
		row.EventTitle = "切换模型"
		if prev != "" && prev != cur {
			row.EventDetail = prev + " → " + cur
		} else {
			row.EventDetail = cur
		}
		return row, true

	case "thinking_level_change":
		cur := strings.TrimSpace(ev.ThinkingLevel)
		if cur == "" {
			return TimelineRow{}, false
		}
		prev := parsePreviousString(ev.Previous)
		row.Role = "event"
		row.EventTitle = "思考档位"
		if prev != "" && prev != cur {
			row.EventDetail = prev + " → " + cur
		} else {
			row.EventDetail = cur
		}
		return row, true

	case "compaction":
		row.Role = "event"
		row.EventTitle = "已压缩上下文"
		row.EventDetail = formatTokenCountShort(ev.TokensBefore)
		row.EventBody = strings.TrimSpace(ev.Summary)
		return row, true

	case "branch_summary":
		row.Role = "event"
		row.EventTitle = "分支摘要"
		row.EventBody = strings.TrimSpace(ev.Summary)
		if row.EventBody != "" {
			row.EventDetail = FirstLine(row.EventBody)
		}
		return row, true

	case "compaction_failed":
		row.Role = "event"
		row.EventLevel = "error"
		row.EventTitle = "压缩上下文失败"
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
		if level != "warning" && level != "error" {
			level = "warning"
		}
		row.Role = "alert"
		row.EventLevel = level
		row.EventTitle = "扩展通知"
		if level == "error" {
			row.EventTitle = "扩展错误"
		}
		row.EventDetail = FirstLine(msg)
		row.EventBody = msg
		return row, true

	case "extension_message":
		body := strings.TrimSpace(JoinTextParts(ev.Content))
		imgs := collectImages(ev.Content)
		if body == "" && len(imgs) == 0 && strings.TrimSpace(ev.CustomType) == "" {
			return TimelineRow{}, false
		}
		title := strings.TrimSpace(ev.CustomType)
		if title == "" {
			title = "扩展消息"
		}
		row.Role = "extension"
		row.EventTitle = title
		if body != "" {
			row.EventDetail = FirstLine(body)
		} else if len(imgs) > 0 {
			row.EventDetail = fmt.Sprintf("%d 张图片", len(imgs))
		}
		row.EventBody = body
		row.Images = imgs
		return row, true
	}
	return TimelineRow{}, false
}

func appendSystemRow(rows []TimelineRow, next TimelineRow) []TimelineRow {
	if len(rows) > 0 && next.Role == "event" && (next.EventKind == "model_change" || next.EventKind == "thinking_level_change") {
		last := &rows[len(rows)-1]
		if last.Role == "event" && (last.EventKind == "model_change" || last.EventKind == "thinking_level_change") && last.EventKind != next.EventKind && last.EventBody == "" {
			last.EventKind = "setting_change"
			last.EventDetail = strings.TrimSpace(last.EventTitle+" "+last.EventDetail) + " · " + strings.TrimSpace(next.EventTitle+" "+next.EventDetail)
			last.EventTitle = ""
			last.Timestamp = next.Timestamp
			return rows
		}
	}
	return append(rows, next)
}
