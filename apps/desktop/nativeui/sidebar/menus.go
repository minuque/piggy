package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func sessionDeleteDisabled(hub *session.Hub, id string) bool {
	return hub == nil || !hub.CanDeleteSession(id)
}

func copySessionID(hub *session.Hub, id string) {
	ui.Current().Clipboard().SetText(id)
	hub.Notify("success", locales.Copied())
}

func attachSessionContextMenu(el ui.Element, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	el.ContextMenu(func(m *ui.Menu) {
		theme.StyleMenu(m)
		if item.Draft {
			theme.DangerItem(m, locales.SidebarDiscardDraft(), "trash", func() {
				hub.DiscardDraft(s.ID)
			})
			return
		}
		pinText, pinIcon := locales.SidebarPin(), "pin"
		if item.Pinned {
			pinText, pinIcon = locales.SidebarUnpin(), "pin-off"
		}
		theme.MenuItem(m, pinText, pinIcon, func() {
			st.TogglePinned(s.ID, hub)
		})
		theme.MenuItem(m, locales.CommonRename(), "pencil", func() {
			title := item.Title
			if cur, ok := hub.SessionByID(s.ID); ok {
				title = hub.SessionTitle(cur)
			}
			st.StartRename(s.ID, title)
		})
		theme.MenuItem(m, locales.SidebarCopySessionID(), "copy", func() {
			copySessionID(hub, s.ID)
		})
		theme.MenuItem(m, locales.SidebarSettle(), "archive", func() {
			hub.ToggleArchiveSession(s.ID)
		})
		if act.ExportSession != nil {
			m.Separator()
			theme.MenuItem(m, locales.SidebarExportHTML(), "download", func() {
				act.ExportSession(s.ID, "html")
			})
			theme.MenuItem(m, locales.SidebarExportJSONL(), "download", func() {
				act.ExportSession(s.ID, "jsonl")
			})
		}
		m.Separator()
		theme.DangerItem(m, locales.SidebarDeleteSession(), "trash", func() {
			st.RequestDeleteSession(s.ID)
		}).Disabled(sessionDeleteDisabled(hub, s.ID))
	})
}
