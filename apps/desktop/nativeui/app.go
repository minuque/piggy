package nativeui

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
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

	connected  bool
	connecting bool
	connError  string

	sessions     []SessionMetadata
	filtered     []SessionMetadata
	cards        map[string]SessionCard
	archives     map[string]int64
	workspaceGit map[string]WorkspaceGit
	models       []ModelMetadata

	activeSessionID string
	transcript      *TranscriptState
	transcriptItems []TranscriptItem
	contextUsage    *ContextUsageEstimate
	loadingSession  bool
	attaching       bool

	sidebarOpen       bool
	searchQuery       string
	projectFilter     string
	showArchived      bool
	renamingSessionID string
	renameDraft       string
	sessionList       ui.ListState
	selectedRow       int
	transcriptList    ui.ListState
	draft             string
	composerKey       int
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
	w := &Workbench{
		client:           opts.Client,
		pickDirectory:    opts.PickDirectory,
		pickFiles:        opts.PickFiles,
		openExternal:     opts.OpenExternal,
		defaultCwd:       opts.DefaultCwd,
		onCloseGuard:     opts.OnCloseGuard,
		runtimeSetup:     opts.RuntimeSetup,
		updater:          opts.Updater,
		cards:            make(map[string]SessionCard),
		archives:         make(map[string]int64),
		workspaceGit:     make(map[string]WorkspaceGit),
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
	w.mdOpts = markdown.Options{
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
	}
	if w.client != nil {
		w.client.OnEvent(func(ev ServerEvent) {
			w.runUI(func() {
				w.handleServerEvent(ev)
			})
		})
		w.client.OnDisconnect(func(err error) {
			w.runUI(func() {
				w.connected = false
				if err != nil {
					w.connError = "与本机网关断开连接：" + err.Error()
				}
			})
		})
	}
	return w
}

func (w *Workbench) AttachWindow(win *mygo.Window) {
	w.win = win
}

func (w *Workbench) AttachClient(client GatewayClient) {
	w.client = client
	if w.client == nil {
		return
	}
	w.client.OnEvent(func(ev ServerEvent) {
		w.runUI(func() {
			w.handleServerEvent(ev)
		})
	})
	w.client.OnDisconnect(func(err error) {
		w.runUI(func() {
			w.connected = false
			if err != nil {
				w.connError = "与本机网关断开连接：" + err.Error()
			}
		})
	})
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
			w.applyServerSnapshot(*snap)
			if w.activeSessionID == "" && len(w.filtered) > 0 {
				w.selectSession(w.filtered[0].ID)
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

func (w *Workbench) rebuildFilteredSessions() {
	q := strings.ToLower(strings.TrimSpace(w.searchQuery))
	w.filtered = w.filtered[:0]
	for _, s := range w.sessions {
		if s.ParentSessionID != "" {
			continue
		}
		_, archived := w.archives[s.ID]
		if archived != w.showArchived {
			continue
		}
		if w.projectFilter != "" && w.projectFilter != "全部项目" && w.projectName(s.Cwd) != w.projectFilter {
			continue
		}
		if q != "" {
			title := strings.ToLower(w.sessionTitle(s))
			cwd := strings.ToLower(s.Cwd)
			if !strings.Contains(title, q) && !strings.Contains(cwd, q) {
				continue
			}
		}
		w.filtered = append(w.filtered, s)
	}
	w.selectedRow = -1
	for i, s := range w.filtered {
		if s.ID == w.activeSessionID {
			w.selectedRow = i
			break
		}
	}
}

func (w *Workbench) projectFilterOptions() []string {
	seen := make(map[string]struct{})
	opts := []string{"全部项目"}
	for _, s := range w.sessions {
		if s.ParentSessionID != "" || s.Cwd == "" {
			continue
		}
		name := w.projectName(s.Cwd)
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		opts = append(opts, name)
	}
	return opts
}

func (w *Workbench) renameSession(id, name string) {
	w.renamingSessionID = ""
	if w.client == nil || id == "" {
		return
	}
	trimmed := strings.TrimSpace(name)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := w.client.RenameSession(ctx, id, trimmed); err != nil {
			w.runUI(func() {
				w.noticeText = "重命名失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			for i := range w.sessions {
				if w.sessions[i].ID == id {
					w.sessions[i].SessionName = trimmed
					break
				}
			}
			if w.transcript != nil && w.transcript.Snapshot.ID == id {
				w.transcript.Snapshot.Name = trimmed
			}
			w.rebuildFilteredSessions()
		})
	}()
}

func (w *Workbench) toggleArchiveSession(id string) {
	if w.client == nil || id == "" {
		return
	}
	_, isArchived := w.archives[id]
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var (
			next map[string]int64
			err  error
		)
		if isArchived {
			next, err = w.client.PatchSessionArchives(ctx, nil, []string{id})
		} else {
			next, err = w.client.PatchSessionArchives(ctx, []string{id}, nil)
		}
		if err != nil {
			w.runUI(func() {
				w.noticeText = "归档更新失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			if next != nil {
				w.archives = next
			}
			w.rebuildFilteredSessions()
		})
	}()
}

func (w *Workbench) deleteSession(id string) {
	if w.client == nil || id == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := w.client.DeleteSession(ctx, id); err != nil {
			w.runUI(func() {
				w.noticeText = "删除会话失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			delete(w.archives, id)
			delete(w.cards, id)
			next := w.sessions[:0]
			for _, s := range w.sessions {
				if s.ID != id {
					next = append(next, s)
				}
			}
			w.sessions = next
			if w.activeSessionID == id {
				w.activeSessionID = ""
				w.transcript = nil
				w.transcriptItems = nil
				w.contextUsage = nil
			}
			w.rebuildFilteredSessions()
			if w.activeSessionID == "" && len(w.filtered) > 0 {
				w.selectSession(w.filtered[0].ID)
			}
		})
	}()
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
			if snap.ID == w.activeSessionID {
				w.applySessionSnapshot(snap)
			}
		}
	case "session_progress":
		if ev.Progress != nil && ev.SessionID == w.activeSessionID && w.transcript != nil {
			w.transcript.ApplyProgress(*ev.Progress)
			w.transcriptItems = w.transcript.Items()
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
		if sessionID == w.activeSessionID {
			if req.StatusText == nil || *req.StatusText == "" {
				delete(w.extStatus, req.StatusKey)
			} else {
				w.extStatus[req.StatusKey] = *req.StatusText
			}
		}
	case "setWidget":
		if sessionID == w.activeSessionID {
			if len(req.WidgetLines) == 0 {
				delete(w.extWidgets, req.WidgetKey)
			} else {
				w.extWidgets[req.WidgetKey] = slices.Clone(req.WidgetLines)
			}
		}
	case "set_editor_text":
		if sessionID == w.activeSessionID {
			w.draft = req.Text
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

func (w *Workbench) applySessionSnapshot(snap SessionSnapshot) {
	if w.transcript == nil || w.transcript.Snapshot.ID != snap.ID {
		prevItems := w.transcriptItems
		w.transcript = NewTranscriptState(snap)
		if len(prevItems) > 0 && w.activeSessionID == snap.ID {
			w.transcript.SetHistory(prevItems)
		}
	} else {
		w.transcript.ApplySnapshot(snap)
	}
	w.transcriptItems = w.transcript.Items()
	if w.onCloseGuard != nil {
		w.onCloseGuard(snap.Phase == "turn")
	}
}

func (w *Workbench) selectSession(sessionID string) {
	if sessionID == "" || sessionID == w.activeSessionID {
		return
	}
	prev := w.activeSessionID
	w.activeSessionID = sessionID
	w.loadingSession = true
	w.attaching = true
	w.transcript = nil
	w.transcriptItems = nil
	w.contextUsage = nil
	w.transcriptList = ui.ListState{}
	w.extStatus = make(map[string]string)
	w.extWidgets = make(map[string][]string)
	w.clearAttachments(true)
	w.rebuildFilteredSessions()

	if w.client == nil {
		w.loadingSession = false
		w.attaching = false
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if prev != "" {
			_ = w.client.DetachSession(ctx, prev)
		}
		if page, err := w.client.TranscriptPage(ctx, sessionID); err == nil && len(page.Items) > 0 {
			w.runUI(func() {
				if w.activeSessionID == sessionID {
					if w.transcript != nil && w.transcript.Snapshot.ID == sessionID {
						w.transcript.SetHistory(page.Items)
						w.transcriptItems = w.transcript.Items()
					} else {
						w.transcriptItems = page.Items
					}
					w.loadingSession = false
				}
			})
		}
		snap, err := w.client.AttachSession(ctx, sessionID, false)
		if err != nil {
			w.runUI(func() {
				if w.activeSessionID == sessionID {
					w.loadingSession = false
					w.attaching = false
					w.noticeText = "打开会话失败：" + err.Error()
					w.noticeKind = "error"
				}
			})
			return
		}
		w.runUI(func() {
			if w.activeSessionID == sessionID {
				w.loadingSession = false
				w.attaching = false
				w.applySessionSnapshot(*snap)
				w.refreshContextUsage(sessionID)
				w.refreshWorkspaceCommands(snap.Cwd, sessionID)
			}
		})
	}()
}

func (w *Workbench) createSession(cwd string) {
	if w.client == nil {
		return
	}
	if cwd == "" {
		if w.transcript != nil && w.transcript.Snapshot.Cwd != "" {
			cwd = w.transcript.Snapshot.Cwd
		} else {
			cwd = w.defaultCwd
		}
	}
	prev := w.activeSessionID
	w.loadingSession = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if prev != "" {
			_ = w.client.DetachSession(ctx, prev)
		}
		snap, err := w.client.CreateSession(ctx, cwd)
		if err != nil {
			w.runUI(func() {
				w.loadingSession = false
				w.noticeText = "创建会话失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			w.loadingSession = false
			w.activeSessionID = snap.ID
			w.transcriptList = ui.ListState{}
			w.contextUsage = nil
			w.clearAttachments(true)
			w.applySessionSnapshot(*snap)
			w.refreshWorkspaceCommands(snap.Cwd, snap.ID)
			w.rebuildFilteredSessions()
		})
	}()
}

func (w *Workbench) pickAndCreateSession() {
	if w.pickDirectory == nil {
		w.createSession("")
		return
	}
	go func() {
		dir, err := w.pickDirectory()
		if err != nil || strings.TrimSpace(dir) == "" {
			return
		}
		w.runUI(func() {
			w.createSession(dir)
		})
	}()
}

func (w *Workbench) currentPhase() string {
	if w.transcript == nil {
		return "idle"
	}
	if w.transcript.Snapshot.Phase == "" {
		return "idle"
	}
	return w.transcript.Snapshot.Phase
}

func (w *Workbench) submitText(raw string) {
	msg := strings.TrimSpace(raw)
	if w.activeSessionID == "" || w.client == nil {
		return
	}
	if msg == "/compact" {
		w.draft = ""
		w.composerKey++
		w.composerTrigger = nil
		w.runCompact("")
		return
	}
	if msg == "/reload" {
		w.draft = ""
		w.composerKey++
		w.composerTrigger = nil
		w.runReload()
		return
	}
	if msg == "/new" {
		w.draft = ""
		w.composerKey++
		w.composerTrigger = nil
		w.createSession("")
		return
	}
	phase := w.currentPhase()
	batch := ""
	if phase != "turn" && len(w.attachments) > 0 {
		batch = w.attachmentBatch
	}
	if msg == "" && batch == "" {
		return
	}
	sessionID := w.activeSessionID
	w.draft = ""
	w.composerKey++
	w.composerTrigger = nil
	w.mentionResults = nil
	if batch != "" {
		w.clearAttachments(false)
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var (
			snap *SessionSnapshot
			err  error
		)
		if phase == "turn" {
			snap, err = w.client.Steer(ctx, sessionID, msg)
		} else {
			snap, err = w.client.Prompt(ctx, sessionID, msg, batch)
		}
		if err != nil {
			w.runUI(func() {
				w.noticeText = "发送失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				if w.activeSessionID == sessionID {
					w.applySessionSnapshot(*snap)
					w.refreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (w *Workbench) abortTurn() {
	if w.activeSessionID == "" || w.client == nil {
		return
	}
	sessionID := w.activeSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		snap, err := w.client.Abort(ctx, sessionID)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "停止失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				if w.activeSessionID == sessionID {
					w.applySessionSnapshot(*snap)
				}
			})
		}
	}()
}

func (w *Workbench) activeBoard() (*Board, *PendingExtensionDialog) {
	for i := range w.extDialogs {
		if w.extDialogs[i].SessionID == w.activeSessionID {
			d := &w.extDialogs[i]
			if b := ExtensionBoard(d.Request); b != nil {
				return b, d
			}
		}
	}
	if w.currentPhase() != "idle" {
		return nil, nil
	}
	ask := AskBoard(w.transcriptItems)
	if ask != nil && !w.boardDone[ask.ID] {
		return ask, nil
	}
	return nil, nil
}

func (w *Workbench) answersFor(b *Board) []BoardAnswer {
	ans := w.boardAnswers[b.ID]
	if len(ans) != len(b.Questions) {
		ans = make([]BoardAnswer, len(b.Questions))
		w.boardAnswers[b.ID] = ans
	}
	return ans
}

func (w *Workbench) removeExtDialog(id string) {
	filtered := w.extDialogs[:0]
	for _, d := range w.extDialogs {
		if d.Request.ID != id {
			filtered = append(filtered, d)
		}
	}
	w.extDialogs = filtered
}

func (w *Workbench) respondExtDialog(d *PendingExtensionDialog, resp ExtensionUIResponse) {
	w.removeExtDialog(d.Request.ID)
	w.boardCustom = ""
	w.boardInputKey = ""
	if w.client == nil {
		return
	}
	sessionID := d.SessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := w.client.RespondExtensionUI(ctx, sessionID, resp); err != nil {
			w.runUI(func() {
				w.noticeText = "提交扩展响应失败：" + err.Error()
				w.noticeKind = "error"
			})
		}
	}()
}

func (w *Workbench) submitAskBoard(b *Board) {
	answers := w.answersFor(b)
	if !AllAnswered(answers) {
		return
	}
	w.boardDone[b.ID] = true
	formatted := FormatAskAnswers(b.Questions, answers)
	structured := BuildAskAnswers(b.Questions, answers)
	sessionID := w.activeSessionID
	toolCallID := b.ID
	w.boardCustom = ""
	w.boardInputKey = ""
	if w.client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, _ = w.client.RecordAskAnswers(ctx, sessionID, toolCallID, structured)
		snap, err := w.client.Prompt(ctx, sessionID, formatted, "")
		if err != nil {
			w.runUI(func() {
				w.noticeText = "提交问答失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				if w.activeSessionID == sessionID {
					w.applySessionSnapshot(*snap)
				}
			})
		}
	}()
}

func (w *Workbench) sessionTitle(s SessionMetadata) string {
	if strings.TrimSpace(s.SessionName) != "" {
		return strings.TrimSpace(s.SessionName)
	}
	if card, ok := w.cards[s.ID]; ok && strings.TrimSpace(card.FirstMessage) != "" {
		first := strings.ReplaceAll(strings.TrimSpace(card.FirstMessage), "\n", " ")
		runes := []rune(first)
		if len(runes) > 36 {
			return string(runes[:36]) + "…"
		}
		return first
	}
	if len(s.ID) > 8 {
		return "会话 " + s.ID[:8]
	}
	return "新会话"
}

func (w *Workbench) projectName(cwd string) string {
	if strings.TrimSpace(cwd) == "" {
		return "未指定目录"
	}
	base := filepath.Base(cwd)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return cwd
	}
	return base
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

	ui.Row(c).Fill().AlignItems(ui.Stretch).Background(t.Background).Children(func() {
		if w.sidebarOpen {
			w.viewSidebar(c, pal)
		}
		w.viewMain(c, pal)
		if w.filePane.Open {
			w.viewFilePane(c, pal)
		}
	})
}

func (w *Workbench) viewSidebar(c *ui.Context, pal Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	topPad := max(bar.Bottom, float32(10))

	ui.Column(c).Width(264).FillHeight().Background(pal.SidebarBg).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		ui.Row(c).Padding(topPad, 12, 8, 12).Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Text(c, "pig").Bold().FontSize(15)
			ui.Spacer(c)
			if ui.Button(c, "+ 新会话").Key("new-session").Padding(4, 10).Clicked() {
				w.createSession("")
			}
			if w.pickDirectory != nil {
				if ui.Button(c, "目录").Key("pick-dir").Padding(4, 8).Clicked() {
					w.pickAndCreateSession()
				}
			}
		})

		ui.Column(c).Padding(0, 12, 8, 12).Gap(6).Children(func() {
			c.Key("session-search")
			if ui.TextInput(c, &w.searchQuery).Placeholder("搜索会话或目录…").Label("搜索会话").FillWidth().Changed() {
				w.rebuildFilteredSessions()
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				opts := w.projectFilterOptions()
				if w.projectFilter == "" {
					w.projectFilter = "全部项目"
				}
				c.Key("project-filter")
				if ui.Select(c, &w.projectFilter, opts).Grow(1).Changed() {
					w.rebuildFilteredSessions()
				}
				archLabel := "归档"
				if w.showArchived {
					archLabel = "返回"
				}
				if ui.Button(c, archLabel).Key("toggle-archived").Padding(4, 8).Clicked() {
					w.showArchived = !w.showArchived
					w.rebuildFilteredSessions()
				}
			})
		})

		if w.renamingSessionID != "" {
			ui.Row(c).Padding(4, 12, 8, 12).Gap(6).AlignItems(ui.Center).Children(func() {
				c.Key("rename-input:" + w.renamingSessionID)
				in := ui.TextInput(c, &w.renameDraft).Placeholder("输入新名称…").Grow(1).AutoFocus()
				if in.Submitted() {
					w.renameSession(w.renamingSessionID, w.renameDraft)
				}
				if ui.PrimaryButton(c, "保存").Padding(3, 8).Clicked() {
					w.renameSession(w.renamingSessionID, w.renameDraft)
				}
				if ui.Button(c, "取消").Padding(3, 6).Clicked() {
					w.renamingSessionID = ""
				}
			})
		}

		w.sessionList.Key = func(i int) any { return w.filtered[i].ID }
		w.sessionList.Label = func(i int) string { return w.sessionTitle(w.filtered[i]) }
		w.sessionList.Selected = &w.selectedRow
		w.sessionList.SelectionColor = pal.SelectedBg
		w.sessionList.SelectionTextColor = t.Text

		c.Key("session-list")
		list := ui.List(c, &w.sessionList, len(w.filtered), func(i int) {
			w.viewSessionRow(c, pal, w.filtered[i])
		}).Grow(1).Padding(4, 8).Gap(2).Children(func() {
			if len(w.filtered) == 0 {
				msg := "暂无会话"
				if w.connecting {
					msg = "正在连接网关…"
				}
				ui.Text(c, msg).TextColor(t.TextMuted).Padding(16)
			}
		})
		if list.Changed() && w.selectedRow >= 0 && w.selectedRow < len(w.filtered) {
			w.selectSession(w.filtered[w.selectedRow].ID)
		}

		ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(pal.BorderSubtle).Children(func() {
			dotColor := t.Success
			statusText := fmt.Sprintf("%d 个会话", len(w.filtered))
			if !w.connected {
				dotColor = t.TextMuted
				if w.connecting {
					dotColor = pal.Cyan
					statusText = "连接中…"
				} else if w.connError != "" {
					dotColor = pal.DangerSolid
					statusText = "未连接"
				}
			}
			ui.Box(c).Size(7, 7).Radius(4).Background(dotColor)
			ui.Text(c, statusText).FontSize(12).TextColor(t.TextMuted)
			ui.Spacer(c)
			if !w.connected && !w.connecting {
				if ui.Button(c, "重连").Padding(2, 8).Clicked() {
					w.Start()
				}
			}
			if ui.Button(c, "设置").Key("open-settings").Padding(2, 8).Clicked() {
				w.openSettings()
			}
		})
	})
}

func (w *Workbench) viewSessionRow(c *ui.Context, pal Palette, s SessionMetadata) {
	t := c.Theme()
	card := w.cards[s.ID]
	title := w.sessionTitle(s)
	project := w.projectName(s.Cwd)
	isActive := s.ID == w.activeSessionID
	_, isArchived := w.archives[s.ID]

	row := ui.Column(c).FillWidth().Padding(8, 10).Gap(3).Radius(6)
	row.ContextMenu(func(m *ui.Menu) {
		if m.Item("重命名").Chosen() {
			w.renamingSessionID = s.ID
			w.renameDraft = title
		}
		archText := "归档"
		if isArchived {
			archText = "取消归档"
		}
		if m.Item(archText).Chosen() {
			w.toggleArchiveSession(s.ID)
		}
		m.Separator()
		if m.Item("删除会话").Chosen() {
			w.deleteSession(s.ID)
		}
	})
	row.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if s.AwaitingAnswer || (isActive && w.currentPhase() == "turn") {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
			}
			txt := ui.Text(c, title).FontSize(13).MaxLines(1).Grow(1)
			if isActive {
				txt.FontWeight(600)
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, project).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1).Grow(1)
			if git, ok := w.workspaceGit[s.Cwd]; ok && git.Branch != "" {
				ui.Text(c, git.Branch).FontSize(11).TextColor(t.TextMuted).MaxLines(1)
			}
			if card.MessageCount > 0 {
				ui.Text(c, fmt.Sprintf("%d", card.MessageCount)).FontSize(11).TextColor(t.TextMuted)
			}
		})
	})
}

func (w *Workbench) viewMain(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		w.viewHeader(c, pal)

		if w.connError != "" {
			ui.Row(c).Padding(8, 16).Gap(8).AlignItems(ui.Center).Background(pal.DangerSubtle).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
				ui.Text(c, w.connError).FontSize(12.5).TextColor(pal.DangerSolid).Grow(1)
				if ui.Button(c, "重试").Padding(2, 10).Clicked() {
					w.Start()
				}
			})
		}

		if w.noticeText != "" {
			bg := pal.StatusBarBg
			fg := t.Text
			if w.noticeKind == "error" {
				bg = pal.DangerSubtle
				fg = pal.DangerSolid
			}
			ui.Row(c).Padding(6, 16).Gap(8).AlignItems(ui.Center).Background(bg).
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
				ui.Text(c, w.noticeText).FontSize(12.5).TextColor(fg).Grow(1)
				if ui.Button(c, "关闭").Padding(2, 8).Clicked() {
					w.noticeText = ""
				}
			})
		}

		w.viewTranscript(c, pal)

		if board, ext := w.activeBoard(); board != nil {
			w.viewQuestionBoard(c, pal, board, ext)
		} else {
			w.viewComposerPopup(c, pal)
		}

		w.viewExtensionStatus(c, pal)
		w.viewComposer(c, pal)
	})
}

func (w *Workbench) viewHeader(c *ui.Context, pal Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	ui.Row(c).Height(h).Padding(0, bar.Right+14, 0, 12).Gap(10).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
		toggleLabel := "收起侧栏"
		if !w.sidebarOpen {
			toggleLabel = "展开侧栏"
		}
		if ui.Button(c, toggleLabel).Key("toggle-sidebar").Padding(4, 8).Clicked() {
			w.sidebarOpen = !w.sidebarOpen
		}

		title := "未选择会话"
		sub := ""
		if w.transcript != nil {
			if w.transcript.Snapshot.Name != "" {
				title = w.transcript.Snapshot.Name
			} else {
				for _, s := range w.sessions {
					if s.ID == w.activeSessionID {
						title = w.sessionTitle(s)
						break
					}
				}
			}
			if w.transcript.Snapshot.Model.ID != "" {
				sub = w.transcript.Snapshot.Model.Provider + " / " + w.transcript.Snapshot.Model.ID
			}
		} else if w.activeSessionID != "" {
			for _, s := range w.sessions {
				if s.ID == w.activeSessionID {
					title = w.sessionTitle(s)
					break
				}
			}
		}

		ui.Column(c).Gap(1).Grow(1).Children(func() {
			ui.Text(c, title).FontWeight(600).FontSize(13.5).MaxLines(1)
			if sub != "" {
				ui.Text(c, sub).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
			}
		})

		if w.currentPhase() == "turn" {
			ui.Row(c).Padding(3, 8).Gap(6).Radius(999).Background(pal.CyanSubtle).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
				ui.Text(c, "生成中").FontSize(11.5).TextColor(pal.Cyan).FontWeight(500)
			})
		}

		if w.showMetrics {
			metric := fmt.Sprintf("Heap %.1fMB · Sys %.1fMB · %.1fms", w.heapMB, w.sysMB, w.lastFrameMs)
			ui.Text(c, metric).FontSize(11).TextColor(t.TextMuted)
		}

		fileLabel := "文件与差异"
		if w.filePane.Open {
			fileLabel = "收起文件"
		}
		if ui.Button(c, fileLabel).Key("toggle-filepane").Padding(4, 8).Clicked() {
			w.toggleFilePane()
		}

		themeLabel := "暗色"
		if t.Dark {
			themeLabel = "亮色"
		}
		if ui.Button(c, themeLabel).Key("toggle-theme").Padding(4, 8).Clicked() {
			if t.Dark {
				w.themeOverride = 1
			} else {
				w.themeOverride = 2
			}
		}
	})
}

func (w *Workbench) viewTranscript(c *ui.Context, pal Palette) {
	t := c.Theme()
	w.transcriptList.Key = func(i int) any { return w.transcriptItems[i].ID }
	w.transcriptList.FollowEnd = true
	w.transcriptList.FollowAnimation = &ui.Smooth

	ui.Box(c).Grow(1).FillWidth().Children(func() {
		c.Key("transcript-list")
		ui.List(c, &w.transcriptList, len(w.transcriptItems), func(i int) {
			w.viewTranscriptItem(c, pal, w.transcriptItems[i])
		}).Fill().Padding(16, 24).Gap(14).Justify(ui.End).Children(func() {
			if len(w.transcriptItems) == 0 {
				emptyMsg := "选择一个会话，或点击「+ 新会话」开始对话"
				if w.loadingSession {
					emptyMsg = "正在加载会话记录…"
				} else if w.activeSessionID != "" {
					emptyMsg = "会话已就绪，输入内容并按 Enter 发送"
				}
				ui.Text(c, emptyMsg).TextColor(t.TextMuted).Margin(ui.Auto)
			}
		})

		if len(w.transcriptItems) > 0 && !w.transcriptList.AtEnd() {
			if ui.Button(c, "回到底部").Key("scroll-to-end").
				Absolute().Right(20).Bottom(14).
				Padding(6, 12).Radius(999).
				Background(t.Inverse).TextColor(t.InverseText).
				Clicked() {
				w.transcriptList.ScrollToEnd()
			}
		}
	})
}

func (w *Workbench) viewTranscriptItem(c *ui.Context, pal Palette, item TranscriptItem) {
	t := c.Theme()
	switch item.Role {
	case "user":
		text := joinTextParts(item.Content)
		if text == "" {
			text = "[附件消息]"
		}
		ui.Row(c).FillWidth().Children(func() {
			ui.Spacer(c)
			ui.Box(c).MaxWidth(620).Padding(10, 14).Radius(12).
				Background(pal.UserBubbleBg).Border(1, pal.BorderSubtle).Children(func() {
				ui.Text(c, text).Selectable().FontSize(14)
			})
		})

	case "assistant":
		ui.Column(c).MaxWidth(820).FillWidth().Gap(8).Children(func() {
			for idx, part := range item.Content {
				switch part.Type {
				case "thinking":
					if strings.TrimSpace(part.Thinking) == "" {
						continue
					}
					key := fmt.Sprintf("%s:think:%d", item.ID, idx)
					expanded := w.expandedThinking[key]
					label := "展开思考过程"
					if expanded {
						label = "收起思考过程"
					}
					if ui.Button(c, label).Key(key).AlignSelf(ui.Start).Padding(3, 8).Clicked() {
						w.transcriptList.HoldPlace()
						w.expandedThinking[key] = !expanded
					}
					if expanded {
						ui.Box(c).FillWidth().Padding(8, 12).Radius(8).
							Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Children(func() {
							ui.Text(c, part.Thinking).Selectable().FontSize(12.5).TextColor(t.TextMuted)
						})
					}
				case "text":
					if part.Text == "" {
						continue
					}
					c.Key(fmt.Sprintf("%s:md:%d", item.ID, idx))
					if item.Status == "streaming" {
						markdown.Stream(c, part.Text, &w.mdOpts)
					} else {
						markdown.View(c, part.Text, &w.mdOpts)
					}
				case "toolCall":
					if part.ToolName == AskToolName {
						continue
					}
					w.viewToolCallChip(c, pal, item.ID, idx, part)
				}
			}
			if item.Status == "error" || item.Status == "aborted" {
				errMsg := item.ErrorMessage
				if errMsg == "" {
					if item.Status == "aborted" {
						errMsg = "已中止本轮回复"
					} else {
						errMsg = "模型返回错误"
					}
				}
				ui.Box(c).Padding(8, 12).Radius(8).Background(pal.DangerSubtle).
					Border(1, pal.BorderSubtle).Children(func() {
					ui.Text(c, errMsg).FontSize(12.5).TextColor(pal.DangerSolid)
				})
			}
		})

	case "tool":
		if item.ToolName == AskToolName {
			return
		}
		w.viewToolResultRow(c, pal, item)

	case "system":
		msg := formatSystemEvent(item.Event)
		if msg != "" {
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				ui.Text(c, msg).FontSize(12).TextColor(t.TextMuted).Padding(2, 10)
			})
		}

	case "task":
		if item.Task != nil {
			label := item.Task.Label
			if label == "" {
				label = item.Task.Command
			}
			ui.Row(c).FillWidth().Padding(6, 10).Radius(6).
				Background(pal.StatusBarBg).Border(1, pal.BorderSubtle).Gap(8).Children(func() {
				ui.Text(c, "任务 "+item.Task.Status).FontSize(12).TextColor(pal.Cyan).FontWeight(500)
				ui.Text(c, label).FontSize(12).TextColor(t.TextMuted).MaxLines(1)
			})
		}
	}
}

func (w *Workbench) viewToolCallChip(c *ui.Context, pal Palette, itemID string, idx int, part ContentPart) {
	t := c.Theme()
	key := fmt.Sprintf("%s:call:%d", itemID, idx)
	expanded := w.expandedTools[key]
	ui.Column(c).FillWidth().Padding(8, 12).Radius(8).
		Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Gap(6).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "工具调用").FontSize(11.5).TextColor(pal.Cyan).FontWeight(600)
			ui.Text(c, part.ToolName).FontSize(12.5).FontWeight(500)
			ui.Spacer(c)
			lbl := "参数"
			if expanded {
				lbl = "收起"
			}
			if ui.Button(c, lbl).Key(key).Padding(2, 8).Clicked() {
				w.transcriptList.HoldPlace()
				w.expandedTools[key] = !expanded
			}
		})
		if expanded && len(part.Input) > 0 {
			ui.Text(c, string(part.Input)).Selectable().FontSize(12).TextColor(t.TextMuted)
		}
	})
}

func (w *Workbench) viewToolResultRow(c *ui.Context, pal Palette, item TranscriptItem) {
	t := c.Theme()
	key := "toolres:" + item.ID
	expanded := w.expandedTools[key]
	statusLabel := "完成"
	statusColor := t.TextMuted
	if item.Status == "running" {
		statusLabel = "运行中"
		statusColor = pal.Cyan
	} else if item.IsError || item.Status == "error" {
		statusLabel = "失败"
		statusColor = pal.DangerSolid
	}
	output := joinTextParts(item.Content)

	ui.Column(c).MaxWidth(820).FillWidth().Padding(8, 12).Radius(8).
		Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Gap(6).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, item.ToolName).FontSize(12.5).FontWeight(500)
			ui.Text(c, statusLabel).FontSize(11.5).TextColor(statusColor)
			ui.Spacer(c)
			if output != "" {
				lbl := "查看输出"
				if expanded {
					lbl = "收起"
				}
				if ui.Button(c, lbl).Key(key).Padding(2, 8).Clicked() {
					w.transcriptList.HoldPlace()
					w.expandedTools[key] = !expanded
				}
			}
		})
		if expanded && output != "" {
			preview := output
			if len(preview) > 4000 {
				preview = preview[:4000] + "\n…（已截断）"
			}
			ui.Text(c, preview).Selectable().FontSize(12).TextColor(t.TextMuted)
		}
	})
}

func (w *Workbench) viewQuestionBoard(c *ui.Context, pal Palette, board *Board, ext *PendingExtensionDialog) {
	t := c.Theme()
	step := w.boardStep[board.ID]
	if step < 0 || step >= len(board.Questions) {
		step = 0
		w.boardStep[board.ID] = 0
	}
	q := board.Questions[step]
	answers := w.answersFor(board)
	curAns := answers[step]

	inputKey := fmt.Sprintf("%s:%d", board.ID, step)
	if w.boardInputKey != inputKey {
		w.boardInputKey = inputKey
		if curAns.Text != "" {
			w.boardCustom = curAns.Text
		} else {
			w.boardCustom = q.Prefill
		}
	}

	ui.Box(c).FillWidth().Padding(0, 24, 8, 24).Children(func() {
		ui.Column(c).MaxWidth(820).FillWidth().Padding(14, 16).Gap(10).Radius(12).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				badge := q.Header
				if badge == "" {
					badge = "需要确认"
				}
				ui.Text(c, badge).FontSize(11.5).FontWeight(600).TextColor(t.Accent).
					Padding(2, 8).Radius(6).Background(pal.SelectedBg)
				if len(board.Questions) > 1 {
					ui.Text(c, fmt.Sprintf("%d / %d", step+1, len(board.Questions))).
						FontSize(12).TextColor(t.TextMuted)
				}
				ui.Spacer(c)
				if len(board.Questions) > 1 {
					if ui.Button(c, "上一题").Disabled(step == 0).Padding(2, 8).Clicked() {
						w.boardStep[board.ID] = step - 1
					}
					if ui.Button(c, "下一题").Disabled(step >= len(board.Questions)-1).Padding(2, 8).Clicked() {
						w.boardStep[board.ID] = step + 1
					}
				}
				cancelText := "跳过"
				if board.Source == "extension" {
					cancelText = "取消"
				}
				if ui.Button(c, cancelText).Key("board-cancel").Padding(2, 8).Clicked() {
					if board.Source == "extension" && ext != nil {
						w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Cancelled: true})
					} else {
						w.boardDone[board.ID] = true
					}
				}
			})

			ui.Text(c, q.Question).FontWeight(600).FontSize(14)
			if q.Message != "" {
				ui.Text(c, q.Message).FontSize(13).TextColor(t.TextMuted)
			}

			if len(q.Options) > 0 {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					for optIdx, opt := range q.Options {
						picked := slices.Contains(curAns.Picked, opt.Label)
						bg := t.Surface
						borderColor := pal.BorderSubtle
						if picked {
							bg = pal.SelectedBg
							borderColor = t.Accent
						}
						row := ui.Column(c).Key(fmt.Sprintf("opt:%s:%d:%d", board.ID, step, optIdx)).
							FillWidth().Padding(8, 12).Gap(2).Radius(8).
							Background(bg).Border(1, borderColor).Cursor(ui.CursorPointer)
						row.Children(func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Text(c, opt.Label).FontSize(13.5).FontWeight(500)
								if picked {
									ui.Spacer(c)
									ui.Text(c, "已选").FontSize(11.5).TextColor(t.Accent).FontWeight(600)
								}
							})
							if opt.Description != "" {
								ui.Text(c, opt.Description).FontSize(12).TextColor(t.TextMuted)
							}
						})
						if row.Clicked() {
							if board.Source == "extension" && ext != nil {
								if board.Method == "confirm" {
									confirmed := optIdx == 1
									w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Confirmed: &confirmed})
								} else {
									val := opt.Label
									w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Value: &val})
								}
								return
							}
							answers[step] = ToggleOption(curAns, opt.Label, q.Multiple)
							w.boardAnswers[board.ID] = answers
							w.boardCustom = ""
							if !q.Multiple {
								if next := NextUnanswered(answers, step); next >= 0 {
									w.boardStep[board.ID] = next
								}
							}
						}
					}
				})
			}

			if q.Reply != "none" {
				ph := q.Placeholder
				if ph == "" {
					ph = "或者直接输入你的回答…"
				}
				if q.Reply == "multiline" {
					c.Key("board-input:" + inputKey)
					if ui.TextArea(c, &w.boardCustom).
						Placeholder(ph).Lines(2, 6).FillWidth().Changed() {
						answers[step] = BoardAnswer{Text: w.boardCustom}
						w.boardAnswers[board.ID] = answers
					}
				} else {
					c.Key("board-input:" + inputKey)
					in := ui.TextInput(c, &w.boardCustom).
						Placeholder(ph).FillWidth()
					if in.Changed() {
						if strings.TrimSpace(w.boardCustom) != "" {
							answers[step] = BoardAnswer{Text: w.boardCustom}
						} else {
							answers[step] = BoardAnswer{Picked: curAns.Picked}
						}
						w.boardAnswers[board.ID] = answers
					}
					if in.Submitted() && strings.TrimSpace(w.boardCustom) != "" {
						if board.Source == "extension" && ext != nil {
							val := w.boardCustom
							w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Value: &val})
							return
						}
						if AllAnswered(answers) {
							w.submitAskBoard(board)
							return
						}
					}
				}
			}

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				if board.Source == "extension" && ext != nil && q.Reply != "none" {
					if ui.PrimaryButton(c, "提交").Key("board-submit").
						Disabled(strings.TrimSpace(w.boardCustom) == "").Clicked() {
						val := w.boardCustom
						w.respondExtDialog(ext, ExtensionUIResponse{ID: board.ID, Value: &val})
					}
				} else if board.Source == "ask" {
					if ui.PrimaryButton(c, "提交回答").Key("board-submit").
						Disabled(!AllAnswered(answers)).Clicked() {
						w.submitAskBoard(board)
					}
				}
			})
		})
	})
}

func (w *Workbench) viewExtensionStatus(c *ui.Context, pal Palette) {
	if len(w.extStatus) == 0 && len(w.extWidgets) == 0 {
		return
	}
	t := c.Theme()
	ui.Box(c).FillWidth().Padding(0, 24, 6, 24).Children(func() {
		ui.Column(c).MaxWidth(820).FillWidth().Padding(6, 12).Gap(4).Radius(8).
			Background(pal.StatusBarBg).Border(1, pal.BorderSubtle).Children(func() {
			if len(w.extStatus) > 0 {
				keys := make([]string, 0, len(w.extStatus))
				for k := range w.extStatus {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				ui.Row(c).Gap(12).Children(func() {
					for _, k := range keys {
						ui.Text(c, w.extStatus[k]).FontSize(12).TextColor(t.TextMuted)
					}
				})
			}
			if len(w.extWidgets) > 0 {
				keys := make([]string, 0, len(w.extWidgets))
				for k := range w.extWidgets {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				for _, k := range keys {
					for _, line := range w.extWidgets[k] {
						ui.Text(c, line).FontSize(12).TextColor(t.TextMuted)
					}
				}
			}
		})
	})
}

func (w *Workbench) viewComposer(c *ui.Context, pal Palette) {
	t := c.Theme()
	phase := w.currentPhase()
	streaming := phase == "turn"
	disabled := w.activeSessionID == "" || !w.connected

	ui.Box(c).FillWidth().Padding(0, 24, 16, 24).Children(func() {
		ui.Column(c).MaxWidth(820).FillWidth().Padding(10, 12).Gap(8).Radius(12).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			if len(w.attachments) > 0 {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					for i, att := range w.attachments {
						ui.Row(c).Padding(3, 8).Gap(6).Radius(6).Background(t.Surface).
							Border(1, pal.BorderSubtle).AlignItems(ui.Center).Children(func() {
							ui.Text(c, att.Name).FontSize(12).MaxLines(1)
							if i == len(w.attachments)-1 {
								if ui.Button(c, "清空").Key("clear-attachments").Padding(1, 5).Clicked() {
									w.clearAttachments(true)
								}
							}
						})
					}
				})
			}
			ph := "输入消息，@ 引用文件，/ 触发命令，Enter 发送…"
			if streaming {
				ph = "回复进行中，输入可插队发送，Esc 停止…"
			} else if disabled {
				ph = "先选择或新建一个会话…"
			}
			c.Key(fmt.Sprintf("composer-%d", w.composerKey))
			area := ui.TextArea(c, &w.draft).
				Placeholder(ph).
				Label("消息输入框").
				Lines(1, 8).
				FillWidth().
				Disabled(disabled).
				OnPaste(w.handleComposerPaste).
				OnTextKey(func(k ui.TextKey) bool {
					switch {
					case k.Key == ui.KeyEnter && k.Mods == 0:
						if strings.TrimSpace(k.Text()) != "" || (!streaming && len(w.attachments) > 0) {
							w.submitText(k.Text())
							k.SetText("")
						}
						return true
					case k.Key == ui.KeyEscape && k.Mods == 0:
						if w.composerTrigger != nil {
							w.composerTrigger = nil
							w.mentionResults = nil
							return true
						}
						if streaming {
							w.abortTurn()
							return true
						}
					}
					return false
				})
			if area.Changed() {
				w.updateComposerTrigger()
			}

			w.viewComposerControls(c, pal, streaming, disabled)
		})
	})
}

func joinTextParts(parts []ContentPart) string {
	var b strings.Builder
	for _, p := range parts {
		if p.Type == "text" && p.Text != "" {
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(p.Text)
		}
	}
	return b.String()
}

func formatSystemEvent(ev *SystemEvent) string {
	if ev == nil {
		return ""
	}
	switch ev.Kind {
	case "model_change":
		if ev.Model != nil {
			return "已切换模型：" + ev.Model.Provider + " / " + ev.Model.ID
		}
	case "thinking_level_change":
		return "思考深度已切换为：" + ev.ThinkingLevel
	case "compaction":
		return "上下文已压缩"
	case "compaction_failed":
		return "上下文压缩失败：" + ev.ErrorMessage
	case "extension_notice":
		return ev.Message
	case "extension_message":
		return joinTextParts(ev.Content)
	}
	return ""
}
