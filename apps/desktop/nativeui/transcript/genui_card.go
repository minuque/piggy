package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript/genui"
)

func (s *State) genuiHost(ts *theme.ThemeState) *genui.Host {
	if s.genui == nil {
		s.genui = genui.NewHost(ts, s.Images)
		s.genui.HoldPlace = s.HoldPlace
		s.genui.OpenImage = func(src ui.ImageSource, title string) {
			s.OpenLightbox([]LightboxImage{{Source: src, Title: title}}, 0)
		}
		s.genui.Markdown = func(key, text string) {
			ui.DynamicOn(s.mdFontRev.Get, func(_ uint64) {
				markdown.View(text, &s.MDOpts).Key(key)
			})
		}
	}
	return s.genui
}

func viewGenuiRow(ts *theme.ThemeState, st *State, slot *RowSlot) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		genui.View(st.genuiHost(ts), func() *session.GenuiCard { return slot.Row.Get().Genui })
	})
}
