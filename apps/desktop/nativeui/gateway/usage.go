package gateway

type UsageTotals struct {
	Requests               int   `json:"requests"`
	Answered               int   `json:"answered"`
	Failed                 int   `json:"failed"`
	Canceled               int   `json:"canceled"`
	Sessions               int   `json:"sessions"`
	Turns                  int   `json:"turns"`
	ActiveSeconds          int   `json:"activeSeconds"`
	ActiveDays             int   `json:"activeDays"`
	StreakDays             int   `json:"streakDays"`
	InputTokens            int64 `json:"inputTokens"`
	OutputTokens           int64 `json:"outputTokens"`
	CacheReadTokens        int64 `json:"cacheReadTokens"`
	CacheWriteTokens       int64 `json:"cacheWriteTokens"`
	CacheWrite1hTokens     int64 `json:"cacheWrite1hTokens"`
	ReasoningTokens        int64 `json:"reasoningTokens"`
	TotalTokens            int64 `json:"totalTokens"`
	CacheKnownPromptTokens int64 `json:"cacheKnownPromptTokens"`
	CacheKnownReadTokens   int64 `json:"cacheKnownReadTokens"`
	BilledMicroUsd         int64 `json:"billedMicroUsd"`
	EquivMicroUsd          int64 `json:"equivMicroUsd"`
	UnpricedRequests       int   `json:"unpricedRequests"`
	MedianTps              *int  `json:"medianTps,omitempty"`
}

type UsageBucket struct {
	Key              string `json:"key"`
	Label            string `json:"label"`
	Requests         int    `json:"requests"`
	InputTokens      int64  `json:"inputTokens"`
	OutputTokens     int64  `json:"outputTokens"`
	CacheReadTokens  int64  `json:"cacheReadTokens"`
	CacheWriteTokens int64  `json:"cacheWriteTokens"`
	ReasoningTokens  int64  `json:"reasoningTokens"`
	BilledMicroUsd   int64  `json:"billedMicroUsd"`
	EquivMicroUsd    int64  `json:"equivMicroUsd"`
}

type UsageHeatDay struct {
	Date           string `json:"date"`
	Tokens         int64  `json:"tokens"`
	Requests       int    `json:"requests"`
	BilledMicroUsd int64  `json:"billedMicroUsd"`
	EquivMicroUsd  int64  `json:"equivMicroUsd"`
	Level          int    `json:"level"`
}

type UsageGroupRow struct {
	Key                    string `json:"key"`
	Label                  string `json:"label"`
	Sublabel               string `json:"sublabel,omitempty"`
	Provider               string `json:"provider,omitempty"`
	CostSource             string `json:"costSource,omitempty"`
	Requests               int    `json:"requests"`
	Sessions               int    `json:"sessions"`
	ActiveSeconds          int    `json:"activeSeconds"`
	InputTokens            int64  `json:"inputTokens"`
	OutputTokens           int64  `json:"outputTokens"`
	CacheReadTokens        int64  `json:"cacheReadTokens"`
	CacheWriteTokens       int64  `json:"cacheWriteTokens"`
	ReasoningTokens        int64  `json:"reasoningTokens"`
	TotalTokens            int64  `json:"totalTokens"`
	CacheKnownPromptTokens int64  `json:"cacheKnownPromptTokens"`
	CacheKnownReadTokens   int64  `json:"cacheKnownReadTokens"`
	BilledMicroUsd         int64  `json:"billedMicroUsd"`
	EquivMicroUsd          int64  `json:"equivMicroUsd"`
	MedianTps              *int   `json:"medianTps,omitempty"`
}

type UsageSessionRow struct {
	SessionID        string `json:"sessionId"`
	Title            string `json:"title"`
	ProjectCwd       string `json:"projectCwd"`
	ProjectName      string `json:"projectName"`
	PrimaryModel     string `json:"primaryModel"`
	PrimaryProvider  string `json:"primaryProvider"`
	CostSource       string `json:"costSource"`
	Turns            int    `json:"turns"`
	Requests         int    `json:"requests"`
	SubagentRequests int    `json:"subagentRequests"`
	InputTokens      int64  `json:"inputTokens"`
	OutputTokens     int64  `json:"outputTokens"`
	CacheReadTokens  int64  `json:"cacheReadTokens"`
	CacheWriteTokens int64  `json:"cacheWriteTokens"`
	TotalTokens      int64  `json:"totalTokens"`
	BilledMicroUsd   int64  `json:"billedMicroUsd"`
	EquivMicroUsd    int64  `json:"equivMicroUsd"`
	LastActivityAt   int64  `json:"lastActivityAt"`
}

type UsageFilterOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type UsageModelPriceOverride struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead,omitempty"`
	CacheWrite float64 `json:"cacheWrite,omitempty"`
	Free       bool    `json:"free,omitempty"`
}

type UsageBalanceConfig struct {
	URL          string `json:"url"`
	Path         string `json:"path"`
	Currency     string `json:"currency,omitempty"`
	HeaderName   string `json:"headerName,omitempty"`
	HeaderPrefix string `json:"headerPrefix,omitempty"`
}

type UsageSettingsView struct {
	Currency           string                             `json:"currency"`
	CnyRate            float64                            `json:"cnyRate"`
	Models             map[string]UsageModelPriceOverride `json:"models"`
	BalanceConfigs     map[string]UsageBalanceConfig      `json:"balanceConfigs"`
	ModelsDevUpdatedAt *int64                             `json:"modelsDevUpdatedAt,omitempty"`
}

type UsageQuotaWindow struct {
	ID               string  `json:"id"`
	Label            string  `json:"label"`
	UsedPercent      float64 `json:"usedPercent"`
	RemainingPercent float64 `json:"remainingPercent"`
	ResetsAt         *int64  `json:"resetsAt,omitempty"`
	Display          string  `json:"display,omitempty"`
	Source           string  `json:"source"`
}

type UsageBalanceView struct {
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Display   string  `json:"display,omitempty"`
	UpdatedAt int64   `json:"updatedAt"`
}

type UsageProviderQuota struct {
	Provider     string             `json:"provider"`
	Label        string             `json:"label"`
	Kind         string             `json:"kind"`
	Windows      []UsageQuotaWindow `json:"windows"`
	Balance      *UsageBalanceView  `json:"balance,omitempty"`
	Status       string             `json:"status"`
	UpdatedAt    int64              `json:"updatedAt"`
	RetryAfterMs *int64             `json:"retryAfterMs,omitempty"`
	Refreshable  bool               `json:"refreshable,omitempty"`
	Error        string             `json:"error,omitempty"`
}

type UsageQuotasResponse struct {
	UpdatedAt int64                `json:"updatedAt"`
	Quotas    []UsageProviderQuota `json:"quotas"`
}

type UsageSummaryResponse struct {
	Stamp              string                             `json:"stamp"`
	Range              string                             `json:"range"`
	BucketUnit         string                             `json:"bucketUnit"`
	CostMode           string                             `json:"costMode"`
	Currency           string                             `json:"currency"`
	CnyRate            float64                            `json:"cnyRate"`
	PriceOverrides     map[string]UsageModelPriceOverride `json:"priceOverrides,omitempty"`
	ModelsDevUpdatedAt *int64                             `json:"modelsDevUpdatedAt,omitempty"`
	Totals             UsageTotals                        `json:"totals"`
	Series             []UsageBucket                      `json:"series"`
	Heatmap            []UsageHeatDay                     `json:"heatmap"`
	ByModel            []UsageGroupRow                    `json:"byModel"`
	ByProject          []UsageGroupRow                    `json:"byProject"`
	ByProvider         []UsageGroupRow                    `json:"byProvider"`
	TopSessions        []UsageSessionRow                  `json:"topSessions"`
	Projects           []UsageFilterOption                `json:"projects"`
	Providers          []UsageFilterOption                `json:"providers"`
	UnpricedModels     []string                           `json:"unpricedModels"`
}

type UserUsageView struct {
	Range        string `json:"range"`
	ChartKind    string `json:"chartKind"`
	ChartMetric  string `json:"chartMetric"`
	HeatmapMode  string `json:"heatmapMode"`
	BreakdownTab string `json:"breakdownTab"`
	QuotaMode    string `json:"quotaMode"`
}
