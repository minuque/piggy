package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type Actions = shared.Actions
type ModelPickerBinding = shared.ModelPickerBinding

type State struct {
	*shared.Host
	Providers          []gateway.ProviderItem
	DefaultModel       *gateway.DefaultModelView
	CompactionDefaults *gateway.CompactionDefaultsView
	UI                 *UIState
}

func NewState() *State {
	return &State{UI: newUIState()}
}

var knownModelAPIs = []string{
	"openai-completions",
	"openai-responses",
	"anthropic-messages",
	"google-generative-ai",
	"google-vertex",
	"azure-openai-responses",
	"openai-codex-responses",
	"bedrock-converse-stream",
	"mistral-conversations",
	"pi-messages",
}

var thinkingLevels = []string{
	"off",
	"minimal",
	"low",
	"medium",
	"high",
	"xhigh",
	"max",
}

var thinkingFormats = []string{
	"auto",
	"openai",
	"zai",
	"qwen",
	"qwen-chat-template",
}

type LoginDeviceCode struct {
	UserCode        string
	VerificationURI string
}

type ProviderLoginState struct {
	ProviderID  string
	Kind        string
	LoginID     string
	Phase       string
	Seq         int
	Prompt      *gateway.LoginPrompt
	Links       []string
	DeviceCodes []LoginDeviceCode
	Instruction string
	Progress    string
	Error       string
	Starting    bool
	Answered    bool
	PromptInput *ui.Signal[string]
	Cancel      context.CancelFunc
}

type KVRow struct {
	Key   *ui.Signal[string]
	Value *ui.Signal[string]
}

type CustomModelDraft struct {
	ID             *ui.Signal[string]
	Name           *ui.Signal[string]
	ContextWindow  *ui.Signal[string]
	MaxTokens      *ui.Signal[string]
	Reasoning      *ui.Signal[bool]
	Image          *ui.Signal[bool]
	CostInput      *ui.Signal[string]
	CostOutput     *ui.Signal[string]
	Include        *ui.Signal[bool]
	Fetched        bool
	fetchedID      string
	fetchedInclude bool
	Open           *ui.Signal[bool]
	SamplingParams map[string]any
}

type CustomProviderDraft struct {
	EditID         string
	ID             *ui.Signal[string]
	Name           *ui.Signal[string]
	BaseURL        *ui.Signal[string]
	API            *ui.Signal[string]
	APIKey         *ui.Signal[string]
	AuthHeader     *ui.Signal[bool]
	ThinkingFormat *ui.Signal[string]
	AdvancedOpen   *ui.Signal[bool]
	Configured     bool
	Headers        []*KVRow
	Models         []*CustomModelDraft
	Saving         bool
	ErrorText      string
	Probing        bool
	Probe          *probeOutcome
}

type paramValues struct {
	thinking, maxTokens, contextWindow, reserve, keepRecent, sampling string
}

type ModelParamsDraft struct {
	ProviderID    string
	ModelID       string
	ThinkingLevel *ui.Signal[string]
	MaxTokens     *ui.Signal[string]
	ContextWindow *ui.Signal[string]
	ReserveTokens *ui.Signal[string]
	KeepRecent    *ui.Signal[string]
	Sampling      []*KVRow
	saved         paramValues
	sent          paramValues
	Saving        bool
}

type UIState struct {
	Search           *ui.Signal[string]
	ModelSearch      *ui.Signal[string]
	ModelFilter      *ui.Signal[int]
	DefaultMenuOpen  *ui.Signal[bool]
	DefaultSearch    *ui.Signal[string]
	SelectedID       *ui.Signal[string]
	Creating         *ui.Signal[bool]
	EditingID        *ui.Signal[string]
	EditingKey       *ui.Signal[bool]
	APIKeyDraft      *ui.Signal[string]
	ParamsModelID    *ui.Signal[string]
	DiscardConfirm   *ui.Signal[bool]
	DefaultInHeader  *ui.Signal[bool]
	pendingLeave     func()
	LogoutConfirm    *ui.Signal[bool]
	DeleteConfirm    *ui.Signal[bool]
	LoginRev         *ui.Signal[uint64]
	CustomRev        *ui.Signal[uint64]
	ParamsRev        *ui.Signal[uint64]
	PreferredMethod  map[string]string
	TestingProvider  map[string]bool
	TestingModels    map[string]bool
	RefreshingModels bool
	Login            *ProviderLoginState
	CustomDraft      *CustomProviderDraft
	ParamsDraft      *ModelParamsDraft
}

func newUIState() *UIState {
	return &UIState{
		Search:          ui.NewSignal(""),
		ModelSearch:     ui.NewSignal(""),
		ModelFilter:     ui.NewSignal(0),
		DefaultMenuOpen: ui.NewSignal(false),
		DefaultSearch:   ui.NewSignal(""),
		SelectedID:      ui.NewSignal(""),
		Creating:        ui.NewSignal(false),
		EditingID:       ui.NewSignal(""),
		EditingKey:      ui.NewSignal(false),
		APIKeyDraft:     ui.NewSignal(""),
		ParamsModelID:   ui.NewSignal(""),
		DiscardConfirm:  ui.NewSignal(false),
		DefaultInHeader: ui.NewSignal(false),
		LogoutConfirm:   ui.NewSignal(false),
		DeleteConfirm:   ui.NewSignal(false),
		LoginRev:        ui.NewSignal(uint64(0)),
		CustomRev:       ui.NewSignal(uint64(0)),
		ParamsRev:       ui.NewSignal(uint64(0)),
		PreferredMethod: make(map[string]string),
		TestingProvider: make(map[string]bool),
		TestingModels:   make(map[string]bool),
		Login: &ProviderLoginState{
			Phase:       "idle",
			PromptInput: ui.NewSignal(""),
		},
	}
}

func (p *UIState) bumpLogin() {
	p.LoginRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (p *UIState) bumpCustom() {
	p.CustomRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (p *UIState) bumpParams() {
	p.ParamsRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (p *UIState) SyncSelection(providers []gateway.ProviderItem) {
	cur := p.SelectedID.Peek()
	if cur != "" {
		for _, item := range providers {
			if item.ID == cur {
				return
			}
		}
	}
	for _, item := range providers {
		if item.Status.Configured {
			p.SelectedID.Set(item.ID)
			return
		}
	}
	if len(providers) > 0 {
		p.SelectedID.Set(providers[0].ID)
		return
	}
	p.SelectedID.Set("")
}

func findProviderByID(providers []gateway.ProviderItem, id string) *gateway.ProviderItem {
	for i := range providers {
		if providers[i].ID == id {
			return &providers[i]
		}
	}
	return nil
}

type providerGroup struct {
	ID        string
	Title     string
	Providers []gateway.ProviderItem
}

func groupProviders(providers []gateway.ProviderItem, query string) []providerGroup {
	q := strings.ToLower(strings.TrimSpace(query))
	var connected, builtin, custom []gateway.ProviderItem
	for _, prov := range providers {
		if q != "" && !strings.Contains(strings.ToLower(prov.Name), q) && !strings.Contains(strings.ToLower(prov.ID), q) {
			continue
		}
		if prov.Status.Configured {
			connected = append(connected, prov)
		} else if prov.Kind == "custom" {
			custom = append(custom, prov)
		} else {
			builtin = append(builtin, prov)
		}
	}
	groups := make([]providerGroup, 0, 3)
	if len(connected) > 0 {
		groups = append(groups, providerGroup{ID: "connected", Title: locales.ProviderGroupConnected(), Providers: connected})
	}
	if len(builtin) > 0 {
		groups = append(groups, providerGroup{ID: "builtin", Title: locales.ProviderGroupBuiltin(), Providers: builtin})
	}
	if len(custom) > 0 {
		groups = append(groups, providerGroup{ID: "custom", Title: locales.ProviderGroupCustom(), Providers: custom})
	}
	return groups
}

func countEnabledModels(models []gateway.ProviderModelItem) int {
	n := 0
	for _, m := range models {
		if m.Enabled {
			n++
		}
	}
	return n
}

func countFavoriteModels(provID string, models []gateway.ProviderModelItem, prefs gateway.UserPreferences) int {
	n := 0
	for _, m := range models {
		if session.IsFavoriteModel(prefs, provID, m.ID) {
			n++
		}
	}
	return n
}

func isModelCustomized(m gateway.ProviderModelItem) bool {
	if m.ThinkingLevel != "" || len(m.SamplingParams) > 0 {
		return true
	}
	if m.CompactionOverride != nil && (m.CompactionOverride.ReserveTokens != nil || m.CompactionOverride.KeepRecentTokens != nil) {
		return true
	}
	return false
}

func filterAndSortProviderModels(
	provID string,
	models []gateway.ProviderModelItem,
	filter int,
	query string,
	def *gateway.DefaultModelView,
	prefs gateway.UserPreferences,
) []gateway.ProviderModelItem {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]gateway.ProviderModelItem, 0, len(models))
	for _, m := range models {
		if filter == 1 && !m.Enabled {
			continue
		}
		if filter == 2 && !session.IsFavoriteModel(prefs, provID, m.ID) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(m.Name), q) && !strings.Contains(strings.ToLower(m.ID), q) {
			continue
		}
		out = append(out, m)
	}
	rank := func(m gateway.ProviderModelItem) int {
		if def != nil && def.Provider == provID && def.ID == m.ID {
			return 0
		}
		fav := session.IsFavoriteModel(prefs, provID, m.ID)
		if m.Enabled && fav {
			return 1
		}
		if m.Enabled {
			return 2
		}
		if fav {
			return 3
		}
		return 4
	}
	buckets := [5][]gateway.ProviderModelItem{}
	for _, m := range out {
		r := rank(m)
		buckets[r] = append(buckets[r], m)
	}
	sorted := make([]gateway.ProviderModelItem, 0, len(out))
	for i := range buckets {
		sorted = append(sorted, buckets[i]...)
	}
	return sorted
}

func formatModelContext(cw int) string {
	if cw >= 1_000_000 && cw%1_000_000 == 0 {
		return fmt.Sprintf("%dM", cw/1_000_000)
	}
	if cw >= 10_000 {
		return fmt.Sprintf("%dK", (cw+500)/1000)
	}
	if cw > 0 {
		return strconv.Itoa(cw)
	}
	return ""
}

func formatModelCost(c *gateway.ModelCostView) string {
	if c == nil || (c.Input <= 0 && c.Output <= 0) {
		return ""
	}
	return fmt.Sprintf("$%g/$%g", c.Input, c.Output)
}

var providerKeyPages = map[string]string{
	"anthropic":  "https://console.anthropic.com/settings/keys",
	"deepseek":   "https://platform.deepseek.com/api_keys",
	"google":     "https://aistudio.google.com/apikey",
	"groq":       "https://console.groq.com/keys",
	"mistral":    "https://console.mistral.ai/api-keys",
	"openai":     "https://platform.openai.com/api-keys",
	"openrouter": "https://openrouter.ai/settings/keys",
}

func usesEnvironmentKey(prov gateway.ProviderItem) bool {
	return prov.Status.Configured && prov.Status.Source != nil && *prov.Status.Source == "environment"
}

func effectiveAuthMethod(p *UIState, prov gateway.ProviderItem) string {
	if pref, ok := p.PreferredMethod[prov.ID]; ok && pref != "" {
		if pref == "apiKey" && prov.Capabilities.APIKey {
			return "apiKey"
		}
		if pref == "oauth" && prov.Capabilities.OAuth {
			return "oauth"
		}
	}
	if prov.Status.Hint != nil && *prov.Status.Hint != "" {
		return "apiKey"
	}
	if prov.Status.Configured {
		src := ""
		if prov.Status.Source != nil {
			src = *prov.Status.Source
		}
		if src == "environment" || src == "models_json_key" {
			return "apiKey"
		}
		if src == "models_json_command" || src == "fallback" {
			return "ambient"
		}
		if prov.Capabilities.OAuth {
			return "oauth"
		}
		return "apiKey"
	}
	if prov.Capabilities.APIKey {
		return "apiKey"
	}
	if prov.Capabilities.OAuth {
		return "oauth"
	}
	return "ambient"
}

func canLogoutProvider(prov gateway.ProviderItem) bool {
	if !prov.Status.Configured || prov.Status.Source == nil {
		return false
	}
	src := *prov.Status.Source
	return src == "stored" || src == "runtime"
}

func parsePositiveInt(text string) (int, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return 0, false
	}
	v, err := strconv.Atoi(t)
	return v, err == nil && v > 0
}

func parseOptionalRangeInt(text string, minVal, maxVal int) (any, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, true
	}
	v, err := strconv.Atoi(t)
	if err != nil || v < minVal || v > maxVal {
		return nil, false
	}
	return v, true
}

func parseNonNegativeFloat(text string) (float64, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return 0, true
	}
	v, err := strconv.ParseFloat(t, 64)
	return v, err == nil && v >= 0
}

func formatSamplingValue(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(raw)
}

func parseSamplingValue(text string) (any, bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, false
	}
	var parsed any
	if err := json.Unmarshal([]byte(t), &parsed); err == nil {
		switch parsed.(type) {
		case map[string]any, []any:
			return nil, false
		default:
			return parsed, true
		}
	}
	return text, true
}
