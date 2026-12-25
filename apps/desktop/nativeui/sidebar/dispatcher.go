package sidebar

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type DispatcherEntry struct {
	ID        string
	Running   int
	Attention int
	State     string
}

func dispatcherEntry(hub *session.Hub) DispatcherEntry {
	var e DispatcherEntry
	if hub.Dispatcher != nil {
		e.ID = hub.Dispatcher.ID
		e.State = hub.SessionState(e.ID)
	}
	best := 0
	for i := range hub.Dispatches {
		r := &hub.Dispatches[i]
		if r.Closed() {
			continue
		}
		state := "unread"
		switch r.Status {
		case gateway.DispatchRunning:
			e.Running++
			continue
		case gateway.DispatchWaiting:
			state = "waiting"
		case gateway.DispatchFailed:
			state = "error"
		}
		e.Attention++
		if rank := session.StatePriority(state); rank > best {
			best, e.State = rank, state
		}
	}
	return e
}

func (e DispatcherEntry) label() string {
	parts := []string{locales.DispatcherTitle()}
	if e.Attention > 0 {
		parts = append(parts, locales.DispatcherAttention(e.Attention))
	}
	if e.Running > 0 {
		parts = append(parts, locales.DispatchRunningCount(e.Running))
	}
	return strings.Join(parts, " · ")
}

func viewDispatcherEntry(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	viewNavEntry(ts, st, navEntry{
		key:   "dispatcher-entry",
		icon:  "radio",
		title: locales.DispatcherTitle(),
		label: func() string { return st.DispatcherSig.Get().label() },
		active: func() bool {
			id := st.DispatcherSig.Get().ID
			return id != "" && st.ActiveID.Get() == id && !st.dailyOpen()
		},
		onClick: func() {
			hub.OpenDispatcher()
			if act.ShowChat != nil {
				act.ShowChat()
			}
		},
		counts: func() {
			ui.DynamicOn(st.DispatcherSig.Get, func(e DispatcherEntry) {
				if e.Running > 0 {
					viewDispatcherCount(ts, "running", e.Running)
				}
				if e.State != "draft" && (e.State != "running" || e.Running == 0) {
					viewDispatcherCount(ts, e.State, e.Attention)
				}
			})
		},
	})
}

func viewDispatcherCount(ts *theme.ThemeState, state string, count int) {
	if icon, color := kit.StateIcon(state); icon != "" {
		viewNavCount(ts, icon, color, count)
	}
}
