package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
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
		kit.StyleMenu(m)
		if item.Draft {
			kit.DangerItem(m, locales.SidebarDiscardDraft(), "trash", func() {
				hub.DiscardDraft(s.ID)
			})
			return
		}
		pinText, pinIcon := locales.SidebarPin(), "pin"
		if item.Pinned {
			pinText, pinIcon = locales.SidebarUnpin(), "pin-off"
		}
		kit.MenuItem(m, pinText, pinIcon, func() {
			st.TogglePinned(s.ID, hub)
		})
		kit.MenuItem(m, locales.CommonRename(), "pencil", func() {
			title := item.Title
			if cur, ok := hub.SessionByID(s.ID); ok {
				title = hub.SessionTitle(cur)
			}
			st.StartRename(s.ID, title)
		})
		kit.MenuItem(m, locales.SidebarCopySessionID(), "copy", func() {
			copySessionID(hub, s.ID)
		})
		kit.MenuItem(m, locales.SidebarSettle(), "archive", func() {
			hub.ToggleArchiveSession(s.ID)
		})
		kit.MenuItem(m, locales.SidebarSessionTree(), "split", func() {
			hub.OpenTree(s.ID)
		})
		if item.UnsentDraft {
			kit.DangerItem(m, locales.SidebarDiscardDraft(), "trash", func() {
				hub.DiscardDraft(s.ID)
			})
		}
		if act.ExportSession != nil {
			m.Separator()
			kit.MenuItem(m, locales.SidebarExportHTML(), "download", func() {
				act.ExportSession(s.ID, "html")
			})
			kit.MenuItem(m, locales.SidebarExportJSONL(), "download", func() {
				act.ExportSession(s.ID, "jsonl")
			})
		}
		m.Separator()
		kit.DangerItem(m, locales.SidebarDeleteSession(), "trash", func() {
			st.RequestDeleteSession(s.ID)
		}).Disabled(sessionDeleteDisabled(hub, s.ID))
	})
}
