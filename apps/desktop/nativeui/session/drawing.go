package session

import (
	"bytes"
	"encoding/json"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type DrawingStage int

const (
	DrawingNone DrawingStage = iota
	DrawingActive
	DrawingRefused
	DrawingSettled
)

const drawingJob = "\x00drawing"

var svgElementMark = []byte(`"type":"svg"`)

func drawingStageOf(entry *ToolCallEntry) DrawingStage {
	if !bytes.Contains(entry.Input, svgElementMark) {
		return DrawingNone
	}
	var details gateway.GenuiDetails
	switch {
	case entry.Genui != nil || entry.IsError:
		return DrawingSettled
	case entry.Running:
		return DrawingActive
	case json.Unmarshal(entry.Details, &details) == nil && details.Redraw:
		return DrawingRefused
	}
	return DrawingSettled
}

func (b *rowBuilder) trackDrawing(entry *ToolCallEntry) {
	at := -1
	for i, job := range b.imageJobs {
		if job.id == drawingJob {
			at = i
		}
	}
	if entry.Drawing != DrawingActive && entry.Drawing != DrawingRefused {
		undecided := entry.Running && (entry.ToolName == gateway.RenderUIToolName || entry.ToolName == gateway.AskWithUIToolName)
		if at >= 0 && !undecided {
			b.imageJobs[at].slot.State = ImageSlotHidden
			b.imageJobs = append(b.imageJobs[:at], b.imageJobs[at+1:]...)
		}
		return
	}
	if at < 0 {
		slot := &ImageSlot{Key: entry.CallID + ":drawing", Kind: MediaDrawing, State: ImageSlotWaiting, Start: b.startedAt(entry)}
		b.images = append(b.images, slot)
		at = len(b.imageJobs)
		b.imageJobs = append(b.imageJobs, openImageJob{id: drawingJob, slot: slot})
	}
	if entry.Drawing == DrawingRefused {
		b.imageJobs[at].slot.Redraw = true
	}
}
