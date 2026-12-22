package main

import (
	"context"
	"encoding/json"
	"net/http"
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

func freshWorld() labWorld {
	w := emptyWorld()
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

func (c *labClient) providerRoute(method, route string, body any, out any) (bool, error) {
	if !strings.HasPrefix(route, providersRoute+"/") {
		return false, nil
	}
	fields := map[string]string{}
	if m, ok := body.(map[string]string); ok {
		fields = m
	}
	payload, _ := c.world.settings[providersRoute].(gateway.ProviderListPayload)
	switch {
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
	case method == http.MethodPut && route == providersRoute+"/default-model":
		payload.DefaultModel = &gateway.DefaultModelView{Provider: fields["provider"], ID: fields["modelId"]}
		c.world.settings[providersRoute] = payload
		return true, roundTrip(map[string]any{"defaultModel": payload.DefaultModel}, out)
	case method == http.MethodPut && strings.HasPrefix(route, providersRoute+"/custom/"):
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
		item := gateway.ProviderItem{ID: strings.TrimPrefix(route, providersRoute+"/custom/"), Name: spec.Name, Kind: "custom", BaseURL: spec.BaseURL, API: spec.API}
		for _, m := range spec.Models {
			item.Models = append(item.Models, gateway.ProviderModelItem{ID: m.ID, Name: m.ID, Enabled: true})
		}
		item.Status.Configured = true
		payload.Providers = append(payload.Providers, item)
		c.world.settings[providersRoute] = payload
		return true, nil
	}
	return true, nil
}

func (c *labClient) StreamSSE(ctx context.Context, path string, fn func(string, string)) error {
	if !strings.Contains(path, "/login/") {
		return nil
	}
	c.mu.Lock()
	id, kind := c.loginProvider, c.loginKind
	c.mu.Unlock()
	emit := func(ev gateway.LoginEvent) {
		raw, _ := json.Marshal(ev)
		fn(ev.Type, string(raw))
	}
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
