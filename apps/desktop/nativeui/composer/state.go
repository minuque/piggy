package composer

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unsafe"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type MentionTrigger struct {
	Kind      string
	Query     string
	StartRune int
	EndRune   int
}

type MenuItem struct {
	Key     string
	Kind    string
	Name    string
	Detail  string
	Header  bool
	Query   string
	Active  bool
	Model   gateway.ModelRef
	Effort  string
	Chevron bool
}

type Answer struct {
	Key              string
	RequestID        string
	Text             string
	Placeholder      string
	Editable         bool
	AllowAttachments bool
}

type Subagent struct {
	Name     string
	Archived bool
}

type AnswerPort struct {
	Current     func() Answer
	SubmitLabel func() string
	CanSubmit   func() bool
	Change      func(string)
	Submit      func()
}

type gitDiffCacheEntry struct {
	diff      *gateway.GitDiff
	fetchedAt time.Time
}

const (
	gitDiffCacheTTL = 15 * time.Second
	stopTimeout     = 10 * time.Second
)

type State struct {
	ComposerKey          *ui.Signal[int]
	Doc                  *richtext.Document
	DraftSig             *ui.Signal[string]
	Trigger              *ui.Signal[*MentionTrigger]
	MentionResults       *ui.Signal[[]gateway.FileSearchEntry]
	MentionLoading       *ui.Signal[bool]
	MenuItems            *ui.Signal[[]MenuItem]
	MenuSel              *ui.Signal[string]
	MenuSub              *ui.Signal[string]
	MenuList             *ui.ListElement[MenuItem, string]
	LastMentionQuery     string
	ModelMenuOpen        *ui.Signal[bool]
	ModelFilter          *ui.Signal[string]
	HomeMode             *ui.Signal[bool]
	Multiline            *ui.Signal[bool]
	RichText             *ui.Signal[bool]
	StreamingSig         *ui.Signal[bool]
	StoppingSig          *ui.Signal[bool]
	DisabledSig          *ui.Signal[bool]
	ReadonlySig          *ui.Signal[bool]
	SubagentSig          *ui.Signal[Subagent]
	UnfinishedSig        *ui.Signal[bool]
	AnswerSig            *ui.Signal[Answer]
	Answers              AnswerPort
	GuardRev             *ui.Signal[uint64]
	guard                TypingGuard
	OnShortcut           func(key ui.Key, mods ui.Modifiers, empty bool) bool
	AttachmentsSig       *ui.Signal[[]session.StagedAttachment]
	PastedSig            *ui.Signal[[]string]
	StashEntriesSig      *ui.Signal[[]session.StashEntry]
	StashOpen            *ui.Signal[bool]
	EditingQueueSig      *ui.Signal[bool]
	EditingQueueIndexSig *ui.Signal[int]
	QueueSavingSig       *ui.Signal[bool]
	StashPulseSig        *ui.Signal[uint64]
	HasModelPicker       *ui.Signal[bool]
	CurrentModelSig      *ui.Signal[gateway.ModelRef]
	CurrentThinkingSig   *ui.Signal[string]
	ThinkingLevelsSig    *ui.Signal[[]string]
	ModelRev             *ui.Signal[uint64]
	ActiveCwdSig         *ui.Signal[string]
	HasWorkspaceGitSig   *ui.Signal[bool]
	WorkspaceGitSig      *ui.Signal[gateway.WorkspaceGit]
	GitDiffSig           *ui.Signal[*gateway.GitDiff]
	GitDiffOpen          *ui.Signal[bool]
	gitDiffCache         map[string]gitDiffCacheEntry
	gitDiffPending       string
	SingleLineWidth      float32
	Input                ui.Element
	RefocusInput         bool
	refocusing           bool
	Composing            bool
	stopSeq              uint64
	stopSessionID        string
	stopTimer            *time.Timer
	Images               *kit.ImageStore
	Theme                *theme.ThemeState
	OnOpenQuote          func(session.ReplyQuote)
	OnOpenBoard          func()
	quoteEdit            quoteEdit
	Queue                queueTray
	shellBang            string
	modelSource          modelSource
}

type modelSource struct {
	models    []gateway.ModelMetadata
	favorites []string
	model     gateway.ModelRef
	thinking  string
}

func (m modelSource) same(next modelSource) bool {
	return len(m.models) == len(next.models) && unsafe.SliceData(m.models) == unsafe.SliceData(next.models) &&
		m.model == next.model && m.thinking == next.thinking && slices.Equal(m.favorites, next.favorites)
}

func (s *State) syncModelSource(hub *session.Hub) {
	next := modelSource{hub.Models, hub.Prefs.FavoriteModels, hub.DefaultModel, hub.DefaultThinking}
	if s.modelSource.same(next) {
		return
	}
	s.modelSource = next
	s.ModelRev.Update(func(v uint64) uint64 { return v + 1 })
}

func NewState() *State {
	return &State{
		ComposerKey:          ui.NewSignal(0),
		Doc:                  richtext.NewDocument(richtext.NewText("")),
		DraftSig:             ui.NewSignal(""),
		Trigger:              ui.NewSignalFunc((*MentionTrigger)(nil), nil),
		MentionResults:       ui.NewSignalFunc([]gateway.FileSearchEntry(nil), nil),
		MentionLoading:       ui.NewSignal(false),
		MenuItems:            ui.NewSignalFunc([]MenuItem(nil), nil),
		MenuSel:              ui.NewSignal(""),
		MenuSub:              ui.NewSignal(""),
		ModelMenuOpen:        ui.NewSignal(false),
		ModelFilter:          ui.NewSignal(""),
		HomeMode:             ui.NewSignal(false),
		Multiline:            ui.NewSignal(false),
		RichText:             ui.NewSignal(true),
		StreamingSig:         ui.NewSignal(false),
		StoppingSig:          ui.NewSignal(false),
		DisabledSig:          ui.NewSignal(true),
		ReadonlySig:          ui.NewSignal(false),
		SubagentSig:          ui.NewSignal(Subagent{}),
		UnfinishedSig:        ui.NewSignal(false),
		AnswerSig:            ui.NewSignal(Answer{}),
		GuardRev:             ui.NewSignal(uint64(0)),
		guard:                NewTypingGuard(),
		AttachmentsSig:       ui.NewSignalFunc([]session.StagedAttachment(nil), func(a, b []session.StagedAttachment) bool { return len(a)+len(b) == 0 }),
		PastedSig:            ui.NewSignalFunc([]string(nil), slices.Equal),
		StashEntriesSig:      ui.NewSignalFunc([]session.StashEntry(nil), slices.Equal),
		StashOpen:            ui.NewSignal(false),
		EditingQueueSig:      ui.NewSignal(false),
		EditingQueueIndexSig: ui.NewSignal(0),
		QueueSavingSig:       ui.NewSignal(false),
		StashPulseSig:        ui.NewSignal(uint64(0)),
		HasModelPicker:       ui.NewSignal(false),
		CurrentModelSig:      ui.NewSignal(gateway.ModelRef{}),
		CurrentThinkingSig:   ui.NewSignal(""),
		ThinkingLevelsSig:    ui.NewSignalFunc([]string(nil), slices.Equal),
		ModelRev:             ui.NewSignal(uint64(0)),
		ActiveCwdSig:         ui.NewSignal(""),
		HasWorkspaceGitSig:   ui.NewSignal(false),
		WorkspaceGitSig:      ui.NewSignal(gateway.WorkspaceGit{}),
		GitDiffSig:           ui.NewSignalFunc((*gateway.GitDiff)(nil), nil),
		GitDiffOpen:          ui.NewSignal(false),
		gitDiffCache:         make(map[string]gitDiffCacheEntry),
		quoteEdit:            newQuoteEdit(),
		Queue:                newQueueTray(),
	}
}

func (s *State) PlainDraft() string {
	return s.Doc.Text().String()
}

func (s *State) Empty() bool {
	return s.shellBang == "" && s.PlainDraft() == ""
}

func (s *State) VisibleAttachments() []session.StagedAttachment {
	atts := s.AttachmentsSig.Get()
	key := s.AnswerSig.Get().Key
	if key == "" {
		return atts
	}
	return slices.DeleteFunc(slices.Clone(atts), func(a session.StagedAttachment) bool {
		return a.Owner != "" && a.Owner != key
	})
}

func (s *State) Answering() bool {
	return s.AnswerSig.Peek().Key != ""
}

func (s *State) clearStopping() {
	s.stopSeq++
	s.stopSessionID = ""
	if s.stopTimer != nil {
		s.stopTimer.Stop()
		s.stopTimer = nil
	}
	s.StoppingSig.Set(false)
}

func (s *State) RequestStop(hub *session.Hub) {
	if hub == nil || s.StoppingSig.Peek() || hub.CurrentPhase() == "idle" {
		return
	}
	s.stopSeq++
	seq := s.stopSeq
	s.stopSessionID = hub.ActiveSessionID
	s.StoppingSig.Set(true)
	if s.stopTimer != nil {
		s.stopTimer.Stop()
	}
	s.stopTimer = time.AfterFunc(stopTimeout, func() {
		hub.RunUI(func() {
			if s.stopSeq == seq {
				s.clearStopping()
			}
		})
	})
	hub.AbortTurn(func(err error) {
		if err != nil && s.stopSeq == seq {
			s.clearStopping()
		}
	})
}

func (s *State) RequestGitDiff(hub *session.Hub, cwd string) {
	if hub == nil || hub.Client == nil || cwd == "" {
		return
	}
	if entry, ok := s.gitDiffCache[cwd]; ok && time.Since(entry.fetchedAt) < gitDiffCacheTTL {
		s.GitDiffSig.Set(entry.diff)
		return
	}
	if s.gitDiffPending == cwd {
		return
	}
	s.gitDiffPending = cwd
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		diff, err := hub.Client.GitDiff(ctx, cwd)
		hub.RunUI(func() {
			if s.gitDiffPending == cwd {
				s.gitDiffPending = ""
			}
			if err != nil {
				return
			}
			s.gitDiffCache[cwd] = gitDiffCacheEntry{diff: diff, fetchedAt: time.Now()}
			if s.ActiveCwdSig.Peek() == cwd {
				s.GitDiffSig.Set(diff)
			}
		})
	}()
}

func (s *State) updateGuard(next TypingGuard) {
	prev := s.guard
	s.guard = next
	if sameHeld(prev.held, next.held) && (!next.HasHeld() || prev.lastTyped.Equal(next.lastTyped)) {
		return
	}
	s.GuardRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) GuardRequests(now time.Time, requestIDs []string) {
	s.updateGuard(UpdateTypingGuard(s.guard, TypingGuardEvent{Kind: TypingGuardRequests, RequestIDs: requestIDs, Now: now}))
}

func (s *State) GuardType(now time.Time) {
	s.updateGuard(UpdateTypingGuard(s.guard, TypingGuardEvent{Kind: TypingGuardType, Now: now}))
}

func (s *State) GuardFocus() {
	s.updateGuard(UpdateTypingGuard(s.guard, TypingGuardEvent{Kind: TypingGuardFocus}))
}

func (s *State) GuardBlur() {
	s.updateGuard(UpdateTypingGuard(s.guard, TypingGuardEvent{Kind: TypingGuardBlur}))
}

func (s *State) GuardSend() {
	s.updateGuard(UpdateTypingGuard(s.guard, TypingGuardEvent{Kind: TypingGuardSend}))
}

func (s *State) GuardIdle() {
	s.updateGuard(UpdateTypingGuard(s.guard, TypingGuardEvent{Kind: TypingGuardIdle}))
}

func (s *State) SyncGuardFocus(focused bool) {
	if s.guard.focused == focused {
		return
	}
	if focused {
		s.GuardFocus()
		return
	}
	s.GuardBlur()
}

func (s *State) Reset(draft string) {
	s.StashOpen.Set(false)
	if s.Answering() {
		return
	}
	s.setDoc(draft)
	s.ComposerKey.Update(func(v int) int { return v + 1 })
	s.DraftSig.Set(draft)
	s.CloseMenu()
	s.Multiline.Set(strings.Contains(draft, "\n"))
}

func (s *State) appendDraftToken(hub *session.Hub, token string) {
	if token == "" || s.Answering() {
		return
	}
	cur := s.Draft()
	next := token + " "
	if strings.TrimSpace(cur) != "" {
		sep := " "
		if strings.HasSuffix(cur, " ") || strings.HasSuffix(cur, "\n") {
			sep = ""
		}
		next = cur + sep + token + " "
	}
	s.Reset(next)
	plain := s.PlainDraft()
	end := len([]rune(plain))
	s.Doc.Edit(func(e *richtext.Edit) {
		if !strings.HasSuffix(plain, " ") {
			e.ReplaceString(end, end, " ", richtext.Attributes{})
			end++
		}
		e.Select(end, end)
	})
	s.Doc.SetTypingAttributes(richtext.Attributes{})
	if hub != nil {
		hub.Draft = s.Draft()
	}
	s.RefocusInput = true
	if s.Input.Valid() {
		s.Input.Focus()
	}
}

func (s *State) AppendReference(hub *session.Hub, relPath string) {
	ref := "@" + strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(relPath), "\\", "/"), "./")
	if ref == "@" {
		return
	}
	s.appendDraftToken(hub, ref)
}

func (s *State) AppendSessionReference(hub *session.Hub, sessionID, title string) {
	if label, href, ok := session.SessionContextLink(sessionID, title); ok {
		s.appendDraftToken(hub, "["+label+"]("+href+")")
	}
}

func (s *State) AppendTerminalReference(hub *session.Hub, sessionID, terminalID, title, text string) {
	s.appendDraftToken(hub, session.FormatTerminalContextRef(sessionID, terminalID, title, text))
}

func (s *State) AppendBrowserReference(hub *session.Hub, sessionID, tabID, pageURL, selector, summary string) {
	s.appendDraftToken(hub, session.FormatBrowserContextRef(sessionID, tabID, pageURL, selector, summary))
}

func lookupWorkspaceGit(m map[string]gateway.WorkspaceGit, cwd string) (gateway.WorkspaceGit, bool) {
	if len(m) == 0 || cwd == "" {
		return gateway.WorkspaceGit{}, false
	}
	if g, ok := m[cwd]; ok {
		return g, true
	}
	key := session.CanonicalProjectKey(cwd)
	for k, v := range m {
		if session.CanonicalProjectKey(k) == key {
			return v, true
		}
	}
	return gateway.WorkspaceGit{}, false
}

func editingQueueIndex(hub *session.Hub) int {
	id := hub.EditingQueueID()
	if id == "" {
		return 0
	}
	followIdx := 0
	for _, q := range hub.ActiveQueue() {
		if q.Kind == "follow_up" {
			followIdx++
			if q.ID == id {
				return followIdx
			}
		}
	}
	if idx := slices.IndexFunc(hub.ActiveQueue(), func(q gateway.QueuedMessage) bool { return q.ID == id }); idx >= 0 {
		return idx + 1
	}
	return 1
}

func (s *State) SyncHub(ts *theme.ThemeState, hub *session.Hub) {
	streaming := hub.CurrentPhase() != "idle"
	if s.StoppingSig.Peek() && (!streaming || (s.stopSessionID != "" && s.stopSessionID != hub.ActiveSessionID)) {
		s.clearStopping()
	}
	unfinished := hub.ActiveExternalTurn()
	hasTarget := hub.ActiveSessionID != "" || hub.HomeTargetCwd() != ""
	disabled := !hasTarget || !hub.Connected || unfinished
	readonly := hub.ActiveReadonly()
	prevReadonly := s.ReadonlySig.Peek()
	name, archived, _ := hub.ActiveSubagent()
	s.SubagentSig.Set(Subagent{Name: name, Archived: archived})
	s.UnfinishedSig.Set(unfinished)
	s.StreamingSig.Set(streaming)
	s.ReadonlySig.Set(readonly)
	if readonly != prevReadonly {
		if trig := s.Trigger.Peek(); trig != nil && trig.Kind == "slash" {
			s.MenuSub.Set("")
			s.setMenuItems(s.slashMenuItems(hub, s.PlainDraft(), trig))
		}
	}
	if rich := hub.Prefs.ComposerRichText; rich != s.RichText.Peek() {
		s.RichText.Set(rich)
		if !s.Answering() {
			s.setDoc(hub.Draft)
		}
	}
	s.DisabledSig.Set(disabled)
	s.AttachmentsSig.Set(slices.Clone(hub.Attachments))
	s.PastedSig.Set(slices.Clone(hub.Pasted))
	s.StashEntriesSig.Set(hub.StashEntries())
	s.StashPulseSig.Set(hub.StashPulse)
	editing := hub.EditingQueue()
	s.EditingQueueSig.Set(editing)
	if editing {
		s.EditingQueueIndexSig.Set(editingQueueIndex(hub))
	} else {
		s.EditingQueueIndexSig.Set(0)
	}
	s.QueueSavingSig.Set(hub.QueueEditSaving())
	s.syncQueue(hub)

	cwd := hub.ActiveCwd()
	if cwd != s.ActiveCwdSig.Peek() {
		s.ActiveCwdSig.Set(cwd)
		s.GitDiffOpen.Set(false)
		if entry, ok := s.gitDiffCache[cwd]; ok && time.Since(entry.fetchedAt) < gitDiffCacheTTL {
			s.GitDiffSig.Set(entry.diff)
		} else {
			s.GitDiffSig.Set(nil)
		}
	}
	if git, ok := lookupWorkspaceGit(hub.WorkspaceGit, cwd); ok {
		s.HasWorkspaceGitSig.Set(true)
		s.WorkspaceGitSig.Set(git)
	} else {
		s.HasWorkspaceGitSig.Set(false)
		s.WorkspaceGitSig.Set(gateway.WorkspaceGit{})
	}

	model, curLevel, hasModel := hub.ActiveModel()
	s.HasModelPicker.Set(hasTarget)
	s.CurrentModelSig.Set(model)
	if hasModel && findModelMeta(hub.Models, model) != nil {
		levels := hub.ThinkingOptionsForActive()
		s.ThinkingLevelsSig.Set(levels)
		if len(levels) > 0 && curLevel == "" && hub.Transcript != nil {
			curLevel = levels[0]
		}
		s.CurrentThinkingSig.Set(curLevel)
	} else {
		s.ThinkingLevelsSig.Set(nil)
		s.CurrentThinkingSig.Set("")
	}
	s.syncModelSource(hub)
	s.UpdateMultiline(ts, hub)
}

func (st *State) inputFocused() bool {
	return st.Input.Valid() && st.Input.Focused()
}

func (st *State) UpdateMultiline(ts *theme.ThemeState, hub *session.Hub) {
	if st.Composing && st.inputFocused() {
		return
	}
	next := shouldUseMultiline(ts, st, hub)
	if next != st.Multiline.Peek() {
		if st.inputFocused() {
			st.RefocusInput = true
		}
		st.Multiline.Set(next)
	}
}

func (st *State) applyAnswer(ts *theme.ThemeState, hub *session.Hub, next, prev Answer) {
	if next.Key != "" && st.StashOpen.Peek() {
		st.StashOpen.Set(false)
	}
	st.AnswerSig.Set(next)
	switch {
	case next.Key == "" && prev.Key != "":
		st.setDoc(hub.Draft)
		st.DraftSig.Set(hub.Draft)
	case next.Key != "" && (next.Key != prev.Key || next.Text != st.PlainDraft()):
		st.shellBang = ""
		st.Doc.SetText(richtext.NewText(next.Text))
		st.DraftSig.Set(next.Text)
	default:
		return
	}
	if st.inputFocused() {
		st.RefocusInput = true
	}
	st.CloseMenu()
	st.UpdateMultiline(ts, hub)
}

func shouldUseMultiline(ts *theme.ThemeState, st *State, hub *session.Hub) bool {
	if st.HomeMode != nil && st.HomeMode.Peek() {
		return true
	}
	if st.EditingQueueSig.Peek() {
		return true
	}
	ans := st.AnswerSig.Peek()
	allowAttach := ans.Key == "" || ans.AllowAttachments
	if allowAttach && (len(hub.Attachments) > 0 || len(hub.Pasted) > 0) {
		return true
	}
	draft := st.PlainDraft()
	if draft == "" {
		return false
	}
	if strings.Contains(draft, "\n") {
		return true
	}
	maxW := float32(720)
	uiFont := ""
	uiSize := float32(14)
	if ts != nil {
		if w := ts.ChatMaxWidth.Peek(); w > 0 {
			maxW = w
		} else {
			maxW = 1200
		}
		uiFont = ts.UIFont.Peek()
		uiSize = ts.UISize.Peek()
	}
	slotW := st.SingleLineWidth
	if slotW < 120 {
		slotW = max(180, maxW-140)
	}
	textW := ui.ShapeText(draft, s.Of(s.Font(uiFont), s.FontSize(uiSize)), 0).Width + st.chipWidth()
	if st.Multiline.Peek() {
		return textW > slotW-40
	}
	return textW > slotW-12
}

func FormatAttachmentSize(n int) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(n)/1024.0)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1024.0*1024.0))
}
