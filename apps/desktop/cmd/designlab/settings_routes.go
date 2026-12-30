package main

import (
	"maps"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (c *labClient) settingsRoute(method, route, rawPath string, body any, out any) (bool, error) {
	switch {
	case route == "/api/v1/platform/preferences":
		return true, c.handlePreferencesLocked(method, body, out)
	case route == "/api/v1/platform/keybindings" && (method == http.MethodPatch || method == http.MethodDelete):
		return true, c.handleKeybindingsLocked(method, body, out)
	case route == "/api/v1/platform/authorize-workspace" && method == http.MethodPost:
		return true, nil
	case route == "/api/v1/platform/project-instructions" && (method == http.MethodGet || method == http.MethodPut):
		return true, c.handleProjectInstructionsLocked(method, rawPath, body, out)
	case route == "/api/v1/platform/pi-settings" && method == http.MethodPatch:
		return true, c.handlePiSettingsPatchLocked(body, out)
	case route == "/api/v1/platform/extensions/enabled" && method == http.MethodPatch:
		return true, c.handleExtensionEnabledLocked(body)
	case route == "/api/v1/platform/extensions/config" && method == http.MethodPatch:
		return true, c.handleExtensionConfigLocked(body, out)
	case route == "/api/v1/platform/skill-settings/enabled" && method == http.MethodPatch:
		return true, c.handleSkillEnabledLocked(body)
	case route == "/api/v1/platform/skill-settings/config" && method == http.MethodPatch:
		return true, c.handleSkillConfigLocked(body)
	case route == "/api/v1/platform/prompt-settings/enabled" && method == http.MethodPatch:
		return true, c.handlePromptEnabledLocked(body)
	case route == "/api/v1/platform/extensions/reload" && method == http.MethodPost:
		return true, nil
	case route == "/api/v1/platform/prompt-settings" && method == http.MethodPost:
		return true, c.handlePromptCreateLocked(body, out)
	case route == "/api/v1/platform/mcp/probe" && method == http.MethodPost:
		return true, roundTrip(c.mcpProbePayloadLocked(), out)
	case route == "/api/v1/platform/mcp/server":
		return c.handleMcpServerLocked(method, body, out)
	case route == "/api/v1/platform/mcp/login" && method == http.MethodPost:
		return true, c.handleMcpLoginLocked(body, out)
	case method == http.MethodPost && strings.HasPrefix(route, "/api/v1/platform/mcp/login/") && strings.HasSuffix(route, "/cancel"):
		return true, nil
	case route == "/api/v1/platform/mcp/logout" && method == http.MethodPost:
		return true, c.handleMcpLogoutLocked(body)
	default:
		return false, nil
	}
}

func (c *labClient) settingsGetFallbackLocked(route, rawPath string, out any) error {
	u, parseErr := url.Parse(rawPath)
	switch data := c.world.settings[route].(type) {
	case map[string]gateway.ExtensionDetailPayload:
		if parseErr != nil {
			return parseErr
		}
		return roundTrip(data[u.Query().Get("path")], out)
	case map[string]gateway.SkillFilePayload:
		if parseErr != nil {
			return parseErr
		}
		return roundTrip(data[u.Query().Get("path")], out)
	case map[string]gateway.PromptFilePayload:
		if parseErr != nil {
			return parseErr
		}
		return roundTrip(data[u.Query().Get("path")], out)
	case map[string]gateway.FileTextResponse:
		if parseErr != nil {
			return parseErr
		}
		return roundTrip(data[u.Query().Get("path")+"|"+u.Query().Get("file")], out)
	}
	if v, ok := c.world.settings[route].(gateway.PiSettingsPayload); ok && parseErr == nil {
		return roundTrip(labScopedPiSettings(v, u.Query().Get("scope")), out)
	}
	if v, ok := c.world.settings[route]; ok {
		return roundTrip(v, out)
	}
	return nil
}

func (c *labClient) handlePreferencesLocked(method string, body any, out any) error {
	if method == http.MethodPatch {
		if patch, ok := body.(map[string]any); ok {
			var next gateway.UserPreferences
			if err := mergeJSONInto(c.world.prefs, patch, &next); err != nil {
				return err
			}
			c.world.prefs = next
		}
	}
	resp := gateway.PreferencesResponse{Preferences: c.world.prefs, Exists: true}
	if existing, ok := c.world.settings["/api/v1/platform/preferences"].(gateway.PreferencesResponse); ok {
		resp.File = existing.File
	}
	return roundTrip(resp, out)
}

func (c *labClient) handleKeybindingsLocked(method string, body any, out any) error {
	const route = "/api/v1/platform/keybindings"
	view, _ := c.world.settings[route].(gateway.KeybindingsView)
	bindings := slices.Clone(view.Bindings)
	if method == http.MethodPatch {
		patch, _ := body.(map[string]any)
		key, hasKey := patch["key"].(string)
		for i, b := range bindings {
			if b.ID == patch["id"] {
				bindings[i].Key = b.Default
				if hasKey {
					bindings[i].Key = key
				}
			}
		}
	} else {
		for i := range bindings {
			bindings[i].Key = bindings[i].Default
		}
	}
	view.Bindings = bindings
	c.world.settings[route] = view
	return roundTrip(view, out)
}

func defaultProjectInstructions(scope string) gateway.ProjectInstructionsPayload {
	return gateway.ProjectInstructionsPayload{
		Files: []gateway.ProjectInstructionFile{
			{ID: "agents", Name: "AGENTS.md", Path: filepath.Join(scope, "AGENTS.md")},
			{ID: "append-system", Name: ".pi/APPEND_SYSTEM.md", Path: filepath.Join(scope, ".pi", "APPEND_SYSTEM.md")},
		},
	}
}

func (c *labClient) projectInstructionsMapLocked() map[string]gateway.ProjectInstructionsPayload {
	const route = "/api/v1/platform/project-instructions"
	m, ok := c.world.settings[route].(map[string]gateway.ProjectInstructionsPayload)
	if !ok || m == nil {
		m = map[string]gateway.ProjectInstructionsPayload{}
		c.world.settings[route] = m
	}
	return m
}

func (c *labClient) handleProjectInstructionsLocked(method, rawPath string, body any, out any) error {
	if method == http.MethodGet {
		if c.world.failReads {
			return errLabSettings
		}
		u, err := url.Parse(rawPath)
		if err != nil {
			return err
		}
		scope := u.Query().Get("scope")
		if m, ok := c.world.settings["/api/v1/platform/project-instructions"].(map[string]gateway.ProjectInstructionsPayload); ok {
			if payload, exists := m[scope]; exists && len(payload.Files) > 0 {
				return roundTrip(payload, out)
			}
		}
		return roundTrip(defaultProjectInstructions(scope), out)
	}
	var req struct {
		Scope   string `json:"scope"`
		ID      string `json:"id"`
		Content string `json:"content"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	m := c.projectInstructionsMapLocked()
	payload, exists := m[req.Scope]
	if !exists || len(payload.Files) == 0 {
		payload = defaultProjectInstructions(req.Scope)
	} else {
		payload.Files = slices.Clone(payload.Files)
	}
	var updated gateway.ProjectInstructionFile
	found := false
	for i := range payload.Files {
		if payload.Files[i].ID == req.ID {
			payload.Files[i].Content = req.Content
			payload.Files[i].Exists = strings.TrimSpace(req.Content) != ""
			updated = payload.Files[i]
			found = true
			break
		}
	}
	if !found {
		updated = gateway.ProjectInstructionFile{
			ID:      req.ID,
			Name:    req.ID,
			Path:    filepath.Join(req.Scope, req.ID),
			Exists:  strings.TrimSpace(req.Content) != "",
			Content: req.Content,
		}
		payload.Files = append(payload.Files, updated)
	}
	m[req.Scope] = payload
	return roundTrip(updated, out)
}

func (c *labClient) handlePiSettingsPatchLocked(body any, out any) error {
	const route = "/api/v1/platform/pi-settings"
	cur, _ := c.world.settings[route].(gateway.PiSettingsPayload)
	patch := map[string]any{}
	if err := roundTrip(body, &patch); err != nil {
		return err
	}
	delete(patch, "scope")
	var next gateway.PiSettingsPayload
	if err := mergeJSONInto(cur, patch, &next); err != nil {
		return err
	}
	c.world.settings[route] = next
	return roundTrip(next, out)
}

func (c *labClient) handleExtensionEnabledLocked(body any) error {
	const route = "/api/v1/platform/extensions"
	var req struct {
		Path    string `json:"path"`
		Enabled bool   `json:"enabled"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	payload, _ := c.world.settings[route].(gateway.ExtensionScopePayload)
	payload.Piggy = slices.Clone(payload.Piggy)
	payload.Pi = slices.Clone(payload.Pi)
	for i := range payload.Piggy {
		if payload.Piggy[i].Path == req.Path {
			payload.Piggy[i].Enabled = req.Enabled
		}
	}
	for i := range payload.Pi {
		if payload.Pi[i].Path == req.Path {
			payload.Pi[i].Enabled = req.Enabled
		}
	}
	c.world.settings[route] = payload
	return nil
}

func (c *labClient) handleExtensionConfigLocked(body any, out any) error {
	const route = "/api/v1/platform/extensions/detail"
	var req struct {
		Path   string         `json:"path"`
		Values map[string]any `json:"values"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	details, _ := c.world.settings[route].(map[string]gateway.ExtensionDetailPayload)
	if details == nil {
		details = map[string]gateway.ExtensionDetailPayload{}
	}
	detail := details[req.Path]
	cfg := map[string]any{}
	maps.Copy(cfg, detail.Config)
	for k, v := range req.Values {
		if v == nil {
			delete(cfg, k)
		} else {
			cfg[k] = v
		}
	}
	detail.Config = cfg
	details[req.Path] = detail
	c.world.settings[route] = details
	return roundTrip(gateway.ExtensionConfigPatchPayload{
		OK:              true,
		Config:          detail.Config,
		InheritedConfig: detail.InheritedConfig,
		Overridden:      detail.Overridden,
		ConfigFile:      detail.ConfigFile,
	}, out)
}

func (c *labClient) handleSkillEnabledLocked(body any) error {
	const route = "/api/v1/platform/skill-settings"
	var req struct {
		FilePath string `json:"filePath"`
		Enabled  bool   `json:"enabled"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	payload, _ := c.world.settings[route].(gateway.SkillScopePayload)
	payload.Skills = slices.Clone(payload.Skills)
	for i := range payload.Skills {
		if payload.Skills[i].FilePath == req.FilePath {
			payload.Skills[i].Enabled = req.Enabled
		}
	}
	c.world.settings[route] = payload
	return nil
}

func (c *labClient) handleSkillConfigLocked(body any) error {
	const route = "/api/v1/platform/skill-settings"
	var req struct {
		EnableSkillCommands *bool `json:"enableSkillCommands"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	if req.EnableSkillCommands == nil {
		return nil
	}
	payload, _ := c.world.settings[route].(gateway.SkillScopePayload)
	payload.EnableSkillCommands = *req.EnableSkillCommands
	c.world.settings[route] = payload
	return nil
}

func (c *labClient) handlePromptEnabledLocked(body any) error {
	const route = "/api/v1/platform/prompt-settings"
	var req struct {
		FilePath string `json:"filePath"`
		Enabled  bool   `json:"enabled"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	payload, _ := c.world.settings[route].(gateway.PromptScopePayload)
	payload.Prompts = slices.Clone(payload.Prompts)
	for i := range payload.Prompts {
		if payload.Prompts[i].FilePath == req.FilePath {
			payload.Prompts[i].Enabled = req.Enabled
		}
	}
	c.world.settings[route] = payload
	return nil
}

func (c *labClient) mcpProbePayloadLocked() gateway.McpProbePayload {
	var payload gateway.McpProbePayload
	if raw, ok := c.world.settings["/api/v1/platform/mcp/probes"]; ok && raw != nil {
		_ = roundTrip(raw, &payload)
	}
	if payload.Probes == nil {
		payload.Probes = map[string]gateway.McpProbeItem{}
	}
	return payload
}

func mcpTransportFromConfig(cfg map[string]any) string {
	if u, ok := cfg["url"].(string); ok && strings.TrimSpace(u) != "" {
		return "http"
	}
	return "stdio"
}

func (c *labClient) handleMcpServerLocked(method string, body any, out any) (bool, error) {
	const route = "/api/v1/platform/mcp"
	scope, _ := c.world.settings[route].(gateway.McpScopePayload)
	scope.Servers = slices.Clone(scope.Servers)
	switch method {
	case http.MethodPut:
		var req struct {
			Name         string         `json:"name"`
			PreviousName string         `json:"previousName"`
			Config       map[string]any `json:"config"`
		}
		if err := roundTrip(body, &req); err != nil {
			return true, err
		}
		matchName := req.Name
		if req.PreviousName != "" {
			matchName = req.PreviousName
		}
		idx := slices.IndexFunc(scope.Servers, func(s gateway.McpServerItem) bool { return s.Name == matchName })
		item := gateway.McpServerItem{
			Name:      req.Name,
			Transport: mcpTransportFromConfig(req.Config),
			Enabled:   true,
			Exposure:  "direct",
			Config:    maps.Clone(req.Config),
		}
		if exp, ok := req.Config["exposure"].(string); ok && exp != "" {
			item.Exposure = exp
		}
		if idx >= 0 {
			item.Enabled = scope.Servers[idx].Enabled
			item.Override = scope.Servers[idx].Override
			if _, hasExp := req.Config["exposure"]; !hasExp && scope.Servers[idx].Exposure != "" {
				item.Exposure = scope.Servers[idx].Exposure
			}
			scope.Servers[idx] = item
		} else {
			scope.Servers = append(scope.Servers, item)
		}
		c.world.settings[route] = scope
		return true, roundTrip(map[string]any{"ok": true}, out)
	case http.MethodPatch:
		var req struct {
			Name           string         `json:"name"`
			Enabled        *bool          `json:"enabled"`
			Exposure       *string        `json:"exposure"`
			Config         map[string]any `json:"config"`
			ToolExposure   map[string]any `json:"toolExposure"`
			CreateOverride bool           `json:"createOverride"`
		}
		if err := roundTrip(body, &req); err != nil {
			return true, err
		}
		idx := slices.IndexFunc(scope.Servers, func(s gateway.McpServerItem) bool { return s.Name == req.Name })
		if idx < 0 && req.CreateOverride {
			if inhIdx := slices.IndexFunc(scope.Inherited, func(s gateway.McpServerItem) bool { return s.Name == req.Name }); inhIdx >= 0 {
				copyItem := scope.Inherited[inhIdx]
				copyItem.Override = true
				copyItem.Config = maps.Clone(copyItem.Config)
				scope.Servers = append(scope.Servers, copyItem)
				idx = len(scope.Servers) - 1
			}
		}
		if idx >= 0 {
			srv := scope.Servers[idx]
			if req.Enabled != nil {
				srv.Enabled = *req.Enabled
			}
			if req.Exposure != nil {
				srv.Exposure = *req.Exposure
			}
			if req.Config != nil {
				srv.Config = maps.Clone(req.Config)
				srv.Transport = mcpTransportFromConfig(srv.Config)
			}
			if req.ToolExposure != nil {
				cfg := map[string]any{}
				maps.Copy(cfg, srv.Config)
				te := map[string]any{}
				if cur, ok := cfg["toolExposure"].(map[string]any); ok {
					maps.Copy(te, cur)
				}
				for k, v := range req.ToolExposure {
					if s, ok := v.(string); v == nil || (ok && s == "") {
						delete(te, k)
					} else {
						te[k] = v
					}
				}
				if len(te) == 0 {
					delete(cfg, "toolExposure")
				} else {
					cfg["toolExposure"] = te
				}
				srv.Config = cfg
			}
			scope.Servers[idx] = srv
			c.world.settings[route] = scope
		}
		return true, nil
	case http.MethodDelete:
		var req struct {
			Name string `json:"name"`
		}
		if err := roundTrip(body, &req); err != nil {
			return true, err
		}
		scope.Servers = slices.DeleteFunc(scope.Servers, func(s gateway.McpServerItem) bool { return s.Name == req.Name })
		c.world.settings[route] = scope
		return true, nil
	default:
		return false, nil
	}
}

func (c *labClient) handleMcpLoginLocked(body any, out any) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	c.mcpLoginServer = req.Name
	return roundTrip(map[string]string{"loginId": "lab-mcp-login"}, out)
}

func (c *labClient) handleMcpLogoutLocked(body any) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	probes := c.mcpProbePayloadLocked()
	probes.Probes[req.Name] = gateway.McpProbeItem{Status: "needs-auth", Tools: nil}
	c.world.settings["/api/v1/platform/mcp/probes"] = probes
	return nil
}

func mergeJSONInto(src any, patch map[string]any, dst any) error {
	var m map[string]any
	if err := roundTrip(src, &m); err != nil {
		return err
	}
	if m == nil {
		m = map[string]any{}
	}
	mergeMap(m, patch)
	return roundTrip(m, dst)
}

func mergeMap(dst, patch map[string]any) {
	for k, v := range patch {
		if v == nil {
			delete(dst, k)
			continue
		}
		if sub, ok := v.(map[string]any); ok {
			cur, ok := dst[k].(map[string]any)
			if !ok {
				cur = map[string]any{}
			}
			mergeMap(cur, sub)
			dst[k] = cur
			continue
		}
		dst[k] = v
	}
}

func (c *labClient) handlePromptCreateLocked(body any, out any) error {
	const route = "/api/v1/platform/prompt-settings"
	var req struct {
		Name string `json:"name"`
	}
	if err := roundTrip(body, &req); err != nil {
		return err
	}
	payload, _ := c.world.settings[route].(gateway.PromptScopePayload)
	path := filepath.Join(`C:\Users\lab\.pi\prompts`, req.Name+".md")
	payload.Prompts = append(slices.Clone(payload.Prompts), gateway.PromptTemplateItem{Name: req.Name, FilePath: path, Enabled: true})
	c.world.settings[route] = payload
	return roundTrip(gateway.PromptCreatePayload{FilePath: path}, out)
}

func labScopedPiSettings(v gateway.PiSettingsPayload, scope string) gateway.PiSettingsPayload {
	if scope != labCwdOther {
		return v
	}
	v.Compaction.Enabled = false
	v.ProjectTools = []string{"-powershell", "+grep"}
	v.Overridden = []string{"compaction.enabled", "defaultTools"}
	return v
}
