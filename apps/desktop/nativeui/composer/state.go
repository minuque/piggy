package composer

import (
	"context"
	"fmt"
	"path"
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
	Key    string
	Kind   string
	Name   string
	Detail string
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

type State struct {
	ComposerKey        *ui.Signal[int]
	Doc                *richtext.Document
	DraftSig           *ui.Signal[string]
	Trigger            *ui.Signal[*MentionTrigger]
	MentionResults     *ui.Signal[[]gateway.FileSearchEntry]
	MenuItems          *ui.Signal[[]MenuItem]
	MenuSel            *ui.Signal[string]
	MenuList           *ui.ListElement[MenuItem, string]
	LastMentionQuery   string
	ModelMenuOpen      *ui.Signal[bool]
	ModelFilter        *ui.Signal[string]
	HomeMode           *ui.Signal[bool]
	Multiline          *ui.Signal[bool]
	RichText           *ui.Signal[bool]
	StreamingSig       *ui.Signal[bool]
	DisabledSig        *ui.Signal[bool]
	SubagentSig        *ui.Signal[Subagent]
	UnfinishedSig      *ui.Signal[bool]
	AnswerSig          *ui.Signal[Answer]
	Answers            AnswerPort
	GuardRev           *ui.Signal[uint64]
	guard              TypingGuard
	OnShortcut         func(key ui.Key, mods ui.Modifiers, empty bool) bool
	AttachmentsSig     *ui.Signal[[]session.StagedAttachment]
	PastedSig          *ui.Signal[[]string]
	StashEntriesSig    *ui.Signal[[]session.StashEntry]
	StashOpen          *ui.Signal[bool]
	EditingQueueSig    *ui.Signal[bool]
	QueueSavingSig     *ui.Signal[bool]
	StashPulseSig      *ui.Signal[uint64]
	HasModelPicker     *ui.Signal[bool]
	CurrentModelSig    *ui.Signal[gateway.ModelRef]
	CurrentThinkingSig *ui.Signal[string]
	ThinkingLevelsSig  *ui.Signal[[]string]
	ModelRev           *ui.Signal[uint64]
	SingleLineWidth    float32
	Input              ui.Element
	RefocusInput       bool
	refocusing         bool
	Images             *kit.ImageStore
	Theme              *theme.ThemeState
	OnOpenQuote        func(session.ReplyQuote)
	quoteEdit          quoteEdit
}

func NewState() *State {
	return &State{
		ComposerKey:        ui.NewSignal(0),
		Doc:                richtext.NewDocument(richtext.NewText("")),
		DraftSig:           ui.NewSignal(""),
		Trigger:            ui.NewSignalFunc((*MentionTrigger)(nil), nil),
		MentionResults:     ui.NewSignalFunc([]gateway.FileSearchEntry(nil), nil),
		MenuItems:          ui.NewSignalFunc([]MenuItem(nil), nil),
		MenuSel:            ui.NewSignal(""),
		ModelMenuOpen:      ui.NewSignal(false),
		ModelFilter:        ui.NewSignal(""),
		HomeMode:           ui.NewSignal(false),
		Multiline:          ui.NewSignal(false),
		RichText:           ui.NewSignal(true),
		StreamingSig:       ui.NewSignal(false),
		DisabledSig:        ui.NewSignal(true),
		SubagentSig:        ui.NewSignal(Subagent{}),
		UnfinishedSig:      ui.NewSignal(false),
		AnswerSig:          ui.NewSignal(Answer{}),
		GuardRev:           ui.NewSignal(uint64(0)),
		guard:              NewTypingGuard(),
		AttachmentsSig:     ui.NewSignalFunc([]session.StagedAttachment(nil), nil),
		PastedSig:          ui.NewSignalFunc([]string(nil), slices.Equal),
		StashEntriesSig:    ui.NewSignalFunc([]session.StashEntry(nil), slices.Equal),
		StashOpen:          ui.NewSignal(false),
		EditingQueueSig:    ui.NewSignal(false),
		QueueSavingSig:     ui.NewSignal(false),
		StashPulseSig:      ui.NewSignal(uint64(0)),
		HasModelPicker:     ui.NewSignal(false),
		CurrentModelSig:    ui.NewSignal(gateway.ModelRef{}),
		CurrentThinkingSig: ui.NewSignal(""),
		ThinkingLevelsSig:  ui.NewSignalFunc([]string(nil), slices.Equal),
		ModelRev:           ui.NewSignal(uint64(0)),
		quoteEdit:          newQuoteEdit(),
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

func (s *State) AppendBoardReference(hub *session.Hub, sessionID, label, text string) {
	s.appendDraftToken(hub, session.FormatBoardContextRef(sessionID, label, text))
}

func (s *State) CloseMenu() {
	s.Trigger.Set(nil)
	s.MentionResults.Set(nil)
	s.MenuItems.Set(nil)
	s.LastMentionQuery = ""
}

func (s *State) MenuOpen() bool {
	return s.Trigger.Peek() != nil && len(s.MenuItems.Peek()) > 0
}

func (s *State) StepMenu(delta int) {
	items := s.MenuItems.Peek()
	if len(items) == 0 {
		return
	}
	cur := slices.IndexFunc(items, func(it MenuItem) bool { return it.Key == s.MenuSel.Peek() })
	next := (cur + delta + len(items)) % len(items)
	if cur < 0 && delta < 0 {
		next = len(items) - 1
	}
	s.MenuSel.Set(items[next].Key)
	if s.MenuList != nil {
		s.MenuList.ScrollTo(next, 0)
	}
}

func (s *State) ChosenMenuItem() (MenuItem, bool) {
	items := s.MenuItems.Peek()
	i := slices.IndexFunc(items, func(it MenuItem) bool { return it.Key == s.MenuSel.Peek() })
	if i < 0 {
		return MenuItem{}, false
	}
	return items[i], true
}

func (s *State) setMenuItems(items []MenuItem) {
	s.MenuItems.Set(items)
	if len(items) == 0 {
		s.MenuSel.Set("")
		return
	}
	s.MenuSel.Set(items[0].Key)
	if s.MenuList != nil {
		s.MenuList.ScrollTo(0, 0)
	}
}

func (s *State) SyncHub(ts *theme.ThemeState, hub *session.Hub) {
	streaming := hub.CurrentPhase() != "idle"
	unfinished := hub.ActiveExternalTurn()
	hasTarget := hub.ActiveSessionID != "" || hub.HomeTargetCwd() != ""
	disabled := !hasTarget || !hub.Connected || unfinished
	name, archived, _ := hub.ActiveSubagent()
	s.SubagentSig.Set(Subagent{Name: name, Archived: archived})
	s.UnfinishedSig.Set(unfinished)
	s.StreamingSig.Set(streaming)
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
	s.EditingQueueSig.Set(hub.EditingQueue())
	s.QueueSavingSig.Set(hub.QueueEditSaving())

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
		slotW = max(180, maxW-260)
	}
	textW := ui.ShapeText(draft, s.Of(s.Font(uiFont), s.FontSize(uiSize)), 0).Width + st.quoteWidth()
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
		s.LastMentionQuery = ""
		if prev == nil || prev.Kind != trig.Kind || prev.Query != trig.Query || prev.StartRune != trig.StartRune {
			s.setMenuItems(SlashCandidates(hub, trig.Query, strings.TrimSpace(ReplaceRuneRange(plain, trig.StartRune, trig.EndRune, "")) == ""))
		}
		return
	}
	cwd := hub.ActiveCwd()
	key := cwd + "\x00" + trig.Query
	if key == s.LastMentionQuery {
		return
	}
	s.LastMentionQuery = key
	query := trig.Query
	searchable := cwd != "" && hub.Client != nil
	if prev == nil || prev.Kind != "file" || !searchable {
		s.setMenuItems(sessionMenuItems(hub, query))
	}
	if !searchable {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		entries, err := hub.Client.SearchFiles(ctx, cwd, query)
		if err != nil {
			return
		}
		hub.RunUI(func() {
			if s.LastMentionQuery != key {
				return
			}
			s.MentionResults.Set(entries)
			s.setMenuItems(append(sessionMenuItems(hub, query), fileMenuItems(entries)...))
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
		out = append(out, MenuItem{Key: "session:" + m.ID, Kind: "session", Name: hub.SessionTitle(m), Detail: session.ProjectName(m.ProjectDir())})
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

func SlashCandidates(hub *session.Hub, query string, alone bool) []MenuItem {
	q := strings.ToLower(strings.TrimSpace(query))
	var all []MenuItem
	if alone {
		all = append(all,
			MenuItem{Kind: "builtin", Name: "compact", Detail: locales.SlashCompact()},
			MenuItem{Kind: "builtin", Name: "reload", Detail: locales.SlashReload()},
			MenuItem{Kind: "builtin", Name: "new", Detail: locales.SlashNew()},
			MenuItem{Kind: "builtin", Name: "tree", Detail: locales.SlashTree()},
			MenuItem{Kind: "builtin", Name: "clone", Detail: locales.SlashClone()},
			MenuItem{Kind: "builtin", Name: "export", Detail: locales.SlashExport()},
		)
	}
	for _, ex := range hub.WorkspaceExtensions {
		all = append(all, MenuItem{Kind: "extension", Name: ex.Name, Detail: ex.Description})
	}
	for _, sk := range hub.WorkspaceSkills {
		all = append(all, MenuItem{Kind: "command", Name: "skill:" + sk.Name, Detail: sk.Description})
	}
	for _, p := range hub.WorkspacePrompts {
		all = append(all, MenuItem{Kind: "command", Name: p.Name, Detail: p.Description})
	}
	out := make([]MenuItem, 0, len(all))
	seen := make(map[string]bool, len(all))
	for _, it := range all {
		if seen[it.Name] {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(it.Name), q) || strings.Contains(strings.ToLower(it.Detail), q) {
			seen[it.Name] = true
			it.Key = "cmd:" + it.Name
			out = append(out, it)
		}
	}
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
