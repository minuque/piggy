package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func attachSessionContextMenu(el ui.Element, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	el.ContextMenu(func(m *ui.Menu) {
		theme.StyleMenu(m)
		if item.Draft {
			m.Item(locales.SidebarDiscardDraft()).Icon(theme.MenuIcon("trash-2")).Danger().OnClick(func() {
				hub.DiscardDraft(s.ID)
			})
			return
		}
		pinText, pinIcon := locales.SidebarPin(), "pin"
		if item.Pinned {
			pinText, pinIcon = locales.SidebarUnpin(), "pin-off"
		}
		m.Item(pinText).Icon(theme.MenuIcon(pinIcon)).OnClick(func() {
			st.TogglePinned(s.ID, hub)
		})
		m.Item(locales.CommonRename()).Icon(theme.MenuIcon("pen")).OnClick(func() {
			st.RenamingSessionID.Set(s.ID)
			st.RenameDraft.Set(item.Title)
		})
		m.Item(locales.SidebarSettle()).Icon(theme.MenuIcon("archive")).OnClick(func() {
			hub.ToggleArchiveSession(s.ID)
		})
		if act.ExportSession != nil {
			m.Separator()
			m.Item(locales.SidebarExportHTML()).Icon(theme.MenuIcon("download")).OnClick(func() {
				act.ExportSession(s.ID, "html")
			})
			m.Item(locales.SidebarExportJSONL()).Icon(theme.MenuIcon("download")).OnClick(func() {
				act.ExportSession(s.ID, "jsonl")
			})
		}
		m.Separator()
		m.Item(locales.SidebarDeleteSession()).Icon(theme.MenuIcon("trash-2")).Danger().OnClick(func() {
			st.PendingDeleteID.Set(s.ID)
		})
	})
}
