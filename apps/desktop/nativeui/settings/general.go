package settings

import (
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func viewGeneral(st *State, hub *session.Hub, act Actions) {
	notify := ui.NewSignal(st.Prefs.Notify)
	richText := ui.NewSignal(st.Prefs.ComposerRichText)
	ui.Watch(st.PrefsRev.Get, func(_, _ uint64) {
		notify.Set(st.PrefsSig.Peek().Notify)
		richText.Set(st.PrefsSig.Peek().ComposerRichText)
	})

	prefs := []func(){
		viewLanguage,
		func() {
			row("row-notify", locales.GeneralNotify(), locales.GeneralNotifyDesc(), func() {
				ui.Switch(notify, "").Key("pref-notify").Label(locales.GeneralNotify()).OnChange(func() {
					v := notify.Peek()
					st.Prefs.Notify = v
					st.PatchPreferences(hub, map[string]any{"notify": v})
				})
			})
		},
		func() {
			row("row-composer-rich-text", locales.GeneralComposerRichText(), locales.GeneralComposerRichTextDesc(), func() {
				ui.Switch(richText, "").Key("pref-composer-rich-text").Label(locales.GeneralComposerRichText()).OnChange(func() {
					v := richText.Peek()
					st.Prefs.ComposerRichText = v
					st.PatchPreferences(hub, map[string]any{"composerRichText": v})
				})
			})
		},
	}
	if act.ShowMetrics != nil {
		prefs = append(prefs, func() {
			row("row-metrics", locales.GeneralMetrics(), locales.GeneralMetricsDesc(), func() {
				ui.Switch(act.ShowMetrics, "").Key("pref-metrics").Label(locales.GeneralMetrics())
			})
		})
	}
	group(locales.GeneralPrefs(), nil, prefs, "")
}

func viewLanguage() {
	tags := append([]string{""}, mygo.App.Languages()...)
	labels := make([]string, len(tags))
	labels[0] = locales.LanguageSystem()
	for i, tag := range tags[1:] {
		labels[i+1] = i18n.Autonym(tag)
	}
	idx := ui.NewSignal(max(0, slices.Index(tags, mygo.App.ChosenLocale())))
	row("row-language", locales.GeneralLanguage(), locales.GeneralLanguageDesc(), func() {
		ui.Segmented(idx, labels...).Key("pref-language").OnChange(func() {
			mygo.App.SetLocale(tags[idx.Peek()])
		})
	})
}
