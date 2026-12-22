package transcript

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	userCollapsedLines = 12
	userBodyLineHeight = 1.5
)

var userMetaFlyTx = &ui.Transition{
	Animation: ui.Animation{Duration: theme.MotionFast, Delay: theme.MotionBase, Ease: ui.EaseOut},
	Opacity:   true,
}

func userCollapsedMaxHeight(ts *theme.ThemeState) float32 {
	return ts.UISize.Get() * userBodyLineHeight * userCollapsedLines
}

func viewUserRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	c := ui.Current()
	st.uiCtx = c
	expandKey := "user:" + slot.ID
	expanded := ui.NewSignal(isExpanded(hub, expandKey))

	ui.Dynamic(func() {
		row := slot.Row.Get()
		var parsed session.ParsedUserMessage
		if row.UserMsg != nil {
			parsed = *row.UserMsg
		} else {
			parsed = session.ParseUserMessage(row.Text, len(row.Images))
		}
		copyText := parsed.CopyText
		parts := parsed.Parts
		extraFiles := parsed.ExtraFiles
		hasBubble := len(parts) > 0 || len(extraFiles) > 0 || len(row.Images) == 0
		if !hasBubble {
			copyText = ""
		}
		if len(parts) == 0 && len(extraFiles) == 0 && len(row.Images) == 0 {
			parts = []session.UserPart{{Kind: session.UserPartText, Text: locales.AttachmentMessage()}}
		}

		fly := slot.flying
		slot.flying = false
		overflows := ui.NewSignal(parsed.LikelyOverflow)
		relTime := session.FormatRelativeTime(row.Timestamp, time.Now())

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Align(style.End),
				style.Gap(theme.Space2),
			).Children(func() {
				if hasBubble {
					bubble := ui.Column().Key("user-bubble:"+slot.ID).Style(
						style.MaxWidth(style.Percent(85)),
						style.Padding(theme.Space2, theme.Space4),
						style.Gap(theme.Space2),
						style.Radius(theme.RadiusXL),
						style.Background(theme.UserBubbleBg),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
					)
					if fly {
						bubble.Style(ui.Animate(kit.SendLandTx))
					}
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
										setExpanded(hub, expandKey, next)
									}).
									Children(func() {
										ui.Text(func() string {
											if expanded.Get() {
												return locales.UserMessageShowLess()
											}
											return locales.UserMessageShowMore()
										}).Style(
											theme.Text(theme.TextSM),
											style.FontWeight(500),
										)
									})
							})
						})
					})
				}

				if len(row.Images) > 0 {
					viewImageThumbnails(st, row.ID+":img", row.Images, locales.ImageLabel(), 120, 90, ui.Cover, true)
				}

				entryID := forkableEntryID(hub, row)
				if copyText != "" || relTime != "" || entryID != "" {
					metaAttrs := []style.Attr{style.Gap(theme.Space2), style.Align(style.Center), style.Padding(0, theme.SpaceHalf)}
					if fly {
						metaAttrs = append(metaAttrs, ui.Animate(userMetaFlyTx), style.Enter(style.Opacity(0)))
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
			viewUserReplyCard(ts, st, hub, fmt.Sprintf("%s:reply:%d", rowID, i), part)
			runStart = i + 1
		}
	}
	flushRun(len(parts))
}

func viewUserReplyCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, part session.UserPart) {
	excerpt := strings.Join(strings.Fields(part.Quote), " ")
	if excerpt == "" {
		excerpt = part.Label
	}
	ui.Column().Style(style.MaxWidth(style.Fill), style.Gap(theme.Space1)).Children(func() {
		btn := ui.ButtonBase().
			Key(key).
			Label(locales.JumpToQuotedReply(part.Label)).
			Style(
				style.MaxWidth(style.Fill),
				style.Align(style.Stretch),
				style.Gap(theme.Space2),
				style.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space1),
				style.Radius(theme.RadiusSM),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(theme.HoverBg)),
			).
			OnClick(func() {
				if hub != nil && part.SessionID != "" && part.SessionID != hub.ActiveSessionID {
					hub.SelectSession(part.SessionID)
					return
				}
				if st != nil && part.EntryID != "" {
					st.ScrollToRowID(part.EntryID)
				}
			})
		btn.Children(func() {
			ui.Box().Style(
				style.Width(2),
				style.Radius(theme.Radius2XS),
				style.Background(style.Palette.Border),
				style.NoShrink(true),
			)
			ui.Text(excerpt).Style(
				theme.Text(theme.TextMD),
				style.TextColor(style.Palette.TextMuted),
				style.MaxLines(2),
				style.Grow(1),
				style.MinWidth(0),
			)
			theme.StaticIconFor(btn, "chevron-right", 14, style.Palette.TextMuted, style.Palette.Text)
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
