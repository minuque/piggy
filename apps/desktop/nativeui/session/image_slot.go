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
	State  ImageSlotState
	Files  []string
	Source *ToolCallEntry
	Err    string
}

type openImageJob struct {
	id   string
	slot *ImageSlot
}

func SameImageSlots(a, b []*ImageSlot) bool {
	return slices.EqualFunc(a, b, func(x, y *ImageSlot) bool {
		return x.Key == y.Key && x.State == y.State && x.Source == y.Source && x.Err == y.Err && slices.Equal(x.Files, y.Files)
	})
}

func (b *rowBuilder) trackImages(entry *ToolCallEntry) {
	call := entry.ImageCall
	if call == nil {
		return
	}
	made := 0
	add := func(state ImageSlotState) *ImageSlot {
		slot := &ImageSlot{Key: entry.CallID + ":" + strconv.Itoa(made), State: state}
		made++
		b.images = append(b.images, slot)
		return slot
	}
	known := func(id string) bool {
		return slices.ContainsFunc(b.imageJobs, func(job openImageJob) bool { return job.id == id })
	}
	fresh := call.Makes || slices.ContainsFunc(call.Polls, func(id string) bool { return !known(id) })
	if entry.Running {
		if fresh {
			add(ImageSlotWaiting)
		}
		return
	}

	var settled []*ImageSlot
	b.imageJobs = slices.DeleteFunc(b.imageJobs, func(job openImageJob) bool {
		waiting := slices.ContainsFunc(call.Pending, func(p ImageJob) bool { return p.ID == job.id })
		if waiting || !slices.Contains(call.Polls, job.id) {
			return false
		}
		if job.slot != nil {
			job.slot.State = ImageSlotHidden
			settled = append(settled, job.slot)
		}
		return true
	})
	for _, job := range call.Pending {
		if known(job.ID) {
			continue
		}
		open := openImageJob{id: job.ID}
		if !job.Video {
			open.slot = add(ImageSlotWaiting)
		}
		b.imageJobs = append(b.imageJobs, open)
	}

	state := ImageSlotHidden
	switch {
	case len(call.Files) > 0 || call.Inline:
		state = ImageSlotReady
	case call.Err != "":
		state = ImageSlotFailed
	}
	if state == ImageSlotHidden || len(settled) == 0 && !fresh {
		return
	}
	var slot *ImageSlot
	if len(settled) > 0 {
		slot = settled[0]
		slot.State = state
	} else {
		slot = add(state)
	}
	slot.Files, slot.Source, slot.Err = call.Files, entry, call.Err
}

func (b *rowBuilder) dropImageJobs() {
	for _, job := range b.imageJobs {
		if job.slot != nil {
			job.slot.State = ImageSlotHidden
		}
	}
	b.imageJobs = nil
}
