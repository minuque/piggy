package settings

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

var sidebarModeValues = []string{"folders", "inbox"}

func viewGeneral(st *State, hub *session.Hub, act Actions) {
	richText := ui.NewSignal(st.Prefs.ComposerRichText)
	sidebarModeIdx := ui.NewSignal(max(0, slices.Index(sidebarModeValues, st.Prefs.SidebarMode)))
	sidebarWorkingSig := ui.NewSignal(st.Prefs.SidebarWorkingShelf)
	ui.Watch(st.PrefsRev.Get, func(_, _ uint64) {
		p := st.PrefsSig.Peek()
		richText.Set(p.ComposerRichText)
		if idx := slices.Index(sidebarModeValues, p.SidebarMode); idx >= 0 {
			sidebarModeIdx.Set(idx)
		}
		sidebarWorkingSig.Set(p.SidebarWorkingShelf)
	})

	prefs := []func(){
		viewLanguage,
	}
	if act.ShowMetrics != nil {
		prefs = append(prefs, func() {
			shared.Row("row-metrics", locales.GeneralMetrics(), locales.GeneralMetricsDesc(), func() {
				ui.Switch(act.ShowMetrics, "").Key("pref-metrics").Label(locales.GeneralMetrics()).OnChange(func() {
					st.PatchPreferences(hub, map[string]any{"showMetrics": act.ShowMetrics.Peek()})
				})
			})
		})
	}
	shared.Group(locales.GeneralPrefs(), nil, prefs, "")

	shared.Group(locales.WorkspaceChat(), nil, []func(){
		func() {
			shared.Row("row-sidebar-mode", locales.AppearanceSidebarMode(), locales.AppearanceSidebarModeDesc(), func() {
				ui.Segmented(sidebarModeIdx, locales.SidebarModeFolders(), locales.SidebarModeInbox()).Key("pref-sidebar-mode").OnChange(func() {
					idx := sidebarModeIdx.Peek()
					if idx >= 0 && idx < len(sidebarModeValues) {
						next := sidebarModeValues[idx]
						st.Prefs.SidebarMode = next
						st.PrefsSig.Set(st.Prefs)
						hub.Prefs.SidebarMode = next
						if act.OnSidebarPref != nil {
							act.OnSidebarPref()
						}
						st.PatchPreferences(hub, map[string]any{"sidebarMode": next})
					}
				})
			})
		},
		func() {
			shared.Row("row-sidebar-working", locales.AppearanceSidebarWorking(), locales.AppearanceSidebarWorkingDesc(), func() {
				ui.Switch(sidebarWorkingSig, "").
					Key("pref-sidebar-working").
					Label(locales.AppearanceSidebarWorking()).
					Disabled(func() bool { return st.PrefsSig.Get().SidebarMode != "inbox" }).
					OnChange(func() {
						v := sidebarWorkingSig.Peek()
						st.Prefs.SidebarWorkingShelf = v
						st.PrefsSig.Set(st.Prefs)
						hub.Prefs.SidebarWorkingShelf = v
						if act.OnSidebarPref != nil {
							act.OnSidebarPref()
						}
						st.PatchPreferences(hub, map[string]any{"sidebarWorkingShelf": v})
					})
			})
		},
		func() {
			shared.Row("row-composer-rich-text", locales.GeneralComposerRichText(), locales.GeneralComposerRichTextDesc(), func() {
				ui.Switch(richText, "").Key("pref-composer-rich-text").Label(locales.GeneralComposerRichText()).OnChange(func() {
					v := richText.Peek()
					st.Prefs.ComposerRichText = v
					st.PatchPreferences(hub, map[string]any{"composerRichText": v})
				})
			})
		},
	}, "")
}

func viewLanguage() {
	tags := append([]string{""}, mygo.App.Languages()...)
	labels := make([]string, len(tags))
	labels[0] = locales.LanguageSystem()
	for i, tag := range tags[1:] {
		labels[i+1] = i18n.Autonym(tag)
	}
	idx := ui.NewSignal(max(0, slices.Index(tags, mygo.App.ChosenLocale())))
	shared.Row("row-language", locales.GeneralLanguage(), locales.GeneralLanguageDesc(), func() {
		ui.Segmented(idx, labels...).Key("pref-language").OnChange(func() {
			mygo.App.SetLocale(tags[idx.Peek()])
		})
	})
}
