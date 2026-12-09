package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func viewNotifications(st *State, hub *session.Hub, act Actions) {
	notify := ui.NewSignal(st.Prefs.Notify)
	notifyInput := ui.NewSignal(st.Prefs.NotifyInput)
	notifyError := ui.NewSignal(st.Prefs.NotifyError)
	ui.Watch(st.PrefsRev.Get, func(_, _ uint64) {
		p := st.PrefsSig.Peek()
		notify.Set(p.Notify)
		notifyInput.Set(p.NotifyInput)
		notifyError.Set(p.NotifyError)
	})

	var trailing func()
	if act.SendTestNotification != nil {
		trailing = func() {
			ui.Button(locales.NotifyTestAction()).Key("notify-test-btn").OnClick(act.SendTestNotification)
		}
	}

	group(locales.SettingsTabNotifications(), trailing, []func(){
		func() {
			row("row-notify", locales.NotifySystem(), locales.NotifySystemDesc(), func() {
				ui.Switch(notify, "").Key("pref-notify").Label(locales.NotifySystem()).OnChange(func() {
					v := notify.Peek()
					st.Prefs.Notify = v
					st.PatchPreferences(hub, map[string]any{"notify": v})
				})
			})
		},
		func() {
			row("row-notify-input", locales.NotifyInput(), locales.NotifyInputDesc(), func() {
				ui.Switch(notifyInput, "").Key("pref-notify-input").Label(locales.NotifyInput()).OnChange(func() {
					v := notifyInput.Peek()
					st.Prefs.NotifyInput = v
					st.PatchPreferences(hub, map[string]any{"notifyInput": v})
				})
			})
		},
		func() {
			row("row-notify-error", locales.NotifyError(), locales.NotifyErrorDesc(), func() {
				ui.Switch(notifyError, "").Key("pref-notify-error").Label(locales.NotifyError()).OnChange(func() {
					v := notifyError.Peek()
					st.Prefs.NotifyError = v
					st.PatchPreferences(hub, map[string]any{"notifyError": v})
				})
			})
		},
	}, "")
}
