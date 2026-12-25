package composer

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	stashRowHeight     float32 = 40
	stashListMaxHeight float32 = 300
	stashSnippetRunes          = 90
)

var stashPulseFrames = []ui.Keyframe{
	{At: 0, Value: 1},
	{At: 120 * time.Millisecond, Value: 1.35, Ease: ui.EaseOut},
	{At: 260 * time.Millisecond, Value: 0.95, Ease: ui.EaseInOut},
	{At: 380 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
}

func stashSnippet(entry session.StashEntry) string {
	text := joinCollapsed(entry.Draft)
	if text == "" {
		return locales.ComposerStashEmptySnippet()
	}
	runes := []rune(text)
	if len(runes) > stashSnippetRunes {
		return string(runes[:stashSnippetRunes]) + "…"
	}
	return text
}

func joinCollapsed(text string) string {
	fields := make([]rune, 0, len(text))
	pendingSpace := false
	for _, r := range text {
		switch r {
		case ' ', '\t', '\r', '\n':
			if len(fields) > 0 {
				pendingSpace = true
			}
		default:
			if pendingSpace {
				fields = append(fields, ' ')
				pendingSpace = false
			}
			fields = append(fields, r)
		}
	}
	return string(fields)
}

func viewStashFooterButton(ts *theme.ThemeState, st *State, hub *session.Hub, cardAnchor ui.Element) {
	pulse := ui.Keyframes(stashPulseFrames)
	if st.StashPulseSig.Peek() > 0 {
		pulse.Play(stashPulseFrames)
	}
	ui.Watch(st.StashPulseSig.Get, func(next, prev uint64) {
		if next > prev {
			pulse.Play(stashPulseFrames)
		}
	})
	shown := func() bool { return len(st.StashEntriesSig.Get()) > 0 || st.StashOpen.Get() }
	ui.Show(shown, func() {
		btn := ui.ButtonBase().Key("composer-stash-tab").
			Label(func() string { return locales.ComposerStashTab(len(st.StashEntriesSig.Get())) }).
			Style(
				s.Height(theme.ControlSM),
				s.Padding(0, theme.Space1),
				s.Radius(theme.RadiusMD),
				s.Align(s.Center),
				s.Gap(theme.Space1),
				s.NoShrink(true),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if st.StashOpen.Get() {
						return theme.HoverBg
					}
					return s.Transparent
				}),
			)
		theme.ShortcutTooltip(ts, btn, locales.ComposerStashTooltip, kit.KeybindingHint(hub.KeyFor, "piggy.composer.stash"))
		btn.OnClick(func() {
			st.CloseMenu()
			st.StashOpen.Set(!st.StashOpen.Peek())
		})
		btn.Children(func() {
			theme.StaticIcon("bookmark", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
			ui.Text(func() string { return strconv.Itoa(len(st.StashEntriesSig.Get())) }).
				Style(
					theme.Text(theme.TextMD),
					s.TextColor(s.Palette.TextMuted),
					s.FontFeatures("tnum"),
					s.Scale(func() float32 { return pulse.Get() }),
				)
		})
	})
	viewStashPanel(ts, st, hub, cardAnchor)
}

func viewStashPanel(ts *theme.ThemeState, st *State, hub *session.Hub, anchor ui.Element) {
	ui.PopoverBase(anchor, st.StashOpen, func(panel ui.Element) {
		panel.Key("composer-stash-panel").
			Label(locales.ComposerStash()).
			Style(
				s.Width(s.Fill),
				s.Padding(theme.Space2),
				theme.PopoverSurface(),
				kit.PopoverMotion(ui.SideTop),
				s.Radius(theme.Radius2XL),
			)
		panel.Children(func() {
			ui.Dynamic(func() {
				entries := st.StashEntriesSig.Get()
				if len(entries) == 0 {
					shortcut := kit.KeybindingText(hub.KeyFor("piggy.composer.stash"))
					kit.EmptyState(kit.EmptyStateSpec{
						Key:   "composer-stash-empty",
						Size:  kit.EmptyRow,
						Kind:  kit.EmptyFirstUse,
						Title: locales.ComposerStashEmpty(shortcut),
					})
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space2), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
						theme.StaticIcon("bookmark", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
						ui.Text(locales.ComposerStash()).
							Style(
								theme.Text(theme.TextSM),
								s.FontWeight(600),
								s.TextColor(s.Palette.TextMuted),
							)
						ui.Spacer()
						ui.Text(strconv.Itoa(len(entries))).
							Style(
								theme.Text(theme.TextSM),
								s.TextColor(s.Palette.TextMuted),
								s.FontFeatures("tnum"),
							)
					})
					list := ui.List(st.StashEntriesSig, func(entry session.StashEntry) string { return entry.ID }, func(entry session.StashEntry, row ui.ListRow) {
						viewStashRow(ts, st, hub, entry)
					}).
						RowHeight(stashRowHeight).
						RowLabel(func(entry session.StashEntry) string { return stashSnippet(entry) }).
						RowStyle(s.Of(
							s.Direction(s.Horizontal),
							s.Align(s.Center),
							s.Gap(theme.Space2),
							s.Padding(0, theme.Space2),
							s.Radius(theme.RadiusMD),
							s.Hover(s.Background(theme.HoverBg)),
						))
					list.Style(
						s.Width(s.Fill),
						s.Padding(0),
						s.Gap(theme.SpaceHalf),
						s.Background(s.Transparent),
						s.BorderWidth(0),
						s.Height(func() float32 {
							return min(float32(len(entries))*(stashRowHeight+theme.SpaceHalf)-theme.SpaceHalf, stashListMaxHeight)
						}),
					)
				})
			})
		})
	}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 8, MatchWidth: true})
}

func viewStashRow(ts *theme.ThemeState, st *State, hub *session.Hub, entry session.StashEntry) {
	restore := ui.ButtonBase().Key("stash-restore:"+entry.ID).
		Label(locales.ComposerStashRestore(stashSnippet(entry))).
		Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Padding(theme.Space1, theme.Space1),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.Radius(theme.RadiusSM),
			s.Cursor(s.CursorPointer),
		)
	restore.OnClick(func() {
		st.StashOpen.Set(false)
		st.CloseMenu()
		if hub.RestoreStashEntry(entry.ID) {
			st.RefocusInput = true
		}
	})
	restore.Children(func() {
		theme.Glyph("file-text", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		ui.Text(stashSnippet(entry)).
			Style(
				theme.Text(theme.TextMD),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
				s.Grow(1),
				s.MinWidth(0),
			)
		if entry.AttachmentCount > 0 {
			ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				theme.StaticIcon("paperclip", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
				ui.Text(locales.ComposerStashAttachments(entry.AttachmentCount)).
					Style(
						theme.Text(theme.TextSM),
						s.TextColor(s.Palette.TextMuted),
						s.NoShrink(true),
					)
			})
		}
		ui.Text(session.FormatRelativeTime(entry.CreatedAt, time.Now())).
			Style(
				theme.Text(theme.TextSM),
				s.TextColor(s.Palette.TextMuted),
				s.NoShrink(true),
			)
	})
	del := ui.ButtonBase().Key("stash-delete:"+entry.ID).
		Label(locales.ComposerStashDelete()).
		Style(
			s.Width(theme.ControlMD),
			s.Height(theme.ControlMD),
			s.Radius(theme.RadiusSM),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.NoShrink(true),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.DangerSubtle)),
		)
	del.OnClick(func() {
		hub.DeleteStashEntry(entry.ID)
		if len(hub.StashEntries()) == 0 {
			st.StashOpen.Set(false)
		}
	})
	del.Children(func() {
		theme.StaticIconFor(del, "trash-2", theme.IconMD, s.Palette.TextMuted, s.Palette.Danger)
	})
}
