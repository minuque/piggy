package gateway

import "encoding/json"

type ServerEvent struct {
	Type         string                   `json:"type"`
	Snapshot     json.RawMessage          `json:"snapshot,omitempty"`
	SessionID    string                   `json:"sessionId,omitempty"`
	Session      *SessionMetadata         `json:"session,omitempty"`
	Progress     *TranscriptProgress      `json:"progress,omitempty"`
	Request      *ExtensionUIRequest      `json:"request,omitempty"`
	Extension    string                   `json:"extension,omitempty"`
	Event        string                   `json:"event,omitempty"`
	Error        string                   `json:"error,omitempty"`
	Changes      map[string]*WorkspaceGit `json:"changes,omitempty"`
	Archives     map[string]int64         `json:"archives,omitempty"`
	Preferences  *UserPreferences         `json:"preferences,omitempty"`
	Keybindings  *KeybindingsView         `json:"keybindings,omitempty"`
	Page         *TranscriptPageResponse  `json:"page,omitempty"`
	RunningSince int64                    `json:"runningSince,omitempty"`
	Interrupted  bool                     `json:"interrupted,omitempty"`
	Restored     *RestoredDraft           `json:"restored,omitempty"`
	ElementCount int                      `json:"elementCount,omitempty"`
	Exists       bool                     `json:"exists,omitempty"`
	Rev          string                   `json:"rev,omitempty"`
	UpdatedAt    int64                    `json:"updatedAt,omitempty"`
}
