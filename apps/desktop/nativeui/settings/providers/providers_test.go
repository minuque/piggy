package providers

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func testModel() gateway.ProviderModelItem {
	return gateway.ProviderModelItem{ID: "m1", Reasoning: true, ContextWindow: 200000, MaxTokens: 32000}
}

func TestLeavingDirtyParamsAsksFirst(t *testing.T) {
	p := newUIState()
	p.ParamsModelID.Set("m1")
	p.ParamsDraft = newModelParamsDraft("p", testModel())
	p.ParamsDraft.MaxTokens.Set("100")
	left := false
	p.leaveParams(func() { left = true })
	if left || !p.DiscardConfirm.Peek() || p.ParamsDraft == nil {
		t.Fatalf("dirty draft left without asking: left=%v confirm=%v", left, p.DiscardConfirm.Peek())
	}
	p.discardParams()
	if !left || p.ParamsDraft != nil || p.ParamsModelID.Peek() != "" {
		t.Fatalf("discard did not leave: left=%v id=%q", left, p.ParamsModelID.Peek())
	}
}

func TestLeavingCleanParamsIsImmediate(t *testing.T) {
	p := newUIState()
	p.ParamsDraft = newModelParamsDraft("p", testModel())
	p.ParamsDraft.Sampling = append(p.ParamsDraft.Sampling, &KVRow{Key: ui.NewSignal(""), Value: ui.NewSignal("")})
	left := false
	p.leaveParams(func() { left = true })
	if !left || p.DiscardConfirm.Peek() {
		t.Fatal("clean draft should leave without asking")
	}
}

func TestParamsSaveMovesBaselineOnlyOnSuccess(t *testing.T) {
	d := newModelParamsDraft("p", testModel())
	d.ThinkingLevel.Set("high")
	sent := d.snapshot()
	d.finishSave(sent, errors.New("boom"))
	if !d.dirty() {
		t.Fatal("failed save must keep the draft dirty")
	}
	d.finishSave(sent, nil)
	if d.dirty() {
		t.Fatal("saved draft should be clean")
	}
}

func TestProbeSuccessFillsModels(t *testing.T) {
	d := newCustomDraft(nil)
	applyProbe(d, "sig", gateway.ProviderProbePayload{OK: true, Models: []string{"big", "text-embed", "small"}}, nil)
	count, blocked := d.savableModels()
	if d.Probe.found != 3 || d.Probe.failure != "" || count != 2 || blocked != "" {
		t.Fatalf("found=%d failure=%q count=%d blocked=%q", d.Probe.found, d.Probe.failure, count, blocked)
	}
	applyProbe(d, "sig", gateway.ProviderProbePayload{OK: true, Models: []string{"small"}}, nil)
	if len(d.Models) != 1 || d.Models[0].ID.Peek() != "small" {
		t.Fatalf("stale fetched models kept: %d", len(d.Models))
	}
}

func TestProbeKeepsExistingModelsWhenEditing(t *testing.T) {
	d := newCustomDraft(&gateway.ProviderItem{ID: "x", Models: []gateway.ProviderModelItem{{ID: "old"}}})
	applyProbe(d, "sig", gateway.ProviderProbePayload{OK: true, Models: []string{"old", "new"}}, nil)
	if count, _ := d.savableModels(); count != 1 || len(d.Models) != 2 {
		t.Fatalf("count=%d models=%d", count, len(d.Models))
	}
}

func TestProbeFailureReportsReasonAndKeepsModels(t *testing.T) {
	for _, tc := range []struct {
		res gateway.ProviderProbePayload
		err error
	}{
		{res: gateway.ProviderProbePayload{Reason: "auth", Status: 401}},
		{err: errors.New("gateway down")},
	} {
		d := newCustomDraft(nil)
		d.Models = append(d.Models, newCustomModel("manual"))
		d.Probing = true
		applyProbe(d, "sig", tc.res, tc.err)
		if d.Probing || d.Probe.failure == "" || len(d.Models) != 1 {
			t.Fatalf("probing=%v failure=%q models=%d", d.Probing, d.Probe.failure, len(d.Models))
		}
	}
}

func TestSaveNeedsAtLeastOneModel(t *testing.T) {
	d := newCustomDraft(nil)
	if count, blocked := d.savableModels(); count != 0 || blocked == "" {
		t.Fatalf("empty draft: count=%d blocked=%q", count, blocked)
	}
	m := newCustomModel("a")
	m.Include.Set(false)
	d.Models = append(d.Models, m)
	d.ID.Set("x")
	d.BaseURL.Set("https://x.test")
	_, payload, _ := buildCustomProviderPayload(d)
	if models := payload["models"].([]map[string]any); len(models) != 0 {
		t.Fatalf("switched-off model saved: %v", models)
	}
}

func revealState() *State {
	st := NewState()
	st.Providers = []gateway.ProviderItem{
		{ID: "cloud", Kind: "builtin", Capabilities: gateway.ProviderCapabilitiesView{APIKey: true}},
		{ID: "local", Kind: "custom"},
	}
	st.UI.SelectedID.Set("cloud")
	return st
}

func TestSearchHitSwitchesToAProviderThatHasTheRow(t *testing.T) {
	st := revealState()
	routeReveal(st, &session.Hub{}, rowBaseURL)
	if st.UI.SelectedID.Peek() != "local" {
		t.Fatalf("base url: selected %q", st.UI.SelectedID.Peek())
	}
	routeReveal(st, &session.Hub{}, rowAPIKey)
	if st.UI.SelectedID.Peek() != "cloud" {
		t.Fatalf("api key: selected %q", st.UI.SelectedID.Peek())
	}
}

func TestSearchHitOpensTheFormWhenNoProviderHasTheRow(t *testing.T) {
	st := revealState()
	st.Providers = st.Providers[:1]
	routeReveal(st, &session.Hub{}, rowBaseURL)
	if !st.UI.Creating.Peek() {
		t.Fatal("base url has nowhere to show")
	}
	draft := st.UI.CustomDraft
	draft.ID.Set("typed")
	routeReveal(st, &session.Hub{}, rowAPIKey)
	routeReveal(st, &session.Hub{}, rowDefaultModel)
	if st.UI.CustomDraft != draft || draft.ID.Peek() != "typed" || !st.UI.DefaultInHeader.Peek() {
		t.Fatal("search hits must keep the unsaved form and show the default picker")
	}
}

func TestSearchHitAsksBeforeDroppingDirtyParams(t *testing.T) {
	st := revealState()
	st.UI.ParamsModelID.Set("m1")
	st.UI.ParamsDraft = newModelParamsDraft("cloud", testModel())
	st.UI.ParamsDraft.MaxTokens.Set("1")
	routeReveal(st, &session.Hub{}, rowBaseURL)
	if !st.UI.DiscardConfirm.Peek() || st.UI.ParamsDraft == nil || st.UI.SelectedID.Peek() != "cloud" {
		t.Fatal("dirty params dropped without asking")
	}
}
