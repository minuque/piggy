package transcript

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	userCollapsedLines = 12
	userBodyLineHeight = theme.UserMarkdownLineHeight
)

func userCollapsedMaxHeight(ts *theme.ThemeState) float32 {
	return ts.UISize.Get() * userBodyLineHeight * userCollapsedLines
}

type userBody struct {
	copyText       string
	parts          []session.UserPart
	extraFiles     []session.AttachedFile
	likelyOverflow bool
	bubble         bool
}

func userBodyOf(row session.TimelineRow) userBody {
	parsed := row.UserMsg
	if parsed == nil {
		fresh := session.ParseUserMessage(row.Text, len(row.Images))
		parsed = &fresh
	}
	if len(parsed.Parts) > 0 || len(parsed.ExtraFiles) > 0 {
		return userBody{parsed.CopyText, parsed.Parts, parsed.ExtraFiles, parsed.LikelyOverflow, true}
	}
	if len(row.Images) > 0 {
		return userBody{}
	}
	return userBody{
		copyText: parsed.CopyText,
		parts:    []session.UserPart{{Kind: session.UserPartText, Text: locales.AttachmentMessage()}},
		bubble:   true,
	}
}

func viewUserRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	fly := slot.flying
	slot.flying = false
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		lane := ui.Column().Style(style.MaxWidth(ts.ChatWidthLength), style.Width(style.Fill))
		if fly {
			lane.Style(kit.SendLandMotion())
		}
		lane.Children(func() { viewUserContent(ts, st, hub, slot, fly) })
	})
}

func viewUserContent(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot, fly bool) {
	c := ui.Current()
	st.uiCtx = c
	expandKey := "user:" + slot.ID
	expanded := ui.NewSignal(isExpanded(hub, expandKey))

	body := ui.NewMemoFunc(func() userBody { return userBodyOf(slot.Row.Get()) }, func(a, b userBody) bool { return reflect.DeepEqual(a, b) })
	content := ui.Column().Group().Style(
		style.Width(style.Fill),
		style.NoShrink(true),
		style.Align(style.End),
		style.Gap(theme.Space2),
	)
	if fly {
		content.Style(ui.Animate(kit.RowFadeTx), style.Enter(style.Opacity(0)))
	}
	content.Children(func() {
		ui.Dynamic(func() {
			b := body.Get()
			if !b.bubble {
				return
			}
			parts, extraFiles, copyText := b.parts, b.extraFiles, b.copyText
			overflows := ui.NewSignal(b.likelyOverflow)
			bubble := ui.Column().Key("user-bubble:"+slot.ID).Style(
				style.MaxWidth(style.Percent(85)),
				style.Padding(theme.Space2, theme.Space4),
				style.Gap(theme.Space2),
				style.Radius(theme.RadiusXL),
				style.Background(theme.UserBubbleBg),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			)
			if copyText != "" {
				bubble.ContextMenu(func(m *ui.Menu) {
					kit.StyleMenu(m)
					kit.MenuItem(m, locales.CopyMessage(), "copy", func() {
						mygo.Clipboard.WriteText(copyText)
						c.AddToast(ui.Toast{Title: locales.Copied(), Type: "success"})
					})
				})
			}
			bubble.Children(func() {
				viewport := ui.Box().Style(
					style.MaxWidth(style.Fill),
					style.MaxHeight(func() style.Length {
						if expanded.Get() {
							return style.Auto
						}
						return style.Px(userCollapsedMaxHeight(ts))
					}),
					style.Overflow(style.Clip),
					ui.Animate(kit.HeightTx),
				)
				viewport.Children(func() {
					bodyInner := ui.Column().Style(
						style.MaxWidth(style.Fill),
						style.Gap(theme.Space2),
						style.NoShrink(true),
					)
					bodyInner.Children(func() {
						viewUserParts(ts, st, hub, slot.ID, parts)
						if len(extraFiles) > 0 {
							viewAttachmentLinks(st, slot.ID+":extra", extraFiles)
						}
					})
					innerSize := bodyInner.Size()
					ui.Watch(func() float32 { return innerSize.Get().Height }, func(h, _ float32) {
						if h <= 0 {
							return
						}
						overflows.Set(h > userCollapsedMaxHeight(ts)+2)
					})

					ui.Show(func() bool { return !expanded.Get() && overflows.Get() }, func() {
						ui.Box().Style(
							style.Position(style.Absolute),
							style.Left(0),
							style.Right(0),
							style.Bottom(0),
							style.Height(36),
							ui.GradientFill(ui.LinearGradient{
								Angle: 180,
								From:  theme.UserBubbleBg.Alpha(0),
								To:    theme.UserBubbleBg,
							}),
							ui.Animate(kit.FadeTx),
							style.Enter(style.Opacity(0)),
							style.Exit(style.Opacity(0)),
						).PassThrough(true)
					})
				})

				ui.Show(func() bool { return overflows.Get() || expanded.Get() }, func() {
					ui.Box().Style(style.AlignSelf(style.End)).Selectable().Children(func() {
						ui.ButtonBase().
							Key("user-toggle:"+slot.ID).
							Label(func() string {
								if expanded.Get() {
									return locales.UserMessageShowLess()
								}
								return locales.UserMessageShowMore()
							}).
							Style(
								style.Padding(theme.SpaceHalf, theme.Space2),
								style.Radius(theme.RadiusSM),
								style.Cursor(style.CursorPointer),
								style.TextColor(style.Palette.TextMuted),
								style.Hover(style.Background(theme.HoverBg), style.TextColor(style.Palette.Text)),
							).
							OnClick(func() {
								st.HoldPlace()
								next := !expanded.Peek()
								expanded.Set(next)
								st.setExpanded(hub, expandKey, next)
							}).
							Children(func() {
								ui.Text(func() string {
									if expanded.Get() {
										return locales.UserMessageShowLess()
									}
									return locales.UserMessageShowMore()
								}).Style(
									theme.Text(theme.TextSM),
									style.FontWeight(theme.WeightMedium),
								)
							})
					})
				})
			})
		})
		ui.Dynamic(func() {
			row, copyText := slot.Row.Get(), body.Get().copyText
			relTime := session.FormatRelativeTime(row.Timestamp, time.Now())
			if len(row.Images) > 0 {
				viewImageThumbnails(st, row.ID+":img", row.Images, locales.ImageLabel(), 120, 90, ui.Cover, true)
			}

			entryID := forkableEntryID(hub, row)
			if copyText != "" || relTime != "" || entryID != "" {
				metaAttrs := []style.Attr{
					style.Gap(theme.Space2),
					style.Align(style.Center),
					style.Padding(0, theme.SpaceHalf),
					style.Opacity(0),
					style.GroupHover(style.Opacity(1)),
					style.FocusWithin(style.Opacity(1)),
					ui.Animate(kit.FadeTx),
				}
				ui.Row().Style(metaAttrs...).Children(func() {
					if copyText != "" {
						theme.SmallCopyIconButton(func() {
							mygo.Clipboard.WriteText(copyText)
						}).Key("copy:" + slot.ID)
					}
					forkEntryButton(st, hub, slot.ID, entryID)
					if relTime != "" {
						ui.Text(relTime).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
					}
				})
			}
		})
	})
}

func viewUserParts(ts *theme.ThemeState, st *State, hub *session.Hub, rowID string, parts []session.UserPart) {
	runStart := 0
	flushRun := func(end int) {
		if end <= runStart {
			return
		}
		src := userPartsMarkdown(parts[runStart:end])
		key := fmt.Sprintf("%s:md:%d", rowID, runStart)
		ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
			markdown.View(src, &st.UserMDOpts).Key(key)
		})
	}

	for i, part := range parts {
		if part.Kind == session.UserPartReplyRef {
			flushRun(i)
			viewUserReplyCard(ts, st, fmt.Sprintf("%s:reply:%d", rowID, i), part)
			runStart = i + 1
		}
	}
	flushRun(len(parts))
}

func viewUserReplyCard(ts *theme.ThemeState, st *State, key string, part session.UserPart) {
	excerpt := strings.Join(strings.Fields(richtext.ParseMarkdown(part.Quote).PlainText()), " ")
	if excerpt == "" {
		excerpt = part.Label
	}
	ui.Column().Style(style.MaxWidth(style.Fill), style.Gap(theme.Space2)).Children(func() {
		btn := ui.ButtonBase().
			Key(key).
			Group().
			Label(locales.JumpToQuotedReply(part.Label)).
			Style(
				style.MaxWidth(style.Fill),
				style.Align(style.Stretch),
				style.Gap(theme.Space2),
				style.Padding(0, 0, 0, theme.SpaceHalf),
				style.TextColor(style.Palette.TextMuted),
				style.Cursor(style.CursorPointer),
				style.Hover(style.TextColor(style.Palette.Text)),
			).
			OnClick(func() {
				st.OpenQuote(part.SessionID, part.EntryID, part.Quote)
			})
		btn.Children(func() {
			ui.Box().Style(
				style.Width(2),
				style.Radius(theme.Radius2XS),
				style.Background(style.Palette.Border),
				style.GroupHover(style.Background(style.Palette.TextMuted)),
				style.NoShrink(true),
			)
			ui.Text(excerpt).Style(
				theme.Text(theme.TextMD),
				style.MaxLines(2),
				style.Grow(1),
				style.MinWidth(0),
			)
		})
		if part.Comment != "" {
			ui.Text(part.Comment).Selectable().Style(
				style.FontSize(ts.UISize),
				style.LineHeight(userBodyLineHeight),
				style.TextColor(style.Palette.Text),
			)
		}
	})
}
