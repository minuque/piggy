package sidebar

import (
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

func (s *State) headerBg(key string) style.Color {
	if s.showing() && s.stuckHeader.Get() != key {
		return style.Transparent
	}
	return theme.FrameBg
}
