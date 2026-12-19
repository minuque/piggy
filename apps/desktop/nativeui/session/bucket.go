package session

import (
	"fmt"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const MaxPromptHistory = 50

type pendingEcho struct {
	item           gateway.TranscriptItem
	text           string
	attachmentKeys []string
}

type StagedAttachment struct {
	Key      string
	ID       string
	Name     string
	MimeType string
	Size     int
	Owner    string
	Error    string
	Retrying bool
	Queued   bool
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
	DraftModel        gateway.ModelRef
	QueueEdit         *QueueEdit
	DraftThinking     string

	Transcript       *TranscriptState
	History          []gateway.TranscriptItem
	DiskItems        []gateway.TranscriptItem
	Timings          []gateway.TurnTiming
	FileVersion      string
	HasMore          bool
	HistoryStart     int
	LoadingOlder     bool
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
	ExtWidgets       []gateway.ExtensionUIWidget
	ExtTitle         string
	ExtWorking       string
	ExtOutdated      bool
	ExpandedTools    map[string]bool
	ExpandedThink    map[string]bool
	ToolStartedAt    map[string]int64
	FullToolOutputs  map[string]gateway.TranscriptItem
	PendingEchoes    []pendingEcho
	sentImages       []sentImages
	echoReplaced     map[string]string
	restoredRefs     map[string]savedAttachment
	lastViewed       int64
	waitingAsk       string
}

func NewBucket(id string) *Bucket {
	return &Bucket{
		ID:              id,
		HistoryCursor:   -1,
		ExtStatus:       make(map[string]string),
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
	var items []gateway.TranscriptItem
	if b.Transcript != nil {
		items = b.Transcript.Items()
	} else {
		items = b.History
	}
	if len(b.PendingEchoes) == 0 {
		return items
	}
	out := make([]gateway.TranscriptItem, 0, len(items)+len(b.PendingEchoes))
	out = append(out, items...)
	for _, e := range b.PendingEchoes {
		out = append(out, e.item)
	}
	return out
}

func (b *Bucket) dropOldestEcho() (pendingEcho, bool) {
	if len(b.PendingEchoes) == 0 {
		return pendingEcho{}, false
	}
	e := b.PendingEchoes[0]
	b.PendingEchoes = b.PendingEchoes[1:]
	return e, true
}

func (b *Bucket) noteEchoReplaced(realID, echoID string) {
	if b.echoReplaced == nil || len(b.echoReplaced) >= 16 {
		b.echoReplaced = make(map[string]string)
	}
	b.echoReplaced[realID] = echoID
}

func (b *Bucket) dropEchoByID(id string) {
	if id == "" {
		return
	}
	for i, e := range b.PendingEchoes {
		if e.item.ID == id {
			b.PendingEchoes = append(b.PendingEchoes[:i], b.PendingEchoes[i+1:]...)
			return
		}
	}
}

func (b *Bucket) dropEchoesInQueue(queue []gateway.QueuedMessage, keyOf func(id string) string) {
	if len(b.PendingEchoes) == 0 || len(queue) == 0 {
		return
	}
	used := make([]bool, len(queue))
	kept := make([]pendingEcho, 0, len(b.PendingEchoes))
	for _, e := range b.PendingEchoes {
		matched := false
		for i, q := range queue {
			if used[i] || q.Text != e.text || len(q.Attachments) != len(e.attachmentKeys) {
				continue
			}
			same := true
			for j, a := range q.Attachments {
				if keyOf(a.ID) != e.attachmentKeys[j] {
					same = false
					break
				}
			}
			if same {
				used[i] = true
				matched = true
				break
			}
		}
		if !matched {
			kept = append(kept, e)
		}
	}
	b.PendingEchoes = kept
}

func (b *Bucket) dropEchoesThrough(ts int64) {
	if ts <= 0 {
		return
	}
	kept := b.PendingEchoes[:0]
	for _, e := range b.PendingEchoes {
		if e.item.Timestamp > ts {
			kept = append(kept, e)
		}
	}
	b.PendingEchoes = kept
}

func (b *Bucket) historyKnown() string {
	if !b.HistoryReady {
		return ""
	}
	return b.FileVersion
}

func (b *Bucket) historyAnchor() string {
	if !b.HistoryReady || len(b.DiskItems) == 0 {
		return ""
	}
	last := b.DiskItems[len(b.DiskItems)-1]
	return fmt.Sprintf("%d:%s", b.HistoryStart+len(b.DiskItems), last.ID)
}

func (b *Bucket) olderAnchor() string {
	if !b.HasMore || len(b.DiskItems) == 0 {
		return ""
	}
	return fmt.Sprintf("%d:%s", b.HistoryStart, b.DiskItems[0].ID)
}

func (b *Bucket) prependHistory(page gateway.TranscriptPageResponse) {
	b.DiskItems = append(slices.Clone(page.Prepend), b.DiskItems...)
	b.History = append(slices.Clone(page.Prepend), b.History...)
	b.HistoryStart = page.Start
	b.HasMore = page.HasMore
	if len(page.Timings) > 0 {
		b.Timings = slices.Clone(page.Timings)
	}
	if b.Transcript != nil {
		b.Transcript.PrependHistory(page.Prepend)
	}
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
	return b.LiveRunning || (b.Transcript != nil && len(b.Transcript.Snapshot.Queue) > 0)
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
