package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type probeOutcome struct {
	signature string
	failure   string
	found     int
}

func probeBody(d *CustomProviderDraft) map[string]any {
	body := map[string]any{
		"baseUrl":    strings.TrimSpace(d.BaseURL.Get()),
		"api":        d.API.Get(),
		"authHeader": d.AuthHeader.Get(),
	}
	if key := strings.TrimSpace(d.APIKey.Get()); key != "" {
		body["apiKey"] = key
	}
	if d.EditID != "" {
		body["providerId"] = d.EditID
	}
	headers := map[string]string{}
	for _, h := range d.Headers {
		if k := strings.TrimSpace(h.Key.Get()); k != "" {
			headers[k] = strings.TrimSpace(h.Value.Get())
		}
	}
	if len(headers) > 0 {
		body["headers"] = headers
	}
	return body
}

func probeSignature(body map[string]any) string {
	raw, _ := json.Marshal(body)
	return string(raw)
}

func probeFailure(res gateway.ProviderProbePayload) string {
	switch res.Reason {
	case "auth":
		return locales.ProviderFetchAuth(res.Status)
	case "http":
		return locales.ProviderFetchHttp(res.Status)
	case "timeout":
		return locales.ProviderFetchTimeout()
	case "invalid_url":
		return locales.ProviderFetchInvalidUrl()
	case "unsupported":
		return locales.ProviderFetchUnsupported()
	case "bad_response":
		return locales.ProviderFetchBadResponse()
	}
	return locales.ProviderFetchNetwork()
}

func (m *CustomModelDraft) edited() bool {
	for _, field := range []*ui.Signal[string]{m.Name, m.ContextWindow, m.MaxTokens, m.CostInput, m.CostOutput} {
		if strings.TrimSpace(field.Peek()) != "" {
			return true
		}
	}
	return strings.TrimSpace(m.ID.Peek()) != m.fetchedID || m.Include.Peek() != m.fetchedInclude || m.Reasoning.Peek() || m.Image.Peek()
}

func applyProbe(d *CustomProviderDraft, signature string, res gateway.ProviderProbePayload, err error) {
	d.Probing = false
	if signature != probeSignature(probeBody(d)) {
		return
	}
	switch {
	case err != nil:
		d.Probe = &probeOutcome{signature: signature, failure: locales.ProviderFetchGateway()}
		return
	case !res.OK:
		d.Probe = &probeOutcome{signature: signature, failure: probeFailure(res)}
		return
	}
	d.Probe = &probeOutcome{signature: signature, found: len(res.Models)}
	d.Models = slices.DeleteFunc(d.Models, func(m *CustomModelDraft) bool {
		return m.Fetched && !m.edited() && !slices.ContainsFunc(res.Models, func(id string) bool { return strings.TrimSpace(id) == m.fetchedID })
	})
	known := map[string]bool{}
	for _, m := range d.Models {
		known[strings.TrimSpace(m.ID.Peek())] = true
	}
	for _, id := range res.Models {
		id = strings.TrimSpace(id)
		if id == "" || known[id] {
			continue
		}
		known[id] = true
		m := newCustomModel(id)
		m.Fetched, m.fetchedID = true, id
		lower := strings.ToLower(id)
		m.Include.Set(d.EditID == "" && !strings.Contains(lower, "embed") && !strings.Contains(lower, "rerank"))
		m.fetchedInclude = m.Include.Peek()
		d.Models = append(d.Models, m)
	}
}

func fetchCustomModels(st *State, hub *session.Hub, d *CustomProviderDraft) {
	if hub.Client == nil || d.Probing {
		return
	}
	body := probeBody(d)
	signature := probeSignature(body)
	d.Probing = true
	st.UI.bumpCustom()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var res gateway.ProviderProbePayload
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/probe-models", body, &res)
		hub.RunUI(func() {
			if st.UI.CustomDraft != d {
				return
			}
			applyProbe(d, signature, res, err)
			st.UI.bumpCustom()
		})
	}()
}

func viewFetchModelsButton(st *State, hub *session.Hub, d *CustomProviderDraft) {
	label := locales.ProviderFetchModels()
	if d.Probing {
		label = locales.ProviderFetching()
	}
	btn := ui.ButtonBase().Key("cp-fetch").Label(label).Disabled(func() bool {
		return d.Probing || strings.TrimSpace(d.BaseURL.Get()) == ""
	}).Style(
		s.Height(theme.ControlLG), s.Padding(0, theme.Space3), s.Radius(theme.RadiusSM), s.Gap(theme.Space2), s.Align(s.Center),
		s.Cursor(s.CursorPointer), s.Background(theme.SelectedBg), s.Hover(s.Background(theme.HoverBg)),
	).OnClick(func() { fetchCustomModels(st, hub, d) })
	btn.Children(func() {
		if d.Probing {
			kit.Spinner(theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
		} else {
			theme.StaticIcon("zap", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
		}
		ui.Text(label).Style(theme.Text(theme.TextMD), s.TextColor(theme.AccentInk))
	})
}

func viewProbeStatus(d *CustomProviderDraft) {
	probe := d.Probe
	if probe == nil || d.Probing || probe.signature != probeSignature(probeBody(d)) {
		return
	}
	if probe.failure != "" {
		kit.Tag(probe.failure, s.Palette.Danger, theme.DangerSubtle)
		return
	}
	kit.Tag(locales.ProviderFetchOk(probe.found), s.Palette.Success, theme.SuccessSubtle)
}
