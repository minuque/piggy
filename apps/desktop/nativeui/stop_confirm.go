package nativeui

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type stopConfirm struct {
	open *ui.Signal[bool]
	req  *ui.Signal[session.StopRequest]
}

func newStopConfirm() stopConfirm {
	return stopConfirm{
		open: ui.NewSignal(false),
		req:  ui.NewSignalFunc(session.StopRequest{}, nil),
	}
}

func (c stopConfirm) ask(req session.StopRequest) {
	c.req.Set(req)
	c.open.Set(true)
}

func (c stopConfirm) sync(hub *session.Hub) {
	if !c.open.Peek() {
		return
	}
	req := c.req.Peek()
	pending := hub.PendingStop(req)
	switch len(pending.Items) {
	case 0:
		c.open.Set(false)
	case len(req.Items):
	default:
		c.req.Set(pending)
	}
}

func (c stopConfirm) view(hub *session.Hub) {
	kit.DangerConfirm(c.open,
		func() string {
			items := c.req.Get().Items
			if len(items) == 1 {
				return locales.WorkStopConfirm(items[0].Title)
			}
			return locales.WorkBarStopConfirm(len(items))
		},
		func() string {
			items := c.req.Get().Items
			switch {
			case len(items) != 1:
				return locales.WorkBarStopConfirmHint()
			case items[0].Kind == session.WorkTerminal:
				return locales.WorkStopTerminalHint()
			default:
				return locales.WorkStopHint()
			}
		},
		locales.CommonCancel(), nil,
		locales.WorkBarStop(), func() { hub.StopWork(c.req.Peek()) },
	)
}

func (w *Workbench) syncBackgroundWork() {
	w.board.Subagents.Sync(w.hub)
	if w.transcript != nil {
		w.transcript.BumpTasks()
	}
	w.stopConfirm.sync(w.hub)
}
