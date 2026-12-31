package transcript

import (
	"slices"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func (sl *RowSlot) update(r session.TimelineRow) {
	sl.live = r.Live || r.Streaming
	sl.Text.Set(r.Text)
	sl.Done.Set(!r.Streaming)
	sl.Streaming.Set(r.Streaming)
	sl.LastInTurn.Set(r.LastInTurn)
	sl.TurnStartAt.Set(r.TurnStartAt)
	sl.IsError.Set(r.IsError)
	sl.Aborted.Set(r.Aborted)
	sl.ErrorMessage.Set(r.ErrorMessage)
	switch r.Role {
	case "tools":
		if !sameToolsRow(sl.Row.Peek(), r) {
			sl.Row.Set(r)
		}
	case "user":
		cur := sl.Row.Peek()
		if cur.Text != r.Text || len(cur.Images) != len(r.Images) || cur.Timestamp != r.Timestamp {
			sl.Row.Set(r)
		}
	case "event", "alert", "extension", "retry":
		cur := sl.Row.Peek()
		if cur.EventKind != r.EventKind ||
			cur.EventLevel != r.EventLevel ||
			cur.EventTitle != r.EventTitle ||
			cur.EventDetail != r.EventDetail ||
			cur.EventBody != r.EventBody ||
			cur.Count != r.Count ||
			!slices.Equal(cur.Attempts, r.Attempts) ||
			len(cur.Images) != len(r.Images) ||
			!modelSwitchEqual(cur.ModelSwitch, r.ModelSwitch) ||
			!piggyCardEqual(cur.ExtCard, r.ExtCard) {
			sl.Row.Set(r)
		}
	case "shell":
		cur := sl.Row.Peek()
		if shellRowChanged(cur.Item, r.Item) {
			sl.Row.Set(r)
		}
	case "task":
		cur := sl.Row.Peek()
		if taskRowChanged(cur.Item, r.Item) {
			sl.Row.Set(r)
		}
	case "genui":
		if !session.SameGenuiCard(sl.Row.Peek().Genui, r.Genui) {
			sl.Row.Set(r)
		}
	case "ask":
		cur := sl.Row.Peek()
		if askRowChanged(cur.AskLines, r.AskLines) || cur.AskDeclined != r.AskDeclined || !slices.Equal(cur.AskFiles, r.AskFiles) || len(cur.Images) != len(r.Images) {
			sl.Row.Set(r)
		}
	}
}

func sameToolsRow(a, b session.TimelineRow) bool {
	return a.SummaryLabel == b.SummaryLabel &&
		a.LiveStep == b.LiveStep &&
		a.ElapsedMs == b.ElapsedMs &&
		a.Added == b.Added &&
		a.Removed == b.Removed &&
		a.FailCount == b.FailCount &&
		a.Aborted == b.Aborted &&
		a.IsError == b.IsError &&
		a.Live == b.Live &&
		a.Timestamp == b.Timestamp &&
		a.TurnStartAt == b.TurnStartAt &&
		slices.Equal(a.Steps, b.Steps) &&
		session.SameImageSlots(a.ImageSlots, b.ImageSlots)
}

func modelSwitchEqual(a, b *session.ModelSwitchEvent) bool {
	if a == nil || b == nil {
		return a == b
	}
	return session.SameModelRef(a.From.Model, b.From.Model) &&
		session.SameModelRef(a.To.Model, b.To.Model) &&
		a.From.ThinkingLevel == b.From.ThinkingLevel &&
		a.To.ThinkingLevel == b.To.ThinkingLevel
}

func piggyCardEqual(a, b *gateway.PiggyUICard) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Version != b.Version || a.Kind != b.Kind || a.Title != b.Title ||
		a.Badge != b.Badge || a.Tone != b.Tone || a.Body != b.Body || a.Detail != b.Detail {
		return false
	}
	return slices.Equal(a.Items, b.Items) && slices.Equal(a.Files, b.Files)
}

func shellRowChanged(a, b *gateway.TranscriptItem) bool {
	return shellShapeChanged(a, b) || a != nil && a.Output != b.Output
}

func shellShapeChanged(a, b *gateway.TranscriptItem) bool {
	if a == nil || b == nil {
		return a != b
	}
	return a.ID != b.ID ||
		a.Command != b.Command ||
		(a.Output == "") != (b.Output == "") ||
		a.Status != b.Status ||
		a.Cancelled != b.Cancelled ||
		a.Truncated != b.Truncated ||
		a.ExcludeFromContext != b.ExcludeFromContext ||
		exitCodeOf(a) != exitCodeOf(b)
}

func exitCodeOf(it *gateway.TranscriptItem) int {
	if it.ExitCode == nil {
		return -1
	}
	return *it.ExitCode
}

func taskRowChanged(a, b *gateway.TranscriptItem) bool {
	if a == nil || b == nil || a.Task == nil || b.Task == nil {
		return (a != nil && a.Task != nil) != (b != nil && b.Task != nil)
	}
	ta, tb := a.Task, b.Task
	return ta.ID != tb.ID ||
		ta.Kind != tb.Kind ||
		ta.Status != tb.Status ||
		ta.Description != tb.Description ||
		ta.Command != tb.Command ||
		ta.Error != tb.Error ||
		ta.Summary != tb.Summary ||
		ta.Output != tb.Output ||
		ta.SessionID != tb.SessionID ||
		ta.StartedAt != tb.StartedAt ||
		ta.CompletedAt != tb.CompletedAt ||
		len(ta.Steps) != len(tb.Steps)
}

func askRowChanged(a, b []session.AskRecordLine) bool {
	if len(a) != len(b) {
		return true
	}
	for i := range a {
		if a[i].Question != b[i].Question || !slices.Equal(a[i].Picked, b[i].Picked) || a[i].Custom != b[i].Custom || !slices.Equal(a[i].Files, b[i].Files) || len(a[i].Images) != len(b[i].Images) {
			return true
		}
	}
	return false
}
