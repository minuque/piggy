package gateway

type ModelCostView struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead,omitempty"`
	CacheWrite float64 `json:"cacheWrite,omitempty"`
}

type ModelCompactionOverride struct {
	ReserveTokens    *int `json:"reserveTokens,omitempty"`
	KeepRecentTokens *int `json:"keepRecentTokens,omitempty"`
}

type CompactionDefaultsView struct {
	ReserveTokens    int `json:"reserveTokens"`
	KeepRecentTokens int `json:"keepRecentTokens"`
}

type ProviderModelItem struct {
	ID                 string                   `json:"id"`
	Name               string                   `json:"name"`
	Input              []string                 `json:"input,omitempty"`
	Reasoning          bool                     `json:"reasoning"`
	ContextWindow      int                      `json:"contextWindow"`
	MaxTokens          int                      `json:"maxTokens,omitempty"`
	SamplingParams     map[string]any           `json:"samplingParams,omitempty"`
	ThinkingLevel      string                   `json:"thinkingLevel,omitempty"`
	CompactionOverride *ModelCompactionOverride `json:"compactionOverride,omitempty"`
	Cost               *ModelCostView           `json:"cost,omitempty"`
	Enabled            bool                     `json:"enabled"`
}

type ProviderCompatView struct {
	ThinkingFormat string `json:"thinkingFormat,omitempty"`
}

type ProviderCapabilitiesView struct {
	APIKey  bool `json:"apiKey"`
	OAuth   bool `json:"oauth"`
	Ambient bool `json:"ambient"`
}

type ProviderItem struct {
	ID           string                   `json:"id"`
	Name         string                   `json:"name"`
	Kind         string                   `json:"kind"`
	BaseURL      string                   `json:"baseUrl,omitempty"`
	API          string                   `json:"api,omitempty"`
	Headers      map[string]string        `json:"headers,omitempty"`
	AuthHeader   *bool                    `json:"authHeader,omitempty"`
	Compat       *ProviderCompatView      `json:"compat,omitempty"`
	Capabilities ProviderCapabilitiesView `json:"capabilities"`
	Status       struct {
		Configured bool    `json:"configured"`
		Source     *string `json:"source"`
		Hint       *string `json:"hint"`
		Label      string  `json:"label,omitempty"`
	} `json:"status"`
	Models []ProviderModelItem `json:"models"`
}

type ProviderProbePayload struct {
	OK     bool     `json:"ok"`
	Models []string `json:"models"`
	Reason string   `json:"reason"`
	Status int      `json:"status"`
}

type ProviderListPayload struct {
	Providers          []ProviderItem          `json:"providers"`
	DefaultModel       *DefaultModelView       `json:"defaultModel"`
	CompactionDefaults *CompactionDefaultsView `json:"compactionDefaults,omitempty"`
}

type ProviderTestPayload struct {
	OK        bool   `json:"ok"`
	LatencyMs int    `json:"latencyMs,omitempty"`
	Message   string `json:"message,omitempty"`
}

type LoginPromptOption struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type LoginPrompt struct {
	ID          string              `json:"id"`
	Type        string              `json:"type"`
	Message     string              `json:"message"`
	Placeholder string              `json:"placeholder,omitempty"`
	Options     []LoginPromptOption `json:"options,omitempty"`
}

type LoginEvent struct {
	Type            string       `json:"type"`
	Message         string       `json:"message,omitempty"`
	URL             string       `json:"url,omitempty"`
	Instructions    string       `json:"instructions,omitempty"`
	UserCode        string       `json:"userCode,omitempty"`
	VerificationURI string       `json:"verificationUri,omitempty"`
	ID              string       `json:"id,omitempty"`
	Prompt          *LoginPrompt `json:"prompt,omitempty"`
	Seq             int          `json:"seq"`
}

type PiSettingsPayload struct {
	File                 string   `json:"file"`
	DefaultProvider      string   `json:"defaultProvider"`
	DefaultModel         string   `json:"defaultModel"`
	DefaultThinkingLevel string   `json:"defaultThinkingLevel"`
	SteeringMode         string   `json:"steeringMode"`
	FollowUpMode         string   `json:"followUpMode"`
	Transport            string   `json:"transport"`
	HTTPProxy            string   `json:"httpProxy"`
	ShellPath            string   `json:"shellPath"`
	ShellCommandPrefix   string   `json:"shellCommandPrefix"`
	DefaultTools         []string `json:"defaultTools"`
	ProjectTools         []string `json:"projectTools"`
	Overridden           []string `json:"overridden"`
	HideThinkingBlock    bool     `json:"hideThinkingBlock"`
	CacheWarming         string   `json:"cacheWarming"`
	HTTPIdleTimeoutMs    any      `json:"httpIdleTimeoutMs"`
	Retry                struct {
		Enabled    bool `json:"enabled"`
		MaxRetries int  `json:"maxRetries"`
	} `json:"retry"`
	ThinkingBudgets struct {
		Minimal *int `json:"minimal"`
		Low     *int `json:"low"`
		Medium  *int `json:"medium"`
		High    *int `json:"high"`
	} `json:"thinkingBudgets"`
	Codemode struct {
		Mode         string `json:"mode"`
		InlineBudget int    `json:"inlineBudget"`
	} `json:"codemode"`
	Compaction struct {
		Enabled          bool `json:"enabled"`
		ReserveTokens    int  `json:"reserveTokens"`
		KeepRecentTokens int  `json:"keepRecentTokens"`
	} `json:"compaction"`
	Images struct {
		AutoResize  bool `json:"autoResize"`
		BlockImages bool `json:"blockImages"`
	} `json:"images"`
}

type McpServerItem struct {
	Name      string         `json:"name"`
	Transport string         `json:"transport"`
	Enabled   bool           `json:"enabled"`
	Exposure  string         `json:"exposure"`
	Override  bool           `json:"override"`
	Config    map[string]any `json:"config,omitempty"`
}

type McpInvalidEntry struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

type McpScopePayload struct {
	File      string            `json:"file"`
	Servers   []McpServerItem   `json:"servers"`
	Inherited []McpServerItem   `json:"inherited"`
	Invalid   []McpInvalidEntry `json:"invalid"`
}

type McpToolAnnotations struct {
	Title           string `json:"title,omitempty"`
	ReadOnlyHint    *bool  `json:"readOnlyHint,omitempty"`
	DestructiveHint *bool  `json:"destructiveHint,omitempty"`
	IdempotentHint  *bool  `json:"idempotentHint,omitempty"`
	OpenWorldHint   *bool  `json:"openWorldHint,omitempty"`
}

type McpToolItem struct {
	Name        string              `json:"name"`
	Title       string              `json:"title,omitempty"`
	Description string              `json:"description,omitempty"`
	Annotations *McpToolAnnotations `json:"annotations,omitempty"`
}

type McpProbeItem struct {
	Status string        `json:"status"`
	Error  string        `json:"error,omitempty"`
	Tools  []McpToolItem `json:"tools"`
}

type McpProbePayload struct {
	Probes map[string]McpProbeItem `json:"probes"`
	Note   string                  `json:"note,omitempty"`
}

type ExtensionSettingOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type ExtensionSettingField struct {
	Key         string                   `json:"key"`
	Type        string                   `json:"type"`
	Title       string                   `json:"title"`
	Description string                   `json:"description,omitempty"`
	Default     any                      `json:"default,omitempty"`
	Options     []ExtensionSettingOption `json:"options,omitempty"`
	Placeholder string                   `json:"placeholder,omitempty"`
}

type ExtensionItem struct {
	Path         string                `json:"path"`
	Name         string                `json:"name"`
	DisplayName  string                `json:"displayName,omitempty"`
	Description  string                `json:"description,omitempty"`
	Source       string                `json:"source"`
	Origin       string                `json:"origin,omitempty"`
	Core         bool                  `json:"core,omitempty"`
	Experimental bool                  `json:"experimental,omitempty"`
	PiEnabled    *bool                 `json:"piEnabled,omitempty"`
	Enabled      bool                  `json:"enabled"`
	Loaded       bool                  `json:"loaded,omitempty"`
	Configurable bool                  `json:"configurable,omitempty"`
	Tools        []string              `json:"tools,omitempty"`
	Commands     []string              `json:"commands,omitempty"`
	Error        string                `json:"error,omitempty"`
	Diagnostics  []ExtensionDiagnostic `json:"diagnostics,omitempty"`
}

type ExtensionScopePayload struct {
	PiggyDir string          `json:"piggyDir"`
	PiDir    string          `json:"piDir"`
	Piggy    []ExtensionItem `json:"piggy"`
	Pi       []ExtensionItem `json:"pi"`
}

type ExtensionCapability struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ExtensionOverviewHighlight struct {
	Kicker      string `json:"kicker,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type ExtensionOverviewNode struct {
	ID       string `json:"id"`
	Col      int    `json:"col"`
	Row      int    `json:"row"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Badge    string `json:"badge,omitempty"`
	Tone     string `json:"tone,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

type ExtensionOverviewEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Label  string `json:"label,omitempty"`
	Tone   string `json:"tone,omitempty"`
	Dashed bool   `json:"dashed,omitempty"`
}

type ExtensionOverviewPreviewLine struct {
	Text     string `json:"text"`
	Meta     string `json:"meta,omitempty"`
	Tone     string `json:"tone,omitempty"`
	Selected bool   `json:"selected,omitempty"`
}

type ExtensionOverviewPreview struct {
	Kind       string                         `json:"kind,omitempty"`
	Header     string                         `json:"header,omitempty"`
	Badge      string                         `json:"badge,omitempty"`
	BadgeTone  string                         `json:"badgeTone,omitempty"`
	Lines      []ExtensionOverviewPreviewLine `json:"lines,omitempty"`
	ActionHint string                         `json:"actionHint,omitempty"`
}

type ExtensionOverviewStep struct {
	ID          string                    `json:"id"`
	Label       string                    `json:"label"`
	Title       string                    `json:"title"`
	Description string                    `json:"description"`
	ActiveNodes []string                  `json:"activeNodes,omitempty"`
	ActiveEdges []int                     `json:"activeEdges,omitempty"`
	Preview     *ExtensionOverviewPreview `json:"preview,omitempty"`
}

type ExtensionOverviewSandboxOption struct {
	ID           string                         `json:"id"`
	Label        string                         `json:"label"`
	Description  string                         `json:"description,omitempty"`
	ResultTitle  string                         `json:"resultTitle,omitempty"`
	ResultText   string                         `json:"resultText,omitempty"`
	ResultTone   string                         `json:"resultTone,omitempty"`
	PreviewLines []ExtensionOverviewPreviewLine `json:"previewLines,omitempty"`
}

type ExtensionOverviewSandbox struct {
	Kind              string                           `json:"kind"`
	Prompt            string                           `json:"prompt,omitempty"`
	Header            string                           `json:"header,omitempty"`
	Options           []ExtensionOverviewSandboxOption `json:"options,omitempty"`
	AllowCustom       bool                             `json:"allowCustom,omitempty"`
	CustomPlaceholder string                           `json:"customPlaceholder,omitempty"`
}

type ExtensionOverviewInteractive struct {
	Kind    string                    `json:"kind"`
	Nodes   []ExtensionOverviewNode   `json:"nodes,omitempty"`
	Edges   []ExtensionOverviewEdge   `json:"edges,omitempty"`
	Steps   []ExtensionOverviewStep   `json:"steps,omitempty"`
	Sandbox *ExtensionOverviewSandbox `json:"sandbox,omitempty"`
}

type ExtensionOverviewArchitecture struct {
	Title   string `json:"title,omitempty"`
	Caption string `json:"caption,omitempty"`
	Mermaid string `json:"mermaid"`
}

type ExtensionOverview struct {
	Summary      string                         `json:"summary,omitempty"`
	Interactive  *ExtensionOverviewInteractive  `json:"interactive,omitempty"`
	Architecture *ExtensionOverviewArchitecture `json:"architecture,omitempty"`
	Highlights   []ExtensionOverviewHighlight   `json:"highlights,omitempty"`
}

type ExtensionDetailPayload struct {
	Readme          string                  `json:"readme"`
	Overview        *ExtensionOverview      `json:"overview,omitempty"`
	Loaded          bool                    `json:"loaded"`
	Tools           []ExtensionCapability   `json:"tools"`
	Commands        []ExtensionCapability   `json:"commands"`
	Error           string                  `json:"error,omitempty"`
	Diagnostics     []ExtensionDiagnostic   `json:"diagnostics,omitempty"`
	Settings        []ExtensionSettingField `json:"settings,omitempty"`
	Config          map[string]any          `json:"config,omitempty"`
	InheritedConfig map[string]any          `json:"inheritedConfig,omitempty"`
	Overridden      []string                `json:"overridden,omitempty"`
	ConfigFile      string                  `json:"configFile,omitempty"`
}

type ExtensionConfigPatchPayload struct {
	OK              bool           `json:"ok"`
	Config          map[string]any `json:"config,omitempty"`
	InheritedConfig map[string]any `json:"inheritedConfig,omitempty"`
	Overridden      []string       `json:"overridden,omitempty"`
	ConfigFile      string         `json:"configFile,omitempty"`
}

type SkillItem struct {
	Name                   string `json:"name"`
	Description            string `json:"description"`
	FilePath               string `json:"filePath"`
	Enabled                bool   `json:"enabled"`
	DisableModelInvocation bool   `json:"disableModelInvocation"`
}

type SkillFilePayload struct {
	Raw   string   `json:"raw"`
	Files []string `json:"files"`
}

type DiagnosticItem struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Name    string `json:"name,omitempty"`
	Message string `json:"message"`
}

type SkillScopePayload struct {
	Roots               []string         `json:"roots"`
	Skills              []SkillItem      `json:"skills"`
	Inherited           []SkillItem      `json:"inherited"`
	Diagnostics         []DiagnosticItem `json:"diagnostics"`
	EnableSkillCommands bool             `json:"enableSkillCommands"`
}

type PromptTemplateItem struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ArgumentHint string `json:"argumentHint,omitempty"`
	FilePath     string `json:"filePath"`
	Enabled      bool   `json:"enabled"`
}

type PromptFilePayload struct {
	Raw string `json:"raw"`
}

type PromptCreatePayload struct {
	FilePath string `json:"filePath"`
}

type PromptScopePayload struct {
	Roots       []string             `json:"roots"`
	Prompts     []PromptTemplateItem `json:"prompts"`
	Inherited   []PromptTemplateItem `json:"inherited"`
	Diagnostics []DiagnosticItem     `json:"diagnostics"`
}

type ProjectInstructionFile struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Path    string `json:"path"`
	Exists  bool   `json:"exists"`
	Content string `json:"content"`
}

type ProjectInstructionsPayload struct {
	Files []ProjectInstructionFile `json:"files"`
}
