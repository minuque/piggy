package app

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	projectToolCandidates = []string{"read", "edit", "write", "bash", "powershell", "grep", "find", "codemode"}
	projectThinkingValues = []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}
)

var toolStates = []string{"", "on", "off"}

func thinkingLabel(level string) string {
	switch level {
	case "off":
		return locales.ThinkingOff()
	case "minimal":
		return locales.ThinkingMinimal()
	case "low":
		return locales.ThinkingLow()
	case "medium":
		return locales.ThinkingMedium()
	case "high":
		return locales.ThinkingHigh()
	case "xhigh":
		return locales.ThinkingXHigh()
	case "max":
		return locales.ThinkingMax()
	}
	return locales.PiDefaultValue()
}

func toolDeltaState(entries []string, name string) string {
	for _, e := range entries {
		if e == "+"+name {
			return "on"
		}
		if e == "-"+name {
			return "off"
		}
	}
	return ""
}

func setToolDelta(entries []string, name, state string) []string {
	out := slices.DeleteFunc(slices.Clone(entries), func(e string) bool {
		return e == "+"+name || e == "-"+name || e == name
	})
	switch state {
	case "on":
		out = append(out, "+"+name)
	case "off":
		out = append(out, "-"+name)
	}
	return out
}

func followAllPatch() map[string]any {
	return map[string]any{
		"defaultProvider": nil, "defaultModel": nil, "defaultThinkingLevel": nil,
		"compaction": map[string]any{"enabled": nil}, "defaultTools": nil,
		"shellPath": nil, "shellCommandPrefix": nil,
	}
}

func toolPatch(name, state string) patchBuilder {
	return func(d gateway.PiSettingsPayload) map[string]any {
		var next any
		if entries := setToolDelta(d.ProjectTools, name, state); len(entries) > 0 {
			next = entries
		}
		return map[string]any{"defaultTools": next}
	}
}

func overriddenAny(d gateway.PiSettingsPayload, keys ...string) bool {
	return slices.ContainsFunc(keys, func(k string) bool { return slices.Contains(d.Overridden, k) })
}

type projectRow struct {
	key     string
	title   string
	global  string
	keys    []string
	reset   map[string]any
	control func()
}

func projectRows(st *State, hub *session.Hub) (newSession, shell []projectRow) {
	global, own := st.globalPi.Data, st.projectPi.Data
	follow := choice{"", locales.ProjectFollowGlobal()}
	patch := func(body map[string]any) { st.patchPi(hub, st.projectPi, fixedPatch(body), nil) }
	orElse := func(v, fallback string) string {
		if v == "" {
			return fallback
		}
		return v
	}

	modelKeys := []string{"defaultProvider", "defaultModel"}
	models := []choice{follow}
	current := ""
	if overriddenAny(own, modelKeys...) && own.DefaultProvider != "" && own.DefaultModel != "" {
		current = own.DefaultProvider + "/" + own.DefaultModel
	}
	globalModel := locales.PiDefaultValue()
	if global.DefaultProvider != "" && global.DefaultModel != "" {
		globalModel = global.DefaultProvider + "/" + global.DefaultModel
	}
	for _, m := range hub.AvailableModels() {
		key := m.Provider + "/" + m.ID
		models = append(models, choice{key, key})
		if key == globalModel {
			globalModel = orElse(m.Name, key)
		}
	}
	if current != "" && !slices.ContainsFunc(models, func(c choice) bool { return c.value == current }) {
		models = append(models, choice{current, current})
	}

	levels := []choice{follow}
	for _, level := range projectThinkingValues {
		levels = append(levels, choice{level, thinkingLabel(level)})
	}
	level := ""
	if overriddenAny(own, "defaultThinkingLevel") {
		level = own.DefaultThinkingLevel
	}

	onOff := func(v bool) string {
		if v {
			return locales.CommonEnabled()
		}
		return locales.CommonDisabled()
	}
	compact := ""
	if overriddenAny(own, "compaction.enabled") {
		compact = "off"
		if own.Compaction.Enabled {
			compact = "on"
		}
	}

	noModel := map[string]any{"defaultProvider": nil, "defaultModel": nil}
	noLevel := map[string]any{"defaultThinkingLevel": nil}
	noCompact := map[string]any{"compaction": map[string]any{"enabled": nil}}
	newSession = []projectRow{
		{key: "model", title: locales.DefaultModelTitle(), global: globalModel, keys: modelKeys, reset: noModel, control: func() {
			selectControl("proj-model", locales.DefaultModelTitle(), models, current, shared.ControlWidth, func(v string) {
				if prov, id, ok := strings.Cut(v, "/"); ok {
					patch(map[string]any{"defaultProvider": prov, "defaultModel": id})
					return
				}
				patch(noModel)
			})
		}},
		{key: "thinking", title: locales.ThinkingLevel(), global: thinkingLabel(global.DefaultThinkingLevel), keys: []string{"defaultThinkingLevel"}, reset: noLevel, control: func() {
			selectControl("proj-thinking", locales.ThinkingLevel(), levels, level, shared.ControlWidth, func(v string) {
				patch(map[string]any{"defaultThinkingLevel": nullableText(v)})
			})
		}},
		{key: "compact", title: locales.PiAutoCompact(), global: onOff(global.Compaction.Enabled), keys: []string{"compaction.enabled"}, reset: noCompact, control: func() {
			choices := []choice{follow, {"on", locales.CommonEnabled()}, {"off", locales.CommonDisabled()}}
			selectControl("proj-compact", locales.PiAutoCompact(), choices, compact, shared.ControlWidth, func(v string) {
				if v == "" {
					patch(noCompact)
					return
				}
				patch(map[string]any{"compaction": map[string]any{"enabled": v == "on"}})
			})
		}},
	}
	input := func(field, key, label string) func() {
		return func() {
			piInput(st, hub, st.projectPi, inputSpec{field: field, key: key, label: label, placeholder: follow.label})
		}
	}
	shell = []projectRow{
		{key: "shell", title: locales.PiShellPath(), global: orElse(global.ShellPath, locales.FontSystemDefault()), keys: []string{"shellPath"},
			reset: map[string]any{"shellPath": nil}, control: input(fieldShellPath, "proj-shell-path", locales.PiShellPath())},
		{key: "shell-prefix", title: locales.PiShellPrefix(), global: orElse(global.ShellCommandPrefix, locales.ProjectNoPrefix()), keys: []string{"shellCommandPrefix"},
			reset: map[string]any{"shellCommandPrefix": nil}, control: input(fieldShellPrefix, "proj-shell-prefix", locales.PiShellPrefix())},
	}
	return newSession, shell
}

var projectOverrideKeys = [][]string{
	{"defaultProvider", "defaultModel"}, {"defaultThinkingLevel"}, {"compaction.enabled"}, {"shellPath"}, {"shellCommandPrefix"},
}

func projectOverrideCount(d gateway.PiSettingsPayload) int {
	n := 0
	for _, keys := range projectOverrideKeys {
		if overriddenAny(d, keys...) {
			n++
		}
	}
	for _, name := range projectToolCandidates {
		if toolDeltaState(d.ProjectTools, name) != "" {
			n++
		}
	}
	return n
}

func overrideDot() {
	ui.Box().Style(s.Width(theme.Space2), s.Height(theme.Space2), s.Radius(theme.RadiusLG), s.Background(theme.AccentInk), s.NoShrink(true)).
		Role(ui.RoleImage).Label(locales.ProjectOverrideTag())
}

func viewProjectRuntime(ts *theme.ThemeState, st *State, hub *session.Hub, cwd string) {
	if st.projectPi.scope != cwd {
		return
	}
	data := st.projectPi.Data
	count := projectOverrideCount(data)
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		changed := locales.ProjectFilterChanged(count)
		kit.Segmented(st.ProjectFilter, locales.ProjectFilterAll(), changed).Key("proj-filter").Label(locales.ProjectFilterAll())
		ui.Spacer()
		if count > 0 {
			kit.SmallGhostButton(locales.ProjectFollowAll()).Key("proj-follow-all").OnClick(func() {
				st.resetPi(hub, st.projectPi, followAllPatch())
			})
		}
	})
	ui.DynamicOn(st.ProjectFilter.Get, func(filter int) {
		onlyChanged := filter == 1
		if onlyChanged && count == 0 {
			kit.EmptyState(kit.EmptyStateSpec{Size: kit.EmptyRow, Kind: kit.EmptyNoResults, Title: locales.ProjectNoChanges()})
			return
		}
		sessionRows, shellRows := projectRows(st, hub)
		group := func(title string, rows []projectRow) {
			var views []func()
			for _, r := range rows {
				if !onlyChanged || overriddenAny(data, r.keys...) {
					views = append(views, func() { viewProjectRow(st, hub, r) })
				}
			}
			if len(views) > 0 {
				shared.Group(title, nil, views, "")
			}
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space5)).Children(func() {
			group(locales.ProjectNewSessionGroup(), sessionRows)
			viewProjectTools(ts, st, hub, onlyChanged)
			group(locales.PiGroupShell(), shellRows)
		})
	})
}

func viewProjectRow(st *State, hub *session.Hub, r projectRow) {
	overridden := overriddenAny(st.projectPi.Data, r.keys...)
	ui.Row().Key("row-proj-"+r.key).Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space4), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				kit.CutTip(ui.Text(r.title).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.MaxLines(1)))
				if overridden {
					overrideDot()
				}
			})
			kit.CutTip(ui.Text(locales.ProjectGlobalValue(r.global)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)))
		})
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			if overridden {
				kit.SmallGhostButton(locales.ProjectRestore()).Key("row-proj-" + r.key + "-reset").OnClick(func() {
					st.resetPi(hub, st.projectPi, r.reset)
				})
			}
			r.control()
		})
	})
}

func viewProjectTools(ts *theme.ThemeState, st *State, hub *session.Hub, onlyChanged bool) {
	var names []string
	for _, name := range projectToolCandidates {
		if !onlyChanged || toolDeltaState(st.projectPi.Data.ProjectTools, name) != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return
	}
	shared.Group(locales.ProjectTools(), nil, []func(){func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space7), s.Align(s.Start)).Children(func() {
			for column := range 2 {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space2)).Children(func() {
					for i := column; i < len(names); i += 2 {
						viewProjectTool(ts, st, hub, names[i])
					}
				})
			}
		})
	}}, "")
}

func viewProjectTool(ts *theme.ThemeState, st *State, hub *session.Hub, name string) {
	state := toolDeltaState(st.projectPi.Data.ProjectTools, name)
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		ui.Text(name).Style(s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.SingleLine(true))
		if state != "" {
			overrideDot()
		}
		ui.Spacer()
		selected := ui.NewSignal(slices.Index(toolStates, state))
		kit.Segmented(selected, locales.ProjectToolFollow(), locales.CommonEnabled(), locales.ProjectToolDisable()).
			Key("proj-tool:" + name).Label(name).OnChange(func() {
			st.patchPi(hub, st.projectPi, toolPatch(name, toolStates[selected.Peek()]), nil)
		})
	})
}
