package composer

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	menuRowHeight    = theme.ControlLG
	menuHeaderHeight = float32(26)
	menuMaxHeight    = float32(320)
)

func menuContentHeight(items []MenuItem) float32 {
	var h float32
	for _, it := range items {
		if it.Header {
			h += menuHeaderHeight
		} else {
			h += menuRowHeight
		}
	}
	h += float32(max(0, len(items)-1)) * theme.SpaceHalf
	return min(h, menuMaxHeight)
}

func viewPopup(ts *theme.ThemeState, st *State, hub *session.Hub, anchor ui.Element) {
	show := func() bool {
		if st.Trigger.Get() == nil {
			return false
		}
		if len(st.MenuItems.Get()) > 0 {
			return true
		}
		return !st.MentionLoading.Get()
	}
	ui.Show(show, func() {
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, Offset: 6, MatchWidth: true}, func(panel ui.Element) {
			panel.Style(kit.PopoverMotion(ui.SideTop))
			viewMenuCard(ts, st, hub)
		})
	})
}

func viewMenuCard(ts *theme.ThemeState, st *State, hub *session.Hub) {
	card := ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(theme.PopoverInset),
		theme.PopoverSurface(),
	)
	card.Children(func() {
		ui.Show(func() bool { return len(st.MenuItems.Get()) > 0 }, func() {
			list := ui.List(st.MenuItems, func(it MenuItem) string { return it.Key }, func(it MenuItem, row ui.ListRow) {
				if it.Header {
					viewMenuHeader(st, hub, it)
					return
				}
				row.Element().OnClick(func() { applyMenuItem(ts, st, hub, it) })
				viewMenuRow(ts, st, hub, it)
			}).
				Select(st.MenuSel).
				EstimatedRowHeight(menuRowHeight).
				RowLabel(func(it MenuItem) string { return it.Name }).
				SelectionColor(theme.SelectedBg).
				SelectionTextColor(s.Palette.Text).
				RowStyle(s.Of(
					kit.PopoverRow(),
					s.Direction(s.Horizontal),
					s.Padding(0, theme.Space3),
				)).
				Label(locales.ComposerSuggestions())
			list.KeepFocus().Key("composer-menu")
			list.Style(s.Width(s.Fill), s.MinHeight(0), s.Padding(0), s.Gap(theme.SpaceHalf), s.Height(func() float32 {
				return menuContentHeight(st.MenuItems.Get())
			}))
			st.MenuList = list
		}, func() {
			msg := func() string {
				if trig := st.Trigger.Get(); trig != nil && trig.Kind == "file" {
					return locales.ComposerMenuNoMatchMention()
				}
				return locales.ComposerMenuNoMatchSlash()
			}
			ui.Row().Key("composer-menu-empty").Style(
				s.Width(s.Fill),
				s.Height(menuRowHeight),
				s.Padding(0, theme.Space3),
				s.Align(s.Center),
			).Children(func() {
				ui.Text(msg).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		})
	})
}

func viewMenuHeader(st *State, hub *session.Hub, it MenuItem) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(menuHeaderHeight),
		s.Padding(theme.Space1, 0, 0, 0),
		s.Align(s.Center),
		s.Gap(theme.Space2),
	).Children(func() {
		ui.Text(it.Name).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Spacer()
		if st.MenuSub.Peek() != "" {
			back := ui.ButtonBase().Key("composer-menu-back").Label(locales.ComposerMenuBack()).Style(
				s.Gap(theme.Space1),
				s.Padding(0, theme.Space1),
				s.Radius(theme.RadiusXS),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				st.ExitMenuSub(hub)
			})
			back.Children(func() {
				ui.Text(locales.ComposerMenuBack()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
				kit.KeyCap("Esc")
			})
		}
	})
}

func matchTextParts(text, query string) (before, match, after string, ok bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return text, "", "", false
	}
	lo := strings.ToLower(text)
	idx := strings.Index(lo, q)
	if idx < 0 || len(lo) != len(text) {
		runes := []rune(text)
		qRunes := []rune(q)
		for i := 0; i <= len(runes)-len(qRunes); i++ {
			if strings.EqualFold(string(runes[i:i+len(qRunes)]), q) {
				return string(runes[:i]), string(runes[i : i+len(qRunes)]), string(runes[i+len(qRunes):]), true
			}
		}
		return text, "", "", false
	}
	return text[:idx], text[idx : idx+len(q)], text[idx+len(q):], true
}

func highlightedName(prefix, name, query string, baseWeight s.Weight) {
	ui.RichText(func() {
		if prefix != "" {
			ui.Text(prefix).Style(s.TextColor(s.Palette.TextMuted), s.FontWeight(theme.WeightRegular))
		}
		before, match, after, ok := matchTextParts(name, query)
		if !ok {
			ui.Text(name).Style(s.TextColor(s.Palette.Text), s.FontWeight(baseWeight))
			return
		}
		if before != "" {
			ui.Text(before).Style(s.TextColor(s.Palette.TextMuted), s.FontWeight(theme.WeightRegular))
		}
		ui.Text(match).Style(s.TextColor(s.Palette.Text), s.FontWeight(theme.WeightSemibold))
		if after != "" {
			ui.Text(after).Style(s.TextColor(s.Palette.TextMuted), s.FontWeight(theme.WeightRegular))
		}
	}).Style(theme.Text(theme.TextMD), s.SingleLine(true), s.NoShrink(true))
}

func settingCurrentValue(st *State, hub *session.Hub, name string) string {
	switch name {
	case "model":
		title, _ := modelTriggerTitle(hub, st.CurrentModelSig.Get())
		return title
	case "effort":
		return thinkingShortLabel(st.CurrentThinkingSig.Get())
	}
	return ""
}

func viewMenuRow(ts *theme.ThemeState, st *State, hub *session.Hub, it MenuItem) {
	ui.Row().Style(s.Width(s.Fill), s.Height(menuRowHeight), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
		switch it.Kind {
		case "file", "directory":
			theme.FileIcon(it.Name, it.Kind == "directory", theme.IconMD).Style(theme.TextIcon(theme.TextMD))
			highlightedName("", it.Name, it.Query, theme.WeightMedium)
			kit.MiddleText(it.Detail, kit.PathTail(it.Detail), func() s.Attr { return s.FontSize(ts.FontPx(theme.TextSM)) }, s.TextColor(s.Palette.TextMuted))
		case "session":
			theme.StaticIcon("message-square", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
			highlightedName("", it.Name, it.Query, theme.WeightMedium)
			kit.CutTip(ui.Text(it.Detail).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0)))
		case "model-opt":
			theme.ModelLogo(it.Model.Provider, it.Model.ID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
			ui.Text(it.Name).Style(theme.Text(theme.TextMD), s.FontWeight(func() s.Weight {
				if it.Active {
					return theme.WeightSemibold
				}
				return theme.WeightRegular
			}), s.TextColor(s.Palette.Text), s.SingleLine(true), s.MinWidth(0))
			if it.Detail != "" {
				ui.Text(it.Detail).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			} else {
				ui.Spacer()
			}
			if it.Active {
				theme.StaticIcon("check", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
			}
		case "effort-opt":
			ui.Text(it.Name).Style(theme.Text(theme.TextMD), s.FontWeight(func() s.Weight {
				if it.Active {
					return theme.WeightSemibold
				}
				return theme.WeightRegular
			}), s.TextColor(s.Palette.Text), s.SingleLine(true), s.NoShrink(true))
			kit.CutTip(ui.Text(it.Detail).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0)))
			if it.Active {
				theme.StaticIcon("check", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
			}
		case "setting":
			highlightedName("/", it.Name, it.Query, theme.WeightMedium)
			kit.CutTip(ui.Text(it.Detail).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0)))
			ui.Text(func() string { return settingCurrentValue(st, hub, it.Name) }).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true))
			theme.StaticIcon("chevron-right", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		default:
			highlightedName("/", it.Name, it.Query, theme.WeightMedium)
			kit.CutTip(ui.Text(it.Detail).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0)))
			if it.Kind == "extension" {
				ui.Text(locales.ComposerExtCommand()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true))
			}
		}
	})
}

func clearTriggerToken(ts *theme.ThemeState, st *State, hub *session.Hub, trig *MentionTrigger) {
	st.Doc.Edit(func(e *richtext.Edit) {
		e.ReplaceString(trig.StartRune, trig.EndRune, "", richtext.Attributes{})
		e.Select(trig.StartRune, trig.StartRune)
	})
	st.Doc.SetTypingAttributes(richtext.Attributes{})
	syncDraft(ts, st, hub)
	st.CloseMenu()
}

func applyMenuItem(ts *theme.ThemeState, st *State, hub *session.Hub, it MenuItem) {
	if it.Header {
		return
	}
	trig := st.Trigger.Peek()
	if trig == nil {
		return
	}
	switch it.Kind {
	case "setting":
		st.OpenMenuSub(hub, it.Name)
		return
	case "model-opt":
		hub.SetModel(it.Model)
		clearTriggerToken(ts, st, hub, trig)
		return
	case "effort-opt":
		hub.SetThinkingLevel(it.Effort)
		clearTriggerToken(ts, st, hub, trig)
		return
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
		case "file", "directory", "session":
			chip, ok := menuChip(it)
			if !ok {
				return
			}
			if _, file := chip.(session.FileChip); file && st.shellBang != "" {
				token := session.DraftChipLink(chip) + " "
				e.ReplaceString(trig.StartRune, trig.EndRune, token, richtext.Attributes{})
				n := trig.StartRune + len([]rune(token))
				e.Select(n, n)
				return
			}
			e.ReplaceString(trig.StartRune, trig.EndRune, " ", richtext.Attributes{})
			e.ReplaceString(trig.StartRune, trig.StartRune, string(richtext.ObjectReplacement), st.chipAttributes(chip))
			e.Select(trig.StartRune+2, trig.StartRune+2)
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

func menuChip(it MenuItem) (session.DraftChip, bool) {
	if it.Kind != "session" {
		return session.NewFileChip(strings.TrimPrefix(it.Key, "file:"), it.Kind == "directory")
	}
	label, href, ok := session.SessionContextLink(strings.TrimPrefix(it.Key, "session:"), it.Name)
	if !ok {
		return nil, false
	}
	return session.ParseDraftChip(href, label)
}
