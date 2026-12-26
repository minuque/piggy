package sidebar

import (
	"reflect"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (s *State) RevealSession(hub *session.Hub, id string) bool {
	sess, ok := hub.SessionByID(id)
	if !ok || sess.Dispatcher || s.IsPinned(id) {
		return false
	}
	if _, archived := hub.Archives[id]; archived {
		return false
	}
	return s.EnsureProjectExpanded(session.ProjectName(sess.ProjectDir()))
}

func (s *State) syncStuckHeader(first int) {
	key := ""
	if ui.Untrack(s.listScroll.Y) > 0 {
		for i := min(first, len(s.Rows)-1); i >= 0; i-- {
			if s.Rows[i].Kind == "header" {
				key = s.Rows[i].Key()
				break
			}
		}
	}
	s.stuckHeader.Set(key)
}

func (s *State) listClip() style.Inset {
	if s.stuckHeader.Get() == "" {
		return style.Inset{}
	}
	return style.Inset{Top: rowHeight}
}

func (s *State) stuckRow() RowItem {
	key := s.stuckHeader.Get()
	for _, row := range s.RowsSig.Get() {
		if row.Kind == "header" && row.Key() == key {
			return row
		}
	}
	return RowItem{}
}

func viewStuckHeader(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, scrollBy func(dy float32) bool) {
	row := ui.NewMemoFunc(st.stuckRow, func(a, b RowItem) bool { return reflect.DeepEqual(a, b) })
	ui.Dynamic(func() {
		header := row.Get()
		if header.Kind == "" {
			return
		}
		ui.Box().Key("stuck-header").Style(
			style.Position(style.Absolute),
			style.Top(0),
			style.Left(0),
			style.Right(scrollGutter),
		).OnScroll(func(ev ui.ScrollEvent) bool {
			_, dy := ev.Distance()
			return scrollBy(dy)
		}).Children(func() { viewGroupHeader(ts, st, hub, act, header) })
	})
}
