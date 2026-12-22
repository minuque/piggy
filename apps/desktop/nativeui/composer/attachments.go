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
			kit.SecondaryButton(locales.CommonClear()).Key("clear-attachments").Style(s.Padding(theme.SpaceHalf, theme.Space2), theme.Text(theme.TextSM)).OnClick(func() {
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

func attachmentFailed(a session.StagedAttachment) bool {
	return a.Error != "" && !a.Retrying
}

func attachmentUploading(a session.StagedAttachment) bool {
	return a.ID == "" && (a.Error == "" || a.Retrying)
}

func viewFileAttachment(st *State, hub *session.Hub, a session.StagedAttachment) {
	failed := attachmentFailed(a)
	uploading := attachmentUploading(a)
	border := theme.BorderSubtle
	if failed {
		border = theme.DangerSolid.Alpha(0.35)
	}
	row := ui.Row().Key("att:"+a.Key).Style(
		s.Padding(theme.Space1, theme.Space2),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Align(s.Center),
	)
	if failed {
		row = row.Tooltip(locales.ComposerAttachmentFailedDetail(a.Error))
	}
	row.Children(func() {
		if uploading {
			loading.Ring(loading.Options{Size: 12, Color: s.Palette.TextMuted})
		}
		ui.Text(a.Name).Style(theme.Text(theme.TextSM), s.MaxLines(1))
		if failed {
			ui.Text(locales.ComposerAttachmentFailed()).Style(theme.Text(theme.TextXS), s.TextColor(theme.DangerSolid))
		} else if a.Size > 0 {
			ui.Text(FormatAttachmentSize(a.Size)).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
		}
		ui.Toolbar(func() {
			if failed {
				theme.SmallIconButton("rotate-cw", locales.ComposerRetryAttachment(a.Name)).Key("att-retry:" + a.Key).OnClick(func() {
					hub.RetryAttachment(a.Key)
				})
			}
			theme.SmallCloseButton(locales.ComposerRemoveAttachment()).Key("att-rm:" + a.Key).OnClick(func() {
				removeStaged(st, hub, a.Key)
			})
		}).Label(locales.ComposerAttachmentActions()).Style(s.Padding(0), s.NoShrink(true))
	})
}

func viewImageAttachment(st *State, hub *session.Hub, act Actions, a session.StagedAttachment, src ui.ImageSource, pv stagedPreview) {
	failed := attachmentFailed(a)
	uploading := attachmentUploading(a)
	tip := a.Name
	border := theme.BorderSubtle
	if failed {
		tip = locales.ComposerAttachmentFailedDetail(a.Error)
		border = theme.DangerSolid.Alpha(0.45)
	}
	ui.Box().Key("att:"+a.Key).Group().Style(
		s.Width(attachmentThumb),
		s.Height(attachmentThumb),
		s.NoShrink(true),
	).Children(func() {
		btn := ui.ButtonBase().Key("att-preview:"+a.Key).Label(locales.ImagePreviewTitle(a.Name)).Tooltip(tip).Style(
			s.Width(attachmentThumb),
			s.Height(attachmentThumb),
			s.Radius(theme.RadiusMD),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(border),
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
			switch {
			case uploading || (src == nil && !failed):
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
			case failed:
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Left(0),
					s.Right(0),
					s.Bottom(0),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Background(theme.SurfaceCard.Alpha(0.65)),
				).PassThrough(true).Children(func() {
					theme.StaticIcon("circle-alert", 16, theme.DangerSolid)
				})
			}
		})
		if failed {
			theme.SmallIconButton("rotate-cw", locales.ComposerRetryAttachment(a.Name)).Key("att-retry:"+a.Key).Style(
				s.Position(s.Absolute),
				s.Top(-7),
				s.Right(17),
				s.Width(20),
				s.Height(20),
				s.Padding(0),
				s.Radius(theme.RadiusLG),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).OnClick(func() {
				hub.RetryAttachment(a.Key)
			})
		}
		theme.SmallCloseButton(locales.ComposerRemoveAttachment()).Key("att-rm:"+a.Key).Style(
			s.Position(s.Absolute),
			s.Top(-7),
			s.Right(-7),
			s.Width(20),
			s.Height(20),
			s.Padding(0),
			s.Radius(theme.RadiusLG),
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
