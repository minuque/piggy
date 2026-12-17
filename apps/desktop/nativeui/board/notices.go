package board

import (
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func NoticeSources(st *State, hub *session.Hub) []kit.NoticeSource {
	return []kit.NoticeSource{
		unfinishedTurnNotice(st, hub),
		outdatedExtensionsNotice(st, hub),
	}
}

func unfinishedTurnNotice(st *State, hub *session.Hub) kit.NoticeSource {
	return func() (kit.DockNotice, bool) {
		if !st.hasUnfinished.Get() {
			return kit.DockNotice{}, false
		}
		return kit.DockNotice{
			Tone:        kit.NoticeWarning,
			Icon:        "triangle-alert",
			Message:     locales.UnfinishedTurnNotice(),
			ActionLabel: locales.UnfinishedTurnTakeover(),
			ActionKey:   "unfinished-takeover",
			OnAction: func() {
				hub.TakeoverSession(hub.ActiveSessionID)
			},
		}, true
	}
}

func outdatedExtensionsNotice(st *State, hub *session.Hub) kit.NoticeSource {
	return func() (kit.DockNotice, bool) {
		o := st.Outdated.Get()
		if !o.Show {
			return kit.DockNotice{}, false
		}
		text := locales.ExtOutdatedNotice()
		if o.Busy {
			text = locales.ExtOutdatedStreaming()
		}
		return kit.DockNotice{
			Tone:        kit.NoticeWarning,
			Icon:        "rotate-cw",
			Message:     text,
			ActionLabel: locales.ExtReloadNow(),
			ActionKey:   "ext-reload",
			ActionBusy:  o.Busy,
			OnAction: func() {
				if !st.Outdated.Peek().Busy {
					hub.ReloadSession(hub.ActiveSessionID)
				}
			},
		}, true
	}
}
