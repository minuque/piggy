package gateway

type ProviderModelItem struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Reasoning     bool   `json:"reasoning"`
	ContextWindow int    `json:"contextWindow"`
	Enabled       bool   `json:"enabled"`
}

type ProviderItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	BaseURL string `json:"baseUrl,omitempty"`
	API     string `json:"api,omitempty"`
	Status  struct {
		Configured bool    `json:"configured"`
		Source     *string `json:"source"`
		Hint       *string `json:"hint"`
	} `json:"status"`
	Models []ProviderModelItem `json:"models"`
}

type ProviderListPayload struct {
	Providers    []ProviderItem    `json:"providers"`
	DefaultModel *DefaultModelView `json:"defaultModel"`
}

type ProviderTestPayload struct {
	OK        bool   `json:"ok"`
	LatencyMs int    `json:"latencyMs,omitempty"`
	Message   string `json:"message,omitempty"`
}

type PiSettingsPayload struct {
	File                 string   `json:"file"`
	DefaultProvider      string   `json:"defaultProvider"`
	DefaultModel         string   `json:"defaultModel"`
	DefaultThinkingLevel string   `json:"defaultThinkingLevel"`
	SteeringMode         string   `json:"steeringMode"`
	Transport            string   `json:"transport"`
	HTTPProxy            string   `json:"httpProxy"`
	ShellPath            string   `json:"shellPath"`
	ShellCommandPrefix   string   `json:"shellCommandPrefix"`
	DefaultTools         []string `json:"defaultTools"`
	ProjectTools         []string `json:"projectTools"`
	Overridden           []string `json:"overridden"`
	HideThinkingBlock    bool     `json:"hideThinkingBlock"`
	Compaction           struct {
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
	Name      string `json:"name"`
	Transport string `json:"transport"`
	Enabled   bool   `json:"enabled"`
	Exposure  string `json:"exposure"`
}

type McpScopePayload struct {
	File      string          `json:"file"`
	Servers   []McpServerItem `json:"servers"`
	Inherited []McpServerItem `json:"inherited"`
}

type McpProbeItem struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Tools  []struct {
		Name string `json:"name"`
	} `json:"tools"`
}

type McpProbePayload struct {
	Probes map[string]McpProbeItem `json:"probes"`
}

type ExtensionItem struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Source    string `json:"source"`
	Scope     string `json:"scope"`
	PiEnabled bool   `json:"piEnabled"`
	Enabled   bool   `json:"enabled"`
}

type ExtensionScopePayload struct {
	Builtin    []ExtensionItem `json:"builtin"`
	Extensions []ExtensionItem `json:"extensions"`
	Inherited  []ExtensionItem `json:"inherited"`
}

type SkillItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	FilePath    string `json:"filePath"`
	Enabled     bool   `json:"enabled"`
}

type DiagnosticItem struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Name    string `json:"name,omitempty"`
	Message string `json:"message"`
}

type SkillScopePayload struct {
	Skills              []SkillItem      `json:"skills"`
	Inherited           []SkillItem      `json:"inherited"`
	Diagnostics         []DiagnosticItem `json:"diagnostics"`
	EnableSkillCommands bool             `json:"enableSkillCommands"`
}

type PromptTemplateItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	FilePath    string `json:"filePath"`
	Enabled     bool   `json:"enabled"`
}

type PromptScopePayload struct {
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
