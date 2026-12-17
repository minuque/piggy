package settings

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type AppUpdateInfo struct {
	Supported   bool
	Auto        bool
	Checked     bool
	Version     string
	Latest      string
	UpdatedFrom string
}

type AboutRuntimeInfo struct {
	Connected      bool
	NodeVersion    string
	PiVersion      string
	GatewayAddress string
}

type UpdaterPort interface {
	State() AppUpdateInfo
	SetAuto(auto bool)
	Check()
}

type State struct {
	Open                 *ui.Signal[bool]
	Tab                  *ui.Signal[int]
	NavQuery             *ui.Signal[string]
	ScopeCwd             *ui.Signal[string]
	ScopeMenuOpen        *ui.Signal[bool]
	ScopeSearch          *ui.Signal[string]
	IconPopOpen          *ui.Signal[bool]
	IconPopTab           *ui.Signal[int]
	PiPopOpen            *ui.Signal[bool]
	PendingDeleteProject *ui.Signal[string]
	DeleteConfirmOpen    *ui.Signal[bool]
	Loading              *ui.Signal[bool]
	loadSeq              int
	toastFn              func(ui.Toast)
	Prefs                gateway.UserPreferences
	PrefsSig             *ui.Signal[gateway.UserPreferences]
	PrefsRev             *ui.Signal[uint64]
	UIFontInput          *ui.Signal[string]
	MarkdownFontInput    *ui.Signal[string]
	CodeFontInput        *ui.Signal[string]
	PiProxySig           *ui.Signal[string]
	PiShellPathSig       *ui.Signal[string]
	PiShellPrefixSig     *ui.Signal[string]
	FontsRev             *ui.Signal[uint64]
	DataRev              *ui.Signal[uint64]
	Providers            []gateway.ProviderItem
	DefaultModel         *gateway.DefaultModelView
	CompactionDefaults   *gateway.CompactionDefaultsView
	ProvidersUI          *ProvidersUIState
	Pi                   gateway.PiSettingsPayload
	Mcp                  gateway.McpScopePayload
	McpProbes            map[string]gateway.McpProbeItem
	McpUI                *McpUIState
	Extensions           gateway.ExtensionScopePayload
	ExtensionsUI         *ExtensionsUIState
	Skills               gateway.SkillScopePayload
	SkillsUI             *SkillsUIState
	Prompts              gateway.PromptScopePayload
	PromptsUI            *PromptsUIState
	ProjectInstructions  []gateway.ProjectInstructionFile
	InstructionDrafts    map[string]*ui.Signal[string]
}

func NewState(prefs gateway.UserPreferences) *State {
	return &State{
		Open:                 ui.NewSignal(false),
		Tab:                  ui.NewSignal(0),
		NavQuery:             ui.NewSignal(""),
		ScopeCwd:             ui.NewSignal(""),
		ScopeMenuOpen:        ui.NewSignal(false),
		ScopeSearch:          ui.NewSignal(""),
		IconPopOpen:          ui.NewSignal(false),
		IconPopTab:           ui.NewSignal(0),
		PiPopOpen:            ui.NewSignal(false),
		PendingDeleteProject: ui.NewSignal(""),
		DeleteConfirmOpen:    ui.NewSignal(false),
		Loading:              ui.NewSignal(false),
		Prefs:                prefs,
		PrefsSig:             ui.NewSignalFunc(prefs, nil),
		PrefsRev:             ui.NewSignal(uint64(0)),
		UIFontInput:          ui.NewSignal(prefs.UIFont),
		MarkdownFontInput:    ui.NewSignal(prefs.MarkdownFont),
		CodeFontInput:        ui.NewSignal(prefs.CodeFont),
		PiProxySig:           ui.NewSignal(""),
		PiShellPathSig:       ui.NewSignal(""),
		PiShellPrefixSig:     ui.NewSignal(""),
		FontsRev:             ui.NewSignal(uint64(0)),
		DataRev:              ui.NewSignal(uint64(0)),
		ProvidersUI:          newProvidersUIState(),
		McpProbes:            make(map[string]gateway.McpProbeItem),
		McpUI:                newMcpUIState(),
		ExtensionsUI:         newExtensionsUIState(),
		SkillsUI:             newSkillsUIState(),
		PromptsUI:            newPromptsUIState(),
		InstructionDrafts: map[string]*ui.Signal[string]{
			"agents":        ui.NewSignal(""),
			"append-system": ui.NewSignal(""),
		},
	}
}

func (s *State) bumpData() {
	s.DataRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) RequestDeleteProject(cwd string) {
	if strings.TrimSpace(cwd) == "" {
		return
	}
	s.PendingDeleteProject.Set(cwd)
	s.DeleteConfirmOpen.Set(true)
}

func (s *State) Toast(id, kind, title, desc string) {
	if s.toastFn == nil || strings.TrimSpace(title) == "" {
		return
	}
	base := 3 * time.Second
	switch kind {
	case "error":
		base = 6 * time.Second
	case "warning":
		base = 5 * time.Second
	}
	s.toastFn(ui.Toast{
		ID:          id,
		Type:        kind,
		Title:       title,
		Description: desc,
		Timeout:     kit.ToastTimeout(base, title, desc),
	})
}

func (s *State) NotifyProjectChanged(msg string, isErr bool) {
	s.bumpData()
	kind := "success"
	if isErr {
		kind = "error"
	}
	s.Toast("settings-project", kind, msg, "")
}

func (s *State) SyncPrefs(p gateway.UserPreferences) {
	s.Prefs = p
	s.PrefsSig.Set(p)
	s.PrefsRev.Update(func(v uint64) uint64 { return v + 1 })
	s.UIFontInput.Set(p.UIFont)
	s.MarkdownFontInput.Set(p.MarkdownFont)
	s.CodeFontInput.Set(p.CodeFont)
}

func (s *State) Scope(_ *session.Hub) string {
	if cwd := strings.TrimSpace(s.ScopeCwd.Peek()); cwd != "" {
		return cwd
	}
	return "global"
}

func (s *State) OpenPage(hub *session.Hub) {
	s.ScopeCwd.Set("")
	s.ScopeMenuOpen.Set(false)
	s.ScopeSearch.Set("")
	s.IconPopOpen.Set(false)
	s.Open.Set(true)
	if s.ProvidersUI == nil {
		s.ProvidersUI = newProvidersUIState()
	}
	if s.McpProbes == nil {
		s.McpProbes = make(map[string]gateway.McpProbeItem)
	}
	if s.McpUI == nil {
		s.McpUI = newMcpUIState()
	}
	if s.ExtensionsUI == nil {
		s.ExtensionsUI = newExtensionsUIState()
	}
	if s.SkillsUI == nil {
		s.SkillsUI = newSkillsUIState()
	}
	if s.PromptsUI == nil {
		s.PromptsUI = newPromptsUIState()
	}
	s.ExtensionsUI.resetDetail()
	s.SkillsUI.resetDetail()
	s.PromptsUI.resetDetail()
	resetMcpLogin(s, hub)
	tab := s.Tab.Peek()
	if tab == tabProjects {
		tab = tabGeneral
	}
	s.LoadTab(hub, tab)
}

func (s *State) OpenProjectPage(hub *session.Hub, cwd string) {
	s.ScopeCwd.Set(strings.TrimSpace(cwd))
	s.ScopeMenuOpen.Set(false)
	s.ScopeSearch.Set("")
	s.IconPopOpen.Set(false)
	s.Open.Set(true)
	if s.ProvidersUI == nil {
		s.ProvidersUI = newProvidersUIState()
	}
	if s.McpProbes == nil {
		s.McpProbes = make(map[string]gateway.McpProbeItem)
	}
	if s.McpUI == nil {
		s.McpUI = newMcpUIState()
	}
	if s.ExtensionsUI == nil {
		s.ExtensionsUI = newExtensionsUIState()
	}
	if s.SkillsUI == nil {
		s.SkillsUI = newSkillsUIState()
	}
	if s.PromptsUI == nil {
		s.PromptsUI = newPromptsUIState()
	}
	s.ExtensionsUI.resetDetail()
	s.SkillsUI.resetDetail()
	s.PromptsUI.resetDetail()
	resetMcpLogin(s, hub)
	s.LoadTab(hub, tabProjects)
}

func (s *State) SelectScope(hub *session.Hub, cwd string) {
	s.ScopeCwd.Set(strings.TrimSpace(cwd))
	s.ScopeMenuOpen.Set(false)
	s.ScopeSearch.Set("")
	s.IconPopOpen.Set(false)
	if s.ExtensionsUI != nil {
		s.ExtensionsUI.resetDetail()
	}
	resetMcpLogin(s, hub)
	s.LoadTab(hub, s.Tab.Peek())
}

func (s *State) syncPiSignals(resp gateway.PiSettingsPayload) {
	s.Pi = resp
	s.PiProxySig.Set(resp.HTTPProxy)
	s.PiShellPathSig.Set(resp.ShellPath)
	s.PiShellPrefixSig.Set(resp.ShellCommandPrefix)
}

func (s *State) syncInstructionDrafts(files []gateway.ProjectInstructionFile) {
	s.ProjectInstructions = files
	if s.InstructionDrafts == nil {
		s.InstructionDrafts = make(map[string]*ui.Signal[string])
	}
	for _, f := range files {
		sig, ok := s.InstructionDrafts[f.ID]
		if !ok {
			sig = ui.NewSignal(f.Content)
			s.InstructionDrafts[f.ID] = sig
		} else {
			sig.Set(f.Content)
		}
	}
}

func (s *State) LoadTab(hub *session.Hub, tab int) {
	s.loadTab(hub, tab, false)
}

func (s *State) loadTab(hub *session.Hub, tab int, quiet bool) {
	s.Tab.Set(tab)
	s.ScopeMenuOpen.Set(false)
	s.IconPopOpen.Set(false)
	s.PiPopOpen.Set(false)
	if s.ProvidersUI != nil {
		s.ProvidersUI.DefaultMenuOpen.Set(false)
	}
	if s.ExtensionsUI != nil && (!quiet || tab != tabExtensions) {
		s.ExtensionsUI.resetDetail()
	}
	if s.SkillsUI != nil && (!quiet || tab != tabSkills) {
		s.SkillsUI.resetDetail()
	}
	if s.PromptsUI != nil && (!quiet || tab != tabPrompts) {
		s.PromptsUI.resetDetail()
	}
	if tab == tabAppearance {
		theme.EnsureSystemFontsLoaded(func() {
			hub.RunUI(func() {
				s.FontsRev.Update(func(v uint64) uint64 { return v + 1 })
			})
		})
	}
	if tab == tabAbout {
		s.Loading.Set(false)
		return
	}
	if hub.Client == nil {
		return
	}
	scope := s.Scope(hub)
	if tab == tabProjects && scope == "global" {
		s.Loading.Set(false)
		s.bumpData()
		return
	}
	if !quiet {
		s.Loading.Set(true)
	}
	s.loadSeq++
	seq := s.loadSeq

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		switch tab {
		case tabGeneral, tabAppearance, tabNotifications:
			var resp struct {
				Preferences gateway.UserPreferences `json:"preferences"`
			}
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/preferences", nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.Toast("settings-load", "error", err.Error(), "")
					return
				}
				hub.ApplyPreferences(resp.Preferences)
			})
		case tabKeybindings:
			var resp gateway.KeybindingsView
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/keybindings", nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.Toast("settings-load", "error", err.Error(), "")
					return
				}
				hub.ApplyKeybindings(resp)
			})
		case tabModels:
			var resp gateway.ProviderListPayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/providers", nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.Toast("settings-load", "error", err.Error(), "")
					return
				}
				s.Providers = resp.Providers
				s.DefaultModel = resp.DefaultModel
				s.CompactionDefaults = resp.CompactionDefaults
				s.ProvidersUI.SyncSelection(resp.Providers)
				s.bumpData()
			})
		case tabCore:
			var resp gateway.PiSettingsPayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings?scope="+url.QueryEscape(scope), nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.Toast("settings-load", "error", err.Error(), "")
					return
				}
				s.syncPiSignals(resp)
				if scope == "global" {
					hub.SetHideThinkingBlock(resp.HideThinkingBlock)
				}
				s.bumpData()
			})
		case tabMcp:
			var resp gateway.McpScopePayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/mcp?scope="+url.QueryEscape(scope), nil, &resp)
			var probes gateway.McpProbePayload
			_ = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/mcp/probes?scope="+url.QueryEscape(scope), nil, &probes)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.Toast("settings-load", "error", err.Error(), "")
					return
				}
				s.Mcp = resp
				if probes.Probes != nil {
					s.McpProbes = probes.Probes
				} else {
					s.McpProbes = make(map[string]gateway.McpProbeItem)
				}
				syncMcpSelection(s)
				s.bumpData()
				if mcpNeedsProbe(s) {
					probeMcpScope(s, hub, false)
				}
			})
		case tabExtensions:
			var resp gateway.ExtensionScopePayload
			q := url.Values{"scope": {scope}}
			if loc := i18n.Locale(); loc != "" {
				q.Set("locale", loc)
			}
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/extensions?"+q.Encode(), nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.Toast("settings-load", "error", err.Error(), "")
					return
				}
				s.Extensions = resp
				refreshExtensionDrawers(s, hub)
				s.bumpData()
			})
		case tabSkills:
			var resp gateway.SkillScopePayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/skill-settings?scope="+url.QueryEscape(scope), nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.Toast("settings-load", "error", err.Error(), "")
					return
				}
				s.Skills = resp
				s.bumpData()
			})
		case tabPrompts:
			var resp gateway.PromptScopePayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/prompt-settings?scope="+url.QueryEscape(scope), nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.Toast("settings-load", "error", err.Error(), "")
					return
				}
				s.Prompts = resp
				s.bumpData()
			})
		case tabProjects:
			var piResp gateway.PiSettingsPayload
			var instrResp gateway.ProjectInstructionsPayload
			err1 := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings?scope="+url.QueryEscape(scope), nil, &piResp)
			err2 := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/project-instructions?scope="+url.QueryEscape(scope), nil, &instrResp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err1 != nil {
					s.Toast("settings-load", "error", err1.Error(), "")
					return
				}
				if err2 != nil {
					s.Toast("settings-load", "error", err2.Error(), "")
					return
				}
				s.syncPiSignals(piResp)
				s.syncInstructionDrafts(instrResp.Files)
				s.bumpData()
			})
		}
	}()
}

func (s *State) PatchPreferences(hub *session.Hub, patch map[string]any) {
	hub.PatchPreferences(patch, func(err error) {
		if err != nil {
			s.Toast("settings-save", "error", locales.SettingsSavePrefsFailed(err.Error()), "")
			return
		}
		s.Toast("settings-save", "success", locales.SettingsSaved(), "")
	})
}

func (s *State) PatchPiSettings(hub *session.Hub, patch map[string]any) {
	if hub.Client == nil {
		return
	}
	scope := s.Scope(hub)
	body := make(map[string]any, len(patch)+1)
	for k, v := range patch {
		body[k] = v
	}
	if scope != "global" {
		body["scope"] = scope
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.PiSettingsPayload
		if err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/pi-settings", body, &resp); err != nil {
			hub.RunUI(func() {
				s.Toast("settings-pi", "error", locales.SettingsSavePiFailed(err.Error()), "")
			})
			return
		}
		hub.RunUI(func() {
			s.syncPiSignals(resp)
			if scope == "global" {
				hub.SetHideThinkingBlock(resp.HideThinkingBlock)
			}
			s.Toast("settings-pi", "success", locales.SettingsSaved(), locales.SettingsWrote(resp.File))
			s.bumpData()
		})
	}()
}

func (s *State) SaveProjectInstruction(hub *session.Hub, cwd, id, content string) {
	if hub.Client == nil || strings.TrimSpace(cwd) == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.ProjectInstructionFile
		err := hub.Client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/project-instructions", map[string]any{
			"scope":   cwd,
			"id":      id,
			"content": content,
		}, &resp)
		hub.RunUI(func() {
			if err != nil {
				s.Toast("settings-instr", "error", err.Error(), "")
				return
			}
			for i := range s.ProjectInstructions {
				if s.ProjectInstructions[i].ID == resp.ID {
					s.ProjectInstructions[i] = resp
					break
				}
			}
			s.Toast("settings-instr", "success", locales.SettingsSaved(), locales.SettingsWrote(resp.Path))
			s.bumpData()
		})
	}()
}
