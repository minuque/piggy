package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript/genui"
)

func (s *State) genuiHost(ts *theme.ThemeState, hub *session.Hub) *genui.Host {
	if s.genui == nil {
		s.genui = genui.NewHost(ts)
		s.genui.HoldPlace = s.HoldPlace
		s.genui.OpenImage = func(image kit.ImageRef, title string) {
			s.OpenLightbox([]LightboxImage{{Ref: image, Title: title}}, 0)
		}
		s.genui.Answering = s.genuiAnswering
		s.genui.Respond = hub.RespondGenui
		s.genui.Reply = func(key string, card *session.GenuiCard) {
			viewUserParts(ts, s, hub, key, card.Reply.Parts)
			if len(card.Reply.ExtraFiles) > 0 {
				viewAttachmentLinks(s, key+":files", card.Reply.ExtraFiles)
			}
			if len(card.Images) > 0 {
				viewImageThumbnails(s, key+":img", card.Images, locales.ImageLabel(), 120, 90, ui.Cover, false)
			}
		}
		s.genui.Markdown = func(key, text string) {
			ui.DynamicOn(s.mdFontRev.Get, func(_ uint64) {
				markdown.View(text, &s.MDOpts).Key(key)
			})
		}
	}
	return s.genui
}

func viewGenuiRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		genui.View(st.genuiHost(ts, hub), func() *session.GenuiCard { return slot.Row.Get().Genui })
	})
}
