package settings

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type keybindingSpec struct {
	id    string
	label func() string
	desc  func() string
}

type keybindingGroup struct {
	title func() string
	items []keybindingSpec
}

var keybindingGroups = []keybindingGroup{
	{locales.KeybindingGroupNavigation, []keybindingSpec{
		{"piggy.search", locales.KeybindingSearch, nil},
		{"piggy.sidebar.toggle", locales.KeybindingToggleSidebar, nil},
		{"piggy.settings.toggle", locales.KeybindingToggleSettings, nil},
		{"piggy.view.chat", locales.KeybindingViewChat, nil},
		{"piggy.view.files", locales.KeybindingViewFiles, nil},
		{"piggy.view.git", locales.KeybindingViewGit, nil},
		{"piggy.view.previous", locales.KeybindingViewPrevious, locales.KeybindingViewCycleDesc},
		{"piggy.view.next", locales.KeybindingViewNext, locales.KeybindingViewCycleDesc},
	}},
	{locales.KeybindingGroupSessions, []keybindingSpec{
		{"piggy.session.new", locales.KeybindingNewSession, nil},
		{"piggy.session.previousActive", locales.KeybindingSessionPrevious, locales.KeybindingSessionCycleDesc},
		{"piggy.session.nextActive", locales.KeybindingSessionNext, locales.KeybindingSessionCycleDesc},
		{"app.interrupt", locales.KeybindingInterrupt, nil},
	}},
	{locales.KeybindingGroupModel, []keybindingSpec{
		{"app.model.cycleForward", locales.KeybindingModelNext, locales.KeybindingModelCycleDesc},
		{"app.model.cycleBackward", locales.KeybindingModelPrevious, locales.KeybindingModelCycleDesc},
		{"app.thinking.cycle", locales.KeybindingThinkingCycle, locales.KeybindingThinkingCycleDesc},
	}},
}

var piTuiKeys = map[string]string{
	"ctrl+left":  "tui.editor.cursorWordLeft",
	"ctrl+right": "tui.editor.cursorWordRight",
	"alt+left":   "tui.editor.cursorWordLeft",
	"alt+right":  "tui.editor.cursorWordRight",
	"ctrl+up":    "tui.altScreen.previousPrompt",
	"ctrl+down":  "tui.altScreen.nextPrompt",
	"ctrl+a":     "tui.editor.cursorLineStart",
	"ctrl+e":     "tui.editor.cursorLineEnd",
	"ctrl+b":     "tui.editor.cursorLeft",
	"ctrl+f":     "tui.editor.cursorRight",
	"ctrl+k":     "tui.editor.deleteToLineEnd",
	"ctrl+u":     "tui.editor.deleteToLineStart",
	"ctrl+w":     "tui.editor.deleteWordBackward",
	"ctrl+y":     "tui.editor.yank",
	"ctrl+j":     "tui.input.newLine",
	"ctrl+c":     "app.clear",
	"ctrl+d":     "app.exit",
	"ctrl+g":     "app.editor.external",
	"ctrl+l":     "app.model.select",
	"ctrl+n":     "app.session.toggleNamedFilter",
	"ctrl+o":     "app.tools.expand",
	"ctrl+t":     "app.thinking.toggle",
	"ctrl+x":     "app.message.copy",
	"ctrl+q":     "app.message.followUp",
	"alt+enter":  "app.message.followUp",
	"alt+up":     "app.message.dequeue",
	"ctrl+v":     "app.clipboard.pasteImage",
	"ctrl+home":  "tui.altScreen.top",
	"ctrl+end":   "tui.altScreen.bottom",
}

func keybindingLabel(id string) string {
	for _, g := range keybindingGroups {
		for _, it := range g.items {
			if it.id == id {
				return it.label()
			}
		}
	}
	return id
}

func normalizedPiKey(key string) string {
	if k, ok := theme.ParsePiKey(key); ok {
		return theme.FormatPiKey(k)
	}
	return key
}

func keyUsers(bindings []gateway.Keybinding, key, except string) []string {
	want := normalizedPiKey(key)
	var out []string
	for _, b := range bindings {
		if b.ID == except {
			continue
		}
		for _, k := range b.Keys {
			if normalizedPiKey(k) == want {
				out = append(out, b.ID)
				break
			}
		}
	}
	return out
}

type keybindingChange struct {
	id    string
	keys  []string
	key   string
	other string
}

func viewKeybindings(st *State, hub *session.Hub, act Actions) {
	confirmOpen := ui.NewSignal(false)
	pending := ui.NewSignal(&keybindingChange{})
	localRev := ui.NewSignal(0)
	apply := func(id string, keys []string, added string) {
		if added != "" {
			if users := keyUsers(hub.Keybindings.Bindings, added, id); len(users) > 0 {
				pending.Set(&keybindingChange{id: id, keys: keys, key: added, other: users[0]})
				confirmOpen.Set(true)
				return
			}
		}
		hub.PatchKeybinding(id, keys)
	}
	ui.Watch(confirmOpen.Get, func(open, was bool) {
		if was && !open {
			localRev.Update(func(v int) int { return v + 1 })
		}
	})
	ui.AlertDialog(
		confirmOpen,
		func() string { return locales.KeybindingConflictTitle(theme.PiKeyText(pending.Get().key)) },
		func() string {
			p := pending.Get()
			return locales.KeybindingConflictBody(keybindingLabel(p.other), theme.PiKeyText(p.key))
		},
		ui.AlertButton{Label: locales.CommonCancel()},
		ui.AlertButton{Label: locales.KeybindingConflictKeep(), OnClick: func() {
			p := pending.Peek()
			hub.PatchKeybinding(p.id, p.keys)
		}},
	)
	ui.Dynamic(func() {
		act.Keybindings.Get()
		localRev.Get()
		bindings := slices.Clone(hub.Keybindings.Bindings)
		for _, g := range keybindingGroups {
			var rows []func()
			for _, it := range g.items {
				idx := slices.IndexFunc(bindings, func(b gateway.Keybinding) bool { return b.ID == it.id })
				if idx < 0 {
					continue
				}
				b := bindings[idx]
				spec := it
				rows = append(rows, func() { keybindingRow(spec, b, bindings, apply) })
			}
			group(g.title(), nil, rows, "")
		}
	})
}

func keybindingRow(spec keybindingSpec, b gateway.Keybinding, all []gateway.Keybinding, apply func(id string, keys []string, added string)) {
	custom := !slices.Equal(b.Keys, b.Defaults)
	var notes []string
	var conflicts []string
	for _, k := range b.Keys {
		for _, other := range keyUsers(all, k, b.ID) {
			conflicts = append(conflicts, locales.KeybindingConflict(keybindingLabel(other)))
		}
		if tui, ok := piTuiKeys[normalizedPiKey(k)]; ok && !strings.HasPrefix(b.ID, "app.") {
			notes = append(notes, locales.KeybindingTuiUse(tui))
		}
	}
	ui.Row().Key("kb:"+b.ID).Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(spec.label()).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
				if strings.HasPrefix(b.ID, "app.") {
					ui.Text(locales.KeybindingSharedWithPi()).Style(
						s.FontSize(11.5),
						s.TextColor(s.Palette.TextMuted),
						s.Padding(1, 6),
						s.Radius(5),
						s.BorderWidth(1),
						s.BorderColor(theme.BorderSubtle),
					)
				}
				if custom {
					reset := ui.ButtonBase().Key("kb-reset:"+b.ID).Label(locales.CommonResetDefault()).Tooltip(locales.CommonResetDefault()).
						Style(s.Width(22), s.Height(22), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)))
					reset.Children(func() { theme.MutedGlyphFor(reset, "undo-2", 14) })
					reset.OnClick(func() { apply(b.ID, nil, "") })
				}
			})
			if spec.desc != nil {
				ui.Text(spec.desc()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			}
			for _, c := range slices.Compact(conflicts) {
				ui.Text(c).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(1))
			}
			for _, n := range slices.Compact(notes) {
				ui.Text(n).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			}
		})
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			for i, key := range b.Keys {
				slot := i
				parsed, ok := theme.ParsePiKey(key)
				if !ok {
					ui.Text(key).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
					continue
				}
				val := ui.NewSignal(parsed)
				ui.ShortcutRecorder(val).Label(spec.label())
				ui.Watch(val.Get, func(next, _ ui.KeyShortcut) {
					if next == parsed {
						return
					}
					keys := slices.Clone(b.Keys)
					if next.IsZero() {
						apply(b.ID, slices.Delete(keys, slot, slot+1), "")
						return
					}
					keys[slot] = theme.FormatPiKey(next)
					apply(b.ID, keys, keys[slot])
				})
			}
			adding := ui.NewSignal(false)
			ui.Show(adding.Get, func() {
				val := ui.NewSignal(ui.KeyShortcut{})
				rec := ui.ShortcutRecorder(val).Label(spec.label()).OnRecording(func(on bool) {
					if !on {
						adding.Set(false)
					}
				})
				rec.Record()
				ui.Watch(val.Get, func(next, _ ui.KeyShortcut) {
					if next.IsZero() {
						return
					}
					key := theme.FormatPiKey(next)
					apply(b.ID, append(slices.Clone(b.Keys), key), key)
				})
			}, func() {
				theme.SmallIconButton("plus", locales.KeybindingAdd()).Key("kb-add:" + b.ID).OnClick(func() { adding.Set(true) })
			})
		})
	})
}
