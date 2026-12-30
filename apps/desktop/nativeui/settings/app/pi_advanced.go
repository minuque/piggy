package app

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type piRow struct {
	key      string
	title    func() string
	desc     func() string
	keywords []string
	control  func(st *State, hub *session.Hub)
}

type piSection struct {
	title func() string
	rows  []piRow
}

func patchSwitch(key, label string, value bool, patch func(bool) map[string]any) func(*State, *session.Hub) {
	return func(st *State, hub *session.Hub) {
		switchControl(key, label, value, func(v bool) { st.PatchPiSettings(hub, patch(v)) })
	}
}

func (s *State) setHideThinking(hub *session.Hub, v bool) {
	hub.SetHideThinkingBlock(v)
	s.patchPi(hub, s.globalPi, fixedPatch(map[string]any{"hideThinkingBlock": v}), func(ok bool) {
		if !ok {
			hub.SetHideThinkingBlock(s.globalPi.Data.HideThinkingBlock)
		}
	})
}

func globalInput(spec inputSpec) func(*State, *session.Hub) {
	return func(st *State, hub *session.Hub) { piInput(st, hub, st.globalPi, spec) }
}

func patchSelect(key, label, field string, choices []choice, current string) func(*State, *session.Hub) {
	return func(st *State, hub *session.Hub) {
		selectControl(key, label, choices, current, shared.ControlWidth, func(v string) {
			st.PatchPiSettings(hub, map[string]any{field: v})
		})
	}
}

func queueChoices() []choice {
	return []choice{{"one-at-a-time", locales.PiQueueOneAtATime()}, {"all", locales.PiQueueAll()}}
}

func nestedPatch(group, key string) func(bool) map[string]any {
	return func(v bool) map[string]any { return map[string]any{group: map[string]any{key: v}} }
}

func piSections(st *State) []piSection {
	d := st.globalPi.Data
	return []piSection{
		{locales.PiGroupMessages, []piRow{
			{key: "row-pi-steer", title: locales.PiSteerMode, desc: locales.PiSteerModeDesc, keywords: []string{"steering", "插队", "queue"},
				control: patchSelect("pi-steer", locales.PiSteerMode(), "steeringMode", queueChoices(), d.SteeringMode)},
			{key: "row-pi-follow-up", title: locales.PiFollowUpMode, desc: locales.PiFollowUpModeDesc, keywords: []string{"follow up", "排队", "queue"},
				control: patchSelect("pi-follow-up", locales.PiFollowUpMode(), "followUpMode", queueChoices(), d.FollowUpMode)},
			{key: "row-pi-hide-think", title: locales.PiHideThinking, keywords: []string{"thinking", "思考"},
				control: func(st *State, hub *session.Hub) {
					switchControl("pi-hide-think", locales.PiHideThinking(), d.HideThinkingBlock, func(v bool) {
						st.setHideThinking(hub, v)
					})
				}},
			{key: "row-pi-skill-commands", title: locales.PiSkillCommands, desc: locales.PiSkillCommandsDesc, keywords: []string{"skill", "slash", "技能", "斜杠"},
				control: func(st *State, hub *session.Hub) {
					switchControl("pi-skill-commands", locales.PiSkillCommands(), st.SkillCommands, func(v bool) { st.SetSkillCommands(hub, v) })
				}},
		}},
		{locales.PiGroupContext, []piRow{
			{key: "row-pi-compact", title: locales.PiAutoCompact, desc: locales.PiAutoCompactDesc, keywords: []string{"compaction", "compact", "压缩"},
				control: patchSwitch("pi-compact", locales.PiAutoCompact(), d.Compaction.Enabled, nestedPatch("compaction", "enabled"))},
			{key: "row-pi-reserve", title: locales.PiReserve, desc: locales.PiReserveDesc, keywords: []string{"reserve", "tokens", "压缩"},
				control: globalInput(inputSpec{field: fieldReserve, key: "pi-reserve", label: locales.PiReserve(), suffix: "tokens"})},
			{key: "row-pi-cache-warming", title: locales.PiCacheWarming, desc: locales.PiCacheWarmingDesc, keywords: []string{"cache", "缓存", "费用", "cost"},
				control: patchSelect("pi-cache-warming", locales.PiCacheWarming(), "cacheWarming", []choice{
					{"off", locales.CommonDisabled()}, {"streaming", locales.PiWarmingStreaming()}, {"idle", locales.PiWarmingIdle()},
				}, d.CacheWarming)},
			{key: "row-pi-image-resize", title: locales.PiImageResize, desc: locales.PiImageResizeDesc, keywords: []string{"image", "图片", "resize"},
				control: patchSwitch("pi-image-resize", locales.PiImageResize(), d.Images.AutoResize, nestedPatch("images", "autoResize"))},
			{key: "row-pi-image-block", title: locales.PiImageBlock, keywords: []string{"image", "图片", "block"},
				control: patchSwitch("pi-image-block", locales.PiImageBlock(), d.Images.BlockImages, nestedPatch("images", "blockImages"))},
		}},
		{locales.PiGroupNetwork, []piRow{
			{key: "row-pi-transport", title: locales.PiTransport, desc: locales.PiTransportDesc, keywords: []string{"transport", "websocket", "sse", "传输"},
				control: patchSelect("pi-transport", locales.PiTransport(), "transport", []choice{
					{"auto", locales.PiTransportAuto()}, {"sse", locales.PiTransportSse()},
					{"websocket", "WebSocket"}, {"websocket-cached", locales.PiTransportCached()},
				}, d.Transport)},
			{key: "row-pi-proxy", title: locales.PiProxy, desc: locales.PiProxyDesc, keywords: []string{"proxy", "代理", "http"},
				control: globalInput(inputSpec{field: fieldProxy, key: "pi-proxy", label: locales.PiProxy(), placeholder: "http://127.0.0.1:7890"})},
			{key: "row-pi-idle-timeout", title: locales.PiIdleTimeout, desc: locales.PiIdleTimeoutDesc, keywords: []string{"timeout", "超时"},
				control: globalInput(inputSpec{field: fieldIdleTimeout, key: "pi-idle-timeout", label: locales.PiIdleTimeout(), suffix: locales.PiSeconds()})},
			{key: "row-pi-retry", title: locales.PiRetry, desc: locales.PiRetryDesc, keywords: []string{"retry", "重试", "限流"},
				control: patchSwitch("pi-retry", locales.PiRetry(), d.Retry.Enabled, nestedPatch("retry", "enabled"))},
		}},
		{locales.PiGroupShell, []piRow{
			{key: "row-pi-shell", title: locales.PiShellPath, keywords: []string{"shell", "bash", "终端"},
				control: globalInput(inputSpec{field: fieldShellPath, key: "pi-shell-path", label: locales.PiShellPath(), placeholder: locales.FontSystemDefault()})},
			{key: "row-pi-shell-prefix", title: locales.PiShellPrefix, desc: locales.PiShellPrefixDesc, keywords: []string{"shell", "prefix", "前缀"},
				control: globalInput(inputSpec{field: fieldShellPrefix, key: "pi-shell-prefix", label: locales.PiShellPrefix(), placeholder: locales.PiShellPrefixExample()})},
		}},
	}
}

func piAdvancedRows(st *State) []piRow {
	d := st.globalPi.Data
	rows := []piRow{
		{key: "row-pi-max-retries", title: locales.PiMaxRetries, keywords: []string{"retry", "重试"},
			control: globalInput(inputSpec{field: fieldMaxRetries, key: "pi-max-retries", label: locales.PiMaxRetries()})},
	}
	for _, level := range piBudgetLevels {
		title := func() string { return locales.PiThinkingBudget(thinkingLabel(level)) }
		rows = append(rows, piRow{key: "row-pi-budget-" + level, title: title, keywords: []string{"thinking", "budget", "思考", "预算"},
			control: globalInput(inputSpec{field: fieldBudgetPrefix + level, key: "pi-budget-" + level, label: title(), placeholder: locales.PiDefaultValue(), suffix: "tokens"})})
	}
	return append(rows,
		piRow{key: "row-pi-codemode", title: locales.PiCodemode, desc: locales.PiCodemodeDesc, keywords: []string{"codemode", "工具"},
			control: func(st *State, hub *session.Hub) {
				selectControl("pi-codemode", locales.PiCodemode(), []choice{{"on", locales.PiCodemodeOn()}, {"only", locales.PiCodemodeOnly()}},
					d.Codemode.Mode, shared.ControlWidth, func(v string) {
						st.PatchPiSettings(hub, map[string]any{"codemode": map[string]any{"mode": v}})
					})
			}},
		piRow{key: "row-pi-codemode-budget", title: locales.PiCodemodeBudget, desc: locales.PiCodemodeBudgetDesc, keywords: []string{"codemode", "inline"},
			control: globalInput(inputSpec{field: fieldInline, key: "pi-codemode-budget", label: locales.PiCodemodeBudget(), suffix: "tokens"})},
	)
}

func coreEntries(st *State) []shared.SettingEntry {
	entries := []shared.SettingEntry{{RowKey: "row-pi-core", Title: locales.PiCoreTitle, Keywords: []string{"pi", "update", "version", "更新", "版本"}}}
	add := func(group func() string, rows []piRow) {
		for _, r := range rows {
			entries = append(entries, shared.SettingEntry{RowKey: r.key, Title: r.title, Group: group, Keywords: r.keywords})
		}
	}
	for _, section := range piSections(st) {
		add(section.title, section.rows)
	}
	add(locales.PiAdvanced, piAdvancedRows(st))
	return entries
}

func piRowViews(st *State, hub *session.Hub, rows []piRow) []func() {
	views := make([]func(), len(rows))
	for i, r := range rows {
		views[i] = func() {
			desc := ""
			if r.desc != nil {
				desc = r.desc()
			}
			shared.Row(r.key, r.title(), desc, func() { r.control(st, hub) })
		}
	}
	return views
}

func settingsFileLink(act Actions, file string) func() {
	if file == "" || act.OpenPath == nil {
		return nil
	}
	return func() {
		link := ui.ButtonBase().Key("pi-settings-file").Label(locales.CommonOpenFile()).Style(
			s.Gap(theme.Space1), s.Align(s.Center), s.MinWidth(0), s.Cursor(s.CursorPointer),
		).OnClick(func() { act.OpenPath(file) })
		link.Children(func() {
			kit.CutTip(ui.Text(file).Style(theme.Text(theme.TextSM), s.TextColor(theme.AccentInk), s.MaxLines(1), s.MinWidth(0)))
			theme.StaticIcon("external-link", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextSM))
		})
	}
}

func viewPi(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			viewPiCoreCard(ts, st, act)
			ui.Text(locales.PiNewSessionHint()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		})
		for i, section := range piSections(st) {
			var trailing func()
			if i == 0 {
				trailing = settingsFileLink(act, st.globalPi.Data.File)
			}
			shared.Group(section.title(), trailing, piRowViews(st, hub, section.rows), "")
		}
		viewPiAdvanced(st, hub)
	})
}

func viewPiAdvanced(st *State, hub *session.Hub) {
	if key, seq := shared.RevealedAt(); seq != st.revealSeen && slices.ContainsFunc(piAdvancedRows(st), func(r piRow) bool { return r.key == key }) {
		st.revealSeen = seq
		st.PiAdvancedOpen.Set(true)
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		parts := ui.CollapsibleBase(st.PiAdvancedOpen)
		parts.Trigger.Key("pi-advanced").Label(locales.PiAdvanced()).Style(
			s.Gap(theme.Space1), s.Align(s.Center), s.AlignSelf(s.Start), s.Cursor(s.CursorPointer), s.MinHeight(theme.ControlMD),
		).Children(func() {
			ui.Text(locales.PiAdvanced()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.TextMuted))
			kit.DisclosureChevron(parts.Trigger, st.PiAdvancedOpen.Get, theme.IconMD)
		})
		parts.Panel(func(panel ui.Element) {
			panel.Style(
				s.Width(s.Fill), s.Radius(theme.RadiusLG), s.Background(theme.SurfaceCard),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip),
			)
			for i, row := range piRowViews(st, hub, piAdvancedRows(st)) {
				if i > 0 {
					ui.Divider()
				}
				row()
			}
		})
	})
}
