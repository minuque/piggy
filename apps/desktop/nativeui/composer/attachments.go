package composer

import (
	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const attachmentThumb = 56

type stagedPreview struct {
	srcs  []ui.ImageSource
	names []string
	index map[string]int
}

func (st *State) stagedImage(hub *session.Hub, a session.StagedAttachment) ui.ImageSource {
	if st.Images == nil || !session.IsImageMime(a.MimeType) {
		return nil
	}
	key, data, mimeType, ok := hub.LocalImage(a.Key)
	if src := st.Images.Get(key); src != nil || !ok {
		return src
	}
	return st.Images.Load(key, data, mimeType)
}

func (st *State) stagedImageLoading(hub *session.Hub, a session.StagedAttachment) bool {
	if st.Images == nil || !session.IsImageMime(a.MimeType) {
		return false
	}
	key, _, _, ok := hub.LocalImage(a.Key)
	return ok && st.Images.Loading(key)
}

func viewStagedAttachments(st *State, hub *session.Hub, act Actions) {
	ui.Dynamic(func() {
		atts := st.VisibleAttachments()
		if st.Images != nil {
			st.Images.Rev.Get()
		}
		pv := stagedPreview{index: make(map[string]int)}
		srcs := make([]ui.ImageSource, len(atts))
		for i, a := range atts {
			if srcs[i] = st.stagedImage(hub, a); srcs[i] != nil {
				pv.index[a.Key] = len(pv.srcs)
				pv.srcs = append(pv.srcs, srcs[i])
				pv.names = append(pv.names, a.Name)
			}
		}
		for i, a := range atts {
			if srcs[i] != nil || st.stagedImageLoading(hub, a) {
				viewImageAttachment(st, hub, act, a, srcs[i], pv)
			} else {
				viewFileAttachment(st, hub, a)
			}
		}
		if len(atts) > 1 {
			kit.SecondaryButton(locales.CommonClear()).Key("clear-attachments").Style(s.Padding(1, 6), s.FontSize(11.5)).OnClick(func() {
				keys := make([]string, len(atts))
				for i, a := range atts {
					keys[i] = a.Key
				}
				removeStaged(st, hub, keys...)
			})
		}
	})
}

func removeStaged(st *State, hub *session.Hub, keys ...string) {
	for _, key := range keys {
		if st.Images != nil {
			st.Images.Forget(key)
		}
	}
	hub.RemoveAttachments(keys...)
}

func viewFileAttachment(st *State, hub *session.Hub, a session.StagedAttachment) {
	ui.Row().Key("att:"+a.Key).Style(
		s.Padding(3, 8),
		s.Gap(6),
		s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Align(s.Center),
	).Children(func() {
		if a.ID == "" {
			loading.Ring(loading.Options{Size: 12, Color: s.Palette.TextMuted})
		}
		ui.Text(a.Name).Style(s.FontSize(12), s.MaxLines(1))
		if a.Size > 0 {
			ui.Text(FormatAttachmentSize(a.Size)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		}
		ui.Toolbar(func() {
			theme.SmallCloseButton(locales.ComposerRemoveAttachment()).Key("att-rm:" + a.Key).OnClick(func() {
				removeStaged(st, hub, a.Key)
			})
		}).Label(locales.ComposerAttachmentActions()).Style(s.Padding(0), s.NoShrink(true))
	})
}

func viewImageAttachment(st *State, hub *session.Hub, act Actions, a session.StagedAttachment, src ui.ImageSource, pv stagedPreview) {
	ui.Box().Key("att:"+a.Key).Group().Style(
		s.Width(attachmentThumb),
		s.Height(attachmentThumb),
		s.NoShrink(true),
	).Children(func() {
		btn := ui.ButtonBase().Key("att-preview:"+a.Key).Label(locales.ImagePreviewTitle(a.Name)).Tooltip(a.Name).Style(
			s.Width(attachmentThumb),
			s.Height(attachmentThumb),
			s.Radius(8),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(theme.BorderSubtle),
			s.Overflow(s.Clip),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.BorderColor(s.Palette.Accent)),
		).OnClick(func() {
			if i, ok := pv.index[a.Key]; ok && act.PreviewImages != nil {
				act.PreviewImages(pv.srcs, pv.names, i)
			}
		})
		btn.Children(func() {
			if src != nil {
				ui.Image(func() ui.ImageSource { return src }).Fit(ui.Cover).Style(s.Width(attachmentThumb), s.Height(attachmentThumb))
			}
			if src == nil || a.ID == "" {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Left(0),
					s.Right(0),
					s.Bottom(0),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Background(theme.SurfaceCard.Alpha(0.55)),
				).PassThrough(true).Children(func() {
					loading.Ring(loading.Options{Size: 14, Color: s.Palette.TextMuted})
				})
			}
		})
		theme.SmallCloseButton(locales.ComposerRemoveAttachment()).Key("att-rm:"+a.Key).Style(
			s.Position(s.Absolute),
			s.Top(-7),
			s.Right(-7),
			s.Width(20),
			s.Height(20),
			s.Padding(0),
			s.Radius(10),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Opacity(0),
			s.GroupHover(s.Opacity(1)),
			s.FocusWithin(s.Opacity(1)),
		).OnClick(func() {
			removeStaged(st, hub, a.Key)
		})
	})
}
