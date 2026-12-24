package composer

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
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
		AttachmentsSig:       ui.NewSignalFunc([]session.StagedAttachment(nil), nil),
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
	}
}

func (s *State) PlainDraft() string {
	return s.Doc.Text().String()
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
	s.Doc.SetText(s.draftText(draft))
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

func (s *State) CloseMenu() {
	s.Trigger.Set(nil)
	s.MentionResults.Set(nil)
	s.MentionLoading.Set(false)
	s.MenuSub.Set("")
	s.MenuItems.Set(nil)
	s.LastMentionQuery = ""
}

func (s *State) hasSelectableMenuItem() bool {
	return slices.ContainsFunc(s.MenuItems.Peek(), func(it MenuItem) bool { return !it.Header })
}

func (s *State) MenuOpen() bool {
	return s.Trigger.Peek() != nil && s.hasSelectableMenuItem()
}

func (s *State) StepMenu(delta int) {
	items := s.MenuItems.Peek()
	var selectable []int
	for i, it := range items {
		if !it.Header {
			selectable = append(selectable, i)
		}
	}
	if len(selectable) == 0 {
		return
	}
	selKey := s.MenuSel.Peek()
	curPos := slices.IndexFunc(selectable, func(idx int) bool { return items[idx].Key == selKey })
	var nextPos int
	if curPos < 0 {
		if delta < 0 {
			nextPos = len(selectable) - 1
		} else {
			nextPos = 0
		}
	} else {
		nextPos = (curPos + delta + len(selectable)) % len(selectable)
	}
	target := selectable[nextPos]
	s.MenuSel.Set(items[target].Key)
	if s.MenuList != nil {
		s.MenuList.ScrollTo(target, 0)
	}
}

func (s *State) ChosenMenuItem() (MenuItem, bool) {
	items := s.MenuItems.Peek()
	i := slices.IndexFunc(items, func(it MenuItem) bool { return !it.Header && it.Key == s.MenuSel.Peek() })
	if i < 0 {
		return MenuItem{}, false
	}
	return items[i], true
}

func (s *State) setMenuItems(items []MenuItem) {
	s.MenuItems.Set(items)
	first := slices.IndexFunc(items, func(it MenuItem) bool { return !it.Header })
	if first < 0 {
		s.MenuSel.Set("")
		return
	}
	s.MenuSel.Set(items[first].Key)
	if s.MenuList != nil {
		s.MenuList.ScrollTo(0, 0)
	}
}

func lookupWorkspaceGit(m map[string]gateway.WorkspaceGit, cwd string) (gateway.WorkspaceGit, bool) {
	if len(m) == 0 || cwd == "" {
		return gateway.WorkspaceGit{}, false
	}
	if g, ok := m[cwd]; ok {
		return g, true
	}
	clean := filepath.Clean(cwd)
	if g, ok := m[clean]; ok {
		return g, true
	}
	slash := filepath.ToSlash(clean)
	for k, v := range m {
		if filepath.ToSlash(filepath.Clean(k)) == slash {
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
			s.Doc.SetText(s.draftText(hub.Draft))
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
	if hasModel && findModelMeta(hub.AvailableModels(), model.Provider, model.ID) != nil {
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
	s.ModelRev.Update(func(v uint64) uint64 { return v + 1 })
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
		st.Doc.SetText(st.draftText(hub.Draft))
		st.DraftSig.Set(hub.Draft)
	case next.Key != "" && (next.Key != prev.Key || next.Text != st.PlainDraft()):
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

func DetectTrigger(text string, cursor int) *MentionTrigger {
	runes := []rune(text)
	cursor = max(0, min(cursor, len(runes)))
	start := cursor
	for start > 0 && !unicode.IsSpace(runes[start-1]) {
		start--
	}
	token := string(runes[start:cursor])
	switch {
	case strings.HasPrefix(token, "/"):
		query := token[1:]
		if strings.Contains(query, "/") {
			return nil
		}
		return &MentionTrigger{Kind: "slash", Query: query, StartRune: start, EndRune: cursor}
	case strings.HasPrefix(token, "@"):
		return &MentionTrigger{Kind: "file", Query: token[1:], StartRune: start, EndRune: cursor}
	}
	return nil
}

func ReplaceRuneRange(text string, start, end int, replacement string) string {
	runes := []rune(text)
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start > end {
		start = end
	}
	return string(runes[:start]) + replacement + string(runes[end:])
}

func (s *State) canShowSettingsMenu(hub *session.Hub) bool {
	return s.HasModelPicker.Peek() && !s.ReadonlySig.Peek() && !s.DisabledSig.Peek() && !hub.ActiveReadonly()
}

func (s *State) slashMenuItems(hub *session.Hub, plain string, trig *MentionTrigger) []MenuItem {
	alone := strings.TrimSpace(ReplaceRuneRange(plain, trig.StartRune, trig.EndRune, "")) == ""
	var settings []MenuItem
	if alone && s.canShowSettingsMenu(hub) {
		settings = append(settings, MenuItem{
			Key:     "setting:model",
			Kind:    "setting",
			Name:    "model",
			Detail:  locales.SlashModel(),
			Chevron: true,
			Query:   strings.ToLower(strings.TrimSpace(trig.Query)),
		})
		if levels := s.ThinkingLevelsSig.Peek(); len(levels) > 0 {
			settings = append(settings, MenuItem{
				Key:     "setting:effort",
				Kind:    "setting",
				Name:    "effort",
				Detail:  locales.SlashEffort(),
				Chevron: true,
				Query:   strings.ToLower(strings.TrimSpace(trig.Query)),
			})
		}
	}
	return groupedSlashCandidates(hub, trig.Query, alone, settings)
}

func (s *State) OpenMenuSub(hub *session.Hub, sub string) {
	s.MenuSub.Set(sub)
	var items []MenuItem
	var activeKey string
	switch sub {
	case "model":
		items = append(items, MenuItem{Key: "hdr:sub-model", Header: true, Name: locales.ComposerMenuGroupSettings() + " · /model"})
		cur := s.CurrentModelSig.Peek()
		models := hub.AvailableModels()
		for _, m := range models {
			ref := gateway.ModelRef{Provider: m.Provider, ID: m.ID}
			active := ref == cur
			key := "model-opt:" + m.Provider + "/" + m.ID
			if active {
				activeKey = key
			}
			items = append(items, MenuItem{
				Key:    key,
				Kind:   "model-opt",
				Name:   modelDisplayTitle(&m, m.ID),
				Detail: theme.VendorDisplayName(m.Provider),
				Active: active,
				Model:  ref,
			})
		}
	case "effort":
		items = append(items, MenuItem{Key: "hdr:sub-effort", Header: true, Name: locales.ThinkingLevel()})
		cur := s.CurrentThinkingSig.Peek()
		for _, lvl := range s.ThinkingLevelsSig.Peek() {
			active := strings.EqualFold(lvl, cur)
			key := "effort-opt:" + lvl
			if active {
				activeKey = key
			}
			items = append(items, MenuItem{
				Key:    key,
				Kind:   "effort-opt",
				Name:   thinkingShortLabel(lvl),
				Detail: thinkingDescLabel(lvl),
				Active: active,
				Effort: lvl,
			})
		}
	default:
		s.MenuSub.Set("")
		return
	}
	s.MenuItems.Set(items)
	if activeKey != "" {
		s.MenuSel.Set(activeKey)
		if idx := slices.IndexFunc(items, func(it MenuItem) bool { return it.Key == activeKey }); idx >= 0 && s.MenuList != nil {
			s.MenuList.ScrollTo(idx, 0)
		}
		return
	}
	if first := slices.IndexFunc(items, func(it MenuItem) bool { return !it.Header }); first >= 0 {
		s.MenuSel.Set(items[first].Key)
		if s.MenuList != nil {
			s.MenuList.ScrollTo(0, 0)
		}
	} else {
		s.MenuSel.Set("")
	}
}

func (s *State) ExitMenuSub(hub *session.Hub) bool {
	if s.MenuSub.Peek() == "" {
		return false
	}
	s.MenuSub.Set("")
	trig := s.Trigger.Peek()
	if trig == nil || trig.Kind != "slash" {
		s.CloseMenu()
		return true
	}
	s.setMenuItems(s.slashMenuItems(hub, s.PlainDraft(), trig))
	return true
}

func (s *State) UpdateTrigger(hub *session.Hub, plain string, cursor int) {
	trig := DetectTrigger(plain, cursor)
	if trig != nil && s.StashOpen.Peek() {
		s.StashOpen.Set(false)
	}
	if trig == nil {
		s.CloseMenu()
		return
	}
	prev := s.Trigger.Peek()
	s.Trigger.Set(trig)
	if trig.Kind == "slash" {
		s.MentionResults.Set(nil)
		s.MentionLoading.Set(false)
		s.LastMentionQuery = ""
		if prev == nil || prev.Kind != trig.Kind || prev.Query != trig.Query || prev.StartRune != trig.StartRune {
			s.MenuSub.Set("")
			s.setMenuItems(s.slashMenuItems(hub, plain, trig))
		}
		return
	}
	s.MenuSub.Set("")
	cwd := hub.ActiveCwd()
	key := cwd + "\x00" + trig.Query
	if key == s.LastMentionQuery {
		return
	}
	s.LastMentionQuery = key
	query := trig.Query
	searchable := cwd != "" && hub.Client != nil
	sessions := sessionMenuItems(hub, query)
	if prev == nil || prev.Kind != "file" || !searchable {
		s.setMenuItems(groupedMentionItems(nil, sessions, query))
	}
	if !searchable {
		s.MentionLoading.Set(false)
		return
	}
	s.MentionLoading.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		entries, err := hub.Client.SearchFiles(ctx, cwd, query)
		hub.RunUI(func() {
			if s.LastMentionQuery != key {
				return
			}
			s.MentionLoading.Set(false)
			if err != nil {
				return
			}
			s.MentionResults.Set(entries)
			s.setMenuItems(groupedMentionItems(fileMenuItems(entries), sessionMenuItems(hub, query), query))
		})
	}()
}

const mentionSessionLimit = 5

func sessionMenuItems(hub *session.Hub, query string) []MenuItem {
	var out []MenuItem
	for _, m := range hub.SearchSessions(query) {
		if m.ID == hub.ActiveSessionID || session.IsDraftSessionID(m.ID) || hub.IsSubagent(m.ID) {
			continue
		}
		out = append(out, MenuItem{Key: "session:" + m.ID, Kind: "session", Name: hub.SessionTitle(m), Detail: session.ProjectName(m.ProjectDir()), Query: query})
		if len(out) == mentionSessionLimit {
			break
		}
	}
	return out
}

func fileMenuItems(entries []gateway.FileSearchEntry) []MenuItem {
	out := make([]MenuItem, 0, len(entries))
	for _, e := range entries {
		clean := strings.TrimSuffix(e.Path, "/")
		dir := path.Dir(clean)
		if dir == "." {
			dir = ""
		}
		out = append(out, MenuItem{Key: "file:" + e.Path, Kind: e.Kind, Name: path.Base(clean), Detail: dir})
	}
	return out
}

func groupedMentionItems(files, sessions []MenuItem, query string) []MenuItem {
	var out []MenuItem
	if len(files) > 0 {
		out = append(out, MenuItem{Key: "hdr:files", Header: true, Name: locales.ComposerMenuGroupFiles()})
		for _, f := range files {
			f.Query = query
			out = append(out, f)
		}
	}
	if len(sessions) > 0 {
		out = append(out, MenuItem{Key: "hdr:sessions", Header: true, Name: locales.ComposerMenuGroupSessions()})
		for _, ss := range sessions {
			ss.Query = query
			out = append(out, ss)
		}
	}
	return out
}

func SlashCandidates(hub *session.Hub, query string, alone bool) []MenuItem {
	return groupedSlashCandidates(hub, query, alone, nil)
}

func groupedSlashCandidates(hub *session.Hub, query string, alone bool, settings []MenuItem) []MenuItem {
	q := strings.ToLower(strings.TrimSpace(query))
	seen := make(map[string]bool)
	matches := func(name, detail string) bool {
		if seen[name] {
			return false
		}
		if q == "" || strings.Contains(strings.ToLower(name), q) || strings.Contains(strings.ToLower(detail), q) {
			seen[name] = true
			return true
		}
		return false
	}

	var commands []MenuItem
	if alone {
		builtins := []MenuItem{
			{Kind: "builtin", Name: "compact", Detail: locales.SlashCompact()},
			{Kind: "builtin", Name: "reload", Detail: locales.SlashReload()},
			{Kind: "builtin", Name: "new", Detail: locales.SlashNew()},
			{Kind: "builtin", Name: "tree", Detail: locales.SlashTree()},
			{Kind: "builtin", Name: "clone", Detail: locales.SlashClone()},
			{Kind: "builtin", Name: "export", Detail: locales.SlashExport()},
		}
		for _, it := range builtins {
			if matches(it.Name, it.Detail) {
				it.Key = "cmd:" + it.Name
				it.Query = q
				commands = append(commands, it)
			}
		}
	}
	for _, ex := range hub.WorkspaceExtensions {
		if matches(ex.Name, ex.Description) {
			commands = append(commands, MenuItem{Key: "cmd:" + ex.Name, Kind: "extension", Name: ex.Name, Detail: ex.Description, Query: q})
		}
	}

	var settingRows []MenuItem
	for _, it := range settings {
		if matches(it.Name, it.Detail) {
			it.Query = q
			settingRows = append(settingRows, it)
		}
	}

	var skills []MenuItem
	for _, sk := range hub.WorkspaceSkills {
		name := "skill:" + sk.Name
		if matches(name, sk.Description) {
			skills = append(skills, MenuItem{Key: "cmd:" + name, Kind: "skill", Name: name, Detail: sk.Description, Query: q})
		}
	}

	var prompts []MenuItem
	for _, p := range hub.WorkspacePrompts {
		if matches(p.Name, p.Description) {
			prompts = append(prompts, MenuItem{Key: "cmd:" + p.Name, Kind: "prompt", Name: p.Name, Detail: p.Description, Query: q})
		}
	}

	var out []MenuItem
	appendGroup := func(hdrKey, title string, items []MenuItem) {
		if len(items) == 0 {
			return
		}
		out = append(out, MenuItem{Key: hdrKey, Header: true, Name: title})
		out = append(out, items...)
	}
	appendGroup("hdr:commands", locales.ComposerMenuGroupCommands(), commands)
	appendGroup("hdr:settings", locales.ComposerMenuGroupSettings(), settingRows)
	appendGroup("hdr:skills", locales.ComposerMenuGroupSkills(), skills)
	appendGroup("hdr:prompts", locales.ComposerMenuGroupPrompts(), prompts)
	return out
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
