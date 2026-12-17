package session

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type HubHooks struct {
	RunUI               func(func())
	OnCloseGuard        func(bool)
	OnSessionsChange    func()
	OnActiveChange      func(sessionID string, promoted bool)
	OnTimelineChange    func()
	OnStreamDelta       func()
	OnStateChange       func()
	OnComposerReset     func()
	OnScrollToEnd       func()
	ReadDraft           func() string
	AttachmentOwner     func() string
	OnPrefsChange       func(gateway.UserPreferences)
	OnKeybindingsChange func(gateway.KeybindingsView)
	OnNotice            func(kind, text string)
	OnActionNotice      func(kind, text, actionLabel string, action func())
	OnSessionEvent      func(kind, sessionID, title, body string)
}

type Hub struct {
	Client     gateway.GatewayClient
	DefaultCwd string
	Hooks      HubHooks

	Connected  bool
	Connecting bool
	ConnError  string

	Prefs             gateway.UserPreferences
	ThemeOverride     int
	HideThinkingBlock bool
	Keybindings       gateway.KeybindingsView

	Sessions        []gateway.SessionMetadata
	Subagents       []gateway.SessionMetadata
	Drafts          map[string]gateway.SessionMetadata
	Finished        map[string]string
	Cards           map[string]gateway.SessionCard
	Archives        map[string]int64
	WorkspaceGit    map[string]gateway.WorkspaceGit
	Models          []gateway.ModelMetadata
	DefaultModel    gateway.ModelRef
	DefaultThinking string
	ScopedModels    bool

	Buckets          map[string]*Bucket
	WatchedSessionID string
	SwitchSeq        uint64

	ActiveSessionID string
	Transcript      *TranscriptState
	TranscriptItems []gateway.TranscriptItem
	ContextUsage    *gateway.ContextUsageEstimate
	contextFetch    map[string]bool
	LoadingSession  bool
	Attaching       bool

	Draft               string
	AttachmentBatch     string
	Attachments         []StagedAttachment
	Pasted              []string
	WorkspaceSkills     []gateway.ComposerCommand
	WorkspacePrompts    []gateway.ComposerCommand
	WorkspaceExtensions []gateway.ComposerCommand

	ExpandedTools    map[string]bool
	ExpandedThinking map[string]bool

	ExtDialogs         []PendingExtensionDialog
	ExtStatus          map[string]string
	ExtWidgets         []gateway.ExtensionUIWidget
	ExtTitle           string
	ExtWorkingMessage  string
	ExtensionsOutdated bool
	answeredExt        map[string]string
}

func NewHub(client gateway.GatewayClient, defaultCwd string, hooks HubHooks) *Hub {
	h := &Hub{
		Client:           client,
		DefaultCwd:       defaultCwd,
		Hooks:            hooks,
		Prefs:            DefaultPreferences(),
		Drafts:           make(map[string]gateway.SessionMetadata),
		Finished:         make(map[string]string),
		Cards:            make(map[string]gateway.SessionCard),
		Archives:         make(map[string]int64),
		WorkspaceGit:     make(map[string]gateway.WorkspaceGit),
		Buckets:          make(map[string]*Bucket),
		ExpandedTools:    make(map[string]bool),
		ExpandedThinking: make(map[string]bool),
		ExtStatus:        make(map[string]string),
		answeredExt:      make(map[string]string),
		contextFetch:     make(map[string]bool),
	}
	if client != nil {
		h.BindClientEvents()
	}
	return h
}

func (h *Hub) RunUI(fn func()) {
	if h.Hooks.RunUI != nil {
		h.Hooks.RunUI(fn)
		return
	}
	fn()
}

func (h *Hub) Notify(kind, text string) {
	if h.Hooks.OnNotice != nil {
		h.Hooks.OnNotice(kind, text)
	}
}

func (h *Hub) emitSessionEvent(kind, sessionID, title, body string) {
	if h.Hooks.OnSessionEvent != nil {
		h.Hooks.OnSessionEvent(kind, sessionID, title, body)
	}
}

func (h *Hub) SetHideThinkingBlock(hide bool) {
	if h.HideThinkingBlock == hide {
		return
	}
	h.HideThinkingBlock = hide
	h.emitTimelineChanged()
}

func (h *Hub) emitSessionsChanged() {
	if h.Hooks.OnSessionsChange != nil {
		h.Hooks.OnSessionsChange()
	}
}

func (h *Hub) emitActiveChanged() {
	h.emitActive(false)
}

func (h *Hub) emitActive(promoted bool) {
	if h.Hooks.OnActiveChange != nil {
		h.Hooks.OnActiveChange(h.ActiveSessionID, promoted)
	}
}

func (h *Hub) emitTimelineChanged() {
	if h.Hooks.OnTimelineChange != nil {
		h.Hooks.OnTimelineChange()
	}
}

func (h *Hub) emitStreamDelta() {
	if h.Hooks.OnStreamDelta != nil {
		h.Hooks.OnStreamDelta()
	} else if h.Hooks.OnTimelineChange != nil {
		h.Hooks.OnTimelineChange()
	}
}

func (h *Hub) emitStateChanged() {
	if h.Hooks.OnStateChange != nil {
		h.Hooks.OnStateChange()
	}
}

func (h *Hub) emitComposerReset() {
	if h.Hooks.OnComposerReset != nil {
		h.Hooks.OnComposerReset()
	}
}

func (h *Hub) emitScrollToEnd() {
	if h.Hooks.OnScrollToEnd != nil {
		h.Hooks.OnScrollToEnd()
	}
}

func (h *Hub) BindClientEvents() {
	if h.Client == nil {
		return
	}
	client := h.Client
	client.OnEvent(func(ev gateway.ServerEvent) {
		h.RunUI(func() {
			if h.Client != client {
				return
			}
			h.HandleServerEvent(ev)
		})
	})
	client.OnDisconnect(func(err error) {
		h.RunUI(func() {
			if h.Client != client {
				return
			}
			h.Connected = false
			h.WatchedSessionID = ""
			for _, b := range h.Buckets {
				b.Attached = false
				if b.Transcript != nil {
					b.Transcript.ForgetRevision()
				}
			}
			if err != nil {
				h.ConnError = locales.GatewayDisconnected(err.Error())
				h.emitSessionEvent("error", "", "piggy", h.ConnError)
			}
			h.emitStateChanged()
		})
	})
}

func (h *Hub) AttachClient(client gateway.GatewayClient) {
	old := h.Client
	h.Client = client
	if old != nil && old != client {
		old.OnEvent(nil)
		old.OnDisconnect(nil)
		_ = old.Close()
	}
	if h.Client != nil {
		h.BindClientEvents()
	}
}

func (h *Hub) Close() {
	if h.Client != nil {
		_ = h.Client.Close()
	}
}

func (h *Hub) Start() {
	if h.Client == nil || h.Connecting {
		return
	}
	h.Connecting = true
	h.ConnError = ""
	h.emitStateChanged()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.Client.Connect(ctx)
		if err != nil {
			h.RunUI(func() {
				h.Connecting = false
				h.Connected = false
				h.ConnError = locales.GatewayConnectFailed(err.Error())
				h.emitStateChanged()
			})
			return
		}
		cards, _ := h.Client.SessionCards(ctx)
		archives, _ := h.Client.SessionArchives(ctx)
		prefs, _, _ := h.Client.Preferences(ctx)
		var piSettings gateway.PiSettingsPayload
		hasPi := h.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings?scope=global", nil, &piSettings) == nil
		keybindings, hasKeybindings := h.loadKeybindings(ctx)
		h.RunUI(func() {
			h.Connecting = false
			h.Connected = true
			h.ConnError = ""
			if hasPi {
				h.HideThinkingBlock = piSettings.HideThinkingBlock
			}
			if hasKeybindings {
				h.ApplyKeybindings(keybindings)
			}
			for _, card := range cards {
				h.Cards[card.ID] = card
			}
			if archives != nil {
				h.Archives = archives
			}
			if prefs != nil {
				h.ApplyPreferences(*prefs)
			}
			h.ApplyServerSnapshot(*snap)
			h.ReattachSessionsAfterConnect()
			h.emitStateChanged()
		})
	}()
}

func (h *Hub) ReattachSessionsAfterConnect() {
	for id, b := range h.Buckets {
		if id != h.ActiveSessionID && !IsDraftSessionID(id) && b.ShouldStayAttached() {
			h.ReattachAfterConnect(id)
		}
	}
	if h.ActiveSessionID != "" {
		h.ReattachAfterConnect(h.ActiveSessionID)
	}
}

func (h *Hub) ReattachAfterConnect(sessionID string) {
	if h.Client == nil || sessionID == "" {
		return
	}
	b := h.Bucket(sessionID)
	h.loadHistory(b, sessionID, func() { h.reattachAfterHistory(sessionID) })
}

func (h *Hub) reattachAfterHistory(sessionID string) {
	after := h.Bucket(sessionID).historyAnchor()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.Client.AttachSession(ctx, sessionID, false, after)
		if err != nil {
			h.RunUI(func() {
				h.SyncWatchedSession()
			})
			return
		}
		h.RunUI(func() {
			b := h.Bucket(sessionID)
			b.Attached = true
			h.ApplySessionSnapshot(*snap)
			if h.ActiveSessionID == sessionID {
				h.RefreshContextUsage(sessionID)
				h.RefreshWorkspaceCommands(snap.Cwd, sessionID)
			} else if !b.ShouldStayAttached() {
				h.RetireBackgroundSession(sessionID)
			}
		})
	}()
}

func (h *Hub) ApplyPreferences(p gateway.UserPreferences) {
	p = NormalizePreferences(p)
	h.Prefs = p
	h.ThemeOverride = ThemeOverrideFor(p.Theme)
	if h.Hooks.OnPrefsChange != nil {
		h.Hooks.OnPrefsChange(p)
	}
}

func (h *Hub) Bucket(id string) *Bucket {
	if id == "" {
		return nil
	}
	if b, ok := h.Buckets[id]; ok {
		return b
	}
	b := NewBucket(id)
	h.Buckets[id] = b
	return b
}

func (h *Hub) PeekBucket(id string) *Bucket {
	if id == "" {
		return nil
	}
	return h.Buckets[id]
}

func (h *Hub) ActiveBucket() *Bucket {
	return h.Bucket(h.ActiveSessionID)
}

func (h *Hub) SaveActiveToBucket() {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil {
		return
	}
	if h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	b.Draft = h.Draft
	b.AttachmentBatch = h.AttachmentBatch
	b.Attachments = slices.Clone(h.Attachments)
	b.Pasted = slices.Clone(h.Pasted)
	b.ExtStatus = h.ExtStatus
	b.ExtWidgets = h.ExtWidgets
	b.ExtTitle = h.ExtTitle
	b.ExtWorking = h.ExtWorkingMessage
	b.ExtOutdated = h.ExtensionsOutdated
	b.ExpandedTools = h.ExpandedTools
	b.ExpandedThink = h.ExpandedThinking
	if h.Transcript != nil && h.Transcript.Snapshot.ID == b.ID {
		b.Transcript = h.Transcript
	}
	b.ContextUsage = h.ContextUsage
}

func (h *Hub) SyncActiveFromBucket() {
	b := h.ActiveBucket()
	if b == nil {
		h.Draft = ""
		h.AttachmentBatch = ""
		h.Attachments = nil
		h.Pasted = nil
		h.Transcript = nil
		h.TranscriptItems = nil
		h.ContextUsage = nil
		h.mirrorExtensionUI(nil)
		h.ExpandedTools = make(map[string]bool)
		h.ExpandedThinking = make(map[string]bool)
		return
	}
	h.Draft = b.Draft
	h.AttachmentBatch = b.AttachmentBatch
	h.Attachments = slices.Clone(b.Attachments)
	h.Pasted = slices.Clone(b.Pasted)
	h.Transcript = b.Transcript
	h.TranscriptItems = b.Items()
	h.ContextUsage = b.ContextUsage
	h.mirrorExtensionUI(b)
	h.ExpandedTools = b.ExpandedTools
	h.ExpandedThinking = b.ExpandedThink
}

func (h *Hub) SessionPhase(id string) string {
	b := h.PeekBucket(id)
	if b != nil {
		return b.Phase()
	}
	return "idle"
}

func (h *Hub) CurrentPhase() string {
	if h.Transcript != nil && h.Transcript.Snapshot.Phase != "" {
		return h.Transcript.Snapshot.Phase
	}
	return h.SessionPhase(h.ActiveSessionID)
}

func (h *Hub) CanDeleteSession(id string) bool {
	if id == h.ActiveSessionID || h.IsSessionRunning(id) {
		return false
	}
	b := h.PeekBucket(id)
	return b == nil || !b.ShouldStayAttached()
}

func (h *Hub) IsSessionRunning(id string) bool {
	b := h.PeekBucket(id)
	if b != nil && b.LiveRunning {
		return true
	}
	if id == h.ActiveSessionID && h.CurrentPhase() != "idle" {
		return true
	}
	return false
}

func (h *Hub) IsSessionAwaitingAnswer(id string) bool {
	for i := range h.ExtDialogs {
		if h.ExtDialogs[i].SessionID == id {
			return true
		}
	}
	for _, s := range h.Sessions {
		if s.ID == id && s.AwaitingAnswer {
			return true
		}
	}
	return false
}

func (h *Hub) AnySessionRunning() bool {
	if h.CurrentPhase() != "idle" {
		return true
	}
	for _, b := range h.Buckets {
		if b.LiveRunning {
			return true
		}
	}
	return false
}

func (h *Hub) SyncCloseGuard() {
	if h.Hooks.OnCloseGuard != nil {
		h.Hooks.OnCloseGuard(h.AnySessionRunning())
	}
}

func (h *Hub) ActiveTimings() []gateway.TurnTiming {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil {
		return nil
	}
	return b.Timings
}

func (h *Hub) ActiveExternalTurn() bool {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil {
		return false
	}
	return b.ExternalTurn
}

func (h *Hub) ActiveCwd() string {
	if IsDraftSessionID(h.ActiveSessionID) {
		if cwd := DraftSessionCwd(h.ActiveSessionID); cwd != "" {
			return cwd
		}
	}
	if h.Transcript != nil && h.Transcript.Snapshot.Cwd != "" {
		return h.Transcript.Snapshot.Cwd
	}
	for _, s := range h.Sessions {
		if s.ID == h.ActiveSessionID && s.Cwd != "" {
			return s.Cwd
		}
	}
	return h.DefaultCwd
}

func (h *Hub) SessionTitle(s gateway.SessionMetadata) string {
	if IsDraftSessionID(s.ID) {
		if b := h.PeekBucket(s.ID); b != nil {
			if first := firstDraftLine(b.Draft); first != "" {
				return first
			}
		}
		return locales.NewSession()
	}
	if strings.TrimSpace(s.SessionName) != "" {
		return strings.TrimSpace(s.SessionName)
	}
	if card, ok := h.Cards[s.ID]; ok && strings.TrimSpace(card.FirstMessage) != "" {
		first := strings.ReplaceAll(strings.TrimSpace(card.FirstMessage), "\n", " ")
		runes := []rune(first)
		if len(runes) > 36 {
			return string(runes[:36]) + "…"
		}
		return first
	}
	if len(s.ID) > 8 {
		return locales.SessionFallbackTitle(s.ID[:8])
	}
	return locales.NewSession()
}

func ProjectName(cwd string) string {
	if strings.TrimSpace(cwd) == "" {
		return locales.NoFolder()
	}
	base := filepath.Base(cwd)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return cwd
	}
	return base
}

func (h *Hub) ChildSessionsOf(parentID string) []gateway.SessionMetadata {
	var out []gateway.SessionMetadata
	for _, s := range h.Sessions {
		if s.ParentSessionID == parentID {
			out = append(out, s)
		}
	}
	return out
}
