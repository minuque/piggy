package sidebar

import (
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const renameFlashDuration = 3 * time.Second

func (s *State) TitleFlashing(id string) bool {
	s.titleFlashRev.Get()
	return s.titleFlash[id]
}

func (s *State) TitleText(id, fallback string) string {
	s.titleRev.Get()
	if title, ok := s.sessionTitles[id]; ok {
		return title
	}
	return fallback
}

func (s *State) syncTitleFlash(hub *session.Hub) {
	if s.titleFlash == nil {
		s.titleFlash = make(map[string]bool)
	}
	if s.titleTimers == nil {
		s.titleTimers = make(map[string]*time.Timer)
	}
	if s.sessionNames == nil {
		s.sessionNames = make(map[string]string)
	}
	if s.sessionTitles == nil {
		s.sessionTitles = make(map[string]string)
	}
	seen := make(map[string]bool, len(hub.Sessions))
	titlesChanged := false
	for _, sess := range hub.Sessions {
		if session.IsDraftSessionID(sess.ID) {
			continue
		}
		seen[sess.ID] = true
		name := strings.TrimSpace(sess.SessionName)
		title := hub.SessionTitle(sess)
		prevName, hadName := s.sessionNames[sess.ID]
		prevTitle, hadTitle := s.sessionTitles[sess.ID]
		s.sessionNames[sess.ID] = name
		s.sessionTitles[sess.ID] = title
		if !hadTitle || prevTitle != title {
			titlesChanged = true
		}
		if hadName && hadTitle && prevName != name && prevTitle != title {
			s.flashTitle(hub, sess.ID)
		}
	}
	for id := range s.sessionNames {
		if seen[id] {
			continue
		}
		delete(s.sessionNames, id)
		delete(s.sessionTitles, id)
		delete(s.titleFlash, id)
		titlesChanged = true
		if timer := s.titleTimers[id]; timer != nil {
			timer.Stop()
			delete(s.titleTimers, id)
		}
	}
	if titlesChanged {
		s.titleRev.Update(func(v uint64) uint64 { return v + 1 })
	}
}

func (s *State) flashTitle(hub *session.Hub, id string) {
	if timer := s.titleTimers[id]; timer != nil {
		timer.Stop()
	}
	s.titleFlash[id] = true
	s.titleFlashRev.Update(func(v uint64) uint64 { return v + 1 })
	s.titleTimers[id] = time.AfterFunc(renameFlashDuration, func() {
		hub.RunUI(func() {
			delete(s.titleFlash, id)
			delete(s.titleTimers, id)
			s.titleFlashRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	})
}
