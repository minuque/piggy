package composer

import (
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
	attachmentThumb   = float32(56)
	attachmentMaxW    = float32(176)
	attachmentIconBox = float32(36)
	pastePreviewW     = float32(104)
	pastePreviewLines = 3
)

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
				s.Height(attachmentThumb),
				s.Padding(theme.Space1, theme.Space3, theme.Space1, theme.Space2),
				s.Gap(theme.Space2),
				s.Radius(theme.RadiusMD),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
				s.Align(s.Center),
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

func viewFileAttachment(st *State, hub *session.Hub, a session.StagedAttachment) {
	failed := attachmentFailed(a)
	uploading := attachmentUploading(a)
	border := theme.BorderSubtle
	if failed {
		border = s.Palette.Danger.Alpha(0.45)
	}
	sub := ""
	switch {
	case uploading:
		sub = locales.ComposerAttachmentUploading()
	case failed:
		sub = locales.ComposerAttachmentFailedRetry()
	case a.Size > 0:
		sub = FormatAttachmentSize(a.Size)
	}

	ui.Box().Key("att:"+a.Key).Group().Style(
		s.Height(attachmentThumb),
		s.NoShrink(true),
	).Children(func() {
		renderContent := func() {
			ui.Box().Style(
				s.Width(attachmentIconBox),
				s.Height(attachmentIconBox),
				s.Radius(theme.RadiusSM),
				s.Background(theme.HoverBg),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
			).Children(func() {
				switch {
				case uploading:
					theme.StaticIcon("circle-dashed", theme.IconLG, theme.Cyan)
				case failed:
					theme.StaticIcon("circle-alert", theme.IconLG, s.Palette.Danger)
				default:
					theme.FileIcon(a.Name, false, theme.IconLG)
				}
			})
			ui.Column().Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
				ui.Text(a.Name).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Text), s.SingleLine(true))
				if sub != "" {
					ui.Text(sub).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				}
			})
		}

		if failed {
			btn := ui.ButtonBase().Key("att-retry:"+a.Key).
				Label(locales.ComposerRetryAttachment(a.Name)).
				Tooltip(locales.ComposerAttachmentFailedDetail(a.Error)).
				Style(
					s.Height(attachmentThumb),
					s.MaxWidth(attachmentMaxW),
					s.Padding(0, theme.Space3, 0, theme.Space2),
					s.Gap(theme.Space2),
					s.Radius(theme.RadiusMD),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(border),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Hover(s.BorderColor(s.Palette.Danger)),
				).OnClick(func() {
				hub.RetryAttachment(a.Key)
			})
			btn.Children(renderContent)
		} else {
			ui.Row().Style(
				s.Height(attachmentThumb),
				s.MaxWidth(attachmentMaxW),
				s.Padding(0, theme.Space3, 0, theme.Space2),
				s.Gap(theme.Space2),
				s.Radius(theme.RadiusMD),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(border),
				s.Align(s.Center),
			).Children(renderContent)
		}
		attachmentRemoveButton("att-rm:"+a.Key, locales.ComposerRemoveAttachment(), func() {
			removeStaged(st, hub, a.Key)
		})
	})
}

func viewImageAttachment(st *State, hub *session.Hub, act Actions, a session.StagedAttachment, src ui.ImageSource, pv stagedPreview) {
	failed := attachmentFailed(a)
	uploading := attachmentUploading(a)
	tip := a.Name
	border := theme.BorderSubtle
	hoverBorder := s.Palette.Accent
	label := locales.ImagePreviewTitle(a.Name)
	if failed {
		tip = locales.ComposerAttachmentFailedDetail(a.Error)
		border = s.Palette.Danger.Alpha(0.45)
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
		btn := ui.ButtonBase().Key(btnKey).Label(label).Tooltip(tip).Style(
			s.Width(attachmentThumb),
			s.Height(attachmentThumb),
			s.Radius(theme.RadiusMD),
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
					theme.StaticIcon("circle-dashed", theme.IconLG, theme.Cyan)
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
			removeStaged(st, hub, a.Key)
		})
	})
}
