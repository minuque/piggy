package providers

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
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
	d.startSave()
	d.finishSave(errors.New("boom"))
	if !d.dirty() {
		t.Fatal("failed save must keep the draft dirty")
	}
	d.startSave()
	d.finishSave(nil)
	if d.dirty() {
		t.Fatal("saved draft should be clean")
	}
}

func TestProbeSuccessFillsModels(t *testing.T) {
	d := newCustomDraft(nil)
	applyProbe(d, probeSignature(probeBody(d)), gateway.ProviderProbePayload{OK: true, Models: []string{"big", "text-embed", "small"}}, nil)
	count, blocked := d.savableModels()
	if d.Probe.found != 3 || d.Probe.failure != "" || count != 2 || blocked != "" {
		t.Fatalf("found=%d failure=%q count=%d blocked=%q", d.Probe.found, d.Probe.failure, count, blocked)
	}
	applyProbe(d, probeSignature(probeBody(d)), gateway.ProviderProbePayload{OK: true, Models: []string{"small"}}, nil)
	if len(d.Models) != 1 || d.Models[0].ID.Peek() != "small" {
		t.Fatalf("stale fetched models kept: %d", len(d.Models))
	}
}

func TestProbeKeepsExistingModelsWhenEditing(t *testing.T) {
	d := newCustomDraft(&gateway.ProviderItem{ID: "x", Models: []gateway.ProviderModelItem{{ID: "old"}}})
	applyProbe(d, probeSignature(probeBody(d)), gateway.ProviderProbePayload{OK: true, Models: []string{"old", "new"}}, nil)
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
		applyProbe(d, probeSignature(probeBody(d)), tc.res, tc.err)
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

func TestProbeKeepsFetchedModelsTheUserTouched(t *testing.T) {
	d := newCustomDraft(nil)
	applyProbe(d, probeSignature(probeBody(d)), gateway.ProviderProbePayload{OK: true, Models: []string{" a ", "b", "c"}}, nil)
	d.Models[0].ID.Set("renamed")
	d.Models[1].MaxTokens.Set("10")
	applyProbe(d, probeSignature(probeBody(d)), gateway.ProviderProbePayload{OK: true, Models: []string{"z"}}, nil)
	var ids []string
	for _, m := range d.Models {
		ids = append(ids, m.ID.Peek())
	}
	if strings.Join(ids, ",") != "renamed,b,z" {
		t.Fatalf("models = %v", ids)
	}
}

func TestStaleProbeResultIsDropped(t *testing.T) {
	d := newCustomDraft(nil)
	d.BaseURL.Set("https://a.test")
	sent := probeSignature(probeBody(d))
	d.BaseURL.Set("https://b.test")
	d.Probing = true
	applyProbe(d, sent, gateway.ProviderProbePayload{OK: true, Models: []string{"a"}}, nil)
	if d.Probing || d.Probe != nil || len(d.Models) != 0 {
		t.Fatal("result for the old address was applied")
	}
}

func TestLeavingWhileSavingOnlyAsksAboutNewerEdits(t *testing.T) {
	p := newUIState()
	p.ParamsDraft = newModelParamsDraft("p", testModel())
	p.ParamsDraft.MaxTokens.Set("100")
	p.ParamsDraft.startSave()
	if p.ParamsDraft.dirty() {
		t.Fatal("what is being saved is not a lost change")
	}
	p.ParamsDraft.MaxTokens.Set("200")
	if !p.ParamsDraft.dirty() {
		t.Fatal("an edit made while saving must be kept")
	}
}

func TestLateResetLeavesOtherModelsPageAlone(t *testing.T) {
	p := newUIState()
	old := newModelParamsDraft("p", testModel())
	p.ParamsDraft = newModelParamsDraft("p", gateway.ProviderModelItem{ID: "m2"})
	p.ParamsModelID.Set("m2")
	p.finishReset(old)
	if p.ParamsDraft == nil || p.ParamsModelID.Peek() != "m2" {
		t.Fatal("closed the wrong page")
	}
}

func TestParamsDraftGoesWithItsModel(t *testing.T) {
	p := newUIState()
	p.ParamsDraft = newModelParamsDraft("p", testModel())
	p.ParamsModelID.Set("m1")
	p.pendingLeave = func() { t.Fatal("stale leave ran") }
	p.DiscardConfirm.Set(true)
	p.pruneParams([]gateway.ProviderItem{{ID: "p", Models: []gateway.ProviderModelItem{testModel()}}})
	if p.ParamsDraft != nil || p.ParamsModelID.Peek() != "" || p.DiscardConfirm.Peek() || p.pendingLeave != nil {
		t.Fatal("disconnected provider kept its draft")
	}
}

func TestUnsetThinkingIsNotSubmittedUntilPicked(t *testing.T) {
	d := newModelParamsDraft("p", testModel())
	d.MaxTokens.Set("100")
	patch, problem := buildModelParamsPatch(d, true)
	if _, sent := patch["thinkingLevel"]; problem != "" || sent {
		t.Fatalf("patch = %v %q", patch, problem)
	}
	d.ThinkingLevel.Set("off")
	if patch, _ = buildModelParamsPatch(d, true); patch["thinkingLevel"] != "off" {
		t.Fatalf("patch = %v", patch)
	}
}

func TestSavingParamsSubmitsOnlyWhatChanged(t *testing.T) {
	d := newModelParamsDraft("p", testModel())
	submitted := func() string {
		t.Helper()
		patch, problem := buildModelParamsPatch(d, true)
		if problem != "" {
			t.Fatal(problem)
		}
		raw, _ := json.Marshal(patch)
		return string(raw)
	}
	d.ReserveTokens.Set("9000")
	if got := submitted(); got != `{"compactionReserveTokens":9000}` {
		t.Fatalf("没动过的参数会被存成自定义，供应商调高上限后跟不上：%s", got)
	}
	d.startSave()
	d.finishSave(nil)
	d.MaxTokens.Set("")
	if got := submitted(); got != `{"maxTokens":null}` {
		t.Fatalf("清空应恢复默认，且不重发已保存的项：%s", got)
	}
}

func TestUnsavableParamsAreRejected(t *testing.T) {
	for _, row := range [][2]string{{"k", ""}, {"", "1"}, {"k", "[1]"}} {
		d := newModelParamsDraft("p", testModel())
		d.Sampling = []*KVRow{{Key: ui.NewSignal(row[0]), Value: ui.NewSignal(row[1])}}
		if _, problem := buildModelParamsPatch(d, true); problem == "" {
			t.Errorf("row %q accepted", row)
		}
	}
	d := newCustomDraft(nil)
	d.ID.Set("x")
	d.BaseURL.Set("https://x.test")
	m := newCustomModel("a")
	m.ContextWindow.Set("128k")
	d.Models = append(d.Models, m)
	if _, _, problem := buildCustomProviderPayload(d); problem == "" {
		t.Fatal("invalid context window silently dropped")
	}
}

func TestProviderRailHiddenOnlyWhenEmptyAndNotCreating(t *testing.T) {
	st := NewState()
	st.Host = shared.NewHost(gateway.UserPreferences{})
	tt := ui.NewTester(func() {
		viewProviders(theme.NewThemeState(), st, &session.Hub{}, Actions{})
	}, 1000, 700)
	defer tt.Close()
	tt.Frame()
	if _, ok := tt.AccessNamed(locales.ProviderSearch()); ok {
		t.Fatal("empty provider view must hide provider-rail")
	}
	if !tt.HasExactText(locales.EmptyProvidersTitle()) {
		t.Fatalf("missing empty state title in %v", tt.Texts())
	}
	addButtons := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == locales.ProviderAdd() {
			addButtons++
		}
	}
	if addButtons != 1 {
		t.Fatalf("expected single add provider button on empty state, got %d", addButtons)
	}
	st.UI.Creating.Set(true)
	tt.Frame()
	if _, ok := tt.AccessNamed(locales.ProviderSearch()); !ok {
		t.Fatal("provider-rail should show while creating")
	}
	st.UI.Creating.Set(false)
	st.applyProviders(gateway.ProviderListPayload{Providers: []gateway.ProviderItem{{ID: "p", Name: "Prov"}}})
	st.BumpData()
	tt.Frame()
	if _, ok := tt.AccessNamed(locales.ProviderSearch()); !ok {
		t.Fatal("provider-rail should show when providers exist")
	}
	st.UI.Search.Set("no-such-provider")
	tt.Frame()
	if !tt.HasExactText(locales.ProviderNoMatch("no-such-provider")) || tt.HasText(locales.CommonClearSearch()) {
		t.Fatalf("provider rail no-match should be single row without clear button, texts=%v", tt.Texts())
	}
}
