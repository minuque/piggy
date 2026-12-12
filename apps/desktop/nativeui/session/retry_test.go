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
	rows := BuildTimelineRows(items, nil, nil, nil, false, false, retrying)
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

func TestRetryArcRecoveredMergesAttempts(t *testing.T) {
	rows := retryRows(t, []gateway.TranscriptItem{
		retryUser("u1", 1000),
		retryErr("a1", 2000, retry429),
		retryErr("a2", 3000, retry429),
		retryOK("a3", 4000, "完成"),
	}, false)
	row := findRetryRow(rows)
	if row == nil {
		t.Fatalf("expected retry row, got %+v", rows)
	}
	if row.EventKind != "retry_recovered" || row.Count != 2 || len(row.Attempts) != 2 {
		t.Fatalf("unexpected recovered row: %+v", *row)
	}
	if !strings.Contains(row.EventTitle, "2") || !strings.Contains(row.EventDetail, "429") {
		t.Fatalf("unexpected recovered labels: title=%q detail=%q", row.EventTitle, row.EventDetail)
	}
	if strings.Contains(row.EventDetail, "{") {
		t.Fatalf("summary must not leak raw json: %q", row.EventDetail)
	}
}

func TestRetryArcExhaustedMergesAttempts(t *testing.T) {
	rows := retryRows(t, []gateway.TranscriptItem{
		retryUser("u1", 1000),
		retryErr("a1", 2000, retry429),
		retryErr("a2", 3000, retry429),
		retryErr("a3", 4000, retry429),
	}, false)
	row := findRetryRow(rows)
	if row == nil {
		t.Fatalf("expected retry row, got %+v", rows)
	}
	if row.EventKind != "retry_failed" || row.Count != 3 {
		t.Fatalf("unexpected failed row: %+v", *row)
	}
	if !strings.Contains(row.EventDetail, "429") {
		t.Fatalf("unexpected failed detail: %q", row.EventDetail)
	}
}

func TestRetryArcDirectErrorHasNoRetryCount(t *testing.T) {
	rows := retryRows(t, []gateway.TranscriptItem{
		retryUser("u1", 1000),
		retryErr("a1", 2000, "401: {\"message\":\"invalid x-api-key\",\"code\":401}"),
	}, false)
	row := findRetryRow(rows)
	if row == nil {
		t.Fatalf("expected retry row, got %+v", rows)
	}
	if row.EventKind != "retry_failed" || row.Count != 1 {
		t.Fatalf("unexpected direct row: %+v", *row)
	}
	if !strings.Contains(row.EventDetail, "401") || strings.Contains(row.EventTitle, "重试") {
		t.Fatalf("unexpected direct labels: title=%q detail=%q", row.EventTitle, row.EventDetail)
	}
}

func TestRetryArcSuppressedWhileRetrying(t *testing.T) {
	rows := retryRows(t, []gateway.TranscriptItem{
		retryUser("u1", 1000),
		retryErr("a1", 2000, retry429),
		retryErr("a2", 3000, retry429),
	}, true)
	if row := findRetryRow(rows); row != nil {
		t.Fatalf("trailing arc must stay hidden while retrying, got %+v", *row)
	}
}

func TestRetryArcAfterToolSuccessIsRecovered(t *testing.T) {
	rows := retryRows(t, []gateway.TranscriptItem{
		retryUser("u1", 1000),
		{
			ID:        "a1",
			Role:      "assistant",
			Timestamp: 2000,
			Content:   []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: json.RawMessage(`{"command":"ls"}`)}},
		},
		{ID: "t1", Role: "tool", ToolCallID: "c1", ToolName: "bash", Timestamp: 3000, Content: []gateway.ContentPart{{Type: "text", Text: "ok"}}},
		retryErr("a2", 4000, retry429),
		retryOK("a3", 5000, "继续完成"),
	}, false)
	row := findRetryRow(rows)
	if row == nil || row.EventKind != "retry_recovered" || row.Count != 1 {
		t.Fatalf("expected single recovered row after tool success, got %+v", rows)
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
	}, nil, nil, nil, false, false, false)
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
