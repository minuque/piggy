package transcript

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	userCollapsedLines = 12
	userBodyLineHeight = 1.5
)

func userCollapsedMaxHeight(ts *theme.ThemeState) float32 {
	return ts.UISize.Get() * userBodyLineHeight * userCollapsedLines
}

func viewUserRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	c := ui.Current()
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

		overflows := ui.NewSignal(parsed.LikelyOverflow)
		relTime := session.FormatRelativeTime(row.Timestamp, time.Now())

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Align(style.End),
				style.Gap(6),
			).Children(func() {
				if hasBubble {
					bubble := ui.Column().Key("user-bubble:"+slot.ID).Style(
						style.MaxWidth(style.Percent(85)),
						style.Padding(10, 14),
						style.Gap(6),
						style.Radius(12),
						style.Background(theme.UserBubbleBg),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
					)
					if copyText != "" {
						bubble.ContextMenu(func(m *ui.Menu) {
							m.Item(locales.CopyMessage()).OnClick(func() {
								mygo.Clipboard.WriteText(copyText)
								c.Toast(locales.Copied())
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
							ui.Animate(heightExpandTx),
						)
						viewport.Children(func() {
							bodyInner := ui.Column().Style(
								style.MaxWidth(style.Fill),
								style.Gap(6),
								style.NoShrink(true),
							)
							bodyInner.Children(func() {
								viewUserParts(c, ts, st, hub, slot.ID, parts)
								if len(extraFiles) > 0 {
									ui.Row().Style(style.Gap(6), style.Wrap(true), style.MaxWidth(style.Fill)).Children(func() {
										for idx, f := range extraFiles {
											viewUserInlineChip(c, ts, fmt.Sprintf("%s:extra:%d", slot.ID, idx), "paperclip", f.Name, f.Path, style.Palette.Text, nil)
										}
									})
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
									ui.Animate(fadeOverlayTx),
									style.Enter(style.Opacity(0)),
									style.Exit(style.Opacity(0)),
								).PassThrough(true)
							})
						})

						ui.Show(func() bool { return overflows.Get() || expanded.Get() }, func() {
							ui.ButtonBase().
								Key("user-toggle:"+slot.ID).
								Label(func() string {
									if expanded.Get() {
										return locales.CommonCollapse()
									}
									return locales.CommonExpand()
								}).
								Style(
									style.AlignSelf(style.Start),
									style.Padding(1, 4),
									style.Radius(4),
									style.Cursor(style.CursorPointer),
									style.Hover(style.Background(theme.HoverBg)),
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
											return locales.CommonCollapse()
										}
										return locales.CommonExpand()
									}).Style(
										style.FontSize(12),
										style.FontWeight(500),
										style.TextColor(style.Palette.TextMuted),
									)
								})
						})
					})
				}

				if len(row.Images) > 0 {
					viewImageThumbnails(st, row.ID+":img", row.Images, locales.ImageLabel(), 120, 90, ui.Cover, true)
				}

				if copyText != "" || relTime != "" {
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(0, 2)).Children(func() {
						if copyText != "" {
							theme.SmallCopyIconButton(func() {
								mygo.Clipboard.WriteText(copyText)
							}).Key("copy:" + slot.ID)
						}
						if relTime != "" {
							ui.Text(relTime).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
						}
					})
				}
			})
		})
	})
}

func viewUserParts(c *ui.Context, ts *theme.ThemeState, st *State, hub *session.Hub, rowID string, parts []session.UserPart) {
	runStart := 0
	flushRun := func(end int) {
		if end <= runStart {
			return
		}
		run := parts[runStart:end]
		ui.RichText(func() {
			for i, part := range run {
				partKey := fmt.Sprintf("%s:p:%d", rowID, runStart+i)
				switch part.Kind {
				case session.UserPartText:
					ui.Text(part.Text)
				case session.UserPartMention:
					icon := "file-code"
					if part.IsDir {
						icon = "folder"
					}
					p := part.Path
					viewUserInlineChip(c, ts, partKey, icon, part.Label, p, style.Palette.Text, func() {
						mygo.Clipboard.WriteText(p)
						c.Toast(locales.PathCopied())
					})
				case session.UserPartCommand:
					fg := style.Palette.Text
					if part.Skill {
						fg = theme.Cyan
					}
					viewUserCommandChip(ts, partKey, part.Label, fg)
				case session.UserPartAttachment:
					tip := part.Path
					if tip == "" {
						tip = part.Label
					}
					var onClick func()
					if part.Path != "" {
						p := part.Path
						onClick = func() {
							mygo.Clipboard.WriteText(p)
							c.Toast(locales.PathCopied())
						}
					}
					viewUserInlineChip(c, ts, partKey, "paperclip", part.Label, tip, style.Palette.Text, onClick)
				case session.UserPartSessionRef:
					sid := part.SessionID
					var onClick func()
					if sid != "" && hub != nil {
						onClick = func() {
							hub.SelectSession(sid)
						}
					}
					viewUserInlineChip(c, ts, partKey, "sidebar", part.Label, part.Label, style.Palette.Accent, onClick)
				case session.UserPartLink:
					viewUserLinkChip(ts, st, partKey, part)
				}
			}
		}).Selectable().Style(
			style.FontSize(ts.UISize),
			style.LineHeight(userBodyLineHeight),
			style.TextColor(style.Palette.Text),
		)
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

func viewUserInlineChip(c *ui.Context, ts *theme.ThemeState, key, icon, label, tip string, fg style.Color, onClick func()) {
	chipStyle := []style.Attr{
		style.Align(style.Center),
		style.Gap(4),
		style.Padding(1, 6),
		style.Margin(0, 2),
		style.Radius(5),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
	}
	content := func(el ui.Element) {
		theme.GlyphFor(el, icon, 12, style.Palette.TextMuted)
		ui.Text(label).Style(
			style.FontSize(func() float32 { return max(11.5, ts.UISize.Get()-1.5) }),
			style.FontWeight(500),
			style.TextColor(fg),
			style.SingleLine(true),
		)
	}
	if onClick != nil {
		btn := ui.ButtonBase().Key(key).Label(label).Style(chipStyle...).Style(
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
		).OnClick(onClick)
		if tip != "" {
			btn.Tooltip(tip)
		}
		btn.Children(func() { content(btn) })
		return
	}
	box := ui.Row().Key(key).Style(chipStyle...)
	if tip != "" {
		box.Tooltip(tip)
	}
	box.Children(func() { content(box) })
}

func viewUserCommandChip(ts *theme.ThemeState, key, label string, fg style.Color) {
	ui.Row().Key(key).Tooltip("/"+label).Style(
		style.Align(style.Center),
		style.Gap(2),
		style.Padding(1, 6),
		style.Margin(0, 2),
		style.Radius(5),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
	).Children(func() {
		ui.Text("/"+label).Style(
			style.Font(ts.MonoFont),
			style.FontSize(func() float32 { return max(11, ts.CodeSize.Get()-0.5) }),
			style.FontWeight(500),
			style.TextColor(fg),
			style.SingleLine(true),
		)
	})
}

func viewUserLinkChip(ts *theme.ThemeState, st *State, key string, part session.UserPart) {
	rawURL := part.URL
	open := func() {
		if st != nil && st.openExternal != nil {
			st.openExternal(rawURL)
		}
	}
	menu := func(m *ui.Menu) {
		m.Item(locales.LinkCopy()).OnClick(func() {
			mygo.Clipboard.WriteText(rawURL)
		})
		if st != nil && st.openExternal != nil {
			m.Item(locales.LinkOpen()).OnClick(open)
		}
	}
	if part.Site != "" {
		btn := ui.ButtonBase().
			Key(key).
			Label(part.Label).
			Tooltip(rawURL).
			ContextMenu(menu).
			Style(
				style.Align(style.Center),
				style.Gap(4),
				style.Padding(1, 5),
				style.Margin(0, 2),
				style.Radius(5),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(theme.HoverBg)),
			).
			OnClick(open)
		btn.Children(func() {
			theme.VendorLogo(part.Site, 13)
			ui.Text(part.Label).Style(
				style.FontSize(func() float32 { return max(12, ts.UISize.Get()-1) }),
				style.FontWeight(500),
				style.TextColor(theme.Cyan),
				style.SingleLine(true),
			)
		})
		return
	}
	ui.Text(part.Label).
		Key(key).
		Tooltip(rawURL).
		ContextMenu(menu).
		Style(
			style.TextColor(theme.Cyan),
			style.FontWeight(500),
			style.DottedUnderline(true),
			style.Cursor(style.CursorPointer),
		).
		OnClick(open)
}

func viewUserReplyCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, part session.UserPart) {
	excerpt := strings.Join(strings.Fields(part.Quote), " ")
	if excerpt == "" {
		excerpt = part.Label
	}
	ui.Column().Style(style.MaxWidth(style.Fill), style.Gap(4)).Children(func() {
		btn := ui.ButtonBase().
			Key(key).
			Label(locales.JumpToQuotedReply(part.Label)).
			Style(
				style.MaxWidth(style.Fill),
				style.Align(style.Stretch),
				style.Gap(8),
				style.Padding(4, 8, 4, 4),
				style.Radius(6),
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
				style.Radius(1),
				style.Background(style.Palette.Border),
				style.NoShrink(true),
			)
			ui.Text(excerpt).Style(
				style.FontSize(12.5),
				style.TextColor(style.Palette.TextMuted),
				style.MaxLines(2),
				style.Grow(1),
				style.MinWidth(0),
			)
			theme.StaticIconFor(btn, "chevron-right", 13, style.Palette.TextMuted, style.Palette.Text)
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
