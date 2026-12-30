package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

type piDraft struct {
	Text     *ui.Signal[string]
	Saved    *ui.Signal[bool]
	base     string
	sent     *string
	savedSeq int
}

func newPiDraft(server string) *piDraft {
	return &piDraft{Text: ui.NewSignal(server), Saved: ui.NewSignal(false), base: server}
}

func (d *piDraft) dirty() bool {
	return strings.TrimSpace(d.Text.Peek()) != strings.TrimSpace(d.base)
}

func (d *piDraft) load(server string) {
	if d.sent == nil && !d.dirty() {
		d.Text.Set(server)
	}
	d.base = server
}

func (d *piDraft) submit() (string, bool) {
	value := strings.TrimSpace(d.Text.Peek())
	if d.sent != nil {
		if value == *d.sent {
			return "", false
		}
	} else if !d.dirty() {
		return "", false
	}
	d.sent = &value
	return value, true
}

func (d *piDraft) done(value string, ok bool) bool {
	if d.sent == nil || *d.sent != value {
		return false
	}
	d.sent = nil
	if ok && strings.TrimSpace(d.Text.Peek()) == value {
		d.Text.Set(d.base)
	}
	return ok
}
