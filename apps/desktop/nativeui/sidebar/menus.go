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
		kit.MenuItem(m, locales.SidebarSessionTree(), "split", func() {
			hub.OpenTree(s.ID)
		})
		kit.MenuItem(m, locales.SidebarSettle(), "archive", func() {
			hub.ToggleArchiveSession(s.ID)
		})
		if item.UnsentDraft {
			kit.DangerItem(m, locales.SidebarDiscardDraft(), "trash", func() {
				hub.DiscardDraft(s.ID)
			})
		}
		sessionFileItems(m, st, hub, act, s.ID)
	})
}

func attachSubagentContextMenu(el ui.Element, st *State, hub *session.Hub, act Actions, item RowItem) {
	id := item.ChildID
	el.ContextMenu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		running := subagentRunning(hub, item)
		if running {
			kit.MenuItem(m, locales.ComposerStop(), "square", func() { stopSubagent(hub, item) })
		}
		kit.MenuItem(m, locales.SidebarCopySessionID(), "copy", func() { copySessionID(hub, id) })
		kit.MenuItem(m, locales.SidebarSessionTree(), "split", func() { hub.OpenTree(id) })
		archiveChildItem(m, hub, id, running)
		sessionFileItems(m, st, hub, act, id)
	})
}

func startSideChatRename(st *State, hub *session.Hub, item RowItem) {
	title := item.Title
	if cur, ok := hub.SessionByID(item.ChildID); ok {
		title = hub.SessionTitle(cur)
	}
	st.StartRename(item.ChildID, title)
}

func populateSideChatMenu(m *ui.Menu, st *State, hub *session.Hub, act Actions, item RowItem) {
	id := item.ChildID
	if hub.IsSessionRunning(id) {
		kit.MenuItem(m, locales.ComposerStop(), "square", func() { stopSideChat(hub, item) })
	}
	kit.MenuItem(m, locales.CommonRename(), "pencil", func() { startSideChatRename(st, hub, item) })
	kit.MenuItem(m, locales.SidebarCopySessionID(), "copy", func() { copySessionID(hub, id) })
	kit.MenuItem(m, locales.SidebarSessionTree(), "split", func() { hub.OpenTree(id) })
	archiveChildItem(m, hub, id, hub.IsSessionRunning(id))
	sessionFileItems(m, st, hub, act, id)
}

func archiveChildItem(m *ui.Menu, hub *session.Hub, id string, running bool) {
	if _, archived := hub.Archives[id]; archived {
		kit.MenuItem(m, locales.SidebarRestore(), "rotate-ccw", func() { hub.RestoreSubagents([]string{id}) })
		return
	}
	kit.MenuItem(m, locales.SidebarSettle(), "archive", func() { hub.ArchiveSubagents([]string{id}) }).Disabled(running)
}

func attachSideChatContextMenu(el ui.Element, st *State, hub *session.Hub, act Actions, item RowItem) {
	el.ContextMenu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		populateSideChatMenu(m, st, hub, act, item)
	})
}

func sessionFileItems(m *ui.Menu, st *State, hub *session.Hub, act Actions, id string) {
	if act.ExportSession != nil {
		m.Separator()
		kit.MenuItem(m, locales.SidebarExportHTML(), "download", func() { act.ExportSession(id, "html") })
		kit.MenuItem(m, locales.SidebarExportJSONL(), "download", func() { act.ExportSession(id, "jsonl") })
	}
	m.Separator()
	kit.DangerItem(m, locales.SidebarDeleteSession(), "trash", func() { st.RequestDeleteSession(hub, id) }).
		Disabled(sessionDeleteDisabled(hub, id))
}
