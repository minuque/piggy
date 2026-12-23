package gateway

import (
	"encoding/json"
	"errors"
)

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
	Provider      string `json:"provider"`
	ID            string `json:"id"`
	ThinkingLevel string `json:"thinkingLevel,omitempty"`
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
	Subagent        bool   `json:"subagent,omitempty"`

	SubagentInfo *SubagentInfo `json:"subagentInfo,omitempty"`

	Ephemeral  bool   `json:"ephemeral,omitempty"`
	ProjectCwd string `json:"projectCwd,omitempty"`

	Dispatcher   bool   `json:"dispatcher,omitempty"`
	DispatchedBy string `json:"dispatchedBy,omitempty"`
}

func (m SessionMetadata) ProjectDir() string {
	if m.Ephemeral {
		return m.ProjectCwd
	}
	return m.Cwd
}

type SubagentInfo struct {
	Name    string    `json:"name"`
	Outcome string    `json:"outcome"`
	Error   string    `json:"error,omitempty"`
	Model   *ModelRef `json:"model,omitempty"`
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
	StartedAt    int64  `json:"startedAt,omitempty"`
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
	Subject       json.RawMessage `json:"subject,omitempty"`
	Content       []ContentPart   `json:"content,omitempty"`
	Card          *PiggyUICard    `json:"card,omitempty"`
	ErrorMessage  string          `json:"errorMessage,omitempty"`
	Level         string          `json:"level,omitempty"`
	Message       string          `json:"message,omitempty"`
	Command       string          `json:"command,omitempty"`
}

type TaskInfo struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind,omitempty"`
	Description string   `json:"description,omitempty"`
	Status      string   `json:"status"`
	StartedAt   int64    `json:"startedAt,omitempty"`
	CompletedAt int64    `json:"completedAt,omitempty"`
	Error       string   `json:"error,omitempty"`
	SessionID   string   `json:"sessionId,omitempty"`
	Prompt      string   `json:"prompt,omitempty"`
	Steps       []string `json:"steps,omitempty"`
	Summary     string   `json:"summary,omitempty"`
	Tokens      int      `json:"tokens,omitempty"`
	Command     string   `json:"command,omitempty"`
	Output      string   `json:"output,omitempty"`
	ExitCode    *int     `json:"exitCode,omitempty"`
	LogPath     string   `json:"logPath,omitempty"`
}

type TranscriptItem struct {
	ID                 string          `json:"id"`
	Role               string          `json:"role"`
	Content            []ContentPart   `json:"content,omitempty"`
	Model              *ModelRef       `json:"model,omitempty"`
	ResponseModel      string          `json:"responseModel,omitempty"`
	Usage              *Usage          `json:"usage,omitempty"`
	Status             string          `json:"status,omitempty"`
	StopReason         string          `json:"stopReason,omitempty"`
	ErrorMessage       string          `json:"errorMessage,omitempty"`
	ToolCallID         string          `json:"toolCallId,omitempty"`
	ToolName           string          `json:"toolName,omitempty"`
	Input              json.RawMessage `json:"input,omitempty"`
	Details            json.RawMessage `json:"details,omitempty"`
	IsError            bool            `json:"isError,omitempty"`
	Truncated          bool            `json:"truncated,omitempty"`
	Command            string          `json:"command,omitempty"`
	Output             string          `json:"output,omitempty"`
	ExitCode           *int            `json:"exitCode,omitempty"`
	Cancelled          bool            `json:"cancelled,omitempty"`
	ExcludeFromContext bool            `json:"excludeFromContext,omitempty"`
	Task               *TaskInfo       `json:"task,omitempty"`
	Event              *SystemEvent    `json:"event,omitempty"`
	Timestamp          int64           `json:"timestamp"`
	CompletedAt        int64           `json:"completedAt,omitempty"`
}

type QueuedAttachment struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
	Size     int    `json:"size"`
}

type QueuedMessage struct {
	ID          string             `json:"id"`
	Kind        string             `json:"kind"`
	Text        string             `json:"text"`
	Attachments []QueuedAttachment `json:"attachments"`
	Held        bool               `json:"held,omitempty"`
}

type RestoredDraft struct {
	Text            string             `json:"text"`
	AttachmentBatch string             `json:"attachmentBatch,omitempty"`
	Attachments     []QueuedAttachment `json:"attachments"`
}

type SessionSnapshot struct {
	ID                 string               `json:"id"`
	Name               string               `json:"name,omitempty"`
	Cwd                string               `json:"cwd"`
	CreatedAt          int64                `json:"createdAt"`
	UpdatedAt          int64                `json:"updatedAt"`
	Phase              string               `json:"phase"`
	Activity           *SessionActivity     `json:"activity,omitempty"`
	Model              ModelRef             `json:"model"`
	ThinkingLevel      string               `json:"thinkingLevel"`
	Attached           bool                 `json:"attached"`
	Locked             bool                 `json:"locked"`
	Revision           int                  `json:"revision"`
	Transcript         []TranscriptItem     `json:"transcript"`
	Queue              []QueuedMessage      `json:"queue"`
	Tasks              []TaskInfo           `json:"tasks"`
	Notices            []TranscriptItem     `json:"notices"`
	Readonly           bool                 `json:"readonly,omitempty"`
	ExtensionsOutdated bool                 `json:"extensionsOutdated,omitempty"`
	ExtensionUI        *ExtensionUISnapshot `json:"extensionUi,omitempty"`
}

type ServerSnapshot struct {
	ServerID        string                  `json:"serverId"`
	ProtocolVersion int                     `json:"protocolVersion"`
	Revision        int                     `json:"revision"`
	Sessions        []SessionMetadata       `json:"sessions"`
	Models          []ModelMetadata         `json:"models"`
	DefaultModel    *DefaultModelView       `json:"defaultModel"`
	ScopedModels    bool                    `json:"scopedModels"`
	WorkspaceGit    map[string]WorkspaceGit `json:"workspaceGit"`
	RunningSessions map[string]int64        `json:"runningSessions,omitempty"`
	Dispatches      []DispatchRecord        `json:"dispatches,omitempty"`
}

type Keybinding struct {
	ID      string `json:"id"`
	Key     string `json:"key"`
	Default string `json:"default"`
}

type KeybindingsView struct {
	File     string       `json:"file"`
	Bindings []Keybinding `json:"bindings"`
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
	ID          string   `json:"id"`
	Method      string   `json:"method"`
	Title       string   `json:"title,omitempty"`
	Options     []string `json:"options,omitempty"`
	Message     string   `json:"message,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Prefill     string   `json:"prefill,omitempty"`
	Timeout     int      `json:"timeout,omitempty"`
	NotifyType  string   `json:"notifyType,omitempty"`
	Text        string   `json:"text,omitempty"`
	Mode        string   `json:"mode,omitempty"`
}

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

type PiggyUICard struct {
	Version int               `json:"version"`
	Kind    string            `json:"kind"`
	Title   string            `json:"title"`
	Badge   string            `json:"badge,omitempty"`
	Tone    string            `json:"tone,omitempty"`
	Items   []PiggyUIKvItem   `json:"items,omitempty"`
	Files   []PiggyUIDiffFile `json:"files,omitempty"`
	Body    string            `json:"body,omitempty"`
	Detail  string            `json:"detail,omitempty"`
}

type ExtensionUIWidget struct {
	Key       string   `json:"key"`
	Lines     []string `json:"lines"`
	Placement string   `json:"placement,omitempty"`
}

type ExtensionUISnapshot struct {
	Title          string               `json:"title,omitempty"`
	WorkingMessage string               `json:"workingMessage,omitempty"`
	Statuses       map[string]string    `json:"statuses"`
	Widgets        []ExtensionUIWidget  `json:"widgets"`
	Dialogs        []ExtensionUIRequest `json:"dialogs"`
}

type ExtensionDiagnostic struct {
	API   string `json:"api"`
	Count int    `json:"count"`
	Note  string `json:"note"`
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

func (e *ProtocolError) Error() string {
	return e.Code + ": " + e.Message
}

const (
	CodeSessionLocked           = "session_locked"
	CodeSessionChangedElsewhere = "session_changed_elsewhere"
)

func HasCode(err error, code string) bool {
	var protocolErr *ProtocolError
	return errors.As(err, &protocolErr) && protocolErr.Code == code
}

type TurnTiming struct {
	UserID    string `json:"userId"`
	StartedAt int64  `json:"startedAt"`
	Outcome   string `json:"outcome"`
	EndedAt   int64  `json:"endedAt,omitempty"`
}

type UserRailLayout struct {
	Closed []string `json:"closed"`
	Hidden []string `json:"hidden"`
}

type ProjectIcon struct {
	Kind    string `json:"kind"`
	Glyph   string `json:"glyph,omitempty"`
	Color   string `json:"color,omitempty"`
	Emoji   string `json:"emoji,omitempty"`
	DataURL string `json:"dataUrl,omitempty"`
}

type UserPreferences struct {
	Theme                string                 `json:"theme"`
	Palette              string                 `json:"palette,omitempty"`
	CodeTheme            string                 `json:"codeTheme,omitempty"`
	UIFont               string                 `json:"uiFont,omitempty"`
	UISize               int                    `json:"uiSize,omitempty"`
	MarkdownFont         string                 `json:"markdownFont,omitempty"`
	MarkdownSize         int                    `json:"markdownSize,omitempty"`
	MarkdownLineHeight   float64                `json:"markdownLineHeight,omitempty"`
	CodeFont             string                 `json:"codeFont,omitempty"`
	CodeSize             int                    `json:"codeSize,omitempty"`
	Contrast             int                    `json:"contrast,omitempty"`
	Locale               string                 `json:"locale,omitempty"`
	ChatMaxWidth         int                    `json:"chatMaxWidth"`
	Notify                bool                   `json:"notify"`
	NotifyComplete        bool                   `json:"notifyComplete"`
	NotifyInput           bool                   `json:"notifyInput"`
	NotifyError           bool                   `json:"notifyError"`
	NotifySound           bool                   `json:"notifySound"`
	NotifyVolume          int                    `json:"notifyVolume"`
	NotifyCompleteSound   string                 `json:"notifyCompleteSound,omitempty"`
	NotifyInputSound      string                 `json:"notifyInputSound,omitempty"`
	NotifyErrorSound      string                 `json:"notifyErrorSound,omitempty"`
	NotifySessionPosition string                 `json:"notifySessionPosition,omitempty"`
	NotifyToastPosition   string                 `json:"notifyToastPosition,omitempty"`
	ComposerRichText     bool                   `json:"composerRichText"`
	Glass                bool                   `json:"glass"`
	UserName             string                 `json:"userName,omitempty"`
	UserAvatar           string                 `json:"userAvatar,omitempty"`
	Onboarded            bool                   `json:"onboarded,omitempty"`
	ClickSound           bool                   `json:"clickSound,omitempty"`
	FavoriteModels       []string               `json:"favoriteModels,omitempty"`
	RailLayout           UserRailLayout         `json:"railLayout,omitempty"`
	SidebarMode          string                 `json:"sidebarMode,omitempty"`
	SidebarWorkingShelf  bool                   `json:"sidebarWorkingShelf"`
	ShowMetrics          bool                   `json:"showMetrics"`
	ProjectIcons         map[string]ProjectIcon `json:"projectIcons,omitempty"`
	PinnedProjects       []string               `json:"pinnedProjects,omitempty"`
	SidebarProjectFilter []string               `json:"sidebarProjectFilter,omitempty"`
}

type PreferencesResponse struct {
	Preferences UserPreferences `json:"preferences"`
	Exists      bool            `json:"exists"`
	File        string          `json:"file,omitempty"`
}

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
	Records      []DispatchRecord         `json:"records,omitempty"`
	Restored     *RestoredDraft           `json:"restored,omitempty"`
	DailyEvent
}

type CommandResult struct {
	Command    string            `json:"command"`
	SessionID  string            `json:"sessionId,omitempty"`
	Sessions   []SessionMetadata `json:"sessions,omitempty"`
	Session    *SessionSnapshot  `json:"session,omitempty"`
	Restored   *RestoredDraft    `json:"restored,omitempty"`
	Tree       *SessionTreeView  `json:"tree,omitempty"`
	EditorText string            `json:"editorText,omitempty"`
	Dispatcher *SessionMetadata  `json:"dispatcher,omitempty"`
	Records    []DispatchRecord  `json:"records,omitempty"`
	Handoff    *WorktreeHandoff  `json:"handoff,omitempty"`
}

type SessionTreeNode struct {
	ID        string `json:"id"`
	ParentID  string `json:"parentId"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`
	Label     string `json:"label,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

type SessionTreeView struct {
	Nodes  []SessionTreeNode `json:"nodes"`
	LeafID string            `json:"leafId"`
}

type ServerMessage struct {
	Type     string          `json:"type"`
	ID       string          `json:"id,omitempty"`
	OK       bool            `json:"ok,omitempty"`
	Snapshot *ServerSnapshot `json:"snapshot,omitempty"`
	Result   *CommandResult  `json:"result,omitempty"`
	Error    *ProtocolError  `json:"error,omitempty"`
	Event    *ServerEvent    `json:"event,omitempty"`
	Call     *HostCall       `json:"call,omitempty"`
}

type SessionCardsResponse struct {
	Cards []SessionCard `json:"cards"`
}

type TranscriptPageResponse struct {
	Unchanged    bool             `json:"unchanged,omitempty"`
	Items        []TranscriptItem `json:"items,omitempty"`
	Append       []TranscriptItem `json:"append,omitempty"`
	Prepend      []TranscriptItem `json:"prepend,omitempty"`
	Start        int              `json:"start,omitempty"`
	Timings      []TurnTiming     `json:"timings,omitempty"`
	HasMore      bool             `json:"hasMore,omitempty"`
	Version      string           `json:"version,omitempty"`
	ExternalTurn bool             `json:"externalTurn,omitempty"`
}

type TranscriptItemResponse struct {
	Item *TranscriptItem `json:"item"`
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
	Ready      bool              `json:"ready"`
	Skills     []ComposerCommand `json:"skills"`
	Prompts    []ComposerCommand `json:"prompts"`
	Extensions []ComposerCommand `json:"extensions"`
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

type GitCommit struct {
	Hash        string `json:"hash"`
	ShortHash   string `json:"shortHash"`
	Subject     string `json:"subject"`
	Body        string `json:"body"`
	Author      string `json:"author"`
	TimestampMs int64  `json:"timestampMs"`
}

type GitCommitsResponse struct {
	Commits []GitCommit `json:"commits"`
	Total   int         `json:"total"`
	Refs    []string    `json:"refs"`
}

type GitFileDiffResponse struct {
	OldContent string `json:"oldContent"`
	NewContent string `json:"newContent"`
	Binary     bool   `json:"binary"`
	TooLarge   bool   `json:"tooLarge"`
}

type DirectoryEntry struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Ignored bool   `json:"ignored,omitempty"`
}

type DirectoryListResponse struct {
	Entries []DirectoryEntry `json:"entries"`
}

type FileTextResponse struct {
	Content  string `json:"content"`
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
	Matches           []ContentSearchMatch `json:"matches"`
	Truncated         bool                 `json:"truncated"`
	TruncationReasons []string             `json:"truncationReasons"`
}
