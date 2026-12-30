package extensions

import (
	"path/filepath"
	"runtime"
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

type resourceStatus int

const (
	resourcePlain resourceStatus = iota
	resourceWins
	resourceUnused
	resourceCovered
	resourceBroken
)

type resourceRow struct {
	Name, Description, FilePath, Hint string
	Enabled, Manual, Own              bool
	Status                            resourceStatus
	Message                           string
}

func pathKey(path string) string {
	clean := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(clean)
	}
	return clean
}

func resourceRows(own, inherited []resourceRow, diags []gateway.DiagnosticItem) ([]resourceRow, []resourceRow) {
	own = append([]resourceRow(nil), own...)
	inherited = append([]resourceRow(nil), inherited...)
	for i := range own {
		own[i].Own = true
	}
	losers := map[string]string{}
	contested := map[string]bool{}
	for _, d := range diags {
		if d.Kind == "collision" {
			losers[pathKey(d.Path)] = d.Message
			contested[d.Name] = true
		}
	}
	lost := func(path string) (string, bool) {
		message, ok := losers[pathKey(path)]
		return message, ok
	}

	winners := map[string]bool{}
	for _, row := range own {
		if _, ok := lost(row.FilePath); !ok && row.Enabled {
			winners[row.Name] = true
		}
	}
	for i := range inherited {
		row := &inherited[i]
		message, isLoser := lost(row.FilePath)
		switch {
		case row.Enabled && winners[row.Name]:
			row.Status, row.Message = resourceCovered, message
			contested[row.Name] = true
		case isLoser:
			row.Status, row.Message = resourceUnused, message
		case row.Enabled && contested[row.Name]:
			row.Status = resourceWins
		}
	}
	for i := range own {
		row := &own[i]
		if message, ok := lost(row.FilePath); ok {
			row.Status, row.Message = resourceUnused, message
		} else if row.Enabled && contested[row.Name] {
			row.Status = resourceWins
		}
	}

	listed := func(path string) *resourceRow {
		for _, list := range [][]resourceRow{own, inherited} {
			for i := range list {
				if pathKey(list[i].FilePath) == pathKey(path) {
					return &list[i]
				}
			}
		}
		return nil
	}
	for _, kind := range []string{"collision", "broken"} {
		for _, d := range diags {
			if (d.Kind == "collision") != (kind == "collision") {
				continue
			}
			if row := listed(d.Path); row != nil {
				if row.Message == "" {
					row.Message = d.Message
				}
				continue
			}
			name := d.Name
			if name == "" {
				name = filepath.Base(d.Path)
			}
			status := resourceBroken
			if d.Kind == "collision" {
				status = resourceUnused
			}
			own = append(own, resourceRow{Name: name, FilePath: d.Path, Enabled: true, Own: true, Status: status, Message: d.Message})
		}
	}
	return own, inherited
}

func findResource(own, inherited []resourceRow, path string) (resourceRow, bool) {
	for _, list := range [][]resourceRow{own, inherited} {
		for _, row := range list {
			if row.FilePath == path {
				return row, true
			}
		}
	}
	return resourceRow{}, false
}

func filterResources(rows []resourceRow, query string) []resourceRow {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return rows
	}
	var out []resourceRow
	for _, row := range rows {
		if strings.Contains(strings.ToLower(row.Name), q) || strings.Contains(strings.ToLower(row.Description), q) {
			out = append(out, row)
		}
	}
	return out
}

type resourceKind struct {
	prefix, icon, namePrefix, patch, empty string
}

type resourceList struct {
	kind    resourceKind
	query   *ui.Signal[string]
	own     []resourceRow
	inherit []resourceRow
	open    func(path string)
}

func resourceStatusTag(row resourceRow) {
	var tag ui.Element
	switch row.Status {
	case resourceWins:
		tag = kit.Tag(locales.ResourceCollisionWins(), s.Palette.Warning, theme.WarningSubtle)
	case resourceUnused:
		tag = kit.Tag(locales.ResourceCollisionUnused(), s.Palette.Warning, theme.WarningSubtle)
	case resourceCovered:
		tag = kit.Tag(locales.ResourceCovered(), s.Palette.TextMuted, s.Palette.SurfaceHover)
	case resourceBroken:
		tag = kit.Tag(locales.ExtStatusError(), s.Palette.Danger, theme.DangerSubtle)
	default:
		return
	}
	if row.Message != "" {
		tag.Tooltip(row.Message)
	}
}

func resourceTags(ts *theme.ThemeState, row resourceRow) {
	if row.Hint != "" {
		kit.Tag(row.Hint, s.Palette.TextMuted, s.Palette.SurfaceHover, s.Font(ts.MonoFont))
	}
	if row.Manual {
		kit.Tag(locales.SkillManualOnly(), s.Palette.TextMuted, s.Palette.SurfaceHover)
	}
	resourceStatusTag(row)
}

func enabledText(enabled bool) string {
	if enabled {
		return locales.ResourceEnabled()
	}
	return locales.ResourceDisabled()
}

func resourceSwitch(st *State, hub *session.Hub, kind resourceKind, row resourceRow, key string) {
	en := ui.NewSignal(row.Enabled)
	ui.Switch(en, "").Key(key).Label(kind.namePrefix + row.Name).OnChange(func() {
		patchScoped(st, hub, kind.patch, map[string]any{
			"scope":    st.Scope(hub),
			"filePath": row.FilePath,
			"enabled":  en.Peek(),
		})
	})
}

func drillChevron(key string, open func()) {
	ui.Box().Key(key).Style(s.NoShrink(true), s.Cursor(s.CursorPointer), s.Padding(theme.SpaceHalf)).OnClick(open).Children(func() {
		theme.StaticIcon("chevron-right", theme.IconMD, s.Palette.TextMuted)
	})
}

func listRow(key string) ui.Element {
	return ui.Row().Key(key).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space3),
		s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	)
}

func listRowHead(key, label string, open func()) ui.Element {
	return ui.Row().Key(key).Label(label).Role(ui.RoleListItem).Focusable().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Gap(theme.Space3),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
	).OnClick(open)
}

func listRowTitle(title string) {
	kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.MaxLines(1)))
}

func listRowSubtitle(text string, color s.Color) {
	kit.CutTip(ui.Text(text).Style(theme.Text(theme.TextSM), s.TextColor(color), s.MaxLines(1)))
}

func rowMeta(text string) {
	ui.Text(text).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
}

func viewResourceRow(ts *theme.ThemeState, st *State, hub *session.Hub, list resourceList, row resourceRow) {
	kind := list.kind
	title := kind.namePrefix + row.Name
	open := func() { list.open(row.FilePath) }
	listRow(kind.prefix + ":" + row.FilePath).Children(func() {
		listRowHead(kind.prefix+"-head:"+row.FilePath, title, open).Children(func() {
			shared.IconBox(kind.icon)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
					listRowTitle(title)
					resourceTags(ts, row)
				})
				switch {
				case row.Status == resourceBroken && row.Message != "":
					listRowSubtitle(session.FirstLine(row.Message), s.Palette.Danger)
				case strings.TrimSpace(row.Description) != "":
					listRowSubtitle(session.FirstLine(row.Description), s.Palette.TextMuted)
				}
			})
		})
		switch {
		case row.Status == resourceBroken || row.Status == resourceCovered:
		case row.Own:
			resourceSwitch(st, hub, kind, row, kind.prefix+"-en:"+row.FilePath)
		default:
			rowMeta(enabledText(row.Enabled))
		}
		drillChevron(kind.prefix+"-go:"+row.FilePath, open)
	})
}

func toolbarButton(button ui.Element, key, icon, label string, color s.Color, onClick func()) {
	button.Key(key).Label(label).OnClick(onClick)
	button.Style(s.NoShrink(true)).Children(func() {
		theme.StaticIcon(icon, theme.IconMD, color)
		ui.Text(label)
	})
}

func openDirButton(act Actions, button ui.Element, key, dir string, color s.Color) {
	if act.OpenPath == nil || dir == "" {
		return
	}
	toolbarButton(button, key, "folder-open", locales.EmptyOpenFolder(), color, func() { act.OpenPath(dir) })
}

func viewResourceList(ts *theme.ThemeState, st *State, hub *session.Hub, list resourceList, searchLabel string, toolbar func()) {
	shared.PaneSearch(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.SearchField(list.query, searchLabel, list.kind.prefix+"-search").Style(s.Grow(1), s.MinWidth(0))
			toolbar()
		})
	})
	shared.ScrollPane(list.kind.prefix+"-list-scroll", func() {
		ui.Dynamic(func() {
			query := list.query.Get()
			own := filterResources(list.own, query)
			inherited := filterResources(list.inherit, query)
			if strings.TrimSpace(query) != "" && len(own) == 0 && len(inherited) == 0 {
				kit.NoResults(kit.NoResultsSpec{
					Key:      list.kind.prefix + "-no-match",
					Title:    locales.ResourceNoMatch(strings.TrimSpace(query)),
					ClearKey: list.kind.prefix + "-clear-search",
					OnClear:  func() { list.query.Set("") },
				})
				return
			}
			rows := func(items []resourceRow) []func() {
				out := make([]func(), 0, len(items))
				for _, row := range items {
					out = append(out, func() { viewResourceRow(ts, st, hub, list, row) })
				}
				return out
			}
			global := st.Scope(hub) == "global"
			title := locales.ResourceGroupProject()
			if global {
				title = locales.ExtScopeGlobal()
			}
			if strings.TrimSpace(query) == "" || len(own) > 0 {
				shared.Group(title, nil, rows(own), list.kind.empty)
			}
			if !global && len(inherited) > 0 {
				shared.Group(locales.ResourceGroupInherited(), func() {
					kit.SmallGhostButton(locales.ExtManageGlobal()).Key(list.kind.prefix + "-go-global").OnClick(func() {
						st.SelectScope(hub, "")
					})
				}, rows(inherited), "")
			}
		})
	})
}
