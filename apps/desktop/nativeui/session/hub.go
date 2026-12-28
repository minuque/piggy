package session

import (
	"context"
	"net/http"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type HubHooks struct {
	RunUI               func(func())
	OnCloseGuard        func(bool)
	Reconnect           func(manual bool)
	OnSessionsChange    func()
	OnActiveChange      func(sessionID string, promoted bool)
	OnTimelineChange    func()
	OnStreamDelta       func()
	OnStateChange       func()
	OnComposerReset     func()
	OnScrollToEnd       func()
	ReadDraft           func() string
	Answering           func() bool
	AttachmentOwner     func() string
	OnPrefsChange       func(gateway.UserPreferences)
	OnKeybindingsChange func(gateway.KeybindingsView)
	OnNotice            func(kind, text string)
	OnActionNotice      func(kind, text, actionLabel string, action func())
	OnSessionEvent      func(kind, sessionID, title, body string)
	SaveFile            func(defaultName, filterName, ext string, data []byte) error
	OnOpenTree          func()
	OnBoard             func(gateway.BoardSummary)
	OnDailyNote         func(gateway.DailyNote)
	OnDailyComments     func(date string, comments []gateway.DailyComment)
	ListTerminals       func(sessionID string) []TerminalSnapshot
	OpenTerminal        func(sessionID, termID string)
	StopTerminal        func(sessionID, termID string)
	ConfirmStop         func(StopRequest)
	PreviewWork         func(item WorkItem)
	OpenSideChat        func(parentID, sideID string)
}

type Hub struct {
	Client     gateway.GatewayClient
	DefaultCwd string
	HomeCwd    string
	Hooks      HubHooks

	ConnectionState
	CatalogState
	DraftState
	ExtensionRuntimeState
	ActiveViewState

	Prefs             gateway.UserPreferences
	ThemeOverride     int
	HideThinkingBlock bool
	Keybindings       gateway.KeybindingsView

	Buckets          map[string]*Bucket
	WatchedSessionID string
	SwitchSeq        uint64

	persist     *composerPersist
	savedDrafts map[string]savedDraft
	stash       []stashRecord
	StashPulse  uint64
	Daily       DailyBadge
	dailyTimer  *time.Timer

	parent         *Hub
	side           *Hub
	activeSideChat map[string]string
}

func NewHub(client gateway.GatewayClient, defaultCwd string, hooks HubHooks) *Hub {
	h := &Hub{
		Client:     client,
		DefaultCwd: defaultCwd,
		Hooks:      hooks,
		Prefs:      DefaultPreferences(),
		CatalogState: CatalogState{
			Drafts:       make(map[string]gateway.SessionMetadata),
			Finished:     make(map[string]string),
			Cards:        make(map[string]gateway.SessionCard),
			Archives:     make(map[string]int64),
			WorkspaceGit: make(map[string]gateway.WorkspaceGit),
		},
		ExtensionRuntimeState: ExtensionRuntimeState{
			ExtStatus:   make(map[string]string),
			answeredExt: make(map[string]string),
		},
		ActiveViewState: ActiveViewState{
			ExpandedTools:    make(map[string]bool),
			ExpandedThinking: make(map[string]bool),
			contextFetch:     make(map[string]bool),
		},
		Buckets:     make(map[string]*Bucket),
		savedDrafts: make(map[string]savedDraft),
	}
	h.initComposerStore()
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
	h.syncSide()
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
	h.syncSide()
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
			h.resetConnection(err)
		})
	})
}

func (h *Hub) resetConnection(err error) {
	h.Connected = false
	h.WatchedSessionID = ""
	h.detachBuckets()
	if h.side != nil {
		h.side.detachBuckets()
		h.syncSide()
	}
	switch {
	case err == nil:
		h.emitStateChanged()
	case h.Hooks.Reconnect != nil:
		h.reconnect(false)
	default:
		h.ShowConnectionLost(locales.GatewayDisconnected(err.Error()))
	}
}

func (h *Hub) detachBuckets() {
	h.WatchedSessionID = ""
	for _, b := range h.Buckets {
		b.Attached = false
		if b.Transcript != nil {
			b.Transcript.Disconnect()
		}
	}
}

func (h *Hub) ShowConnectionLost(message string) {
	h.Connecting = false
	h.Connected = false
	h.ConnError = message
	h.emitSessionEvent("error", "", "piggy", message)
	h.emitStateChanged()
}

func (h *Hub) Reconnect() {
	if h.Connecting {
		return
	}
	if h.Hooks.Reconnect == nil {
		h.Start()
		return
	}
	h.reconnect(true)
}

func (h *Hub) reconnect(manual bool) {
	h.Connecting = true
	h.ConnError = ""
	h.emitStateChanged()
	h.Hooks.Reconnect(manual)
}

func (h *Hub) AttachClient(client gateway.GatewayClient) {
	old := h.Client
	h.Client = client
	if old != nil && old != client {
		old.OnEvent(nil)
		old.OnDisconnect(nil)
		_ = old.Close()
		h.resetConnection(nil)
	}
	if h.Client != nil {
		h.BindClientEvents()
	}
	h.syncSide()
}

func (h *Hub) Close() {
	if h.dailyTimer != nil {
		h.dailyTimer.Stop()
	}
	if h.persist != nil {
		h.scheduleComposerPersist()
		h.persist.flush()
	}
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
			h.RefreshDaily()
			h.emitStateChanged()
		})
	}()
}

func (h *Hub) ApplyPreferences(p gateway.UserPreferences) {
	p = NormalizePreferences(p)
	h.Prefs = p
	h.ThemeOverride = ThemeOverrideFor(p.Theme)
	h.syncSide()
	if h.Hooks.OnPrefsChange != nil {
		h.Hooks.OnPrefsChange(p)
	}
}
