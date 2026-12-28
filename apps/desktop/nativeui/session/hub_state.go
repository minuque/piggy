package session

import "github.com/minuque/piggy/apps/desktop/nativeui/gateway"

type ConnectionState struct {
	Connected  bool
	Connecting bool
	ConnError  string
}

type CatalogState struct {
	Sessions           []gateway.SessionMetadata
	Subagents          []gateway.SessionMetadata
	Dispatcher         *gateway.SessionMetadata
	SideChats          []gateway.SessionMetadata
	Dispatches         []gateway.DispatchRecord
	dispatchBusy       map[string]bool
	dispatchRefreshing bool
	Drafts             map[string]gateway.SessionMetadata
	Finished           map[string]string
	runningSince       map[string]int64
	runsLost           bool
	Cards              map[string]gateway.SessionCard
	Archives           map[string]int64
	WorkspaceGit       map[string]gateway.WorkspaceGit
	Models             []gateway.ModelMetadata
	DefaultModel       gateway.ModelRef
	DefaultThinking    string
	ScopedModels       bool
}

type DraftState struct {
	Draft               string
	AttachmentBatch     string
	Attachments         []StagedAttachment
	Pasted              []string
	WorkspaceSkills     []gateway.ComposerCommand
	WorkspacePrompts    []gateway.ComposerCommand
	WorkspaceExtensions []gateway.ComposerCommand
	uploads             map[string]*stagedUpload
	localImages         map[string]localImage
	localImageOrder     []string
	localRefs           map[string]string
	stagedBytes         map[string][]byte
	attachmentBlobs     map[string]string
	attachmentSeq       int
	failedSends         map[string]sendRequest
}

type ExtensionRuntimeState struct {
	ExtDialogs         []PendingExtensionDialog
	ExtStatus          map[string]string
	ExtWidgets         []gateway.ExtensionUIWidget
	ExtTitle           string
	ExtWorkingMessage  string
	ExtensionsOutdated bool
	answeredExt        map[string]string
}

type ActiveViewState struct {
	ActiveSessionID  string
	Transcript       *TranscriptState
	TranscriptItems  []gateway.TranscriptItem
	ContextUsage     *gateway.ContextUsageEstimate
	contextFetch     map[string]bool
	LoadingSession   bool
	Attaching        bool
	ExpandedTools    map[string]bool
	ExpandedThinking map[string]bool
}
