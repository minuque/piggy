package app

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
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
		{"piggy.usage.toggle", locales.KeybindingToggleUsage, nil},
		{"piggy.view.chat", locales.KeybindingViewChat, nil},
		{"piggy.view.files", locales.KeybindingViewFiles, nil},
		{"piggy.view.git", locales.KeybindingViewGit, nil},
		{"piggy.terminal.toggle", locales.KeybindingToggleTerminal, nil},
		{"piggy.browser.toggle", locales.KeybindingToggleBrowser, nil},
		{"piggy.board.toggle", locales.KeybindingToggleBoard, nil},
		{"piggy.daily.toggle", locales.KeybindingToggleDaily, nil},
		{"piggy.view.previous", locales.KeybindingViewPrevious, locales.KeybindingViewCycleDesc},
		{"piggy.view.next", locales.KeybindingViewNext, locales.KeybindingViewCycleDesc},
	}},
	{locales.KeybindingGroupSessions, []keybindingSpec{
		{"piggy.session.new", locales.KeybindingNewSession, nil},
		{"piggy.session.previousActive", locales.KeybindingSessionPrevious, locales.KeybindingSessionCycleDesc},
		{"piggy.session.nextActive", locales.KeybindingSessionNext, locales.KeybindingSessionCycleDesc},
		{"piggy.interrupt", locales.KeybindingInterrupt, nil},
	}},
	{locales.KeybindingGroupModel, []keybindingSpec{
		{"piggy.model.next", locales.KeybindingModelNext, locales.KeybindingModelCycleDesc},
		{"piggy.model.previous", locales.KeybindingModelPrevious, locales.KeybindingModelCycleDesc},
		{"piggy.thinking.cycle", locales.KeybindingThinkingCycle, locales.KeybindingThinkingCycleDesc},
	}},
	{locales.KeybindingGroupComposer, []keybindingSpec{
		{"piggy.composer.stash", locales.KeybindingComposerStash, nil},
	}},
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

func normalizedKey(key string) string {
	if k, ok := kit.ParseKeybinding(key); ok {
		return kit.FormatKeybinding(k)
	}
	return key
}

func keyUsers(bindings []gateway.Keybinding, key, except string) []string {
	want := normalizedKey(key)
	var out []string
	for _, b := range bindings {
		if b.ID == except || b.Key == "" {
			continue
		}
		if normalizedKey(b.Key) == want {
			out = append(out, b.ID)
		}
	}
	return out
}

func parseBinding(key string) ui.KeyShortcut {
	if k, ok := kit.ParseKeybinding(key); ok {
		return k
	}
	return ui.KeyShortcut{}
}

func keybindingVisible(spec keybindingSpec, b gateway.Keybinding, query string) bool {
	if query == "" {
		return true
	}
	if strings.Contains(strings.ToLower(spec.label()), query) {
		return true
	}
	return strings.Contains(strings.ToLower(b.Key), query) ||
		strings.Contains(strings.ToLower(kit.KeybindingText(b.Key)), query)
}

type keybindingChange struct {
	id    string
	key   string
	other string
}

func viewKeybindings(st *State, hub *session.Hub, act Actions) {
	query := ui.NewSignal("")
	confirmOpen := ui.NewSignal(false)
	pending := ui.NewSignal(&keybindingChange{})
	localRev := ui.NewSignal(0)
	applyKey := func(id, key string, added bool) {
		if added {
			if users := keyUsers(hub.Keybindings.Bindings, key, id); len(users) > 0 {
				pending.Set(&keybindingChange{id: id, key: key, other: users[0]})
				confirmOpen.Set(true)
				return
			}
		}
		hub.PatchKeybinding(id, &key)
	}
	ui.Watch(confirmOpen.Get, func(open, was bool) {
		if was && !open {
			localRev.Update(func(v int) int { return v + 1 })
		}
	})
	resetKey := func(id string) { hub.PatchKeybinding(id, nil) }
	ui.AlertDialog(
		confirmOpen,
		func() string { return locales.KeybindingConflictTitle(kit.KeybindingText(pending.Get().key)) },
		func() string {
			p := pending.Get()
			return locales.KeybindingConflictBody(keybindingLabel(p.other), kit.KeybindingText(p.key))
		},
		ui.AlertButton{Label: locales.CommonCancel()},
		ui.AlertButton{Label: locales.KeybindingConflictKeep(), OnClick: func() {
			p := pending.Peek()
			key := p.key
			hub.PatchKeybinding(p.id, &key)
		}},
	)
	ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space5, theme.Space7, 0, theme.Space7), s.NoShrink(true)).Children(func() {
		ui.SearchField(query).
			Placeholder(locales.KeybindingSearchPlaceholder()).
			Key("keybinding-search").
			Label(locales.KeybindingSearchPlaceholder()).
			Style(
				s.Width(s.Fill),
				s.MinHeight(theme.ControlLG),
				s.Padding(theme.Space2, theme.Space7, theme.Space2, theme.Space8),
				s.Radius(theme.RadiusMD),
				s.Background(theme.SurfaceCard),
				theme.Text(theme.TextMD),
			)
	})
	noMatch := func() bool {
		act.Keybindings.Get()
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		if q == "" {
			return false
		}
		bindings := hub.Keybindings.Bindings
		for _, g := range keybindingGroups {
			for _, it := range g.items {
				idx := slices.IndexFunc(bindings, func(b gateway.Keybinding) bool { return b.ID == it.id })
				if idx >= 0 && keybindingVisible(it, bindings[idx], q) {
					return false
				}
			}
		}
		return true
	}
	ui.Show(noMatch, func() {
		ui.Dynamic(func() {
			kit.NoResults(kit.NoResultsSpec{
				Key:         "keybindings-no-match",
				Title:       locales.KeybindingNoMatch(strings.TrimSpace(query.Get())),
				Description: locales.EmptyKeybindingNoMatchDesc(),
				ClearKey:    "keybinding-clear-search",
				OnClear:     func() { query.Set("") },
			})
		})
	}, func() {
		shared.ScrollPane("settings-scroll:keybindings", func() {
			ui.Dynamic(func() {
				act.Keybindings.Get()
				localRev.Get()
				q := strings.ToLower(strings.TrimSpace(query.Get()))
				bindings := slices.Clone(hub.Keybindings.Bindings)
				for _, g := range keybindingGroups {
					var rows []func()
					for _, it := range g.items {
						idx := slices.IndexFunc(bindings, func(b gateway.Keybinding) bool { return b.ID == it.id })
						if idx < 0 {
							continue
						}
						b := bindings[idx]
						if !keybindingVisible(it, b, q) {
							continue
						}
						spec := it
						rows = append(rows, func() { keybindingRow(spec, b, bindings, applyKey, resetKey) })
					}
					if len(rows) == 0 {
						continue
					}
					shared.Group(g.title(), nil, rows, "")
				}
			})
		})
	})
}

func keybindingRow(spec keybindingSpec, b gateway.Keybinding, all []gateway.Keybinding, apply func(id, key string, added bool), resetKey func(id string)) {
	custom := b.Key != b.Default
	var conflicts []string
	for _, other := range keyUsers(all, b.Key, b.ID) {
		conflicts = append(conflicts, locales.KeybindingConflict(keybindingLabel(other)))
	}
	ui.Row().Key("kb:"+b.ID).Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space4), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				kit.CutTip(ui.Text(spec.label()).Style(theme.Text(theme.TextLG), s.FontWeight(500), s.MaxLines(1)))
				if custom {
					reset := ui.ButtonBase().Key("kb-reset:"+b.ID).Label(locales.CommonResetDefault()).Tooltip(locales.CommonResetDefault()).
						Style(s.Width(theme.ControlSM), s.Height(theme.ControlSM), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)))
					reset.Children(func() { theme.MutedGlyphFor(reset, "undo-2", theme.IconMD) })
					reset.OnClick(func() { resetKey(b.ID) })
				}
			})
			if spec.desc != nil {
				ui.Text(spec.desc()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			}
			for _, c := range slices.Compact(conflicts) {
				kit.CutTip(ui.Text(c).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger), s.MaxLines(1)))
			}
		})
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			parsed := parseBinding(b.Key)
			val := ui.NewSignal(parsed)
			ui.ShortcutRecorder(val).Label(spec.label())
			ui.Watch(val.Get, func(next, _ ui.KeyShortcut) {
				if next == parsed {
					return
				}
				if next.IsZero() {
					apply(b.ID, "", false)
					return
				}
				apply(b.ID, kit.FormatKeybinding(next), true)
			})
		})
	})
}
