package session

import (
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const MaxPromptHistory = 50

type StagedAttachment struct {
	ID       string
	Name     string
	MimeType string
	Size     int
}

type PendingPrompt struct {
	ID              string
	Text            string
	AttachmentBatch string
	Attachments     []StagedAttachment
}

type Bucket struct {
	ID                string
	Draft             string
	PromptHistory     []string
	HistoryCursor     int
	HistorySavedDraft string
	AttachmentBatch   string
	Attachments       []StagedAttachment
	Pasted            []string
	QueuedPrompts     []PendingPrompt
	EditingQueueID    string
	DraftModel        gateway.ModelRef
	DraftThinking     string

	Transcript       *TranscriptState
	History          []gateway.TranscriptItem
	DiskItems        []gateway.TranscriptItem
	Timings          []gateway.TurnTiming
	FileVersion      string
	HasMore          bool
	ExternalTurn     bool
	HistoryReady     bool
	HistoryFailed    bool
	HistoryError     string
	HistoryReqSeq    int
	Attached         bool
	LiveRunning      bool
	RunningStartedAt int64
	ReturnedAt       int64
	ContextUsage     *gateway.ContextUsageEstimate
	ExtStatus        map[string]string
	ExtWidgets       map[string][]string
	ExpandedTools    map[string]bool
	ExpandedThink    map[string]bool
	ToolStartedAt    map[string]int64
	FullToolOutputs  map[string]gateway.TranscriptItem
}

func NewBucket(id string) *Bucket {
	return &Bucket{
		ID:              id,
		HistoryCursor:   -1,
		ExtStatus:       make(map[string]string),
		ExtWidgets:      make(map[string][]string),
		ExpandedTools:   make(map[string]bool),
		ExpandedThink:   make(map[string]bool),
		ToolStartedAt:   make(map[string]int64),
		FullToolOutputs: make(map[string]gateway.TranscriptItem),
	}
}

func (b *Bucket) Items() []gateway.TranscriptItem {
	if b == nil {
		return nil
	}
	if b.Transcript != nil {
		return b.Transcript.Items()
	}
	return b.History
}

func (b *Bucket) Phase() string {
	if b == nil || b.Transcript == nil || b.Transcript.Snapshot.Phase == "" {
		return "idle"
	}
	return b.Transcript.Snapshot.Phase
}

func SnapshotIsRunning(snap gateway.SessionSnapshot) bool {
	if snap.Phase != "" && snap.Phase != "idle" {
		return true
	}
	for _, task := range snap.Tasks {
		if task.Status == "running" || task.Status == "queued" {
			return true
		}
	}
	return false
}

func (b *Bucket) ShouldStayAttached() bool {
	if b == nil {
		return false
	}
	return b.LiveRunning || len(b.QueuedPrompts) > 0
}

func (b *Bucket) RecordToolStarts(items []gateway.TranscriptItem) {
	now := time.Now().UnixMilli()
	for _, item := range items {
		if item.Role == "tool" && item.Status == "running" && item.ToolCallID != "" {
			if _, ok := b.ToolStartedAt[item.ToolCallID]; !ok {
				started := item.Timestamp
				if started <= 0 {
					started = now
				}
				b.ToolStartedAt[item.ToolCallID] = started
			}
		}
	}
}

func (b *Bucket) RecordToolStartFromProgress(p gateway.TranscriptProgress) {
	if p.Item == nil {
		return
	}
	b.RecordToolStarts([]gateway.TranscriptItem{*p.Item})
}
