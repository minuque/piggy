package browserpanel

import (
	"cmp"
	"errors"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

var errBlankCapture = errors.New("the page has not painted yet")

func (s *State) canAnnotate() bool {
	tab := s.ActiveTab()
	return tab != nil && tab.View != nil && tab.URL != "" && tab.URL != BlankURL && !s.capturing.Get() &&
		s.Actions.CanAttach != nil && s.Actions.CanAttach()
}

func (s *State) annotatePage() {
	if !ui.Untrack(s.canAnnotate) {
		return
	}
	tab := ui.Untrack(s.ActiveTab)
	s.capturing.Set(true)
	go func() {
		png, err := s.capturePNG(tab)
		var picture *ui.Bitmap
		switch {
		case err != nil:
		case len(png) == 0:
			err = errBlankCapture
		default:
			picture, err = ui.DecodeBitmap(png)
		}
		s.runUI(func() {
			s.capturing.Set(false)
			if err != nil {
				if s.Actions.Notify != nil {
					s.Actions.Notify("error", locales.LightboxAttachFailed(err.Error()))
				}
				return
			}
			if s.ActiveSession.Peek() == tab.SessionID && s.Actions.OnAnnotate != nil {
				s.Actions.OnAnnotate(cmp.Or(tab.Title, tab.URL), picture)
			}
		})
	}()
}
