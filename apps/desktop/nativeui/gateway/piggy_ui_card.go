package gateway

type PiggyUIKvItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Tone  string `json:"tone,omitempty"`
}

type PiggyUIDiffFile struct {
	Path string `json:"path"`
	Add  int    `json:"add"`
	Del  int    `json:"del"`
}

type PiggyUITurnArtifact struct {
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Target string `json:"target"`
}

type PiggyUICard struct {
	Version   int                   `json:"version"`
	Kind      string                `json:"kind"`
	Title     string                `json:"title"`
	Badge     string                `json:"badge,omitempty"`
	Tone      string                `json:"tone,omitempty"`
	Items     []PiggyUIKvItem       `json:"items,omitempty"`
	Files     []PiggyUIDiffFile     `json:"files,omitempty"`
	Artifacts []PiggyUITurnArtifact `json:"artifacts,omitempty"`
	Body      string                `json:"body,omitempty"`
	Detail    string                `json:"detail,omitempty"`
}
