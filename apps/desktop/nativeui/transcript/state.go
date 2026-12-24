package transcript

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type RowSlot struct {
	Key           string
	ID            string
	Role          string
	InitStreaming bool
	Row           *ui.Signal[session.TimelineRow]
	Text          *ui.Signal[string]
	Done          *ui.Signal[bool]
	Streaming     *ui.Signal[bool]
	LastInTurn    *ui.Signal[bool]
	TurnStartAt   *ui.Signal[int64]
	IsError       *ui.Signal[bool]
	Aborted       *ui.Signal[bool]
	ErrorMessage  *ui.Signal[string]
	body          *markdown.ViewElement
	flying        bool
	animateEnter  bool
}

func newRowSlot(r session.TimelineRow) *RowSlot {
	return &RowSlot{
		Key:           r.ID,
		ID:            r.ID,
		Role:          r.Role,
		InitStreaming: r.Streaming,
		Row:           ui.NewSignalFunc(r, nil),
		Text:          ui.NewSignal(r.Text),
		Done:          ui.NewSignal(!r.Streaming),
		Streaming:     ui.NewSignal(r.Streaming),
		LastInTurn:    ui.NewSignal(r.LastInTurn),
		TurnStartAt:   ui.NewSignal(r.TurnStartAt),
		IsError:       ui.NewSignal(r.IsError),
		Aborted:       ui.NewSignal(r.Aborted),
		ErrorMessage:  ui.NewSignal(r.ErrorMessage),
	}
}

type State struct {
	paneSeq          uint64
	panes            map[string]*SessionPane
	paneOrder        []*SessionPane
	activePane       *SessionPane
	PanesSig         *ui.Signal[[]*SessionPane]
	ActivePaneID     *ui.Signal[string]
	ActivePaneSig    *ui.Signal[*SessionPane]
	LoadingSig       *ui.Signal[bool]
	ActiveID         *ui.Signal[string]
	HistoryFailed    *ui.Signal[bool]
	HistoryError     *ui.Signal[string]
	OlderLoading     *ui.Signal[bool]
	expandRev        *ui.Signal[uint64]
	Activity         *ui.Signal[*gateway.SessionActivity]
	ActivityLabel    *ui.Signal[string]
	ActivityOverride *ui.Signal[string]
	ExtWorking       *ui.Signal[string]
	ClockRunning     *ui.Signal[bool]
	ClockSig         *ui.Signal[int64]
	LightboxOpen     *ui.Signal[bool]
	ForkOpen         *ui.Signal[bool]
	forkEntryID      string
	LightboxImages   *ui.Signal[[]LightboxImage]
	LightboxIndex    *ui.Signal[int]
	ImageRev         *ui.Signal[uint64]
	hub              *session.Hub
	Images           *kit.ImageStore
	openExternal     func(string)
	queueDragging    *ui.Signal[bool]
	ImageCache       map[string]ui.ImageSource
	imageLoading     map[string]bool
	imageFailed      map[string]bool
	mermaidCache     map[string]mermaidEntry
	diffCache        map[string]*diffCacheEntry
	codeCache        map[string]*codeCacheEntry
	mdFontRev        *ui.Signal[uint64]
	MDOpts           markdown.Options
	UserMDOpts       markdown.Options
	uiCtx            *ui.Context
	mdDark           bool
	mdUIFont         string
	mdUISize         float32
	mdLineHeight     float32
	mdCodeFont       string
	mdCodeSize       float32
	mdThemeReady     bool
	OnOpenFile       func(path string, line int)
	OnOpenTerminal   func(id string)
	HasTerminal      func(id string) bool
	OnOpenSession    func(id string)
	OnOpenDaily      func(date string)
	OnOpenBoard      func()
	OnEditMermaid    func(source string)
	FindSubagent     func(session.SubagentSubject) string
	FindPeer         func(session.PeerSubject) string
	FindDispatch     func(session.DispatchSubject) string
	HasSessions      func() bool
	CanAnnotate      func() bool
	noteState
	revealState
	OnNote func(entryID, quote, comment string, send bool)
}

func NewState(hub *session.Hub, openExternal func(string)) *State {
	images := kit.NewImageStore(func(fn func()) {
		if hub == nil {
			fn()
			return
		}
		hub.RunUI(fn)
	})
	initialPane := newSessionPane(1, "")
	st := &State{
		paneSeq:          1,
		panes:            map[string]*SessionPane{"": initialPane},
		paneOrder:        []*SessionPane{initialPane},
		activePane:       initialPane,
		PanesSig:         ui.NewSignalFunc([]*SessionPane{initialPane}, nil),
		ActivePaneID:     ui.NewSignal(""),
		ActivePaneSig:    ui.NewSignal(initialPane),
		LoadingSig:       ui.NewSignal(false),
		ActiveID:         ui.NewSignal(""),
		HistoryFailed:    ui.NewSignal(false),
		HistoryError:     ui.NewSignal(""),
		OlderLoading:     ui.NewSignal(false),
		expandRev:        ui.NewSignal(uint64(0)),
		Activity:         ui.NewSignalFunc[*gateway.SessionActivity](nil, activityEqual),
		ActivityLabel:    ui.NewSignal(locales.ActivityWorking()),
		ActivityOverride: ui.NewSignal(""),
		ExtWorking:       ui.NewSignal(""),
		ClockRunning:     ui.NewSignal(false),
		ClockSig:         ui.NewSignal(time.Now().UnixMilli()),
		LightboxOpen:     ui.NewSignal(false),
		ForkOpen:         ui.NewSignal(false),
		queueDragging:    ui.NewSignal(false),
		LightboxImages:   ui.NewSignalFunc([]LightboxImage(nil), nil),
		LightboxIndex:    ui.NewSignal(0),
		ImageRev:         images.Rev,
		hub:              hub,
		Images:           images,
		openExternal:     openExternal,
		ImageCache:       make(map[string]ui.ImageSource),
		imageLoading:     make(map[string]bool),
		imageFailed:      make(map[string]bool),
		mermaidCache:     make(map[string]mermaidEntry),
		diffCache:        make(map[string]*diffCacheEntry),
		codeCache:        make(map[string]*codeCacheEntry),
		mdFontRev:        ui.NewSignal(uint64(0)),
		noteState:        newNoteState(),
	}
	st.MDOpts = markdown.Options{
		ShareSelection: true,
		CodeBlock:      st.viewCodeBlock,
		AnchorBlock:    st.quoteBlock,
		Reveal: &markdown.Reveal{
			Unit:    markdown.ByWord,
			CatchUp: 220 * time.Millisecond,
			Fade:    180 * time.Millisecond,
		},
		OnLink:    st.onLink,
		LinkMenu:  st.linkMenu,
		LinkColor: partLinkColor,
		LinkIcon:  partLinkIcon,
		LoadImage: func(rawURL string) (ui.ImageSource, error) {
			return loadMarkdownImage(hub, rawURL)
		},
	}
	st.UserMDOpts = st.userMarkdownOptions()
	return st
}

func (s *State) ResetScroll() {
	clear(s.diffCache)
	clear(s.codeCache)
	clear(s.imageFailed)
	s.CloseLightbox()
	old := s.activePane
	id := ""
	if old != nil {
		id = old.ID
		old.stopLoadOlderTimer()
		s.paneOrder = slices.DeleteFunc(s.paneOrder, func(it *SessionPane) bool { return it == old })
		delete(s.panes, id)
	}
	p := s.createPane(id)
	s.publishPanes()
	s.setActivePane(p)
}

func (s *State) LoadOlder(hub *session.Hub) {
	p := s.activePane
	if len(p.slots) > 1 {
		p.keepRowID = p.slots[1].ID
	}
	hub.LoadOlderHistory(hub.ActiveSessionID)
}

func (s *State) HoldPlace() {
	if s.activePane.listEl != nil {
		s.activePane.listEl.HoldPlace()
	}
}

func (s *State) SyncStatus(hub *session.Hub) {
	s.LoadingSig.Set(hub.LoadingSession)
	s.ActiveID.Set(hub.ActiveSessionID)
	failed := false
	errMsg := ""
	b := hub.PeekBucket(hub.ActiveSessionID)
	if b != nil && b.HistoryFailed && len(s.activePane.slots) == 0 {
		failed = true
		errMsg = b.HistoryError
	}
	s.OlderLoading.Set(b != nil && b.LoadingOlder)
	if b == nil || !b.LoadingOlder {
		s.activePane.keepRowID = ""
	}
	s.HistoryFailed.Set(failed)
	s.HistoryError.Set(errMsg)
	var act *gateway.SessionActivity
	if hub.Transcript != nil && hub.Transcript.Snapshot.Activity != nil {
		cp := *hub.Transcript.Snapshot.Activity
		act = &cp
	}
	s.Activity.Set(act)
	override := formatActivityText(act, 0, false)
	s.ActivityOverride.Set(override)
	extWorking := strings.TrimSpace(hub.ExtWorkingMessage)
	s.ExtWorking.Set(extWorking)
	switch {
	case override != "":
		s.ActivityLabel.Set(override)
	case extWorking != "":
		s.ActivityLabel.Set(extWorking)
	default:
		s.ActivityLabel.Set(locales.ActivityWorking())
	}
	s.ClockRunning.Set(hub.CurrentPhase() == "turn" || act != nil || extWorking != "" || s.liveElapsed())
}

func (s *State) liveElapsed() bool {
	for _, slot := range s.activePane.slots {
		if slot.Streaming.Peek() || slot.Row.Peek().Live {
			return true
		}
	}
	return false
}

func activityEqual(a, b *gateway.SessionActivity) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func formatActivityText(act *gateway.SessionActivity, nowMs int64, withCountdown bool) string {
	if act == nil {
		return ""
	}
	switch act.Kind {
	case "compaction":
		if reason := strings.TrimSpace(act.Reason); reason != "" {
			return locales.ActivityCompactingReason(session.FirstLine(reason))
		}
		return locales.ActivityCompacting()
	case "retry":
		parts := []string{locales.ActivityRetrying()}
		if act.Attempt > 0 && act.MaxAttempts > 0 {
			parts = append(parts, locales.ActivityAttemptOf(act.Attempt, act.MaxAttempts))
		} else if act.Attempt > 0 {
			parts = append(parts, locales.ActivityAttempt(act.Attempt))
		}
		if summary := session.SummarizeModelError(act.ErrorMessage); summary != "" {
			parts = append(parts, summary)
		}
		if withCountdown && act.RetryAt > 0 && nowMs > 0 {
			if remMs := act.RetryAt - nowMs; remMs > 0 {
				sec := (remMs + 999) / 1000
				parts = append(parts, locales.ActivityRetryIn(int(sec)))
			}
		}
		return strings.Join(parts, " · ")
	}
	return ""
}

func (s *State) FormatActivityOverride(nowMs int64) string {
	return formatActivityText(s.Activity.Get(), nowMs, true)
}

func (s *State) IsRetrying() bool {
	act := s.Activity.Get()
	return act != nil && act.Kind == "retry"
}

func (s *State) FormatActivityLabel(nowMs int64) string {
	if ov := s.FormatActivityOverride(nowMs); ov != "" {
		return ov
	}
	if msg := s.ExtWorking.Get(); msg != "" {
		return msg
	}
	return locales.ActivityWorking()
}

func (s *State) SyncStream(hub *session.Hub) {
	p := s.activePane
	n := len(hub.TranscriptItems)
	if n > 0 && n == p.lastSrcLen && p.lastSlot != nil && p.lastSlot.Role == "assistant" {
		last := hub.TranscriptItems[n-1]
		if last.ID == p.lastItemID &&
			last.Role == "assistant" &&
			last.Status == "streaming" &&
			len(last.Content) == p.lastItemParts &&
			p.lastSlot.ID == last.ID {
			txt := session.JoinTextParts(last.Content)
			if txt != p.lastSlot.Text.Peek() {
				p.lastSlot.Text.Set(txt)
				return
			}
		}
	}
	s.SyncRows(hub)
}

func (s *State) SyncRows(hub *session.Hub) {
	p := s.activePane
	var toolStarts map[string]int64
	var fullOutputs map[string]gateway.TranscriptItem
	var timings []gateway.TurnTiming
	hasOlder := false
	if b := hub.PeekBucket(hub.ActiveSessionID); b != nil {
		toolStarts = b.ToolStartedAt
		fullOutputs = b.FullToolOutputs
		timings = b.Timings
		hasOlder = b.HasMore
	}
	phase := hub.CurrentPhase()
	retrying := phase == "retry"
	if hub.Transcript != nil && hub.Transcript.Snapshot.Activity != nil && hub.Transcript.Snapshot.Activity.Kind == "retry" {
		retrying = true
	}
	rows := session.BuildTimelineRows(hub.TranscriptItems, timings, toolStarts, fullOutputs, phase == "turn", hub.ActiveExternalTurn(), retrying)
	if hub.HideThinkingBlock {
		rows = session.FilterHiddenThinking(rows)
	}

	lastBusy := len(rows) > 0 && (rows[len(rows)-1].Streaming || (rows[len(rows)-1].Role == "tools" && rows[len(rows)-1].Live))
	hasActivity := hub.Transcript != nil && hub.Transcript.Snapshot.Activity != nil
	hasExtWorking := strings.TrimSpace(hub.ExtWorkingMessage) != ""
	showTurnTail := (phase == "turn" || hasActivity || hasExtWorking) && !lastBusy
	queued := s.queueRows(p, hub.ActiveQueue(), hub.EditingQueueID())
	hasOlder = hasOlder && len(rows) > 0
	lead := 0
	if hasOlder {
		lead = 1
	}
	total := lead + len(rows) + len(queued)
	if showTurnTail {
		total++
	}

	wasHydrated := p.hydrated
	prevSlots := make(map[*RowSlot]struct{}, len(p.slots))
	for _, sl := range p.slots {
		prevSlots[sl] = struct{}{}
	}

	next := make([]*RowSlot, 0, total)
	seen := make(map[string]struct{}, total)
	listChanged := len(p.slots) != total

	if hasOlder {
		next = s.appendSlot(p, next, session.TimelineRow{ID: "history-older", Role: "history-older"}, seen, &listChanged, false)
	}

	for _, r := range rows {
		s.adoptReplacedSlot(p, hub, r)
		next = s.appendSlot(p, next, r, seen, &listChanged, wasHydrated)
	}

	if showTurnTail {
		next = s.appendSlot(p, next, session.TimelineRow{
			ID:          "turn-status-tail",
			Role:        "turn-tail",
			TurnStartAt: activeTurnStartAt(rows),
		}, seen, &listChanged, wasHydrated)
	}

	for _, r := range queued {
		next = s.appendSlot(p, next, r, seen, &listChanged, wasHydrated)
	}

	stickToEnd := wasHydrated && len(prevSlots) > 0 && newUserRowsAtEnd(prevSlots, next)

	for id := range p.slotsByID {
		if _, ok := seen[id]; !ok {
			delete(p.slotsByID, id)
		}
	}

	p.slots = next
	if len(rows) > 0 {
		p.lastSlot = next[lead+len(rows)-1]
	} else {
		p.lastSlot = nil
	}
	p.lastSrcLen = len(hub.TranscriptItems)
	if p.lastSrcLen > 0 {
		last := hub.TranscriptItems[p.lastSrcLen-1]
		p.lastItemID = last.ID
		p.lastItemParts = len(last.Content)
	} else {
		p.lastItemID = ""
		p.lastItemParts = 0
	}

	if listChanged {
		p.RowsSig.Set(next)
		if i := slices.IndexFunc(next, func(sl *RowSlot) bool { return sl.ID == p.keepRowID }); p.keepRowID != "" && i > 1 && p.listEl != nil {
			p.keepRowID = ""
			p.listEl.ScrollTo(i, style.Start)
		}
	}
	if !wasHydrated && (len(rows) > 0 || len(queued) > 0 || !hub.LoadingSession) {
		p.hydrated = true
		if len(rows) > 1 || len(queued) > 1 {
			p.triggerFade(0, paneColdFade)
		}
	}
	s.SyncStatus(hub)
	if stickToEnd {
		s.stickToEnd()
	}
}

func (s *State) adoptReplacedSlot(p *SessionPane, hub *session.Hub, r session.TimelineRow) {
	if p.slotsByID[r.ID] != nil {
		return
	}
	base, suffix, _ := strings.Cut(r.ID, ":")
	old := hub.ReplacedFrom(base)
	if old == "" {
		return
	}
	if suffix != "" {
		old += ":" + suffix
	}
	slot := p.slotsByID[old]
	if slot == nil || slot.Role != r.Role {
		return
	}
	delete(p.slotsByID, old)
	slot.ID = r.ID
	p.slotsByID[r.ID] = slot
}

func (s *State) appendSlot(p *SessionPane, next []*RowSlot, r session.TimelineRow, seen map[string]struct{}, changed *bool, animate bool) []*RowSlot {
	seen[r.ID] = struct{}{}
	slot, ok := p.slotsByID[r.ID]
	if !ok || slot.Role != r.Role {
		slot = newRowSlot(r)
		slot.animateEnter = animate
		p.slotsByID[r.ID] = slot
		*changed = true
		if animate && r.Role == "user" && strings.HasPrefix(r.ID, "echo-") && time.Since(time.UnixMilli(r.Timestamp)) < time.Second {
			slot.flying = true
		}
	} else {
		slot.update(r)
	}
	if !*changed && (len(next) >= len(p.slots) || p.slots[len(next)] != slot) {
		*changed = true
	}
	return append(next, slot)
}

type mdThemeKey struct {
	dark       bool
	bodyFont   string
	bodySize   float32
	lineHeight float32
	codeFont   string
	codeSize   float32
}

func readMarkdownThemeKey(c *ui.Context, ts *theme.ThemeState) mdThemeKey {
	return mdThemeKey{
		dark:       c.Theme().Dark,
		bodyFont:   ts.BodyFont(),
		bodySize:   ts.MarkdownSize.Get(),
		lineHeight: ts.MarkdownLineHeight.Get(),
		codeFont:   ts.CodeFont.Get(),
		codeSize:   ts.CodeSize.Get(),
	}
}

func applyMarkdownTheme(c *ui.Context, ts *theme.ThemeState, st *State, key mdThemeKey) {
	if st.mdThemeReady &&
		st.mdDark == key.dark &&
		st.mdUIFont == key.bodyFont &&
		st.mdUISize == key.bodySize &&
		st.mdLineHeight == key.lineHeight &&
		st.mdCodeFont == key.codeFont &&
		st.mdCodeSize == key.codeSize {
		return
	}
	mt := ts.MarkdownTheme(c.Theme())
	typographyChanged := st.mdThemeReady && (st.mdDark != key.dark ||
		st.mdUIFont != key.bodyFont ||
		st.mdUISize != key.bodySize ||
		st.mdLineHeight != key.lineHeight ||
		st.mdCodeFont != key.codeFont ||
		st.mdCodeSize != key.codeSize)
	st.MDOpts.Theme = mt
	st.UserMDOpts.Theme = ts.UserMarkdownTheme(c.Theme())
	st.mdDark = key.dark
	st.mdUIFont = key.bodyFont
	st.mdUISize = key.bodySize
	st.mdLineHeight = key.lineHeight
	st.mdCodeFont = key.codeFont
	st.mdCodeSize = key.codeSize
	st.mdThemeReady = true
	if typographyChanged {
		st.mdFontRev.Update(func(v uint64) uint64 { return v + 1 })
	}
}

func loadMarkdownImage(hub *session.Hub, rawURL string) (ui.ImageSource, error) {
	if strings.HasPrefix(rawURL, "/api/v1/") && hub != nil && hub.Client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		data, mimeType, err := hub.Client.FetchBytes(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		if strings.Contains(mimeType, "svg") {
			return ui.ParseSVG(data)
		}
		return ui.DecodeBitmap(data)
	}
	if strings.HasPrefix(rawURL, "data:") {
		comma := strings.IndexByte(rawURL, ',')
		if comma > 0 {
			header := rawURL[:comma]
			payload := rawURL[comma+1:]
			var data []byte
			var err error
			if strings.Contains(header, ";base64") {
				data, err = base64.StdEncoding.DecodeString(payload)
			} else {
				data = []byte(payload)
			}
			if err != nil {
				return nil, err
			}
			if strings.Contains(header, "svg") {
				return ui.ParseSVG(data)
			}
			return ui.DecodeBitmap(data)
		}
	}
	if strings.Contains(rawURL, "://") {
		return nil, os.ErrNotExist
	}
	p := strings.TrimPrefix(rawURL, "file:")
	if !filepath.IsAbs(p) && hub != nil {
		if cwd := hub.ActiveCwd(); cwd != "" {
			p = filepath.Join(cwd, filepath.FromSlash(p))
		}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(filepath.Ext(p), ".svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmap(data)
}
