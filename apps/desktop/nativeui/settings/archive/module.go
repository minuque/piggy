package archive

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func Module(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	st.sort.Set(locales.ArchiveSortRecent())
	return shared.TabModule{
		Key:      "archive",
		Icon:     "archive",
		Label:    locales.SettingsTabArchive,
		Keywords: []string{"session", "会话", "restore", "恢复", "delete", "删除"},
		Layout:   shared.PaneSplit,
		PaneKey:  "settings-archive-pane",
		HeaderSuffix: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			ui.Text(func() string {
				list := st.entries.Get()
				if len(list) == 0 {
					return ""
				}
				return locales.ArchiveSummary(len(list), kit.FormatSize(bytesOf(list)))
			}).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.Padding(0, theme.Space2))
		},
		OnEnter: func(hub *session.Hub, quiet bool) {
			host.Loading.Set(false)
			st.Sync(hub)
			go hub.RefreshCards()
		},
		OnReset: func(*session.Hub) { st.Show("") },
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewArchive(st, hub, act)
		},
	}
}
