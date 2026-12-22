package composer

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const menuRowHeight = theme.ControlLG

func viewPopup(ts *theme.ThemeState, st *State, hub *session.Hub, anchor ui.Element) {
	ui.Show(func() bool { return len(st.MenuItems.Get()) > 0 }, func() {
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, Offset: 6, MatchWidth: true}, func(panel ui.Element) {
			panel.Style(kit.PopoverMotion(ui.SideTop))
			viewMenuCard(ts, st, hub)
		})
	})
}

func viewMenuCard(ts *theme.ThemeState, st *State, hub *session.Hub) {
	card := ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2),
		s.Radius(theme.Radius2XL),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
	card.Children(func() {
		list := ui.List(st.MenuItems, func(it MenuItem) string { return it.Key }, func(it MenuItem, row ui.ListRow) {
			row.Element().OnClick(func() { applyMenuItem(ts, st, hub, it) })
			viewMenuRow(ts, it)
		}).
			Select(st.MenuSel).
			RowHeight(menuRowHeight).
			RowLabel(func(it MenuItem) string { return it.Name }).
			SelectionColor(theme.SelectedBg).
			SelectionTextColor(s.Palette.Text).
			RowStyle(s.Of(
				s.Direction(s.Horizontal),
				s.Align(s.Center),
				s.Gap(theme.Space2),
				s.Padding(0, theme.Space3),
				s.Radius(theme.RadiusMD),
				s.Hover(s.Background(theme.HoverBg)),
			)).
			Label(locales.ComposerSuggestions())
		list.KeepFocus().Key("composer-menu")
		list.Style(s.Width(s.Fill), s.MinHeight(0), s.Padding(0), s.Height(func() float32 {
			return float32(min(len(st.MenuItems.Get()), 9)) * menuRowHeight
		}))
		st.MenuList = list
	})
}

func viewMenuRow(ts *theme.ThemeState, it MenuItem) {
	switch it.Kind {
	case "file", "directory":
		theme.FileIcon(it.Name, it.Kind == "directory", 16)
		kit.MiddleText(it.Name, kit.FileTail(it.Name), func() s.Attr { return s.Of(s.FontSize(ts.FontPx(theme.TextMD)), s.FontWeight(500)) }).Style(s.Grow(0), s.Shrink(0.25))
	case "session":
		theme.StaticIcon("message-square", 16, s.Palette.Text)
		kit.CutTip(ui.Text(it.Name).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.SingleLine(true), s.MinWidth(0)))
	default:
		ui.Text("/"+it.Name).Style(theme.Text(theme.TextMD), s.FontWeight(600), s.SingleLine(true), s.NoShrink(true))
	}
	if it.Kind == "file" || it.Kind == "directory" {
		kit.MiddleText(it.Detail, kit.PathTail(it.Detail), func() s.Attr { return s.FontSize(ts.FontPx(theme.TextMD)) }, s.TextColor(s.Palette.TextMuted))
	} else {
		kit.CutTip(ui.Text(it.Detail).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0)))
	}
	if it.Kind == "extension" {
		ui.Text(locales.ComposerExtCommand()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true))
	}
}

func applyMenuItem(ts *theme.ThemeState, st *State, hub *session.Hub, it MenuItem) {
	trig := st.Trigger.Peek()
	if trig == nil {
		return
	}
	switch it.Kind {
	case "builtin":
		hub.Draft = ""
		st.Reset("")
		switch it.Name {
		case "compact":
			hub.RunCompact("")
		case "reload":
			hub.RunReload()
		case "new":
			hub.CreateSession("")
		case "tree":
			hub.OpenTree(hub.ActiveSessionID)
		case "clone":
			hub.ForkSession("")
		case "export":
			hub.ExportSession(hub.ActiveSessionID, "html")
		}
		return
	}
	st.Doc.Edit(func(e *richtext.Edit) {
		switch it.Kind {
		case "file", "directory":
			ref := "@" + strings.TrimPrefix(it.Key, "file:")
			e.ReplaceString(trig.StartRune, trig.EndRune, " ", richtext.Attributes{})
			e.ReplaceString(trig.StartRune, trig.StartRune, ref, richtext.Attributes{Tag: "file"})
			n := trig.StartRune + len([]rune(ref)) + 1
			e.Select(n, n)
		case "session":
			label, href, ok := session.SessionContextLink(strings.TrimPrefix(it.Key, "session:"), it.Name)
			if !ok {
				return
			}
			if st.RichText.Peek() {
				e.ReplaceString(trig.StartRune, trig.EndRune, " ", richtext.Attributes{})
				e.ReplaceString(trig.StartRune, trig.StartRune, label, richtext.Attributes{Link: href})
				n := trig.StartRune + len([]rune(label)) + 1
				e.Select(n, n)
				return
			}
			token := "[" + label + "](" + href + ") "
			e.ReplaceString(trig.StartRune, trig.EndRune, token, richtext.Attributes{})
			n := trig.StartRune + len([]rune(token))
			e.Select(n, n)
		default:
			cmd := "/" + it.Name + " "
			e.ReplaceString(trig.StartRune, trig.EndRune, cmd, richtext.Attributes{})
			n := trig.StartRune + len([]rune(cmd))
			e.Select(n, n)
		}
	})
	st.Doc.SetTypingAttributes(richtext.Attributes{})
	syncDraft(ts, st, hub)
	st.CloseMenu()
}
