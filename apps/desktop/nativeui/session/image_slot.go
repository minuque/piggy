package session

import (
	"slices"
	"strconv"
)

type ImageSlotState int

const (
	ImageSlotHidden ImageSlotState = iota
	ImageSlotWaiting
	ImageSlotReady
	ImageSlotFailed
)

type ImageSlot struct {
	Key    string
	Kind   MediaKind
	State  ImageSlotState
	Start  int64
	Files  []string
	Source *ToolCallEntry
	Err    string
	Redraw bool
}

type openImageJob struct {
	id   string
	slot *ImageSlot
}

func SameImageSlots(a, b []*ImageSlot) bool {
	return slices.EqualFunc(a, b, func(x, y *ImageSlot) bool {
		return x.Key == y.Key && x.Kind == y.Kind && x.State == y.State && x.Start == y.Start && x.Source == y.Source && x.Err == y.Err && x.Redraw == y.Redraw && slices.Equal(x.Files, y.Files)
	})
}

func (b *rowBuilder) trackImages(entry *ToolCallEntry) {
	call := entry.ImageCall
	if call == nil {
		return
	}
	made := 0
	start := b.startedAt(entry)
	add := func(kind MediaKind, state ImageSlotState) *ImageSlot {
		slot := &ImageSlot{Key: entry.CallID + ":" + strconv.Itoa(made), Kind: kind, State: state, Start: start}
		made++
		b.images = append(b.images, slot)
		return slot
	}
	known := func(id string) bool {
		return slices.ContainsFunc(b.imageJobs, func(job openImageJob) bool { return job.id == id })
	}
	kinds := slices.Clone(call.Makes)
	for _, poll := range call.Polls {
		if !known(poll.ID) && !slices.Contains(kinds, poll.Kind) {
			kinds = append(kinds, poll.Kind)
		}
	}
	if entry.Running {
		for _, kind := range kinds {
			add(kind, ImageSlotWaiting)
		}
		return
	}

	var settled []*ImageSlot
	b.imageJobs = slices.DeleteFunc(b.imageJobs, func(job openImageJob) bool {
		waiting := slices.ContainsFunc(call.Pending, func(p ImageJob) bool { return p.ID == job.id })
		polled := slices.ContainsFunc(call.Polls, func(p ImageJob) bool { return p.ID == job.id })
		if waiting || !polled {
			return false
		}
		job.slot.State = ImageSlotHidden
		settled = append(settled, job.slot)
		return true
	})
	for _, job := range call.Pending {
		if known(job.ID) {
			continue
		}
		b.imageJobs = append(b.imageJobs, openImageJob{id: job.ID, slot: add(job.Kind, ImageSlotWaiting)})
	}

	state := ImageSlotHidden
	switch {
	case len(call.Files) > 0 || call.Inline:
		state = ImageSlotReady
	case call.Err != "":
		state = ImageSlotFailed
	}
	if state != ImageSlotHidden && (len(settled) > 0 || len(kinds) > 0) {
		var slot *ImageSlot
		if len(settled) > 0 {
			slot = settled[0]
			slot.State = state
		} else {
			slot = add(kinds[0], state)
		}
		slot.Files, slot.Source, slot.Err = call.Files, entry, call.Err
	}
	for _, failure := range call.Failed {
		slot := add(failure.Kind, ImageSlotFailed)
		slot.Source, slot.Err = entry, failure.Err
	}
}

func (b *rowBuilder) dropImageJobs() {
	for _, job := range b.imageJobs {
		job.slot.State = ImageSlotHidden
	}
	b.imageJobs = nil
}
