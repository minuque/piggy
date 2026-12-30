package session

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func DefaultPreferences() gateway.UserPreferences {
	return gateway.UserPreferences{
		Theme:                 "auto",
		LightTheme:            theme.DefaultLightScheme,
		DarkTheme:             theme.DefaultDarkScheme,
		Palette:               "piggy",
		CodeTheme:             "github",
		UIFont:                theme.DefaultUIFont,
		UISize:                14,
		MarkdownFont:          theme.DefaultUIFont,
		MarkdownSize:          14,
		CodeFont:              theme.DefaultCodeFont,
		CodeSize:              13,
		Locale:                "zh-CN",
		ChatMaxWidth:          800,
		SessionNotify:         true,
		Notify:                true,
		NotifyComplete:        true,
		NotifyInput:           true,
		NotifyError:           true,
		NotifySound:           true,
		NotifyVolume:          60,
		NotifyCompleteSound:   "zeron-done",
		NotifyInputSound:      "rise",
		NotifyErrorSound:      "error-low",
		NotifySessionPosition: "top-right",
		NotifyToastPosition:   "top-center",
		ComposerRichText:      true,
		Glass:                 true,
		SidebarMode:           "folders",
		SidebarWorkingShelf:   true,
	}
}

func NormalizePreferences(p gateway.UserPreferences) gateway.UserPreferences {
	d := DefaultPreferences()
	if p.Theme == "" {
		p.Theme = "auto"
	}
	p.LightTheme = theme.SchemeFor(false, p.LightTheme).ID
	p.DarkTheme = theme.SchemeFor(true, p.DarkTheme).ID
	if p.UISize < 12 || p.UISize > 16 {
		p.UISize = d.UISize
	}
	if p.MarkdownSize < 12 || p.MarkdownSize > 20 {
		p.MarkdownSize = d.MarkdownSize
	}
	if p.CodeSize < 10 || p.CodeSize > 16 {
		p.CodeSize = d.CodeSize
	}
	p.ChatMaxWidth = NormalizeChatMaxWidth(p.ChatMaxWidth)
	if p.Locale == "" {
		p.Locale = "zh-CN"
	}
	if p.SidebarMode != "folders" && p.SidebarMode != "inbox" {
		p.SidebarMode = "folders"
	}
	p.NotifyVolume = NormalizeNotifyVolume(p.NotifyVolume)
	p.NotifyCompleteSound = NormalizeNotifySound(p.NotifyCompleteSound, d.NotifyCompleteSound)
	p.NotifyInputSound = NormalizeNotifySound(p.NotifyInputSound, d.NotifyInputSound)
	p.NotifyErrorSound = NormalizeNotifySound(p.NotifyErrorSound, d.NotifyErrorSound)
	p.NotifySessionPosition, p.NotifyToastPosition = ResolveNotifyPositions(p.NotifySessionPosition, p.NotifyToastPosition)
	return p
}

const (
	NotifyVolumeMin  = 0
	NotifyVolumeMax  = 100
	NotifyVolumeStep = 5
)

var NotifyPositions = []string{
	"top-left",
	"top-center",
	"top-right",
	"bottom-left",
	"bottom-center",
	"bottom-right",
}

var NotifySounds = []string{
	"none",
	"zeron-done",
	"zeron-request",
	"zeron-attention",
	"chime",
	"rise",
	"error-low",
}

func NormalizeNotifyVolume(v int) int {
	if v < NotifyVolumeMin {
		return NotifyVolumeMin
	}
	if v > NotifyVolumeMax {
		return NotifyVolumeMax
	}
	step := NotifyVolumeStep
	return ((v + step/2) / step) * step
}

func NormalizeNotifySound(v, fallback string) string {
	if slices.Contains(NotifySounds, v) {
		return v
	}
	return fallback
}

func NormalizeNotifyPosition(v, fallback string) string {
	if slices.Contains(NotifyPositions, v) {
		return v
	}
	return fallback
}

func ResolveNotifyPositions(sessionPos, toastPos string) (string, string) {
	d := DefaultPreferences()
	sp := NormalizeNotifyPosition(sessionPos, d.NotifySessionPosition)
	tp := NormalizeNotifyPosition(toastPos, d.NotifyToastPosition)
	if tp == sp {
		if sp == d.NotifyToastPosition {
			tp = d.NotifySessionPosition
		} else {
			tp = d.NotifyToastPosition
		}
	}
	return sp, tp
}

const (
	ChatMaxWidthMin  = 640
	ChatMaxWidthMax  = 1280
	ChatMaxWidthStep = 40
)

func NormalizeChatMaxWidth(v int) int {
	if v == 0 {
		return 0
	}
	if v < ChatMaxWidthMin || v > ChatMaxWidthMax || (v-ChatMaxWidthMin)%ChatMaxWidthStep != 0 {
		return DefaultPreferences().ChatMaxWidth
	}
	return v
}

func ThemeOverrideFor(theme string) int {
	switch theme {
	case "light":
		return 1
	case "dark":
		return 2
	default:
		return 0
	}
}

func ModelFavoriteKey(provider, id string) string {
	return strings.TrimSpace(provider) + "/" + strings.TrimSpace(id)
}

func IsFavoriteModel(prefs gateway.UserPreferences, provider, id string) bool {
	return slices.Contains(prefs.FavoriteModels, ModelFavoriteKey(provider, id))
}

type ProjectItem struct {
	Name string
	Cwd  string
}

func CanonicalProjectKey(cwd string) string {
	cleaned := strings.TrimSpace(cwd)
	if cleaned == "" {
		return ""
	}
	cleaned = filepath.Clean(cleaned)
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleaned)
	}
	return cleaned
}

func ProjectIconFor(prefs gateway.UserPreferences, cwd string) (gateway.ProjectIcon, bool) {
	key := CanonicalProjectKey(cwd)
	if key == "" {
		return gateway.ProjectIcon{Kind: "none"}, true
	}
	if len(prefs.ProjectIcons) == 0 {
		return gateway.ProjectIcon{}, false
	}
	if ic, ok := prefs.ProjectIcons[cwd]; ok {
		return ic, true
	}
	for rawKey, ic := range prefs.ProjectIcons {
		if CanonicalProjectKey(rawKey) == key {
			return ic, true
		}
	}
	return gateway.ProjectIcon{}, false
}

func WithProjectIcon(prefs gateway.UserPreferences, cwd string, icon *gateway.ProjectIcon) map[string]gateway.ProjectIcon {
	key := CanonicalProjectKey(cwd)
	next := make(map[string]gateway.ProjectIcon, len(prefs.ProjectIcons)+1)
	for rawKey, ic := range prefs.ProjectIcons {
		if CanonicalProjectKey(rawKey) == key {
			continue
		}
		next[rawKey] = ic
	}
	if icon != nil && icon.Kind != "" && strings.TrimSpace(cwd) != "" {
		next[filepath.Clean(strings.TrimSpace(cwd))] = *icon
	}
	return next
}

func PinnedProjectIndex(prefs gateway.UserPreferences, cwd string) int {
	key := CanonicalProjectKey(cwd)
	for i, raw := range prefs.PinnedProjects {
		if key == "" {
			if raw == "" {
				return i
			}
			continue
		}
		if CanonicalProjectKey(raw) == key {
			return i
		}
	}
	return -1
}

func IsPinnedProject(prefs gateway.UserPreferences, cwd string) bool {
	return PinnedProjectIndex(prefs, cwd) >= 0
}

func WithToggledPinnedProject(prefs gateway.UserPreferences, cwd string) []string {
	key := CanonicalProjectKey(cwd)
	cleaned := ""
	if key != "" {
		cleaned = filepath.Clean(strings.TrimSpace(cwd))
	}
	next := make([]string, 0, len(prefs.PinnedProjects)+1)
	found := false
	for _, raw := range prefs.PinnedProjects {
		if (key == "" && raw == "") || (key != "" && CanonicalProjectKey(raw) == key) {
			found = true
			continue
		}
		next = append(next, raw)
	}
	if !found {
		next = append([]string{cleaned}, next...)
	}
	return next
}

func WithoutPinnedProject(prefs gateway.UserPreferences, cwd string) []string {
	key := CanonicalProjectKey(cwd)
	next := make([]string, 0, len(prefs.PinnedProjects))
	for _, raw := range prefs.PinnedProjects {
		if (key == "" && raw == "") || (key != "" && CanonicalProjectKey(raw) == key) {
			continue
		}
		next = append(next, raw)
	}
	return next
}

func InProjectFilter(prefs gateway.UserPreferences, cwd string) bool {
	key := CanonicalProjectKey(cwd)
	if key == "" {
		return false
	}
	for _, raw := range prefs.SidebarProjectFilter {
		if CanonicalProjectKey(raw) == key {
			return true
		}
	}
	return false
}

func WithoutProjectFilter(prefs gateway.UserPreferences, cwd string) []string {
	key := CanonicalProjectKey(cwd)
	if key == "" {
		return slices.Clone(prefs.SidebarProjectFilter)
	}
	next := make([]string, 0, len(prefs.SidebarProjectFilter))
	for _, raw := range prefs.SidebarProjectFilter {
		if CanonicalProjectKey(raw) == key {
			continue
		}
		next = append(next, raw)
	}
	return next
}

func HasNoProjectSessions(hub *Hub) bool {
	return slices.ContainsFunc(hub.AllSessions(), func(s gateway.SessionMetadata) bool {
		return !s.Dispatcher && strings.TrimSpace(s.ProjectDir()) == ""
	})
}

func WithNoProjectItem(projects []ProjectItem, prefs gateway.UserPreferences) []ProjectItem {
	item := ProjectItem{Name: ProjectName("")}
	pinIdx := PinnedProjectIndex(prefs, "")
	if pinIdx < 0 {
		return append([]ProjectItem{item}, projects...)
	}
	at := len(projects)
	for i, p := range projects {
		other := PinnedProjectIndex(prefs, p.Cwd)
		if other < 0 || other > pinIdx {
			at = i
			break
		}
	}
	return slices.Insert(slices.Clone(projects), at, item)
}

func KnownProjects(hub *Hub, workspaces []string) []ProjectItem {
	seen := make(map[string]struct{})
	var out []ProjectItem
	add := func(cwd string) {
		cleaned := strings.TrimSpace(cwd)
		if cleaned == "" {
			return
		}
		cleaned = filepath.Clean(cleaned)
		key := CanonicalProjectKey(cleaned)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, ProjectItem{
			Name: ProjectName(cleaned),
			Cwd:  cleaned,
		})
	}
	if hub != nil {
		for _, sess := range hub.AllSessions() {
			add(sess.ProjectDir())
		}
	}
	for _, ws := range workspaces {
		add(ws)
	}
	var prefs gateway.UserPreferences
	if hub != nil {
		prefs = hub.Prefs
	}
	slices.SortFunc(out, func(a, b ProjectItem) int {
		pa := PinnedProjectIndex(prefs, a.Cwd)
		pb := PinnedProjectIndex(prefs, b.Cwd)
		if pa >= 0 || pb >= 0 {
			if pa < 0 {
				return 1
			}
			if pb < 0 {
				return -1
			}
			return pa - pb
		}
		if cmp := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); cmp != 0 {
			return cmp
		}
		return strings.Compare(strings.ToLower(a.Cwd), strings.ToLower(b.Cwd))
	})
	return out
}
