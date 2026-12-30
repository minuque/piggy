package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const providersRoute = "/api/v1/platform/providers"

var loginReplies = make(chan string, 1)

func firstRunWorld() labWorld {
	w := fullWorld()
	w.prefs.Onboarded = false
	return w
}

func stripProviders(w *labWorld) {
	w.prefs.Onboarded = false
	payload := w.settings[providersRoute].(gateway.ProviderListPayload)
	providers := make([]gateway.ProviderItem, 0, len(payload.Providers))
	for _, p := range payload.Providers {
		if p.Kind == "custom" {
			continue
		}
		p.Status.Configured = false
		p.Status.Source = nil
		p.Status.Hint = nil
		providers = append(providers, p)
	}
	payload.Providers = providers
	payload.DefaultModel = nil
	w.settings[providersRoute] = payload
}

func freshWorld() labWorld {
	w := emptyWorld()
	stripProviders(&w)
	return w
}

func unconfiguredWorld() labWorld {
	w := fullWorld()
	stripProviders(&w)
	return w
}

func (c *labClient) markConfigured(id string) {
	payload, ok := c.world.settings[providersRoute].(gateway.ProviderListPayload)
	if !ok {
		return
	}
	stored := "stored"
	for i := range payload.Providers {
		if payload.Providers[i].ID == id {
			payload.Providers[i].Status.Configured = true
			payload.Providers[i].Status.Source = &stored
		}
	}
	c.world.settings[providersRoute] = payload
}

func updateProviderModel(payload *gateway.ProviderListPayload, providerID, modelID string, fn func(*gateway.ProviderModelItem)) {
	for i := range payload.Providers {
		if payload.Providers[i].ID != providerID {
			continue
		}
		for j := range payload.Providers[i].Models {
			if payload.Providers[i].Models[j].ID == modelID {
				fn(&payload.Providers[i].Models[j])
				return
			}
		}
	}
}

func isJSONNull(raw json.RawMessage) bool {
	return len(raw) == 0 || strings.TrimSpace(string(raw)) == "null"
}

func applyModelParamsPatch(m *gateway.ProviderModelItem, patch map[string]json.RawMessage) {
	if raw, ok := patch["maxTokens"]; ok {
		if isJSONNull(raw) {
			m.MaxTokens = 0
		} else {
			var v int
			if json.Unmarshal(raw, &v) == nil {
				m.MaxTokens = v
			}
		}
	}
	if raw, ok := patch["contextWindow"]; ok {
		if isJSONNull(raw) {
			m.ContextWindow = 0
		} else {
			var v int
			if json.Unmarshal(raw, &v) == nil {
				m.ContextWindow = v
			}
		}
	}
	if raw, ok := patch["thinkingLevel"]; ok {
		if isJSONNull(raw) {
			m.ThinkingLevel = ""
		} else {
			var v string
			if json.Unmarshal(raw, &v) == nil {
				m.ThinkingLevel = v
			}
		}
	}
	if raw, ok := patch["samplingParams"]; ok {
		if isJSONNull(raw) {
			m.SamplingParams = nil
		} else {
			var v map[string]any
			if json.Unmarshal(raw, &v) == nil {
				m.SamplingParams = v
			}
		}
	}
	resRaw, hasRes := patch["compactionReserveTokens"]
	keepRaw, hasKeep := patch["compactionKeepRecentTokens"]
	if hasRes || hasKeep {
		var ov gateway.ModelCompactionOverride
		if m.CompactionOverride != nil {
			ov = *m.CompactionOverride
		}
		if hasRes {
			if isJSONNull(resRaw) {
				ov.ReserveTokens = nil
			} else {
				var v int
				if json.Unmarshal(resRaw, &v) == nil {
					ov.ReserveTokens = &v
				}
			}
		}
		if hasKeep {
			if isJSONNull(keepRaw) {
				ov.KeepRecentTokens = nil
			} else {
				var v int
				if json.Unmarshal(keepRaw, &v) == nil {
					ov.KeepRecentTokens = &v
				}
			}
		}
		if ov.ReserveTokens == nil && ov.KeepRecentTokens == nil {
			m.CompactionOverride = nil
		} else {
			m.CompactionOverride = &ov
		}
	}
}

func (c *labClient) markMcpConnected(name string) {
	if name == "" {
		return
	}
	const probesRoute = "/api/v1/platform/mcp/probes"
	var payload gateway.McpProbePayload
	if cur, ok := c.world.settings[probesRoute]; ok {
		_ = roundTrip(cur, &payload)
	}
	if payload.Probes == nil {
		payload.Probes = make(map[string]gateway.McpProbeItem)
	}
	payload.Probes[name] = gateway.McpProbeItem{
		Status: "ok",
		Tools: []gateway.McpToolItem{
			{Name: name + "__list_items", Description: "List items from " + name + "."},
			{Name: name + "__create_item", Description: "Create a new item in " + name + "."},
		},
	}
	c.world.settings[probesRoute] = payload
}

func (c *labClient) providerRoute(method, route string, body any, out any) (bool, error) {
	if !strings.HasPrefix(route, providersRoute+"/") {
		return false, nil
	}
	parts := strings.Split(strings.TrimPrefix(route, providersRoute+"/"), "/")
	fields := map[string]string{}
	if m, ok := body.(map[string]string); ok {
		fields = m
	}
	payload, _ := c.world.settings[providersRoute].(gateway.ProviderListPayload)
	switch {
	case method == http.MethodPost && route == providersRoute+"/refresh":
		return true, roundTrip(payload, out)
	case method == http.MethodPost && route == providersRoute+"/probe-models":
		if raw, _ := json.Marshal(body); strings.Contains(string(raw), "fail") {
			return true, roundTrip(gateway.ProviderProbePayload{Reason: "auth", Status: 401}, out)
		}
		return true, roundTrip(gateway.ProviderProbePayload{OK: true, Models: []string{"model-embed", "model-large", "model-small"}}, out)
	case method == http.MethodPost && route == providersRoute+"/test":
		return true, roundTrip(gateway.ProviderTestPayload{OK: true, LatencyMs: 146}, out)
	case method == http.MethodPost && route == providersRoute+"/login":
		c.loginProvider = fields["providerId"]
		c.loginKind = fields["type"]
		return true, roundTrip(map[string]string{"loginId": "lab-login"}, out)
	case method == http.MethodPost && strings.HasSuffix(route, "/responses"):
		select {
		case loginReplies <- fields["value"]:
		default:
		}
		return true, nil
	case method == http.MethodPost && route == providersRoute+"/logout":
		pid := fields["providerId"]
		for i := range payload.Providers {
			if payload.Providers[i].ID == pid {
				payload.Providers[i].Status.Configured = false
				payload.Providers[i].Status.Source = nil
				payload.Providers[i].Status.Hint = nil
			}
		}
		c.world.settings[providersRoute] = payload
		return true, nil
	case method == http.MethodGet && len(parts) == 2 && parts[1] == "key":
		id, _ := url.PathUnescape(parts[0])
		return true, roundTrip(map[string]string{"key": "sk-lab-" + id + "-demo"}, out)
	case method == http.MethodPut && route == providersRoute+"/default-model":
		payload.DefaultModel = &gateway.DefaultModelView{Provider: fields["provider"], ID: fields["modelId"]}
		c.world.settings[providersRoute] = payload
		return true, roundTrip(map[string]any{"defaultModel": payload.DefaultModel}, out)
	case method == http.MethodPut && len(parts) == 2 && parts[0] == "custom":
		id, _ := url.PathUnescape(parts[1])
		raw, _ := json.Marshal(body)
		var spec struct {
			Name    string `json:"name"`
			BaseURL string `json:"baseUrl"`
			API     string `json:"api"`
			Models  []struct {
				ID string `json:"id"`
			} `json:"models"`
		}
		_ = json.Unmarshal(raw, &spec)
		item := gateway.ProviderItem{ID: id, Name: spec.Name, Kind: "custom", BaseURL: spec.BaseURL, API: spec.API}
		for _, m := range spec.Models {
			item.Models = append(item.Models, gateway.ProviderModelItem{ID: m.ID, Name: m.ID, Enabled: true})
		}
		item.Status.Configured = true
		if idx := slices.IndexFunc(payload.Providers, func(p gateway.ProviderItem) bool { return p.ID == id }); idx >= 0 {
			payload.Providers[idx] = item
		} else {
			payload.Providers = append(payload.Providers, item)
		}
		c.world.settings[providersRoute] = payload
		return true, nil
	case method == http.MethodDelete && len(parts) == 2 && parts[0] == "custom":
		id, _ := url.PathUnescape(parts[1])
		payload.Providers = slices.DeleteFunc(payload.Providers, func(p gateway.ProviderItem) bool {
			return p.Kind == "custom" && p.ID == id
		})
		c.world.settings[providersRoute] = payload
		return true, nil
	case method == http.MethodPut && len(parts) == 4 && parts[1] == "models" && parts[3] == "enabled":
		pid, _ := url.PathUnescape(parts[0])
		mid, _ := url.PathUnescape(parts[2])
		raw, _ := json.Marshal(body)
		var req struct {
			Enabled bool `json:"enabled"`
		}
		_ = json.Unmarshal(raw, &req)
		updateProviderModel(&payload, pid, mid, func(m *gateway.ProviderModelItem) {
			m.Enabled = req.Enabled
		})
		c.world.settings[providersRoute] = payload
		return true, nil
	case method == http.MethodPut && len(parts) == 4 && parts[1] == "models" && parts[3] == "params":
		pid, _ := url.PathUnescape(parts[0])
		mid, _ := url.PathUnescape(parts[2])
		raw, _ := json.Marshal(body)
		var patch map[string]json.RawMessage
		_ = json.Unmarshal(raw, &patch)
		updateProviderModel(&payload, pid, mid, func(m *gateway.ProviderModelItem) {
			applyModelParamsPatch(m, patch)
		})
		c.world.settings[providersRoute] = payload
		return true, nil
	}
	return true, nil
}

func (c *labClient) StreamSSE(ctx context.Context, path string, fn func(string, string)) error {
	emit := func(ev gateway.LoginEvent) {
		raw, _ := json.Marshal(ev)
		fn(ev.Type, string(raw))
	}
	if strings.Contains(path, "/mcp/login/") {
		emit(gateway.LoginEvent{Type: "device_code", Seq: 1, UserCode: "MCP-4X9K", VerificationURI: "https://example.com/mcp/oauth"})
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(1500 * time.Millisecond):
		}
		c.mu.Lock()
		c.markMcpConnected(c.mcpLoginServer)
		c.mu.Unlock()
		emit(gateway.LoginEvent{Type: "done", Seq: 2})
		return nil
	}
	if !strings.Contains(path, "/login/") {
		return nil
	}
	c.mu.Lock()
	id, kind := c.loginProvider, c.loginKind
	c.mu.Unlock()
	seq := 1
	if kind == "oauth" {
		emit(gateway.LoginEvent{Type: "device_code", Seq: seq, UserCode: "PIG-7K4M", VerificationURI: "https://example.com/device"})
		seq++
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(1500 * time.Millisecond):
		}
	} else {
		emit(gateway.LoginEvent{Type: "prompt", Seq: seq, Prompt: &gateway.LoginPrompt{ID: "key", Type: "secret", Message: "API Key", Placeholder: "sk-…"}})
		seq++
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-loginReplies:
		}
	}
	c.mu.Lock()
	c.markConfigured(id)
	c.mu.Unlock()
	emit(gateway.LoginEvent{Type: "done", Seq: seq})
	<-ctx.Done()
	return nil
}
