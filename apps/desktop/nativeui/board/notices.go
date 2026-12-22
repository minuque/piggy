package board

import (
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func NoticeSources(st *State, hub *session.Hub) []kit.NoticeSource {
	return []kit.NoticeSource{
		externalTurnNotice(st, hub),
		outdatedExtensionsNotice(st, hub),
	}
}

func externalTurnNotice(st *State, hub *session.Hub) kit.NoticeSource {
	return func() (kit.DockNotice, bool) {
		if !st.external.Get() {
			return kit.DockNotice{}, false
		}
		return kit.DockNotice{
			Tone:        kit.NoticeInfo,
			Icon:        "eye",
			Message:     locales.ExternalTurnNotice(),
			ActionLabel: locales.ExternalTurnFork(),
			ActionKey:   "external-fork",
			OnAction:    func() { hub.ForkSession("") },
			AltLabel:    locales.ExternalTurnContinue(),
			AltKey:      "external-continue",
			OnAlt:       func() { st.ContinueOpen.Set(true) },
		}, true
	}
}

func ViewContinueConfirm(st *State, hub *session.Hub) {
	kit.Confirm(st.ContinueOpen, locales.ExternalContinueTitle(), locales.ExternalContinueBody(), locales.CommonCancel(), locales.ExternalContinueConfirm(), func() {
		hub.ContinueExternalSession(hub.ActiveSessionID)
	})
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
