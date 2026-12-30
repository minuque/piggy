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
	words []string
}

type keybindingGroup struct {
	title func() string
	items []keybindingSpec
}

var keybindingGroups = []keybindingGroup{
	{locales.KeybindingGroupNavigation, []keybindingSpec{
		{"piggy.search", locales.KeybindingSearch, []string{"search", "搜索", "查找"}},
		{"piggy.sidebar.toggle", locales.KeybindingToggleSidebar, []string{"sidebar", "侧栏", "侧边栏"}},
		{"piggy.settings.toggle", locales.KeybindingToggleSettings, []string{"settings", "设置", "偏好"}},
		{"piggy.usage.toggle", locales.KeybindingToggleUsage, []string{"usage", "用量", "统计"}},
		{"piggy.view.files", locales.KeybindingViewFiles, []string{"files", "文件"}},
		{"piggy.view.git", locales.KeybindingViewGit, []string{"git", "版本"}},
		{"piggy.terminal.toggle", locales.KeybindingToggleTerminal, []string{"terminal", "终端", "命令行"}},
		{"piggy.browser.toggle", locales.KeybindingToggleBrowser, []string{"browser", "浏览器"}},
		{"piggy.board.toggle", locales.KeybindingToggleBoard, []string{"board", "画板"}},
		{"piggy.sidechat.toggle", locales.KeybindingToggleSideChat, []string{"side chat", "侧聊"}},
		{"piggy.daily.toggle", locales.KeybindingToggleDaily, []string{"daily notes", "每日笔记"}},
	}},
	{locales.KeybindingGroupSessions, []keybindingSpec{
		{"piggy.session.new", locales.KeybindingNewSession, []string{"new session", "新建会话"}},
		{"piggy.session.previousActive", locales.KeybindingSessionPrevious, []string{"previous session", "上一个会话"}},
		{"piggy.session.nextActive", locales.KeybindingSessionNext, []string{"next session", "下一个会话"}},
		{"piggy.interrupt", locales.KeybindingInterrupt, []string{"stop", "interrupt", "停止", "中断"}},
	}},
	{locales.KeybindingGroupModel, []keybindingSpec{
		{"piggy.model.next", locales.KeybindingModelNext, []string{"next model", "切换模型"}},
		{"piggy.model.previous", locales.KeybindingModelPrevious, []string{"previous model", "切换模型"}},
		{"piggy.thinking.cycle", locales.KeybindingThinkingCycle, []string{"thinking", "思考强度"}},
	}},
	{locales.KeybindingGroupComposer, []keybindingSpec{
		{"piggy.composer.stash", locales.KeybindingComposerStash, []string{"stash", "composer", "暂存", "输入框"}},
	}},
}

func keybindingRowKey(id string) string {
	return "kb:" + id
}

func keybindingEntries() []shared.SettingEntry {
	var out []shared.SettingEntry
	for _, g := range keybindingGroups {
		for _, it := range g.items {
			out = append(out, shared.SettingEntry{RowKey: keybindingRowKey(it.id), Title: it.label, Group: g.title, Keywords: it.words})
		}
	}
	return out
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
		if b.ID == except || b.Key == "" || keybindingLabel(b.ID) == b.ID {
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
	ui.Watch(shared.Revealed, func(key, _ string) {
		if key != "" {
			query.Set("")
		}
	})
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
	shared.PaneSearch(func() {
		kit.SearchField(query, locales.KeybindingSearchPlaceholder(), "keybinding-search").Style(s.Width(s.Fill))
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
	hovered := ui.NewSignal(false)
	row := ui.Row().Key(keybindingRowKey(b.ID)).Style(
		s.Width(s.Fill), s.MinHeight(theme.Space10), s.Padding(theme.Space1, theme.Space4), s.Gap(theme.Space4), s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	).OnHover(hovered.Set)
	shared.Revealable(row, keybindingRowKey(b.ID))
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				kit.CutTip(ui.Text(spec.label()).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.MaxLines(1)))
				if custom {
					reset := kit.SquareButton(locales.CommonResetDefault(), theme.ControlSM).Key("kb-reset:" + b.ID)
					reset.Children(func() { theme.MutedGlyphFor(reset, "undo-2", theme.IconLG) })
					reset.OnClick(func() { resetKey(b.ID) })
				}
			})
			for _, c := range slices.Compact(conflicts) {
				kit.CutTip(ui.Text(c).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger), s.MaxLines(1)))
			}
		})
		keybindingControl(spec, b, hovered, apply)
	})
}

func keybindingControl(spec keybindingSpec, b gateway.Keybinding, hovered *ui.Signal[bool], apply func(id, key string, added bool)) {
	parsed := parseBinding(b.Key)
	val := ui.NewSignal(parsed)
	recording := ui.NewSignal(false)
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
	ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Show(recording.Get, func() {
			rec := ui.ShortcutRecorder(val).Label(spec.label()).OnRecording(recording.Set)
			rec.Style(s.Width(shared.ControlWidthSmall))
			ui.Current().Post(rec.Record)
		}, func() {
			if !parsed.IsZero() {
				ui.Show(hovered.Get, func() {
					clearBtn := ui.ButtonBase().Key("kb-clear:"+b.ID).Label(locales.KeybindingClear()).Style(
						s.Height(theme.ControlMD), s.Padding(0, theme.Space2), s.Radius(theme.RadiusSM), s.Gap(theme.Space1), s.Align(s.Center),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.HoverBg)),
					).OnClick(func() { val.Set(ui.KeyShortcut{}) })
					clearBtn.Children(func() {
						theme.StaticIcon("x", theme.IconSM, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
						ui.Text(locales.KeybindingClear()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
					})
				})
			}
			keys := ui.ButtonBase().Key("kb-record:"+b.ID).Label(spec.label()).Style(
				s.MinHeight(theme.ControlMD), s.Padding(0, theme.Space1), s.Margin(0, -theme.Space1, 0, 0), s.Radius(theme.RadiusSM),
				s.Gap(theme.Space1), s.Align(s.Center), s.Cursor(s.CursorPointer),
			).Value(func() string { return parsed.String() }).OnClick(func() { recording.Set(true) })
			keys.Children(func() {
				if parsed.IsZero() {
					ui.Text(locales.KeybindingUnset()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
					return
				}
				for _, part := range kit.ShortcutParts(parsed) {
					kit.OutlineKeyCap(part)
				}
			})
		})
	})
}
