package app

import (
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewGeneral(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	viewAppUpdatesGroup(ts, act)

	shared.Group(locales.GeneralPrefs(), nil, []func(){viewLanguage}, "")

	viewAboutSupportGroup(ts, act)

	if act.ShowMetrics != nil {
		shared.Group(locales.GeneralDiagnostics(), nil, []func(){
			func() {
				shared.Row("row-metrics", locales.GeneralMetrics(), locales.GeneralMetricsDesc(), func() {
					ui.Switch(act.ShowMetrics, "").Key("pref-metrics").Label(locales.GeneralMetrics()).OnChange(func() {
						st.PatchPreferences(hub, map[string]any{"showMetrics": act.ShowMetrics.Peek()})
					})
				})
			},
		}, "")
	}
}

func viewLanguage() {
	tags := append([]string{""}, mygo.App.Languages()...)
	labels := make([]string, len(tags))
	labels[0] = locales.LanguageSystem()
	for i, tag := range tags[1:] {
		labels[i+1] = i18n.Autonym(tag)
	}
	idx := ui.NewSignal(max(0, slices.Index(tags, mygo.App.ChosenLocale())))
	shared.Row("row-language", locales.GeneralLanguage(), "", func() {
		kit.Segmented(idx, labels...).Key("pref-language").OnChange(func() {
			mygo.App.SetLocale(tags[idx.Peek()])
		})
	})
}
