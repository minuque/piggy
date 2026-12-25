package session

import (
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestReplyFooterShowsWhenTheTurnEnded(t *testing.T) {
	now := time.Date(2026, 3, 1, 9, 30, 0, 0, time.Local)
	for _, tc := range []struct {
		at   time.Time
		want string
	}{
		{now.Add(-time.Minute), "09:29"},
		{now.Add(-10 * time.Hour), locales.YesterdayAt("23:30")},
		{now.AddDate(0, 0, -2), "02-27 09:30"},
	} {
		if got := FormatClock(tc.at.UnixMilli(), now); got != tc.want {
			t.Errorf("FormatClock(%v) = %q, want %q", tc.at, got, tc.want)
		}
	}
	if got := FormatFullTime(now.UnixMilli()); got != "2026-03-01 09:30:00" {
		t.Errorf("full time = %q", got)
	}
	rows := BuildTimelineRows([]gateway.TranscriptItem{
		{ID: "a", Role: "assistant", Status: "complete", Timestamp: 1000, CompletedAt: 9000, Content: []gateway.ContentPart{{Type: "text", Text: "好"}}},
	}, nil, nil, false, false, false)
	if got := rows[0].EndedAt(); got != 9000 {
		t.Errorf("ended at %d, want 9000", got)
	}
}
