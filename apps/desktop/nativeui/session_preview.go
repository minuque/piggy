package nativeui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type previewMessage struct {
	id   string
	user bool
	text string
}

type previewPage struct {
	items  []gateway.TranscriptItem
	start  int
	more   bool
	loaded bool
	err    string
}

func previewMessages(items []gateway.TranscriptItem) []previewMessage {
	var out []previewMessage
	for _, item := range items {
		if item.Role != "user" && item.Role != "assistant" {
			continue
		}
		text := session.JoinTextParts(item.Content)
		if item.Role == "user" {
			text = session.ParseUserMessage(text, 0).CopyText
		}
		if text = strings.TrimSpace(text); text != "" {
			out = append(out, previewMessage{id: item.ID, user: item.Role == "user", text: text})
		}
	}
	return out
}

func (w *Workbench) loadPreviewPage(id string, state *ui.Signal[previewPage]) {
	client := w.hub.Client
	if client == nil {
		return
	}
	held := state.Peek()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var page *gateway.TranscriptPageResponse
		var err error
		if held.more && len(held.items) > 0 {
			page, err = client.TranscriptBefore(ctx, id, fmt.Sprintf("%d:%s", held.start, held.items[0].ID))
		} else {
			page, err = client.TranscriptPage(ctx, id, "", "")
		}
		w.runUI(func() {
			switch {
			case err != nil:
				next := held
				next.loaded, next.err = true, err.Error()
				state.Set(next)
			case page != nil:
				items := page.Items
				if page.Prepend != nil {
					items = append(slices.Clone(page.Prepend), held.items...)
				}
				state.Set(previewPage{items: items, start: page.Start, more: page.HasMore, loaded: true})
			}
		})
	}()
}

func (w *Workbench) viewSessionPreview() {
	kit.DialogFor(w.sessionPreview, func(id string, panel ui.Element) {
		title := ""
		if meta, ok := w.hub.SessionByID(id); ok {
			title = w.hub.SessionTitle(meta)
		}
		state := ui.NewSignalFunc(previewPage{}, nil)
		w.loadPreviewPage(id, state)
		panel.Key("session-preview").Label(title).Style(
			theme.PageDialogSurface(),
			s.Width(w.themeState.PreviewDialogWidth),
			kit.DialogPanelMotion(),
			s.Direction(s.Vertical),
			s.Background(s.Palette.Background),
		)
		panel.Children(func() {
			base := &w.transcript.MDOpts
			opts := w.themeState.MarkdownOptions(ui.Current().Theme())
			opts.ShareSelection, opts.OnLink, opts.LoadImage = true, base.OnLink, base.LoadImage
			opts.LinkColor, opts.LinkIcon = base.LinkColor, base.LinkIcon
			ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4, theme.Space3, theme.Space6), s.Gap(theme.Space3), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border), s.NoShrink(true)).Children(func() {
				kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold), s.Grow(1), s.MinWidth(0), s.SingleLine(true)))
				closeBtn := kit.SquareButton(locales.CommonClose(), theme.ControlMD).Key("session-preview-close")
				closeBtn.Children(func() {
					theme.MutedGlyphFor(closeBtn, "x", theme.IconLG)
				})
				closeBtn.OnClick(func() { w.sessionPreview.Set("") })
			})
			ui.Dynamic(func() {
				page := state.Get()
				switch {
				case !page.loaded:
					kit.Skeleton(kit.SkeletonCompactCard)
					return
				case page.err != "":
					ui.Text(page.err).Selectable().Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Danger), s.Padding(theme.Space6))
				}
				if page.more {
					ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space2), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
						kit.SmallGhostButton(locales.ArchivePreviewEarlier()).Key("session-preview-earlier").OnClick(func() {
							w.loadPreviewPage(id, state)
						})
					})
				}
				messages := previewMessages(page.items)
				if len(messages) == 0 && page.err == "" {
					ui.Text(locales.ArchivePreviewEmpty()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.Padding(theme.Space6))
					return
				}
				ui.List(messages, func(m previewMessage) string { return m.id }, func(m previewMessage, _ ui.ListRow) {
					ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space6), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.MaxWidth(w.themeState.ChatWidthLength)).Children(func() {
							if !m.user {
								markdown.View(m.text, opts)
								return
							}
							ui.Text(m.text).Selectable().Style(theme.Text(theme.TextMD), s.AlignSelf(s.End), s.MaxWidth(s.Percent(80)), s.Padding(theme.Space2, theme.Space3), s.Radius(theme.RadiusLG), s.Background(theme.SubtleBg))
						})
					})
				}).
					EstimatedRowHeight(96).
					Label(title).
					Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
					Key("session-preview-list")
			})
		})
	})
}
