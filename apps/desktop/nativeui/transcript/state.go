package transcript

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript/genui"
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
	live          bool
	animateEnter  bool
}

func newRowSlot(r session.TimelineRow) *RowSlot {
	return &RowSlot{
		Key:           r.ID,
		ID:            r.ID,
		Role:          r.Role,
		InitStreaming: r.Streaming,
		live:          r.Live || r.Streaming,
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
	paneSeq           uint64
	panes             map[string]*SessionPane
	paneOrder         []*SessionPane
	activePane        *SessionPane
	PanesSig          *ui.Signal[[]*SessionPane]
	ActivePaneID      *ui.Signal[string]
	ActivePaneSig     *ui.Signal[*SessionPane]
	LoadingSig        *ui.Signal[bool]
	ActiveID          *ui.Signal[string]
	HistoryFailed     *ui.Signal[bool]
	HistoryError      *ui.Signal[string]
	OlderLoading      *ui.Signal[bool]
	expandRev         *ui.Signal[uint64]
	taskRev           *ui.Signal[uint64]
	Activity          *ui.Signal[*gateway.SessionActivity]
	ActivityLabel     *ui.Signal[string]
	ActivityOverride  *ui.Signal[string]
	ExtWorking        *ui.Signal[string]
	AwaitingTurn      *ui.Signal[bool]
	ClockRunning      *ui.Signal[bool]
	ClockSig          *ui.Signal[int64]
	LightboxOpen      *ui.Signal[bool]
	ForkOpen          *ui.Signal[bool]
	forkEntryID       string
	LightboxImages    *ui.Signal[[]LightboxImage]
	LightboxIndex     *ui.Signal[int]
	LightboxOrigin    ui.Rect
	lightboxToastID   string
	hub               *session.Hub
	Images            *kit.ImageStore
	Media             *kit.MediaStage
	openExternal      func(string)
	mermaidCache      *kit.MermaidCache
	diffCache         map[string]*diffCacheEntry
	codeCache         map[string]*codeCacheEntry
	mdFontRev         *ui.Signal[uint64]
	MDOpts            markdown.Options
	UserMDOpts        markdown.Options
	uiCtx             *ui.Context
	mdDark            bool
	mdUIFont          string
	mdUISize          float32
	mdLineHeight      float32
	mdCodeFont        string
	mdCodeSize        float32
	mdThemeReady      bool
	OnOpenFile        func(path string, line int)
	OnOpenFileRange   func(path string, line, endLine int)
	OnOpenFilePanel   func(path string, line int)
	OnOpenDiffPreview func(path string)
	OnOpenGitPanel    func(path string)
	IsGitRepo         func() bool
	OnOpenDir         func(path string)
	OnOpenAttachment  func(path string)
	OnAttachFile      func(path string)
	OnCiteFile        func(path string, dir bool)
	OpenPath          func(path string)
	RevealPath        func(path string)
	CanAttach         func() bool
	attachingLight    *ui.Signal[bool]
	OnOpenTerminal    func(id string)
	HasTerminal       func(id string) bool
	ReadTerminalMeta  func(id string) (session.TerminalSnapshot, bool)
	ReadTerminal      func(id string) (session.TerminalSnapshot, bool)
	OpenURL           func(url string)
	OnOpenSession     func(id string)
	OnOpenBoard       func()
	FindSubagent      func(session.SubagentSubject) string
	HasSessions       func() bool
	CanAnnotate       func() bool
	noteState
	revealState
	taskPreview    taskPreviewState
	genui          *genui.Host
	genuiAnswering *ui.Signal[string]
	OnNote         func(entryID, quote, comment string, send bool)
	Side           bool
	OnAddToChat    func(entryID, text string)
	OnAskSide      func(entryID, quote, target string)
	SideTargets    func() []SideTarget
	OnOpenQuote    func(sessionID, entryID, quote string)
	OnOpenCode     func(session.CodeQuote)
	pendingQuote   pendingQuote
}

func NewState(hub *session.Hub, openExternal func(string)) *State {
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
		taskRev:          ui.NewSignal(uint64(0)),
		Activity:         ui.NewSignalFunc[*gateway.SessionActivity](nil, activityEqual),
		ActivityLabel:    ui.NewSignal(locales.ActivityWorking()),
		ActivityOverride: ui.NewSignal(""),
		ExtWorking:       ui.NewSignal(""),
		AwaitingTurn:     ui.NewSignal(false),
		ClockRunning:     ui.NewSignal(false),
		ClockSig:         ui.NewSignal(time.Now().UnixMilli()),
		LightboxOpen:     ui.NewSignal(false),
		ForkOpen:         ui.NewSignal(false),
		LightboxImages:   ui.NewSignalFunc([]LightboxImage(nil), nil),
		LightboxIndex:    ui.NewSignal(0),
		attachingLight:   ui.NewSignal(false),
		hub:              hub,
		Images:           kit.NewImageStore(),
		Media:            kit.NewMediaStage(),
		openExternal:     openExternal,
		mermaidCache:     kit.NewMermaidCache(kit.DefaultMermaidCacheCap),
		diffCache:        make(map[string]*diffCacheEntry),
		codeCache:        make(map[string]*codeCacheEntry),
		mdFontRev:        ui.NewSignal(uint64(0)),
		noteState:        newNoteState(),
		genuiAnswering:   ui.NewSignal(""),
		taskPreview:      newTaskPreviewState(),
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
		LoadImage: func(ctx context.Context, rawURL string) (ui.ImageSource, error) {
			return loadMarkdownImage(ctx, hub, rawURL)
		},
	}
	st.UserMDOpts = st.userMarkdownOptions()
	kit.TableTools(&st.MDOpts)
	kit.TableTools(&st.UserMDOpts)
	return st
}

func (s *State) BumpTasks() {
	s.taskRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) ResetScroll() {
	clear(s.diffCache)
	clear(s.codeCache)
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

func (s *State) SyncStream(hub *session.Hub) {
	p := s.activePane
	n := len(hub.TranscriptItems)
	if n > 0 && n == p.lastSrcLen && p.lastSlot != nil && p.lastSlot.Role == "assistant" {
		last := &hub.TranscriptItems[n-1]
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
	rows, kept := p.timeline.Sync(hub, i18n.Locale())

	lastBusy := len(rows) > 0 && (rows[len(rows)-1].Streaming || (rows[len(rows)-1].Role == "tools" && rows[len(rows)-1].Live))
	if n := len(rows); n > 0 && rows[n-1].Genui != nil && rows[n-1].Genui.State == session.GenuiWaiting {
		lastBusy = true
	}
	hasActivity := hub.Transcript != nil && hub.Transcript.Snapshot.Activity != nil
	hasExtWorking := strings.TrimSpace(hub.ExtWorkingMessage) != ""
	showTurnTail := (hub.CurrentPhase() == "turn" || hub.AwaitingTurn() || hasActivity || hasExtWorking) && !lastBusy
	bucket := hub.PeekBucket(hub.ActiveSessionID)
	leadRole := ""
	leadText := ""
	if len(rows) > 0 && bucket != nil && bucket.HasMore {
		leadRole = "history-older"
	} else if title := s.sideContextTitle(hub, len(rows)); title != "" {
		leadRole = "side-context"
		leadText = locales.SideChatInheritedContext(title)
	}
	lead := 0
	if leadRole != "" {
		lead = 1
	}

	wasHydrated := p.hydrated
	if lead != p.lead || leadRole != p.leadRole || lead+kept > len(p.slots) {
		kept = 0
	}
	same := 0
	if kept > 0 {
		same = lead + kept
	}
	p.lead = lead
	p.leadRole = leadRole
	old := p.slots[same:]
	tail := make([]*RowSlot, 0, lead+len(rows)-same+1)
	if lead > 0 && same == 0 {
		tail = append(tail, s.slotFor(p, session.TimelineRow{ID: leadRole, Role: leadRole, Text: leadText}, false))
	} else if leadRole == "side-context" && len(p.slots) > 0 {
		p.slots[0].Text.Set(leadText)
	}
	for i := kept; i < len(rows); i++ {
		s.adoptReplacedSlot(p, hub, &rows[i])
		tail = append(tail, s.slotFor(p, rows[i], wasHydrated))
	}
	p.lastSlot = nil
	if n := len(tail); len(rows) > 0 && n > 0 {
		p.lastSlot = tail[n-1]
	} else if len(rows) > 0 {
		p.lastSlot = p.slots[same-1]
	}
	if showTurnTail {
		tail = append(tail, s.slotFor(p, session.TimelineRow{
			ID:          "turn-status-tail",
			Role:        "turn-tail",
			TurnStartAt: activeTurnStartAt(rows),
		}, wasHydrated))
	}

	stickToEnd := false
	if !slices.Equal(old, tail) {
		stickToEnd = wasHydrated && len(p.slots) > 0 && newUserRowsAtEnd(old, tail)
		shown := make(map[*RowSlot]struct{}, len(tail))
		for _, sl := range tail {
			shown[sl] = struct{}{}
		}
		for _, sl := range old {
			if _, ok := shown[sl]; !ok && p.slotsByID[sl.ID] == sl {
				delete(p.slotsByID, sl.ID)
			}
		}
		next := slices.Concat(p.slots[:same], tail)
		p.slots = next
		p.RowsSig.Set(next)
		if i := slices.IndexFunc(next, func(sl *RowSlot) bool { return sl.ID == p.keepRowID }); p.keepRowID != "" && i > 1 && p.listEl != nil {
			p.keepRowID = ""
			p.listEl.ScrollTo(i, style.Start)
		}
	}
	p.lastSrcLen = len(hub.TranscriptItems)
	if p.lastSrcLen > 0 {
		last := &hub.TranscriptItems[p.lastSrcLen-1]
		p.lastItemID = last.ID
		p.lastItemParts = len(last.Content)
	} else {
		p.lastItemID = ""
		p.lastItemParts = 0
	}

	if !wasHydrated && (len(rows) > 0 || !hub.LoadingSession) {
		p.hydrated = true
		if len(rows) > 1 {
			p.triggerFade(0, paneColdFade)
		}
	}
	s.SyncStatus(hub)
	if stickToEnd {
		s.stickToEnd()
	}
}

func (s *State) sideContextTitle(hub *session.Hub, rowCount int) string {
	if !s.Side {
		return ""
	}
	bucket := hub.PeekBucket(hub.ActiveSessionID)
	ready := rowCount > 0 || session.IsDraftSessionID(hub.ActiveSessionID) || (bucket != nil && bucket.HistoryReady && !bucket.HistoryFailed && !hub.LoadingSession)
	if !ready {
		return ""
	}
	return hub.SideInheritedParentTitle(hub.ActiveSessionID)
}

func (s *State) SyncSideContext(hub *session.Hub) {
	p := s.activePane
	if !s.Side || p == nil || p.leadRole == "history-older" {
		return
	}
	rowCount := len(p.slots) - p.lead
	title := s.sideContextTitle(hub, rowCount)
	if p.leadRole == "side-context" && len(p.slots) > 0 && title != "" {
		p.slots[0].Text.Set(locales.SideChatInheritedContext(title))
		return
	}
	if (title != "") != (p.leadRole == "side-context") {
		s.SyncRows(hub)
	}
}

func (s *State) adoptReplacedSlot(p *SessionPane, hub *session.Hub, r *session.TimelineRow) {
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

func (s *State) slotFor(p *SessionPane, r session.TimelineRow, animate bool) *RowSlot {
	if slot, ok := p.slotsByID[r.ID]; ok && slot.Role == r.Role {
		slot.update(r)
		return slot
	}
	slot := newRowSlot(r)
	slot.animateEnter = animate
	p.slotsByID[r.ID] = slot
	return slot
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
		lineHeight: ts.BodyLineHeight(),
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
	st.UserMDOpts.Theme = mt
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

func loadMarkdownImage(ctx context.Context, hub *session.Hub, rawURL string) (ui.ImageSource, error) {
	if strings.HasPrefix(rawURL, "/api/v1/") && hub != nil && hub.Client != nil {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		data, mimeType, err := hub.Client.FetchBytes(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		if len(data) > kit.ImageFileMaxBytes {
			return nil, os.ErrInvalid
		}
		if strings.Contains(mimeType, "svg") {
			return ui.ParseSVG(data)
		}
		return ui.DecodeBitmap(data)
	}
	cwd := ""
	if hub != nil {
		cwd = hub.ActiveCwd()
	}
	return loadMarkdownImageFromRoots(rawURL, cwd, kit.PiggyAttachmentDirs())
}

func loadMarkdownImageFromRoots(rawURL, cwd string, allowedAttachmentDirs []string) (ui.ImageSource, error) {
	if strings.HasPrefix(rawURL, "data:") {
		return kit.DecodeDataURL(rawURL)
	}
	if kit.HasNonFileScheme(rawURL) {
		return nil, os.ErrNotExist
	}
	p, ok := kit.ResolveLocalPath(rawURL, cwd)
	if !ok || !filepath.IsAbs(p) {
		return nil, os.ErrPermission
	}
	allowed := make([]string, 0, len(allowedAttachmentDirs)+1)
	if strings.TrimSpace(cwd) != "" {
		allowed = append(allowed, cwd)
	}
	allowed = append(allowed, allowedAttachmentDirs...)
	if !kit.IsPathWithinAny(p, allowed) {
		return nil, os.ErrPermission
	}
	enc, err := kit.ReadImageFile(p)
	if err != nil {
		return nil, err
	}
	return kit.DecodeImage(enc.Data, enc.MimeType)
}
