package composer

import (
	"context"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (s *State) CloseMenu() {
	s.Trigger.Set(nil)
	s.MentionResults.Set(nil)
	s.MentionLoading.Set(false)
	s.MenuSub.Set("")
	s.MenuItems.Set(nil)
	s.LastMentionQuery = ""
}

func (s *State) hasSelectableMenuItem() bool {
	return slices.ContainsFunc(s.MenuItems.Peek(), func(it MenuItem) bool { return !it.Header })
}

func (s *State) MenuOpen() bool {
	return s.Trigger.Peek() != nil && s.hasSelectableMenuItem()
}

func (s *State) StepMenu(delta int) {
	items := s.MenuItems.Peek()
	var selectable []int
	for i, it := range items {
		if !it.Header {
			selectable = append(selectable, i)
		}
	}
	if len(selectable) == 0 {
		return
	}
	selKey := s.MenuSel.Peek()
	curPos := slices.IndexFunc(selectable, func(idx int) bool { return items[idx].Key == selKey })
	var nextPos int
	if curPos < 0 {
		if delta < 0 {
			nextPos = len(selectable) - 1
		} else {
			nextPos = 0
		}
	} else {
		nextPos = (curPos + delta + len(selectable)) % len(selectable)
	}
	target := selectable[nextPos]
	s.MenuSel.Set(items[target].Key)
	if s.MenuList != nil {
		s.MenuList.ScrollTo(target, 0)
	}
}

func (s *State) ChosenMenuItem() (MenuItem, bool) {
	items := s.MenuItems.Peek()
	i := slices.IndexFunc(items, func(it MenuItem) bool { return !it.Header && it.Key == s.MenuSel.Peek() })
	if i < 0 {
		return MenuItem{}, false
	}
	return items[i], true
}

func (s *State) setMenuItems(items []MenuItem) {
	s.MenuItems.Set(items)
	first := slices.IndexFunc(items, func(it MenuItem) bool { return !it.Header })
	if first < 0 {
		s.MenuSel.Set("")
		return
	}
	s.MenuSel.Set(items[first].Key)
	if s.MenuList != nil {
		s.MenuList.ScrollTo(0, 0)
	}
}

func DetectTrigger(text string, cursor int) *MentionTrigger {
	runes := []rune(text)
	cursor = max(0, min(cursor, len(runes)))
	start := cursor
	for start > 0 && !unicode.IsSpace(runes[start-1]) {
		start--
	}
	token := string(runes[start:cursor])
	switch {
	case strings.HasPrefix(token, "/"):
		query := token[1:]
		if strings.Contains(query, "/") {
			return nil
		}
		return &MentionTrigger{Kind: "slash", Query: query, StartRune: start, EndRune: cursor}
	case strings.HasPrefix(token, "@"):
		return &MentionTrigger{Kind: "file", Query: token[1:], StartRune: start, EndRune: cursor}
	}
	return nil
}

func ReplaceRuneRange(text string, start, end int, replacement string) string {
	runes := []rune(text)
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start > end {
		start = end
	}
	return string(runes[:start]) + replacement + string(runes[end:])
}

func (s *State) canShowSettingsMenu(hub *session.Hub) bool {
	return s.HasModelPicker.Peek() && !s.ReadonlySig.Peek() && !s.DisabledSig.Peek() && !hub.ActiveReadonly()
}

func (s *State) slashMenuItems(hub *session.Hub, plain string, trig *MentionTrigger) []MenuItem {
	alone := strings.TrimSpace(ReplaceRuneRange(plain, trig.StartRune, trig.EndRune, "")) == ""
	var settings []MenuItem
	if alone && s.canShowSettingsMenu(hub) {
		settings = append(settings, MenuItem{
			Key:     "setting:model",
			Kind:    "setting",
			Name:    "model",
			Detail:  locales.SlashModel(),
			Chevron: true,
			Query:   strings.ToLower(strings.TrimSpace(trig.Query)),
		})
		if levels := s.ThinkingLevelsSig.Peek(); len(levels) > 0 {
			settings = append(settings, MenuItem{
				Key:     "setting:effort",
				Kind:    "setting",
				Name:    "effort",
				Detail:  locales.SlashEffort(),
				Chevron: true,
				Query:   strings.ToLower(strings.TrimSpace(trig.Query)),
			})
		}
	}
	return groupedSlashCandidates(hub, trig.Query, alone, settings)
}

func (s *State) OpenMenuSub(hub *session.Hub, sub string) {
	s.MenuSub.Set(sub)
	var items []MenuItem
	var activeKey string
	switch sub {
	case "model":
		items = append(items, MenuItem{Key: "hdr:sub-model", Header: true, Name: locales.ComposerMenuGroupSettings() + " · /model"})
		cur := s.CurrentModelSig.Peek()
		models := hub.AvailableModels()
		for _, m := range models {
			ref := gateway.ModelRef{Provider: m.Provider, ID: m.ID}
			active := ref == cur
			key := "model-opt:" + m.Provider + "/" + m.ID
			if active {
				activeKey = key
			}
			items = append(items, MenuItem{
				Key:    key,
				Kind:   "model-opt",
				Name:   modelDisplayTitle(&m, m.ID),
				Detail: theme.VendorDisplayName(m.Provider),
				Active: active,
				Model:  ref,
			})
		}
	case "effort":
		items = append(items, MenuItem{Key: "hdr:sub-effort", Header: true, Name: locales.ThinkingLevel()})
		cur := s.CurrentThinkingSig.Peek()
		for _, lvl := range s.ThinkingLevelsSig.Peek() {
			active := strings.EqualFold(lvl, cur)
			key := "effort-opt:" + lvl
			if active {
				activeKey = key
			}
			items = append(items, MenuItem{
				Key:    key,
				Kind:   "effort-opt",
				Name:   thinkingShortLabel(lvl),
				Detail: thinkingDescLabel(lvl),
				Active: active,
				Effort: lvl,
			})
		}
	default:
		s.MenuSub.Set("")
		return
	}
	s.MenuItems.Set(items)
	if activeKey != "" {
		s.MenuSel.Set(activeKey)
		if idx := slices.IndexFunc(items, func(it MenuItem) bool { return it.Key == activeKey }); idx >= 0 && s.MenuList != nil {
			s.MenuList.ScrollTo(idx, 0)
		}
		return
	}
	if first := slices.IndexFunc(items, func(it MenuItem) bool { return !it.Header }); first >= 0 {
		s.MenuSel.Set(items[first].Key)
		if s.MenuList != nil {
			s.MenuList.ScrollTo(0, 0)
		}
	} else {
		s.MenuSel.Set("")
	}
}

func (s *State) ExitMenuSub(hub *session.Hub) bool {
	if s.MenuSub.Peek() == "" {
		return false
	}
	s.MenuSub.Set("")
	trig := s.Trigger.Peek()
	if trig == nil || trig.Kind != "slash" {
		s.CloseMenu()
		return true
	}
	s.setMenuItems(s.slashMenuItems(hub, s.PlainDraft(), trig))
	return true
}

func (s *State) UpdateTrigger(hub *session.Hub, plain string, cursor int) {
	trig := DetectTrigger(plain, cursor)
	if trig != nil && trig.Kind == "slash" && s.shellBang != "" {
		trig = nil
	}
	if trig != nil && s.StashOpen.Peek() {
		s.StashOpen.Set(false)
	}
	if trig == nil {
		s.CloseMenu()
		return
	}
	prev := s.Trigger.Peek()
	s.Trigger.Set(trig)
	if trig.Kind == "slash" {
		s.MentionResults.Set(nil)
		s.MentionLoading.Set(false)
		s.LastMentionQuery = ""
		if prev == nil || prev.Kind != trig.Kind || prev.Query != trig.Query || prev.StartRune != trig.StartRune {
			s.MenuSub.Set("")
			s.setMenuItems(s.slashMenuItems(hub, plain, trig))
		}
		return
	}
	s.MenuSub.Set("")
	cwd := hub.ActiveCwd()
	key := cwd + "\x00" + trig.Query
	if key == s.LastMentionQuery {
		return
	}
	s.LastMentionQuery = key
	query := trig.Query
	searchable := cwd != "" && hub.Client != nil
	sessions := sessionMenuItems(hub, query)
	if prev == nil || prev.Kind != "file" || !searchable {
		s.setMenuItems(groupedMentionItems(nil, sessions, query))
	}
	if !searchable {
		s.MentionLoading.Set(false)
		return
	}
	s.MentionLoading.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		entries, err := hub.Client.SearchFiles(ctx, cwd, query)
		hub.RunUI(func() {
			if s.LastMentionQuery != key {
				return
			}
			s.MentionLoading.Set(false)
			if err != nil {
				return
			}
			s.MentionResults.Set(entries)
			s.setMenuItems(groupedMentionItems(fileMenuItems(entries), sessionMenuItems(hub, query), query))
		})
	}()
}

const mentionSessionLimit = 5

func sessionMenuItems(hub *session.Hub, query string) []MenuItem {
	var out []MenuItem
	for _, m := range hub.SearchSessions(query) {
		if m.ID == hub.ActiveSessionID || session.IsDraftSessionID(m.ID) || hub.IsSubagent(m.ID) {
			continue
		}
		out = append(out, MenuItem{Key: "session:" + m.ID, Kind: "session", Name: hub.SessionTitle(m), Detail: session.ProjectName(m.ProjectDir()), Query: query})
		if len(out) == mentionSessionLimit {
			break
		}
	}
	return out
}

func fileMenuItems(entries []gateway.FileSearchEntry) []MenuItem {
	out := make([]MenuItem, 0, len(entries))
	for _, e := range entries {
		clean := strings.TrimSuffix(e.Path, "/")
		dir := path.Dir(clean)
		if dir == "." {
			dir = ""
		}
		out = append(out, MenuItem{Key: "file:" + e.Path, Kind: e.Kind, Name: path.Base(clean), Detail: dir})
	}
	return out
}

func groupedMentionItems(files, sessions []MenuItem, query string) []MenuItem {
	var out []MenuItem
	if len(files) > 0 {
		out = append(out, MenuItem{Key: "hdr:files", Header: true, Name: locales.ComposerMenuGroupFiles()})
		for _, f := range files {
			f.Query = query
			out = append(out, f)
		}
	}
	if len(sessions) > 0 {
		out = append(out, MenuItem{Key: "hdr:sessions", Header: true, Name: locales.ComposerMenuGroupSessions()})
		for _, ss := range sessions {
			ss.Query = query
			out = append(out, ss)
		}
	}
	return out
}

func SlashCandidates(hub *session.Hub, query string, alone bool) []MenuItem {
	return groupedSlashCandidates(hub, query, alone, nil)
}

func groupedSlashCandidates(hub *session.Hub, query string, alone bool, settings []MenuItem) []MenuItem {
	q := strings.ToLower(strings.TrimSpace(query))
	seen := make(map[string]bool)
	matches := func(name, detail string) bool {
		if seen[name] {
			return false
		}
		if q == "" || strings.Contains(strings.ToLower(name), q) || strings.Contains(strings.ToLower(detail), q) {
			seen[name] = true
			return true
		}
		return false
	}

	var commands []MenuItem
	if alone {
		builtins := []MenuItem{
			{Kind: "builtin", Name: "compact", Detail: locales.SlashCompact()},
			{Kind: "builtin", Name: "reload", Detail: locales.SlashReload()},
			{Kind: "builtin", Name: "new", Detail: locales.SlashNew()},
			{Kind: "builtin", Name: "tree", Detail: locales.SlashTree()},
			{Kind: "builtin", Name: "clone", Detail: locales.SlashClone()},
			{Kind: "builtin", Name: "export", Detail: locales.SlashExport()},
		}
		for _, it := range builtins {
			if matches(it.Name, it.Detail) {
				it.Key = "cmd:" + it.Name
				it.Query = q
				commands = append(commands, it)
			}
		}
	}
	for _, ex := range hub.WorkspaceExtensions {
		if matches(ex.Name, ex.Description) {
			commands = append(commands, MenuItem{Key: "cmd:" + ex.Name, Kind: "extension", Name: ex.Name, Detail: ex.Description, Query: q})
		}
	}

	var settingRows []MenuItem
	for _, it := range settings {
		if matches(it.Name, it.Detail) {
			it.Query = q
			settingRows = append(settingRows, it)
		}
	}

	var skills []MenuItem
	for _, sk := range hub.WorkspaceSkills {
		name := "skill:" + sk.Name
		if matches(name, sk.Description) {
			skills = append(skills, MenuItem{Key: "cmd:" + name, Kind: "skill", Name: name, Detail: sk.Description, Query: q})
		}
	}

	var prompts []MenuItem
	for _, p := range hub.WorkspacePrompts {
		if matches(p.Name, p.Description) {
			prompts = append(prompts, MenuItem{Key: "cmd:" + p.Name, Kind: "prompt", Name: p.Name, Detail: p.Description, Query: q})
		}
	}

	var out []MenuItem
	appendGroup := func(hdrKey, title string, items []MenuItem) {
		if len(items) == 0 {
			return
		}
		out = append(out, MenuItem{Key: hdrKey, Header: true, Name: title})
		out = append(out, items...)
	}
	appendGroup("hdr:commands", locales.ComposerMenuGroupCommands(), commands)
	appendGroup("hdr:settings", locales.ComposerMenuGroupSettings(), settingRows)
	appendGroup("hdr:skills", locales.ComposerMenuGroupSkills(), skills)
	appendGroup("hdr:prompts", locales.ComposerMenuGroupPrompts(), prompts)
	return out
}
