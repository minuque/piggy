package gateway

type ContextUsageTokens struct {
	Input      int     `json:"input"`
	Output     int     `json:"output"`
	CacheRead  int     `json:"cacheRead"`
	CacheWrite int     `json:"cacheWrite"`
	Total      int     `json:"total"`
	Cost       float64 `json:"cost"`
}

type ContextUsageSegments struct {
	SystemPrompt int `json:"systemPrompt"`
	Memory       int `json:"memory"`
	Skills       int `json:"skills"`
	Tools        int `json:"tools"`
	McpTools     int `json:"mcpTools"`
	ToolResults  int `json:"toolResults"`
	Summary      int `json:"summary"`
	Conversation int `json:"conversation"`
	Idle         int `json:"idle"`
}

type ContextCompaction struct {
	TokensBefore int `json:"tokensBefore"`
}

type ContextResponse struct {
	Input      int  `json:"input"`
	Output     int  `json:"output"`
	CacheRead  int  `json:"cacheRead"`
	CacheWrite int  `json:"cacheWrite"`
	DurationMs *int `json:"durationMs,omitempty"`
	TtftMs     *int `json:"ttftMs,omitempty"`
}

type ContextPreviewItem struct {
	Bucket       string `json:"bucket"`
	Kind         string `json:"kind"`
	Label        string `json:"label,omitempty"`
	Subtitle     string `json:"subtitle,omitempty"`
	Source       string `json:"source,omitempty"`
	SourceDetail string `json:"sourceDetail,omitempty"`
	Tokens       int    `json:"tokens"`
	Exact        bool   `json:"exact,omitempty"`
	Request      int    `json:"request"`
	Content      string `json:"content"`
	Omitted      int    `json:"omitted,omitempty"`
	Change       string `json:"change,omitempty"`
	Before       string `json:"before,omitempty"`
}

type ContextPreviewRequest struct {
	Tokens   int  `json:"tokens"`
	Measured bool `json:"measured"`
}

type ContextUsagePreview struct {
	Items    []ContextPreviewItem    `json:"items"`
	Requests []ContextPreviewRequest `json:"requests"`
	Removed  []ContextPreviewItem    `json:"removed,omitempty"`
}

type ContextPrevious struct {
	Used    int                  `json:"used"`
	Delta   ContextUsageSegments `json:"delta"`
	Reasons []string             `json:"reasons"`
}

type ContextSessionStats struct {
	Turns int  `json:"turns"`
	Steps int  `json:"steps"`
	Tps   *int `json:"tps,omitempty"`
}

type ContextUsageCounts struct {
	SystemPrompt int `json:"systemPrompt"`
	Memory       int `json:"memory"`
	Skills       int `json:"skills"`
	Tools        int `json:"tools"`
	McpActive    int `json:"mcpActive"`
	McpOnDemand  int `json:"mcpOnDemand"`
	Messages     int `json:"messages"`
}

type ContextUsageEstimate struct {
	Used           int                   `json:"used"`
	Window         int                   `json:"window"`
	ReserveTokens  int                   `json:"reserveTokens"`
	AutoCompact    bool                  `json:"autoCompact"`
	LastCompaction *ContextCompaction    `json:"lastCompaction,omitempty"`
	LastResponse   *ContextResponse      `json:"lastResponse,omitempty"`
	SessionStats   *ContextSessionStats  `json:"sessionStats,omitempty"`
	McpToolCount   int                   `json:"mcpToolCount"`
	Counts         *ContextUsageCounts   `json:"counts,omitempty"`
	Tokens         *ContextUsageTokens   `json:"tokens,omitempty"`
	Segments       *ContextUsageSegments `json:"segments,omitempty"`
	Previous       *ContextPrevious      `json:"previous,omitempty"`
	Preview        *ContextUsagePreview  `json:"preview,omitempty"`
}

type ContextUsageResponse struct {
	Usage   *ContextUsageEstimate `json:"usage"`
	Preview *ContextUsagePreview  `json:"preview,omitempty"`
}
