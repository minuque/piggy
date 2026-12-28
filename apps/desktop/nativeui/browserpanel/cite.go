package browserpanel

import (
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func (s *State) pageDrag(tab *Tab) *kit.CiteDrag {
	s.mu.Lock()
	address := displayAddress(tab.URL)
	s.mu.Unlock()
	if s.Actions.OnCitePage == nil || address == "" {
		return nil
	}
	return &kit.CiteDrag{Icon: "globe", Hint: locales.ComposerDropPage(), Cite: func(kit.CiteDest) { s.citePage(tab) }}
}

func (s *State) citePage(tab *Tab) {
	s.mu.Lock()
	pageURL, title := tab.URL, tab.Title
	s.mu.Unlock()
	if s.Actions.OnCitePage != nil {
		s.Actions.OnCitePage(tab.SessionID, tab.ID, pageURL, title)
	}
}
