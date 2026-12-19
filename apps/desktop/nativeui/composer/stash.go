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
	stashTabHeight     float32 = 24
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

func viewStashTab(ts *theme.ThemeState, st *State, hub *session.Hub) ui.Element {
	row := ui.Row().Key("composer-stash-anchor").Style(
		s.Width(s.Fill),
		s.Height(func() float32 {
			if len(st.StashEntriesSig.Get()) > 0 {
				return stashTabHeight
			}
			return 0
		}),
		s.Justify(s.End),
		s.Align(s.End),
	)
	row.Children(func() {
		ui.Show(func() bool { return len(st.StashEntriesSig.Get()) > 0 }, func() {
			viewStashTabButton(ts, st, hub)
		})
	})
	return row
}

func viewStashTabButton(ts *theme.ThemeState, st *State, hub *session.Hub) {
	pulse := ui.Keyframes(stashPulseFrames)
	if st.StashPulseSig.Peek() > 0 {
		pulse.Play(stashPulseFrames)
	}
	ui.Watch(st.StashPulseSig.Get, func(next, prev uint64) {
		if next > prev {
			pulse.Play(stashPulseFrames)
		}
	})
	btn := ui.ButtonBase().Key("composer-stash-tab").
		Label(func() string { return locales.ComposerStashTab(len(st.StashEntriesSig.Get())) }).
		Style(
			s.Padding(2, 9),
			s.MarginRight(10),
			s.Radius(8),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Align(s.Center),
			s.Gap(5),
			s.NoShrink(true),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		)
	theme.ShortcutTooltip(ts, btn, locales.ComposerStashTooltip, kit.KeybindingHint(hub.KeyFor, "piggy.composer.stash"))
	btn.OnClick(func() {
		st.CloseMenu()
		st.StashOpen.Set(!st.StashOpen.Peek())
	})
	btn.Children(func() {
		theme.StaticIcon("bookmark", 13, s.Palette.TextMuted)
		ui.Text(func() string { return locales.ComposerStashTab(len(st.StashEntriesSig.Get())) }).
			Style(
				s.FontSize(func() float32 { return ts.FontPx(12) }),
				s.FontWeight(500),
				s.TextColor(s.Palette.TextMuted),
				s.Scale(func() float32 { return pulse.Get() }),
			)
	})
}

func viewStashPanel(ts *theme.ThemeState, st *State, hub *session.Hub, anchor ui.Element) {
	ui.PopoverBase(anchor, st.StashOpen, func(panel ui.Element) {
		panel.Key("composer-stash-panel").
			Label(locales.ComposerStash()).
			Style(
				s.Width(s.Fill),
				s.Padding(6),
				s.Radius(14),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Color: s.RGBA(0, 0, 0, 0.28)}),
			)
		panel.Children(func() {
			ui.Dynamic(func() {
				entries := st.StashEntriesSig.Get()
				if len(entries) == 0 {
					shortcut := kit.KeybindingText(hub.KeyFor("piggy.composer.stash"))
					ui.Text(locales.ComposerStashEmpty(shortcut)).
						Key("composer-stash-empty").
						Style(
							s.Padding(10, 10),
							s.FontSize(func() float32 { return ts.FontPx(12.5) }),
							s.TextColor(s.Palette.TextMuted),
							s.MaxLines(3),
						)
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(4, 8), s.Align(s.Center), s.Gap(6)).Children(func() {
						theme.StaticIcon("bookmark", 13, s.Palette.TextMuted)
						ui.Text(locales.ComposerStash()).
							Style(
								s.FontSize(func() float32 { return ts.FontPx(12) }),
								s.FontWeight(600),
								s.TextColor(s.Palette.TextMuted),
							)
						ui.Spacer()
						ui.Text(strconv.Itoa(len(entries))).
							Style(
								s.FontSize(func() float32 { return ts.FontPx(12) }),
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
							s.Gap(8),
							s.Padding(0, 6),
							s.Radius(8),
							s.Hover(s.Background(theme.HoverBg)),
						))
					list.Style(
						s.Width(s.Fill),
						s.Padding(0),
						s.Background(s.Transparent),
						s.BorderWidth(0),
						s.Height(func() float32 {
							return min(float32(len(entries))*stashRowHeight, stashListMaxHeight)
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
			s.Padding(4, 4),
			s.Gap(8),
			s.Align(s.Center),
			s.Radius(6),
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
		theme.Glyph("file-text", 14, s.Palette.TextMuted)
		ui.Text(stashSnippet(entry)).
			Style(
				s.FontSize(func() float32 { return ts.FontPx(13) }),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
				s.Grow(1),
				s.MinWidth(0),
			)
		if entry.AttachmentCount > 0 {
			ui.Row().Style(s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				theme.StaticIcon("paperclip", 12, s.Palette.TextMuted)
				ui.Text(locales.ComposerStashAttachments(entry.AttachmentCount)).
					Style(
						s.FontSize(func() float32 { return ts.FontPx(11.5) }),
						s.TextColor(s.Palette.TextMuted),
						s.NoShrink(true),
					)
			})
		}
		ui.Text(session.FormatRelativeTime(entry.CreatedAt, time.Now())).
			Style(
				s.FontSize(func() float32 { return ts.FontPx(11.5) }),
				s.TextColor(s.Palette.TextMuted),
				s.NoShrink(true),
			)
	})
	del := ui.ButtonBase().Key("stash-delete:"+entry.ID).
		Label(locales.ComposerStashDelete()).
		Style(
			s.Width(26),
			s.Height(26),
			s.Radius(6),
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
		theme.StaticIconFor(del, "trash-2", 14, s.Palette.TextMuted, theme.DangerSolid)
	})
}
