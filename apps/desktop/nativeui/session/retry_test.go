package session

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const retry429 = "429: {\"message\":\"Provider returned error\",\"code\":429,\"metadata\":{\"raw\":\"meta/x:free rate limited\"}}"

func retryUser(id string, ts int64) gateway.TranscriptItem {
	return gateway.TranscriptItem{ID: id, Role: "user", Timestamp: ts, Content: []gateway.ContentPart{{Type: "text", Text: "继续"}}}
}

func retryErr(id string, ts int64, msg string) gateway.TranscriptItem {
	return gateway.TranscriptItem{ID: id, Role: "assistant", Status: "error", StopReason: "error", ErrorMessage: msg, Timestamp: ts}
}

func retryOK(id string, ts int64, text string) gateway.TranscriptItem {
	return gateway.TranscriptItem{ID: id, Role: "assistant", Timestamp: ts, Content: []gateway.ContentPart{{Type: "text", Text: text}}}
}

func retryRows(t *testing.T, items []gateway.TranscriptItem, retrying bool) []TimelineRow {
	t.Helper()
	rows := BuildTimelineRows(items, nil, nil, false, false, retrying)
	for _, r := range rows {
		if r.Role == "assistant" && r.IsError {
			t.Fatalf("error assistant row leaked into timeline: %+v", rows)
		}
	}
	return rows
}

func findRetryRow(rows []TimelineRow) *TimelineRow {
	for i := range rows {
		if rows[i].Role == "retry" {
			return &rows[i]
		}
	}
	return nil
}

func TestRetryArcs(t *testing.T) {
	const auth401 = "401: {\"message\":\"invalid x-api-key\",\"code\":401}"
	tool := []gateway.TranscriptItem{
		{ID: "a0", Role: "assistant", Timestamp: 1100, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: json.RawMessage(`{"command":"ls"}`)}}},
		{ID: "t1", Role: "tool", ToolCallID: "c1", ToolName: "bash", Timestamp: 1200, Content: []gateway.ContentPart{{Type: "text", Text: "ok"}}},
	}
	cases := []struct {
		name     string
		items    []gateway.TranscriptItem
		retrying bool
		kind     string
		count    int
		detail   string
	}{
		{name: "recovered", items: []gateway.TranscriptItem{retryErr("a1", 2000, retry429), retryErr("a2", 3000, retry429), retryOK("a3", 4000, "完成")}, kind: "retry_recovered", count: 2, detail: "429"},
		{name: "exhausted", items: []gateway.TranscriptItem{retryErr("a1", 2000, retry429), retryErr("a2", 3000, retry429), retryErr("a3", 4000, retry429)}, kind: "retry_failed", count: 3, detail: "429"},
		{name: "direct error", items: []gateway.TranscriptItem{retryErr("a1", 2000, auth401)}, kind: "retry_failed", count: 1, detail: "401"},
		{name: "hidden while retrying", items: []gateway.TranscriptItem{retryErr("a1", 2000, retry429), retryErr("a2", 3000, retry429)}, retrying: true},
		{name: "recovered after tool success", items: append(tool, retryErr("a2", 4000, retry429), retryOK("a3", 5000, "继续完成")), kind: "retry_recovered", count: 1, detail: "429"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows := retryRows(t, append([]gateway.TranscriptItem{retryUser("u1", 1000)}, c.items...), c.retrying)
			row := findRetryRow(rows)
			if c.kind == "" {
				if row != nil {
					t.Fatalf("trailing arc must stay hidden, got %+v", *row)
				}
				return
			}
			if row == nil || row.EventKind != c.kind || row.Count != c.count || !strings.Contains(row.EventDetail, c.detail) || strings.Contains(row.EventDetail, "{") {
				t.Fatalf("rows = %+v", rows)
			}
		})
	}
}

func TestSystemNoticeMerging(t *testing.T) {
	notice := func(id string, ts int64, msg string) gateway.TranscriptItem {
		return gateway.TranscriptItem{
			ID:        id,
			Role:      "system",
			Timestamp: ts,
			Event:     &gateway.SystemEvent{Kind: "extension_notice", Level: "error", Message: msg},
		}
	}
	rows := BuildTimelineRows([]gateway.TranscriptItem{
		retryUser("u1", 1000),
		notice("e1", 2000, "钩子崩溃一"),
		notice("e2", 3000, "钩子崩溃二"),
		retryOK("a1", 4000, "完成"),
		notice("e3", 5000, "钩子崩溃三"),
	}, nil, nil, false, false, false)
	var alerts []TimelineRow
	for _, r := range rows {
		if r.Role == "alert" {
			alerts = append(alerts, r)
		}
	}
	if len(alerts) != 2 {
		t.Fatalf("expected 2 alert groups, got %+v", alerts)
	}
	if alerts[0].Count != 2 || !strings.Contains(alerts[0].EventBody, "钩子崩溃一") || !strings.Contains(alerts[0].EventBody, "钩子崩溃二") {
		t.Fatalf("unexpected merged alert: %+v", alerts[0])
	}
	if alerts[1].Count != 0 {
		t.Fatalf("alert after success must stay separate: %+v", alerts[1])
	}
}

func TestSummarizeModelError(t *testing.T) {
	if got := SummarizeModelError(retry429); !strings.Contains(got, "429") || strings.Contains(got, "{") {
		t.Fatalf("unexpected 429 summary: %q", got)
	}
	if got := SummarizeModelError("400: {\"message\":\"max_tokens too large\",\"code\":400}"); !strings.Contains(got, "max_tokens too large") {
		t.Fatalf("unexpected 400 summary: %q", got)
	}
	if got := SummarizeModelError("plain failure"); got != "plain failure" {
		t.Fatalf("unexpected plain summary: %q", got)
	}
}
