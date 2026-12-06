package nativeui

import "encoding/json"

const (
	ProtocolVersion = 1
	WebSocketPath   = "/api/v1/pi"
	AskToolName     = "ask_user_question"
)

type ModelRef struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

type ModelMetadata struct {
	Provider                string   `json:"provider"`
	ID                      string   `json:"id"`
	Name                    string   `json:"name,omitempty"`
	API                     string   `json:"api,omitempty"`
	ContextWindow           int      `json:"contextWindow,omitempty"`
	MaxTokens               int      `json:"maxTokens,omitempty"`
	Reasoning               bool     `json:"reasoning,omitempty"`
	SupportedThinkingLevels []string `json:"supportedThinkingLevels,omitempty"`
	Authenticated           bool     `json:"authenticated,omitempty"`
}

type DefaultModelView struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

type WorkspaceGit struct {
	Branch   string `json:"branch"`
	Detached bool   `json:"detached"`
	Worktree bool   `json:"worktree"`
}

type SessionMetadata struct {
	ID              string `json:"id"`
	CreatedAt       int64  `json:"createdAt"`
	UpdatedAt       int64  `json:"updatedAt,omitempty"`
	ParentSessionID string `json:"parentSessionId,omitempty"`
	SessionName     string `json:"sessionName,omitempty"`
	Cwd             string `json:"cwd,omitempty"`
	AwaitingAnswer  bool   `json:"awaitingAnswer,omitempty"`
}

type SessionCard struct {
	ID           string    `json:"id"`
	MessageCount int       `json:"messageCount"`
	Model        *ModelRef `json:"model,omitempty"`
	FirstMessage string    `json:"firstMessage,omitempty"`
}

type SessionActivity struct {
	Kind         string `json:"kind"`
	Attempt      int    `json:"attempt,omitempty"`
	MaxAttempts  int    `json:"maxAttempts,omitempty"`
	RetryAt      int64  `json:"retryAt,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
	Reason       string `json:"reason,omitempty"`
}

type ContentPart struct {
	Type       string          `json:"type"`
	Text       string          `json:"text,omitempty"`
	Thinking   string          `json:"thinking,omitempty"`
	Redacted   bool            `json:"redacted,omitempty"`
	Data       string          `json:"data,omitempty"`
	MimeType   string          `json:"mimeType,omitempty"`
	ToolCallID string          `json:"toolCallId,omitempty"`
	ToolName   string          `json:"toolName,omitempty"`
	Input      json.RawMessage `json:"input,omitempty"`
}

type UsageCost struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead"`
	CacheWrite float64 `json:"cacheWrite"`
	Total      float64 `json:"total"`
}

type Usage struct {
	Input       int       `json:"input"`
	Output      int       `json:"output"`
	CacheRead   int       `json:"cacheRead"`
	CacheWrite  int       `json:"cacheWrite"`
	Reasoning   int       `json:"reasoning,omitempty"`
	TotalTokens int       `json:"totalTokens"`
	Cost        UsageCost `json:"cost"`
}

type SystemEvent struct {
	Kind          string          `json:"kind"`
	Model         *ModelRef       `json:"model,omitempty"`
	Previous      json.RawMessage `json:"previous,omitempty"`
	ThinkingLevel string          `json:"thinkingLevel,omitempty"`
	TokensBefore  int             `json:"tokensBefore,omitempty"`
	Summary       string          `json:"summary,omitempty"`
	CustomType    string          `json:"customType,omitempty"`
	Content       []ContentPart   `json:"content,omitempty"`
	ErrorMessage  string          `json:"errorMessage,omitempty"`
	Level         string          `json:"level,omitempty"`
	Message       string          `json:"message,omitempty"`
}

type TaskInfo struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Command string `json:"command,omitempty"`
	Label   string `json:"label,omitempty"`
}

type TranscriptItem struct {
	ID            string          `json:"id"`
	Role          string          `json:"role"`
	Content       []ContentPart   `json:"content,omitempty"`
	Model         *ModelRef       `json:"model,omitempty"`
	ResponseModel string          `json:"responseModel,omitempty"`
	Usage         *Usage          `json:"usage,omitempty"`
	Status        string          `json:"status,omitempty"`
	StopReason    string          `json:"stopReason,omitempty"`
	ErrorMessage  string          `json:"errorMessage,omitempty"`
	ToolCallID    string          `json:"toolCallId,omitempty"`
	ToolName      string          `json:"toolName,omitempty"`
	Input         json.RawMessage `json:"input,omitempty"`
	Details       json.RawMessage `json:"details,omitempty"`
	IsError       bool            `json:"isError,omitempty"`
	Truncated     bool            `json:"truncated,omitempty"`
	Task          *TaskInfo       `json:"task,omitempty"`
	Event         *SystemEvent    `json:"event,omitempty"`
	Timestamp     int64           `json:"timestamp"`
}

type SessionSnapshot struct {
	ID               string           `json:"id"`
	Name             string           `json:"name,omitempty"`
	Cwd              string           `json:"cwd"`
	CreatedAt        int64            `json:"createdAt"`
	UpdatedAt        int64            `json:"updatedAt"`
	Phase            string           `json:"phase"`
	Activity         *SessionActivity `json:"activity,omitempty"`
	Model            ModelRef         `json:"model"`
	ThinkingLevel    string           `json:"thinkingLevel"`
	Attached         bool             `json:"attached"`
	Locked           bool             `json:"locked"`
	Revision         int              `json:"revision"`
	Transcript       []TranscriptItem `json:"transcript"`
	QueuedSteer      []TranscriptItem `json:"queuedSteer"`
	QueuedSteerCount int              `json:"queuedSteerCount"`
	Tasks            []TaskInfo       `json:"tasks"`
	Notices          []TranscriptItem `json:"notices"`
}

type ServerSnapshot struct {
	ServerID        string                  `json:"serverId"`
	ProtocolVersion int                     `json:"protocolVersion"`
	Revision        int                     `json:"revision"`
	Sessions        []SessionMetadata       `json:"sessions"`
	Models          []ModelMetadata         `json:"models"`
	DefaultModel    *DefaultModelView       `json:"defaultModel"`
	WorkspaceGit    map[string]WorkspaceGit `json:"workspaceGit"`
}

type TranscriptProgress struct {
	Type         string          `json:"type"`
	Item         *TranscriptItem `json:"item,omitempty"`
	MessageID    string          `json:"messageId,omitempty"`
	ContentIndex int             `json:"contentIndex,omitempty"`
	Kind         string          `json:"kind,omitempty"`
	Delta        string          `json:"delta,omitempty"`
	Replaces     string          `json:"replaces,omitempty"`
}

type ExtensionUIRequest struct {
	ID              string   `json:"id"`
	Method          string   `json:"method"`
	Title           string   `json:"title,omitempty"`
	Options         []string `json:"options,omitempty"`
	Message         string   `json:"message,omitempty"`
	Placeholder     string   `json:"placeholder,omitempty"`
	Prefill         string   `json:"prefill,omitempty"`
	Timeout         int      `json:"timeout,omitempty"`
	NotifyType      string   `json:"notifyType,omitempty"`
	StatusKey       string   `json:"statusKey,omitempty"`
	StatusText      *string  `json:"statusText,omitempty"`
	WidgetKey       string   `json:"widgetKey,omitempty"`
	WidgetLines     []string `json:"widgetLines,omitempty"`
	WidgetPlacement string   `json:"widgetPlacement,omitempty"`
	Text            string   `json:"text,omitempty"`
}

type ExtensionUIResponse struct {
	ID        string  `json:"id"`
	Value     *string `json:"value,omitempty"`
	Confirmed *bool   `json:"confirmed,omitempty"`
	Cancelled bool    `json:"cancelled,omitempty"`
}

type AskAnswer struct {
	QuestionIndex int      `json:"questionIndex"`
	Question      string   `json:"question"`
	Kind          string   `json:"kind"`
	Answer        *string  `json:"answer"`
	Selected      []string `json:"selected,omitempty"`
}

type ProtocolError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ServerEvent struct {
	Type        string                   `json:"type"`
	Snapshot    json.RawMessage          `json:"snapshot,omitempty"`
	SessionID   string                   `json:"sessionId,omitempty"`
	Progress    *TranscriptProgress      `json:"progress,omitempty"`
	Request     *ExtensionUIRequest      `json:"request,omitempty"`
	Changes     map[string]*WorkspaceGit `json:"changes,omitempty"`
	Archives    map[string]int64         `json:"archives,omitempty"`
	Preferences map[string]any           `json:"preferences,omitempty"`
}

type CommandResult struct {
	Command   string            `json:"command"`
	SessionID string            `json:"sessionId,omitempty"`
	Sessions  []SessionMetadata `json:"sessions,omitempty"`
	Session   *SessionSnapshot  `json:"session,omitempty"`
}

type ServerMessage struct {
	Type     string          `json:"type"`
	ID       string          `json:"id,omitempty"`
	OK       bool            `json:"ok,omitempty"`
	Snapshot *ServerSnapshot `json:"snapshot,omitempty"`
	Result   *CommandResult  `json:"result,omitempty"`
	Error    *ProtocolError  `json:"error,omitempty"`
	Event    *ServerEvent    `json:"event,omitempty"`
}

type SessionCardsResponse struct {
	Cards []SessionCard `json:"cards"`
}

type TranscriptPageResponse struct {
	Unchanged    bool             `json:"unchanged,omitempty"`
	Items        []TranscriptItem `json:"items,omitempty"`
	Append       []TranscriptItem `json:"append,omitempty"`
	HasMore      bool             `json:"hasMore,omitempty"`
	Version      string           `json:"version,omitempty"`
	ExternalTurn bool             `json:"externalTurn,omitempty"`
}

type ContextUsageEstimate struct {
	Used         int `json:"used"`
	Window       int `json:"window"`
	McpToolCount int `json:"mcpToolCount"`
}

type ContextUsageResponse struct {
	Usage *ContextUsageEstimate `json:"usage"`
}

type FileSearchEntry struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

type FileSearchResponse struct {
	Entries []FileSearchEntry `json:"entries"`
}

type ComposerCommand struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ArgumentHint string `json:"argumentHint,omitempty"`
}

type WorkspaceCommandsResponse struct {
	Ready   bool              `json:"ready"`
	Skills  []ComposerCommand `json:"skills"`
	Prompts []ComposerCommand `json:"prompts"`
}

type SessionArchivesResponse struct {
	Archives map[string]int64 `json:"archives"`
	Exists   bool             `json:"exists"`
}

type StageAttachmentResponse struct {
	ID string `json:"id"`
}

type GitDiffFile struct {
	Path      string `json:"path"`
	Added     *int   `json:"added"`
	Deleted   *int   `json:"deleted"`
	Untracked bool   `json:"untracked"`
}

type GitDiff struct {
	Branch string        `json:"branch"`
	Base   *string       `json:"base"`
	Ahead  int           `json:"ahead"`
	Behind int           `json:"behind"`
	Files  []GitDiffFile `json:"files"`
}

type GitDiffResponse struct {
	Diff *GitDiff `json:"diff"`
}

type DirectoryEntry struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type DirectoryListResponse struct {
	Entries []DirectoryEntry `json:"entries"`
}

type FileTextResponse struct {
	Content  string `json:"content,omitempty"`
	Size     int64  `json:"size"`
	Binary   bool   `json:"binary"`
	TooLarge bool   `json:"tooLarge"`
}

type ContentSearchMatch struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type ContentSearchResponse struct {
	Matches   []ContentSearchMatch `json:"matches"`
	Truncated bool                 `json:"truncated"`
}
