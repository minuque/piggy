package nativeui

import (
	"context"
	"encoding/json"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

type PendingExtensionDialog struct {
	SessionID string
	Request   ExtensionUIRequest
}

type WorkbenchOptions struct {
	Client        GatewayClient
	PickDirectory func() (string, error)
	PickFiles     func() ([]string, error)
	OpenExternal  func(string)
	DefaultCwd    string
	OnCloseGuard  func(bool)
	RuntimeSetup  RuntimeSetupPort
	Updater       UpdaterPort
}

type Workbench struct {
	win           *mygo.Window
	client        GatewayClient
	pickDirectory func() (string, error)
	pickFiles     func() ([]string, error)
	openExternal  func(string)
	defaultCwd    string
	onCloseGuard  func(bool)
	runtimeSetup  RuntimeSetupPort
	updater       UpdaterPort

	onboardingMode bool
	runtimeStatus  RuntimeStatus
	setupMirrorIdx int
	setupCopyHint  string
	setupLaunchErr string

	filePane FilePaneState
	settings SettingsState
	prefs    UserPreferences

	connected  bool
	connecting bool
	connError  string

	sessions     []SessionMetadata
	filtered     []SessionMetadata
	cards        map[string]SessionCard
	archives     map[string]int64
	workspaceGit map[string]WorkspaceGit
	models       []ModelMetadata

	buckets          map[string]*SessionBucket
	watchedSessionID string
	queueSeq         uint64

	activeSessionID string
	transcript      *TranscriptState
	transcriptItems []TranscriptItem
	timelineRows    []TimelineRow
	rowsGen         uint64
	rowsBuiltGen    uint64
	rowsSrcLen      int
	rowsLastID      string
	rowsLastStatus  string
	rowsLastParts   int
	rowsLastTextLen int
	rowsLastPhase   string
	contextUsage    *ContextUsageEstimate
	loadingSession  bool
	attaching       bool
	imageCache      map[string]ui.ImageSource

	sidebarOpen       bool
	searchQuery       string
	projectFilter     string
	showArchived      bool
	pinnedIDs         []string
	scopeFilter       map[string]bool
	scopeMenuOpen     bool
	searchModalOpen   bool
	searchModalQuery  string
	searchSelectedIdx int
	workingExpanded   bool
	settledExpanded   bool
	pendingDeleteID   string
	profileMenuOpen   bool
	renamingSessionID string
	renameDraft       string
	sessionList       ui.ListState
	selectedRow       int
	sidebarRows       []sidebarRowItem
	workingSessions   []SessionMetadata
	settledSessions   []SessionMetadata
	rootSessionCount  int
	transcriptList    ui.ListState
	draft             string
	composerKey       int
	editingQueueID    string
	contextMenuOpen   bool
	mdOpts            markdown.Options

	workspaceSkills  []ComposerCommand
	workspacePrompts []ComposerCommand
	composerTrigger  *MentionTrigger
	mentionResults   []FileSearchEntry
	lastMentionQuery string
	attachmentBatch  string
	attachments      []StagedAttachment
	modelMenuOpen    bool
	modelFilter      string

	expandedTools    map[string]bool
	expandedThinking map[string]bool

	extDialogs    []PendingExtensionDialog
	extStatus     map[string]string
	extWidgets    map[string][]string
	boardAnswers  map[string][]BoardAnswer
	boardStep     map[string]int
	boardDone     map[string]bool
	boardCustom   string
	boardInputKey string
	boardFocusIdx int

	noticeText    string
	noticeKind    string
	themeOverride int

	frameCount  uint64
	lastFrameAt time.Time
	lastFrameMs float64
	showMetrics bool
	memStatsAt  time.Time
	heapMB      float64
	sysMB       float64
}

func NewWorkbench(opts WorkbenchOptions) *Workbench {
	prefs := defaultUserPreferences()
	w := &Workbench{
		client:           opts.Client,
		pickDirectory:    opts.PickDirectory,
		pickFiles:        opts.PickFiles,
		openExternal:     opts.OpenExternal,
		defaultCwd:       opts.DefaultCwd,
		onCloseGuard:     opts.OnCloseGuard,
		runtimeSetup:     opts.RuntimeSetup,
		updater:          opts.Updater,
		prefs:            prefs,
		cards:            make(map[string]SessionCard),
		archives:         make(map[string]int64),
		workspaceGit:     make(map[string]WorkspaceGit),
		buckets:          make(map[string]*SessionBucket),
		imageCache:       make(map[string]ui.ImageSource),
		scopeFilter:      make(map[string]bool),
		sidebarOpen:      true,
		selectedRow:      -1,
		expandedTools:    make(map[string]bool),
		expandedThinking: make(map[string]bool),
		extStatus:        make(map[string]string),
		extWidgets:       make(map[string][]string),
		boardAnswers:     make(map[string][]BoardAnswer),
		boardStep:        make(map[string]int),
		boardDone:        make(map[string]bool),
		showMetrics:      true,
	}
	w.settings.Prefs = prefs
	w.loadSidebarPersisted()
	w.mdOpts = markdown.Options{
		ShareSelection: true,
		Reveal: &markdown.Reveal{
			Unit:    markdown.ByWord,
			CatchUp: 220 * time.Millisecond,
			Fade:    180 * time.Millisecond,
		},
		OnLink: func(raw string) {
			if w.openExternal != nil {
				w.openExternal(raw)
			}
		},
		LinkMenu: func(m *ui.Menu, dest string) {
			if m.Item("复制链接").Chosen() {
				mygo.Clipboard.WriteText(dest)
			}
			if w.openExternal != nil && m.Item("打开链接").Chosen() {
				w.openExternal(dest)
			}
		},
		LoadImage: func(rawURL string) (ui.ImageSource, error) {
			return w.loadMarkdownImage(rawURL)
		},
	}
	if w.client != nil {
		w.bindClientEvents()
	}
	return w
}

func (w *Workbench) bindClientEvents() {
	w.client.OnEvent(func(ev ServerEvent) {
		w.runUI(func() {
			w.handleServerEvent(ev)
		})
	})
	w.client.OnDisconnect(func(err error) {
		w.runUI(func() {
			w.connected = false
			w.watchedSessionID = ""
			for _, b := range w.buckets {
				b.Attached = false
			}
			if err != nil {
				w.connError = "与本机网关断开连接：" + err.Error()
			}
		})
	})
}

func (w *Workbench) AttachWindow(win *mygo.Window) {
	w.win = win
}

func (w *Workbench) AttachClient(client GatewayClient) {
	w.client = client
	if w.client == nil {
		return
	}
	w.bindClientEvents()
}

func (w *Workbench) ConnectClient(client GatewayClient) {
	w.runUI(func() {
		w.AttachClient(client)
		w.connecting = false
		w.Start()
	})
}

func (w *Workbench) SetBootError(msg string) {
	w.runUI(func() {
		w.connecting = false
		w.connected = false
		w.connError = msg
	})
}

func (w *Workbench) SetBooting(booting bool) {
	w.runUI(func() {
		w.connecting = booting
	})
}

func (w *Workbench) runUI(fn func()) {
	if w.win != nil {
		w.win.Update(fn)
		return
	}
	fn()
}

func (w *Workbench) Start() {
	if w.client == nil || w.connecting {
		return
	}
	w.connecting = true
	w.connError = ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := w.client.Connect(ctx)
		if err != nil {
			w.runUI(func() {
				w.connecting = false
				w.connected = false
				w.connError = "连接网关失败：" + err.Error()
			})
			return
		}
		cards, _ := w.client.SessionCards(ctx)
		archives, _ := w.client.SessionArchives(ctx)
		prefs, _, _ := w.client.Preferences(ctx)
		w.runUI(func() {
			w.connecting = false
			w.connected = true
			w.connError = ""
			for _, card := range cards {
				w.cards[card.ID] = card
			}
			if archives != nil {
				w.archives = archives
			}
			if prefs != nil {
				w.applyPreferences(*prefs)
			}
			w.applyServerSnapshot(*snap)
			if w.activeSessionID != "" {
				w.reattachAfterConnect(w.activeSessionID)
			} else if len(w.filtered) > 0 {
				w.selectSession(w.filtered[0].ID)
			}
		})
	}()
}

func (w *Workbench) reattachAfterConnect(sessionID string) {
	if w.client == nil || sessionID == "" {
		return
	}
	w.loadSessionHistory(sessionID, true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := w.client.AttachSession(ctx, sessionID, false)
		if err != nil {
			w.runUI(func() {
				w.syncWatchedSession()
			})
			return
		}
		w.runUI(func() {
			b := w.bucket(sessionID)
			b.Attached = true
			w.applySessionSnapshot(*snap)
			if w.activeSessionID == sessionID {
				w.refreshContextUsage(sessionID)
				w.refreshWorkspaceCommands(snap.Cwd, sessionID)
			}
		})
	}()
}

func (w *Workbench) Close() {
	if w.client != nil {
		_ = w.client.Close()
	}
}

func (w *Workbench) applyServerSnapshot(snap ServerSnapshot) {
	w.sessions = slices.Clone(snap.Sessions)
	slices.SortFunc(w.sessions, func(a, b SessionMetadata) int {
		ta := a.UpdatedAt
		if ta == 0 {
			ta = a.CreatedAt
		}
		tb := b.UpdatedAt
		if tb == 0 {
			tb = b.CreatedAt
		}
		if tb > ta {
			return 1
		}
		if tb < ta {
			return -1
		}
		return strings.Compare(a.ID, b.ID)
	})
	w.models = slices.Clone(snap.Models)
	if snap.WorkspaceGit != nil {
		w.workspaceGit = snap.WorkspaceGit
	}
	w.rebuildFilteredSessions()
}

func (w *Workbench) handleServerEvent(ev ServerEvent) {
	switch ev.Type {
	case "server_snapshot":
		var snap ServerSnapshot
		if json.Unmarshal(ev.Snapshot, &snap) == nil {
			w.applyServerSnapshot(snap)
			go w.refreshCards()
		}
	case "session_snapshot":
		var snap SessionSnapshot
		if json.Unmarshal(ev.Snapshot, &snap) == nil {
			w.applySessionSnapshot(snap)
		}
	case "session_progress":
		if ev.Progress != nil && ev.SessionID != "" {
			w.applySessionProgress(ev.SessionID, *ev.Progress)
		}
	case "session_file_changed":
		if ev.SessionID != "" {
			w.loadSessionHistory(ev.SessionID, true)
		}
	case "preferences_changed":
		if ev.Preferences != nil {
			w.applyPreferences(*ev.Preferences)
		}
	case "extension_ui_request":
		if ev.Request == nil {
			return
		}
		w.handleExtensionUIRequest(ev.SessionID, *ev.Request)
	case "workspace_git_changed":
		for k, v := range ev.Changes {
			if v == nil {
				delete(w.workspaceGit, k)
			} else {
				w.workspaceGit[k] = *v
			}
		}
	case "session_archives_changed":
		if ev.Archives != nil {
			w.archives = ev.Archives
			w.rebuildFilteredSessions()
		}
	}
}

func (w *Workbench) handleExtensionUIRequest(sessionID string, req ExtensionUIRequest) {
	switch req.Method {
	case "select", "confirm", "input", "editor":
		w.extDialogs = append(w.extDialogs, PendingExtensionDialog{
			SessionID: sessionID,
			Request:   req,
		})
	case "notify":
		w.noticeText = req.Message
		w.noticeKind = req.NotifyType
	case "setStatus":
		if b := w.bucket(sessionID); b != nil {
			if req.StatusText == nil || *req.StatusText == "" {
				delete(b.ExtStatus, req.StatusKey)
			} else {
				b.ExtStatus[req.StatusKey] = *req.StatusText
			}
			if sessionID == w.activeSessionID {
				w.extStatus = b.ExtStatus
			}
		}
	case "setWidget":
		if b := w.bucket(sessionID); b != nil {
			if len(req.WidgetLines) == 0 {
				delete(b.ExtWidgets, req.WidgetKey)
			} else {
				b.ExtWidgets[req.WidgetKey] = slices.Clone(req.WidgetLines)
			}
			if sessionID == w.activeSessionID {
				w.extWidgets = b.ExtWidgets
			}
		}
	case "set_editor_text":
		if b := w.bucket(sessionID); b != nil {
			b.Draft = req.Text
		}
		if sessionID == w.activeSessionID {
			w.draft = req.Text
			w.composerKey++
		}
	}
}

func (w *Workbench) refreshCards() {
	if w.client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cards, err := w.client.SessionCards(ctx)
	if err != nil {
		return
	}
	w.runUI(func() {
		for _, c := range cards {
			w.cards[c.ID] = c
		}
		w.rebuildFilteredSessions()
	})
}

func (w *Workbench) updateTelemetry() {
	now := time.Now()
	w.frameCount++
	if !w.lastFrameAt.IsZero() {
		dt := now.Sub(w.lastFrameAt)
		if dt > 0 && dt < 2*time.Second {
			w.lastFrameMs = float64(dt.Microseconds()) / 1000.0
		}
	}
	w.lastFrameAt = now
	if w.memStatsAt.IsZero() || now.Sub(w.memStatsAt) >= time.Second {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		w.heapMB = float64(ms.HeapAlloc) / (1024 * 1024)
		w.sysMB = float64(ms.Sys) / (1024 * 1024)
		w.memStatsAt = now
	}
}

func (w *Workbench) View(c *ui.Context) {
	w.updateTelemetry()

	dark := c.Theme().Dark
	if w.themeOverride == 1 {
		dark = false
	} else if w.themeOverride == 2 {
		dark = true
	}
	pal := BuildPalette(dark)
	c.SetTheme(pal.Theme)
	t := c.Theme()

	if w.onboardingMode {
		w.viewOnboarding(c, pal)
		return
	}

	if w.settings.Open {
		w.viewSettings(c, pal)
		return
	}

	if !w.onboardingMode && !w.settings.Open {
		if c.Shortcut(ui.Ctrl, ui.KeyK) || c.Shortcut(ui.Super, ui.KeyK) {
			w.searchModalOpen = !w.searchModalOpen
			w.searchSelectedIdx = 0
		}
		if c.Shortcut(ui.Ctrl, ui.KeyN) || c.Shortcut(ui.Super, ui.KeyN) {
			w.createSession("")
		}
		if c.Shortcut(ui.Ctrl, ui.KeyB) || c.Shortcut(ui.Super, ui.KeyB) {
			w.sidebarOpen = !w.sidebarOpen
		}
	}

	ui.Row(c).Fill().AlignItems(ui.Stretch).Background(t.Background).Children(func() {
		if w.sidebarOpen {
			w.viewSidebar(c, pal)
		}
		w.viewMain(c, pal)
		if w.filePane.Open {
			w.viewFilePane(c, pal)
		}
	})

	if w.searchModalOpen {
		w.viewSessionSearchModal(c, pal)
	}
}
