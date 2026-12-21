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
	flying        bool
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
	SessionEpoch     *ui.Signal[uint64]
	RowsSig          *ui.Signal[[]*RowSlot]
	LoadingSig       *ui.Signal[bool]
	ActiveID         *ui.Signal[string]
	HistoryFailed    *ui.Signal[bool]
	HistoryError     *ui.Signal[string]
	OlderLoading     *ui.Signal[bool]
	keepRowID        string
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
	listEl           *ui.ListElement[*RowSlot, string]
	atEnd            *ui.Signal[bool]
	visible          *ui.Signal[[2]int]
	glide            *pendingGlide
	loadOlderTimer   *time.Timer
	loadOlderDone    bool
	flashID          *ui.Signal[string]
	flash            *ui.Animated
	slotsByID        map[string]*RowSlot
	slots            []*RowSlot
	queueShowAll     bool
	queueDragging    *ui.Signal[bool]
	lastSlot         *RowSlot
	lastSrcLen       int
	lastItemID       string
	lastItemParts    int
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
	HasSessions      func() bool
}

func NewState(hub *session.Hub, openExternal func(string)) *State {
	images := kit.NewImageStore(func(fn func()) {
		if hub == nil {
			fn()
			return
		}
		hub.RunUI(fn)
	})
	st := &State{
		SessionEpoch:     ui.NewSignal(uint64(0)),
		RowsSig:          ui.NewSignalFunc([]*RowSlot(nil), nil),
		LoadingSig:       ui.NewSignal(false),
		ActiveID:         ui.NewSignal(""),
		HistoryFailed:    ui.NewSignal(false),
		HistoryError:     ui.NewSignal(""),
		OlderLoading:     ui.NewSignal(false),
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
		slotsByID:        make(map[string]*RowSlot),
		ImageCache:       make(map[string]ui.ImageSource),
		imageLoading:     make(map[string]bool),
		imageFailed:      make(map[string]bool),
		mermaidCache:     make(map[string]mermaidEntry),
		diffCache:        make(map[string]*diffCacheEntry),
		codeCache:        make(map[string]*codeCacheEntry),
		mdFontRev:        ui.NewSignal(uint64(0)),
		atEnd:            ui.NewSignal(true),
		visible:          ui.NewSignal([2]int{}),
		flashID:          ui.NewSignal(""),
	}
	st.MDOpts = markdown.Options{
		ShareSelection: true,
		CodeBlock:      st.viewCodeBlock,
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
	clear(s.slotsByID)
	clear(s.diffCache)
	clear(s.codeCache)
	clear(s.imageFailed)
	s.slots = nil
	s.queueShowAll = false
	s.lastSlot = nil
	s.lastSrcLen = 0
	s.lastItemID = ""
	s.lastItemParts = 0
	s.listEl = nil
	s.glide = nil
	s.stopLoadOlderTimer()
	s.loadOlderDone = false
	s.flashID.Set("")
	s.atEnd.Set(true)
	s.CloseLightbox()
	s.RowsSig.Set(nil)
	s.SessionEpoch.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) LoadOlder(hub *session.Hub) {
	if len(s.slots) > 1 {
		s.keepRowID = s.slots[1].ID
	}
	hub.LoadOlderHistory(hub.ActiveSessionID)
}

func (s *State) HoldPlace() {
	if s.listEl != nil {
		s.listEl.HoldPlace()
	}
}

func (s *State) ScrollToRowID(entryID string) bool {
	if s.listEl == nil || entryID == "" {
		return false
	}
	prefix := entryID + ":"
	for i, sl := range s.slots {
		if sl.ID == entryID || strings.HasPrefix(sl.ID, prefix) {
			s.glideTo(i, style.Center)
			s.flashRow(sl.ID)
			return true
		}
	}
	return false
}

func (s *State) SyncStatus(hub *session.Hub) {
	s.LoadingSig.Set(hub.LoadingSession)
	s.ActiveID.Set(hub.ActiveSessionID)
	failed := false
	errMsg := ""
	b := hub.PeekBucket(hub.ActiveSessionID)
	if b != nil && b.HistoryFailed && len(s.slots) == 0 {
		failed = true
		errMsg = b.HistoryError
	}
	s.OlderLoading.Set(b != nil && b.LoadingOlder)
	if b == nil || !b.LoadingOlder {
		s.keepRowID = ""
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
	for _, slot := range s.slots {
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
	n := len(hub.TranscriptItems)
	if n > 0 && n == s.lastSrcLen && s.lastSlot != nil && s.lastSlot.Role == "assistant" {
		last := hub.TranscriptItems[n-1]
		if last.ID == s.lastItemID &&
			last.Role == "assistant" &&
			last.Status == "streaming" &&
			len(last.Content) == s.lastItemParts &&
			s.lastSlot.ID == last.ID {
			txt := session.JoinTextParts(last.Content)
			if txt != s.lastSlot.Text.Peek() {
				s.lastSlot.Text.Set(txt)
				return
			}
		}
	}
	s.SyncRows(hub)
}

func (s *State) SyncRows(hub *session.Hub) {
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
	queued := s.queueRows(hub.ActiveQueue(), hub.EditingQueueID())
	hasOlder = hasOlder && len(rows) > 0
	lead := 0
	if hasOlder {
		lead = 1
	}
	total := lead + len(rows) + len(queued)
	if showTurnTail {
		total++
	}

	prevSlots := make(map[*RowSlot]struct{}, len(s.slots))
	for _, sl := range s.slots {
		prevSlots[sl] = struct{}{}
	}

	next := make([]*RowSlot, 0, total)
	seen := make(map[string]struct{}, total)
	listChanged := len(s.slots) != total

	if hasOlder {
		next = s.appendSlot(next, session.TimelineRow{ID: "history-older", Role: "history-older"}, seen, &listChanged)
	}

	for _, r := range rows {
		s.adoptReplacedSlot(hub, r)
		next = s.appendSlot(next, r, seen, &listChanged)
	}

	if showTurnTail {
		next = s.appendSlot(next, session.TimelineRow{
			ID:          "turn-status-tail",
			Role:        "turn-tail",
			TurnStartAt: activeTurnStartAt(rows),
		}, seen, &listChanged)
	}

	for _, r := range queued {
		next = s.appendSlot(next, r, seen, &listChanged)
	}

	stickToEnd := len(prevSlots) > 0 && newUserRowsAtEnd(prevSlots, next)

	for id := range s.slotsByID {
		if _, ok := seen[id]; !ok {
			delete(s.slotsByID, id)
		}
	}

	s.slots = next
	if len(rows) > 0 {
		s.lastSlot = next[lead+len(rows)-1]
	} else {
		s.lastSlot = nil
	}
	s.lastSrcLen = len(hub.TranscriptItems)
	if s.lastSrcLen > 0 {
		last := hub.TranscriptItems[s.lastSrcLen-1]
		s.lastItemID = last.ID
		s.lastItemParts = len(last.Content)
	} else {
		s.lastItemID = ""
		s.lastItemParts = 0
	}

	if listChanged {
		backfill := len(s.RowsSig.Peek()) == 0 && (len(hub.TranscriptItems) > 1 || len(queued) > 1)
		s.RowsSig.Set(next)
		if backfill {
			s.SessionEpoch.Update(func(v uint64) uint64 { return v + 1 })
		}
		if i := slices.IndexFunc(next, func(sl *RowSlot) bool { return sl.ID == s.keepRowID }); s.keepRowID != "" && i > 1 && s.listEl != nil {
			s.keepRowID = ""
			s.listEl.ScrollTo(i, style.Start)
		}
	}
	s.SyncStatus(hub)
	if stickToEnd {
		s.stickToEnd()
	}
}

func (s *State) adoptReplacedSlot(hub *session.Hub, r session.TimelineRow) {
	if s.slotsByID[r.ID] != nil {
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
	slot := s.slotsByID[old]
	if slot == nil || slot.Role != r.Role {
		return
	}
	delete(s.slotsByID, old)
	slot.ID = r.ID
	s.slotsByID[r.ID] = slot
}

func (s *State) appendSlot(next []*RowSlot, r session.TimelineRow, seen map[string]struct{}, changed *bool) []*RowSlot {
	seen[r.ID] = struct{}{}
	slot, ok := s.slotsByID[r.ID]
	if !ok || slot.Role != r.Role {
		slot = newRowSlot(r)
		s.slotsByID[r.ID] = slot
		*changed = true
		if r.Role == "user" && strings.HasPrefix(r.ID, "echo-") && time.Since(time.UnixMilli(r.Timestamp)) < time.Second {
			slot.flying = true
		}
	} else {
		slot.update(r)
	}
	if !*changed && (len(next) >= len(s.slots) || s.slots[len(next)] != slot) {
		*changed = true
	}
	return append(next, slot)
}

func syncMarkdownTheme(c *ui.Context, ts *theme.ThemeState, st *State) {
	t := c.Theme()
	bodyFont := ts.BodyFont()
	bodySize := ts.MarkdownSize.Get()
	lineHeight := ts.MarkdownLineHeight.Get()
	codeFont := ts.CodeFont.Get()
	codeSize := ts.CodeSize.Get()
	if st.mdThemeReady &&
		st.mdDark == t.Dark &&
		st.mdUIFont == bodyFont &&
		st.mdUISize == bodySize &&
		st.mdLineHeight == lineHeight &&
		st.mdCodeFont == codeFont &&
		st.mdCodeSize == codeSize {
		return
	}
	mt := ts.MarkdownTheme(t)
	typographyChanged := st.mdThemeReady && (st.mdDark != t.Dark ||
		st.mdUIFont != bodyFont ||
		st.mdUISize != bodySize ||
		st.mdLineHeight != lineHeight ||
		st.mdCodeFont != codeFont ||
		st.mdCodeSize != codeSize)
	st.MDOpts.Theme = mt
	st.UserMDOpts.Theme = mt
	st.mdDark = t.Dark
	st.mdUIFont = bodyFont
	st.mdUISize = bodySize
	st.mdLineHeight = lineHeight
	st.mdCodeFont = codeFont
	st.mdCodeSize = codeSize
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
