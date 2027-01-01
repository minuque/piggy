package onboarding

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	kindNewLocal  = "onboarding-local"
	kindNewCustom = "onboarding-custom"
	localDefault  = "http://127.0.0.1:11434/v1"

	advanceDelay = 700 * time.Millisecond
)

var providerPriority = []string{"anthropic", "openai", "google", "deepseek", "kimi-coding", "minimax-cn", "zhipu", "openrouter", "opencode-go"}

func watchProviders(st *State, act Actions) {
	ui.Effect(func() {
		if !st.Active.Get() || !st.connected.Get() || st.providersState != 0 {
			return
		}
		loadProviders(st, act, "")
	})
}

func hubClient(act Actions) gateway.JSONPort {
	if act.Hub == nil {
		return nil
	}
	return act.Hub.Client
}

func loadProviders(st *State, act Actions, selectID string) {
	client := hubClient(act)
	if client == nil {
		return
	}
	st.providersState = 1
	st.providersLoading.Set(true)
	st.providersErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var resp gateway.ProviderListPayload
		err := client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/providers", nil, &resp)
		act.runUI(func() {
			st.providersLoading.Set(false)
			if err != nil {
				st.providersState = 3
				st.providersErr.Set(err.Error())
				return
			}
			st.providersState = 2
			st.providersErr.Set("")
			st.providers.Set(resp.Providers)
			if resp.DefaultModel != nil {
				st.defaultModel.Set(*resp.DefaultModel)
			}
			scan := st.scan.Peek()
			scan.providers = 0
			for _, p := range resp.Providers {
				if p.Status.Configured {
					scan.providers++
				}
			}
			st.scan.Set(scan)
			if st.existing() && st.stepIdx.Peek() == 0 && scan.providers == 0 {
				st.needsModels.Set(true)
			}
			target := selectID
			if target == "" {
				target = st.activeProvider.Peek()
			}
			if st.ping.Peek().phase == "ok" && target == st.activeProvider.Peek() {
				adoptDefaultModel(st, act, target)
			}
			pills := providerPills(resp.Providers, target)
			if findPill(pills, target) == nil {
				target = pills[0].ID
				for _, p := range pills {
					if p.Status.Configured {
						target = p.ID
						break
					}
				}
			}
			if target != st.activeProvider.Peek() {
				selectProvider(st, act, target)
			}
		})
	}()
}

func providerPills(list []gateway.ProviderItem, keep string) []gateway.ProviderItem {
	used := map[string]bool{}
	var out []gateway.ProviderItem
	add := func(p gateway.ProviderItem) {
		if !used[p.ID] {
			used[p.ID] = true
			out = append(out, p)
		}
	}
	for _, want := range providerPriority {
		idx := slices.IndexFunc(list, func(p gateway.ProviderItem) bool { return p.Kind != "custom" && p.ID == want })
		if idx < 0 {
			idx = slices.IndexFunc(list, func(p gateway.ProviderItem) bool {
				return p.Kind != "custom" && theme.VendorFamily(p.ID) == theme.VendorFamily(want)
			})
		}
		if idx >= 0 {
			add(list[idx])
		}
	}
	for _, p := range list {
		if p.Status.Configured || p.ID == keep {
			add(p)
		}
	}
	if !used["ollama"] {
		add(gateway.ProviderItem{ID: "ollama", Name: "Ollama", Kind: kindNewLocal, BaseURL: localDefault})
	}
	add(gateway.ProviderItem{ID: "custom", Name: locales.OnboardingCustom(), Kind: kindNewCustom})
	return out
}

func findPill(pills []gateway.ProviderItem, id string) *gateway.ProviderItem {
	for i := range pills {
		if pills[i].ID == id {
			return &pills[i]
		}
	}
	return nil
}

func activePill(st *State) (gateway.ProviderItem, bool) {
	active := st.activeProvider.Get()
	if p := findPill(providerPills(st.providers.Get(), active), active); p != nil {
		return *p, true
	}
	return gateway.ProviderItem{}, false
}

func isNewProvider(p gateway.ProviderItem) bool {
	return p.Kind == kindNewLocal || p.Kind == kindNewCustom
}

func selectProvider(st *State, act Actions, id string) {
	if l := st.login.Peek(); l.phase == "running" && l.providerID != id {
		cancelLogin(st, act)
	}
	st.activeProvider.Set(id)
	st.keyDraft.Set("")
	st.keyVisible.Set(false)
	st.ping.Set(pingState{})
	base := ""
	model := ""
	if p := findPill(providerPills(st.providers.Peek(), id), id); p != nil {
		base = p.BaseURL
		if len(p.Models) > 0 {
			model = p.Models[0].ID
		}
	}
	st.baseURLDraft.Set(base)
	st.modelDraft.Set(model)
}

func sourceLabel(src *string) string {
	if src == nil {
		return ""
	}
	switch *src {
	case "stored", "runtime":
		return locales.OnboardingSourceAuthJson()
	case "environment":
		return locales.OnboardingSourceEnv()
	case "models_json_key", "models_json_command":
		return locales.OnboardingSourceModelsJson()
	}
	return ""
}

func expectConnection(st *State, providerID string) {
	st.advanceOnOK = true
	st.adoptFrom = providerID
}

func authenticateProvider(st *State, act Actions, p gateway.ProviderItem) {
	selectProvider(st, act, p.ID)
	if p.Status.Configured {
		return
	}
	switch {
	case p.Capabilities.OAuth:
		expectConnection(st, p.ID)
		startLogin(st, act, p.ID, "oauth", "")
	case p.Capabilities.APIKey:
		expectConnection(st, p.ID)
		startLogin(st, act, p.ID, "api_key", "")
	}
}

func interactiveLogin(l loginState, providerID string) bool {
	return l.providerID == providerID && l.phase != "idle" && (l.kind == "oauth" || l.apiKey == "" || l.prompt != nil)
}

func connectProvider(st *State, act Actions, p gateway.ProviderItem) {
	client := hubClient(act)
	if client == nil || st.ping.Peek().phase == "running" {
		return
	}
	key := strings.TrimSpace(st.keyDraft.Peek())
	if isNewProvider(p) {
		expectConnection(st, p.ID)
		saveCustomAndTest(st, act, client, p)
		return
	}
	if key != "" && p.Capabilities.APIKey {
		expectConnection(st, p.ID)
		startLogin(st, act, p.ID, "api_key", key)
		st.ping.Set(pingState{phase: "running", text: locales.OnboardingPinging()})
		return
	}
	if !p.Status.Configured && !p.Capabilities.Ambient {
		st.ping.Set(pingState{phase: "error", text: locales.OnboardingKeyRequired()})
		return
	}
	st.advanceOnOK = false
	testProvider(st, act, p.ID)
}

func saveCustomAndTest(st *State, act Actions, client gateway.JSONPort, p gateway.ProviderItem) {
	baseURL := strings.TrimSpace(st.baseURLDraft.Peek())
	if baseURL == "" && p.Kind == kindNewLocal {
		baseURL = localDefault
	}
	modelID := strings.TrimSpace(st.modelDraft.Peek())
	if baseURL == "" || modelID == "" {
		st.ping.Set(pingState{phase: "error", text: locales.OnboardingCustomRequired()})
		return
	}
	payload := map[string]any{
		"name":    p.Name,
		"api":     "openai-completions",
		"baseUrl": baseURL,
		"models":  []map[string]any{{"id": modelID, "input": []string{"text"}, "reasoning": false}},
	}
	if key := strings.TrimSpace(st.keyDraft.Peek()); key != "" {
		payload["apiKey"] = key
	} else if p.Kind == kindNewLocal {
		payload["apiKey"] = "ollama"
	}
	id := p.ID
	st.ping.Set(pingState{phase: "running", text: locales.OnboardingPinging()})
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/providers/custom/"+url.PathEscape(id), payload, nil)
		act.runUI(func() {
			if err != nil {
				st.ping.Set(pingState{phase: "error", text: err.Error()})
				return
			}
			loadProviders(st, act, id)
			testProvider(st, act, id)
		})
	}()
}

func testProvider(st *State, act Actions, providerID string) {
	client := hubClient(act)
	if client == nil {
		return
	}
	st.ping.Set(pingState{phase: "running", text: locales.OnboardingPinging()})
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		var res gateway.ProviderTestPayload
		err := client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/test", map[string]string{"providerId": providerID}, &res)
		act.runUI(func() {
			if st.activeProvider.Peek() != providerID {
				return
			}
			switch {
			case err != nil:
				st.ping.Set(pingState{phase: "error", text: err.Error()})
			case res.OK:
				st.ping.Set(pingState{phase: "ok", text: locales.OnboardingPingOK(res.LatencyMs)})
				adoptDefaultModel(st, act, providerID)
				advanceFromModels(st, act, providerID)
			default:
				msg := res.Message
				if msg == "" {
					msg = locales.OnboardingPingFailed()
				}
				st.ping.Set(pingState{phase: "error", text: msg})
			}
		})
	}()
}

func configuredModels(st *State) []gateway.DefaultModelView {
	var out []gateway.DefaultModelView
	for _, p := range st.providers.Peek() {
		if !p.Status.Configured {
			continue
		}
		for _, m := range p.Models {
			if m.Enabled {
				out = append(out, gateway.DefaultModelView{Provider: p.ID, ID: m.ID})
			}
		}
	}
	return out
}

func advanceFromModels(st *State, act Actions, providerID string) {
	if !st.advanceOnOK {
		return
	}
	st.advanceOnOK = false
	time.AfterFunc(advanceDelay, func() {
		act.runUI(func() {
			if st.Active.Peek() && st.currentStepID() == stepModels && st.activeProvider.Peek() == providerID {
				st.goStep(st.stepIdx.Peek() + 1)
			}
		})
	})
}

func adoptDefaultModel(st *State, act Actions, providerID string) {
	cur := st.defaultModel.Peek()
	models := configuredModels(st)
	keep := cur.Provider == providerID || st.adoptFrom != providerID
	if keep && cur.ID != "" && slices.ContainsFunc(models, func(m gateway.DefaultModelView) bool { return m.Provider == cur.Provider && m.ID == cur.ID }) {
		return
	}
	for _, m := range models {
		if m.Provider == providerID {
			st.adoptFrom = ""
			setDefaultModel(st, act, m)
			return
		}
	}
}

func setDefaultModel(st *State, act Actions, m gateway.DefaultModelView) {
	st.defaultModel.Set(m)
	client := hubClient(act)
	if client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/providers/default-model", map[string]string{"provider": m.Provider, "modelId": m.ID}, nil)
	}()
}

func chosenModel(st *State, providerID string) (gateway.ProviderModelItem, bool) {
	m := st.defaultModel.Get()
	if m.Provider != providerID {
		return gateway.ProviderModelItem{}, false
	}
	for _, p := range st.providers.Get() {
		if p.ID != providerID {
			continue
		}
		for _, item := range p.Models {
			if item.ID == m.ID {
				return item, true
			}
		}
	}
	return gateway.ProviderModelItem{}, false
}

func updateLogin(st *State, fn func(*loginState)) {
	st.login.Update(func(l loginState) loginState {
		l.links = slices.Clone(l.links)
		l.deviceCodes = slices.Clone(l.deviceCodes)
		fn(&l)
		return l
	})
}

func cancelLogin(st *State, act Actions) {
	l := st.login.Peek()
	if l.cancel != nil {
		l.cancel()
	}
	if client := hubClient(act); client != nil && l.loginID != "" {
		lid := l.loginID
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/login/"+url.PathEscape(lid)+"/cancel", nil, nil)
		}()
	}
	if l.phase != "idle" {
		st.login.Set(loginState{phase: "idle"})
	}
	if l.kind == "api_key" && st.ping.Peek().phase == "running" {
		st.ping.Set(pingState{})
	}
}

func startLogin(st *State, act Actions, providerID, kind, apiKey string) {
	client := hubClient(act)
	if client == nil {
		return
	}
	cancelLogin(st, act)
	ctx, cancel := context.WithCancel(context.Background())
	st.login.Set(loginState{phase: "running", kind: kind, providerID: providerID, apiKey: apiKey, cancel: cancel})
	st.promptInput.Set("")
	go func() {
		var started struct {
			LoginID string `json:"loginId"`
		}
		err := client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/login", map[string]string{"providerId": providerID, "type": kind}, &started)
		if err != nil {
			act.runUI(func() { failLogin(st, ctx, err.Error()) })
			return
		}
		act.runUI(func() {
			if ctx.Err() == nil {
				updateLogin(st, func(l *loginState) { l.loginID = started.LoginID })
			}
		})
		path := "/api/v1/platform/providers/login/" + url.PathEscape(started.LoginID) + "/events?after=0"
		streamErr := client.StreamSSE(ctx, path, func(_, data string) {
			var ev gateway.LoginEvent
			if json.Unmarshal([]byte(data), &ev) != nil {
				return
			}
			act.runUI(func() {
				if ctx.Err() == nil && ev.Seq > st.login.Peek().seq {
					applyLoginEvent(st, act, ev)
				}
			})
		})
		act.runUI(func() {
			if ctx.Err() != nil || st.login.Peek().phase != "running" {
				return
			}
			msg := locales.ProviderLoginInterrupted()
			if streamErr != nil {
				msg = streamErr.Error()
			}
			failLogin(st, ctx, msg)
		})
	}()
}

func failLogin(st *State, ctx context.Context, msg string) {
	if ctx.Err() != nil {
		return
	}
	typed := st.login.Peek().apiKey != ""
	updateLogin(st, func(l *loginState) {
		l.phase = "error"
		l.errText = msg
		l.prompt = nil
		l.loginID = ""
	})
	if typed {
		st.ping.Set(pingState{phase: "error", text: msg})
	}
}

func applyLoginEvent(st *State, act Actions, ev gateway.LoginEvent) {
	l := st.login.Peek()
	switch ev.Type {
	case "prompt":
		if l.apiKey != "" && !l.answered {
			updateLogin(st, func(n *loginState) { n.seq = ev.Seq; n.answered = true })
			respondLogin(st, act, l.apiKey)
			return
		}
		updateLogin(st, func(n *loginState) { n.seq = ev.Seq; n.prompt = ev.Prompt })
		if ev.Prompt != nil && ev.Prompt.Type == "select" && len(ev.Prompt.Options) > 0 {
			st.promptInput.Set(ev.Prompt.Options[0].ID)
		} else {
			st.promptInput.Set("")
		}
	case "auth_url":
		if ev.URL != "" && !slices.Contains(l.links, ev.URL) && act.OpenExternal != nil {
			act.OpenExternal(ev.URL)
		}
		updateLogin(st, func(n *loginState) {
			n.seq = ev.Seq
			if ev.URL != "" && !slices.Contains(n.links, ev.URL) {
				n.links = append(n.links, ev.URL)
			}
			if ev.Instructions != "" {
				n.instruction = ev.Instructions
			}
		})
	case "device_code":
		if !slices.Contains(l.deviceCodes, ev.UserCode) && ev.VerificationURI != "" && act.OpenExternal != nil {
			act.OpenExternal(ev.VerificationURI)
		}
		updateLogin(st, func(n *loginState) {
			n.seq = ev.Seq
			if ev.UserCode != "" && !slices.Contains(n.deviceCodes, ev.UserCode) {
				n.deviceCodes = append(n.deviceCodes, ev.UserCode)
			}
			if ev.VerificationURI != "" && !slices.Contains(n.links, ev.VerificationURI) {
				n.links = append(n.links, ev.VerificationURI)
			}
		})
	case "info", "progress":
		updateLogin(st, func(n *loginState) { n.seq = ev.Seq; n.instruction = ev.Message })
	case "done":
		if l.cancel != nil {
			l.cancel()
		}
		st.login.Set(loginState{phase: "idle"})
		st.keyDraft.Set("")
		loadProviders(st, act, l.providerID)
		testProvider(st, act, l.providerID)
	case "error":
		if l.cancel != nil {
			l.cancel()
		}
		updateLogin(st, func(n *loginState) {
			n.seq = ev.Seq
			n.phase = "error"
			n.errText = ev.Message
			n.prompt = nil
			n.loginID = ""
		})
		if l.apiKey != "" {
			st.ping.Set(pingState{phase: "error", text: ev.Message})
		}
	}
}

func respondLogin(st *State, act Actions, value string) {
	client := hubClient(act)
	lid := st.login.Peek().loginID
	if client == nil || lid == "" {
		return
	}
	st.keyFocused.Set(false)
	updateLogin(st, func(n *loginState) { n.prompt = nil; n.answered = true })
	st.promptInput.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/login/"+url.PathEscape(lid)+"/responses", map[string]string{"value": value}, nil)
		if err != nil {
			act.runUI(func() { failLogin(st, context.Background(), err.Error()) })
		}
	}()
}
