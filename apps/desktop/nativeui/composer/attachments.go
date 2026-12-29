package composer

import (
	"context"
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	attachmentThumb   = kit.FileCardHeight
	pastePreviewW     = float32(104)
	pastePreviewLines = 3
)

type stagedPreview struct {
	items []PreviewImage
	index map[string]int
}

func isEditableRasterImage(a session.StagedAttachment) bool {
	if a.Queued || !session.IsImageMime(a.MimeType) {
		return false
	}
	mt := strings.ToLower(strings.TrimSpace(a.MimeType))
	if semi := strings.IndexByte(mt, ';'); semi >= 0 {
		mt = strings.TrimSpace(mt[:semi])
	}
	return mt != "image/svg+xml" && mt != "image/svg"
}

func (st *State) stagedImage(hub *session.Hub, a session.StagedAttachment) (kit.ImageRef, bool) {
	if st.Images == nil || !session.IsImageMime(a.MimeType) {
		return kit.ImageRef{}, false
	}
	key, data, mimeType, ok := hub.LocalImage(a.Key)
	return kit.ImageRef{Key: key, Fetch: func(context.Context) (kit.EncodedImage, error) {
		return kit.EncodedImage{Data: data, MimeType: mimeType}, nil
	}}, ok
}

func viewAttachmentStrip(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Show(func() bool {
		a := st.AnswerSig.Get()
		return (a.Key == "" || a.AllowAttachments) && (len(st.VisibleAttachments()) > 0 || len(st.PastedSig.Get()) > 0)
	}, func() {
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true), s.NoShrink(true)).Children(func() {
			ui.Dynamic(func() {
				for i, text := range st.PastedSig.Get() {
					viewPastedCard(ts, st, hub, i, text)
				}
			})
			viewStagedAttachments(st, hub, act)
		})
	})
}

func pastedPreview(text string) string {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
	if len(lines) > pastePreviewLines {
		lines = lines[:pastePreviewLines]
	}
	return strings.Join(lines, "\n")
}

func viewPastedCard(ts *theme.ThemeState, st *State, hub *session.Hub, idx int, text string) {
	count := pastedLineCount(text)
	ui.Box().Key(fmt.Sprintf("pasted:%d", idx)).Group().Style(
		s.Height(attachmentThumb),
		s.NoShrink(true),
	).Children(func() {
		btn := ui.ButtonBase().Key(fmt.Sprintf("pasted-expand:%d", idx)).
			Label(locales.ComposerPastedLines(count)).
			Tooltip(locales.ComposerExpandPasted()).
			Style(
				kit.FileCardStyle(false),
				s.Padding(theme.Space1, theme.Space4, theme.Space1, theme.Space3),
				s.Gap(theme.Space2),
				s.Cursor(s.CursorPointer),
				s.Hover(s.BorderColor(s.Palette.Border)),
			).OnClick(func() {
			expandPasted(ts, st, hub, idx)
		})
		btn.Children(func() {
			ui.Text(pastedPreview(text)).Style(
				s.Font(ts.MonoFont),
				theme.Text(theme.TextXS),
				s.TextColor(s.Palette.TextMuted),
				s.MaxLines(pastePreviewLines),
				s.MaxWidth(pastePreviewW),
				s.Overflow(s.Clip),
			)
			ui.Text(locales.ComposerPastedShort(count)).Style(
				theme.Text(theme.TextXS),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
				s.NoShrink(true),
			)
		})
		attachmentRemoveButton(fmt.Sprintf("pasted-rm:%d", idx), locales.ComposerRemovePasted(), func() {
			hub.RemovePastedAt(idx)
		})
	})
}

func viewStagedAttachments(st *State, hub *session.Hub, act Actions) {
	ui.Dynamic(func() {
		atts := st.VisibleAttachments()
		pv := stagedPreview{index: make(map[string]int)}
		for _, a := range atts {
			if ref, ok := st.stagedImage(hub, a); ok {
				pv.index[a.Key] = len(pv.items)
				pv.items = append(pv.items, PreviewImage{
					Ref:      ref,
					Name:     a.Name,
					Key:      a.Key,
					MimeType: a.MimeType,
					Editable: isEditableRasterImage(a),
				})
			}
		}
		for _, a := range atts {
			i, ok := pv.index[a.Key]
			if !ok {
				viewFileAttachment(hub, a)
				continue
			}
			src := st.Images.Thumb(pv.items[i].Ref)
			ui.Loading(func() {
				viewImageAttachment(st, hub, act, a, nil, pv)
			}, func() {
				ui.Show(func() bool { return src() != nil }, func() {
					viewImageAttachment(st, hub, act, a, src, pv)
				}, func() {
					viewFileAttachment(hub, a)
				})
			})
		}
		if len(atts) > 1 {
			kit.SecondaryButton(locales.CommonClear()).Key("clear-attachments").Style(s.Padding(theme.SpaceHalf, theme.Space2), theme.Text(theme.TextSM)).OnClick(func() {
				keys := make([]string, len(atts))
				for i, a := range atts {
					keys[i] = a.Key
				}
				hub.RemoveAttachments(keys...)
			})
		}
	})
}

func attachmentFailed(a session.StagedAttachment) bool {
	return a.Error != "" && !a.Retrying
}

func attachmentUploading(a session.StagedAttachment) bool {
	return a.ID == "" && (a.Error == "" || a.Retrying)
}

func attachmentRemoveButton(key, label string, onClick func()) {
	theme.SmallCloseButton(label).Key(key).Style(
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
	).OnClick(onClick)
}

func viewFileAttachment(hub *session.Hub, a session.StagedAttachment) {
	card := kit.FileCardSpec{
		Name:   a.Name,
		Detail: kit.FileDetail(a.Name, int64(a.Size)),
		Busy:   attachmentUploading(a),
		Failed: attachmentFailed(a),
	}
	switch {
	case card.Busy:
		card.Detail = locales.ComposerAttachmentUploading()
	case card.Failed:
		card.Detail = locales.ComposerAttachmentFailedRetry()
	}
	ui.Box().Key("att:"+a.Key).Group().Style(
		s.Height(kit.FileCardHeight),
		s.NoShrink(true),
	).Children(func() {
		if card.Failed {
			kit.FileCard(ui.ButtonBase().Key("att-retry:"+a.Key).
				Label(locales.ComposerRetryAttachment(a.Name)).
				Tooltip(locales.ComposerAttachmentFailedDetail(a.Error)).
				Style(s.Cursor(s.CursorPointer), s.Hover(s.BorderColor(s.Palette.Danger))).
				OnClick(func() { hub.RetryAttachment(a.Key) }), card)
		} else {
			kit.FileCard(ui.Row(), card)
		}
		attachmentRemoveButton("att-rm:"+a.Key, locales.ComposerRemoveAttachment(), func() {
			hub.RemoveAttachments(a.Key)
		})
	})
}

func viewImageAttachment(st *State, hub *session.Hub, act Actions, a session.StagedAttachment, src func() ui.ImageSource, pv stagedPreview) {
	failed := attachmentFailed(a)
	uploading := attachmentUploading(a)
	tip := a.Name
	border := theme.BorderSubtle
	hoverBorder := s.Palette.Accent
	label := locales.ImagePreviewTitle(a.Name)
	if failed {
		tip = locales.ComposerAttachmentFailedDetail(a.Error)
		border = theme.Line(s.Palette.Danger)
		hoverBorder = s.Palette.Danger
		label = locales.ComposerRetryAttachment(a.Name)
	}
	ui.Box().Key("att:"+a.Key).Group().Style(
		s.Width(attachmentThumb),
		s.Height(attachmentThumb),
		s.NoShrink(true),
	).Children(func() {
		btnKey := "att-preview:" + a.Key
		if failed {
			btnKey = "att-retry:" + a.Key
		}
		var btn ui.Element
		btn = ui.ButtonBase().Key(btnKey).Label(label).Tooltip(tip).Style(
			s.Width(attachmentThumb),
			s.Height(attachmentThumb),
			s.Radius(theme.RadiusLG),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(border),
			s.Overflow(s.Clip),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.BorderColor(hoverBorder)),
		).OnClick(func() {
			if failed {
				hub.RetryAttachment(a.Key)
				return
			}
			if i, ok := pv.index[a.Key]; ok && act.PreviewImages != nil {
				act.PreviewImages(pv.items, i, btn.Bounds())
			}
		})
		btn.Children(func() {
			if src != nil {
				ui.Image(src).Fit(ui.Cover).Style(s.Width(attachmentThumb), s.Height(attachmentThumb))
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
					kit.Spinner(theme.IconLG, theme.Cyan)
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
					theme.StaticIcon("circle-alert", theme.IconLG, s.Palette.Danger)
				})
			}
		})
		attachmentRemoveButton("att-rm:"+a.Key, locales.ComposerRemoveAttachment(), func() {
			hub.RemoveAttachments(a.Key)
		})
	})
}
