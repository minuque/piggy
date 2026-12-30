package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

type piDraft struct {
	Text     *ui.Signal[string]
	Saved    *ui.Signal[bool]
	base     string
	sent     string
	seq      int
	inflight bool
	savedSeq int
}

func newPiDraft(server string) *piDraft {
	return &piDraft{Text: ui.NewSignal(server), Saved: ui.NewSignal(false), base: server}
}

func (d *piDraft) value() string {
	return strings.TrimSpace(d.Text.Peek())
}

func (d *piDraft) dirty() bool {
	return d.value() != strings.TrimSpace(d.base)
}

func (d *piDraft) load(server string) {
	if !d.inflight && !d.dirty() {
		d.Text.Set(server)
	}
	d.base = server
}

func (d *piDraft) changed() (string, bool) {
	value := d.value()
	if d.inflight {
		return value, value != d.sent
	}
	return value, d.dirty()
}

func (d *piDraft) claim() int {
	d.seq++
	d.sent, d.inflight = d.value(), true
	return d.seq
}

func (d *piDraft) submit() (int, bool) {
	if _, ok := d.changed(); !ok {
		return 0, false
	}
	return d.claim(), true
}

func (d *piDraft) done(seq int, ok bool) bool {
	if !d.inflight || d.seq != seq {
		return false
	}
	d.inflight = false
	if !ok || d.value() != d.sent {
		return false
	}
	d.Text.Set(d.base)
	return true
}
