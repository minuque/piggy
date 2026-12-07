package composer

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type MentionTrigger struct {
	Kind      string
	Query     string
	StartRune int
	EndRune   int
}

type State struct {
	ComposerKey        *ui.Signal[int]
	Buf                *ui.TextBuffer
	DraftSig           *ui.Signal[string]
	Trigger            *ui.Signal[*MentionTrigger]
	MentionResults     *ui.Signal[[]gateway.FileSearchEntry]
	LastMentionQuery   string
	ModelMenuOpen      *ui.Signal[bool]
	ModelFilter        *ui.Signal[string]
	Multiline          *ui.Signal[bool]
	StreamingSig       *ui.Signal[bool]
	DisabledSig        *ui.Signal[bool]
	LockedByExtSig     *ui.Signal[bool]
	EditingQueueSig    *ui.Signal[string]
	AttachmentsSig     *ui.Signal[[]session.StagedAttachment]
	QueueSig           *ui.Signal[[]session.PendingPrompt]
	HasModelPicker     *ui.Signal[bool]
	CurrentModelSig    *ui.Signal[gateway.ModelRef]
	CurrentThinkingSig *ui.Signal[string]
	ThinkingLevelsSig  *ui.Signal[[]string]
	ModelRev           *ui.Signal[uint64]
	SingleLineWidth    float32
	InputFocused       bool
	RefocusInput       bool
}

func NewState() *State {
	return &State{
		ComposerKey:        ui.NewSignal(0),
		Buf:                ui.NewTextBuffer(""),
		DraftSig:           ui.NewSignal(""),
		Trigger:            ui.NewSignalFunc((*MentionTrigger)(nil), nil),
		MentionResults:     ui.NewSignalFunc([]gateway.FileSearchEntry(nil), nil),
		ModelMenuOpen:      ui.NewSignal(false),
		ModelFilter:        ui.NewSignal(""),
		Multiline:          ui.NewSignal(false),
		StreamingSig:       ui.NewSignal(false),
		DisabledSig:        ui.NewSignal(true),
		LockedByExtSig:     ui.NewSignal(false),
		EditingQueueSig:    ui.NewSignal(""),
		AttachmentsSig:     ui.NewSignalFunc([]session.StagedAttachment(nil), nil),
		QueueSig:           ui.NewSignalFunc([]session.PendingPrompt(nil), nil),
		HasModelPicker:     ui.NewSignal(false),
		CurrentModelSig:    ui.NewSignal(gateway.ModelRef{}),
		CurrentThinkingSig: ui.NewSignal(""),
		ThinkingLevelsSig:  ui.NewSignalFunc([]string(nil), slices.Equal),
		ModelRev:           ui.NewSignal(uint64(0)),
	}
}

func (s *State) Draft() string {
	if s.Buf == nil {
		return ""
	}
	return s.Buf.String()
}

func (s *State) Reset(draft string) {
	if s.Buf == nil {
		s.Buf = ui.NewTextBuffer(draft)
	} else {
		s.Buf.Set(draft)
	}
	s.ComposerKey.Update(func(v int) int { return v + 1 })
	s.DraftSig.Set(draft)
	s.Trigger.Set(nil)
	s.MentionResults.Set(nil)
	s.LastMentionQuery = ""
	s.Multiline.Set(strings.Contains(draft, "\n"))
}

func (s *State) HasTrigger() bool {
	return s.Trigger.Get() != nil
}

func (s *State) SyncHub(ts *theme.ThemeState, hub *session.Hub, lockedByExt bool) {
	streaming := hub.CurrentPhase() == "turn"
	disabled := hub.ActiveSessionID == "" || !hub.Connected || lockedByExt
	s.StreamingSig.Set(streaming)
	s.LockedByExtSig.Set(lockedByExt)
	s.DisabledSig.Set(disabled)
	s.EditingQueueSig.Set(hub.EditingQueueID)
	s.AttachmentsSig.Set(slices.Clone(hub.Attachments))
	if b := hub.PeekBucket(hub.ActiveSessionID); b != nil {
		s.QueueSig.Set(slices.Clone(b.QueuedPrompts))
	} else {
		s.QueueSig.Set(nil)
	}

	models := hub.AvailableModels()
	hasPicker := len(models) > 0 && hub.Transcript != nil
	s.HasModelPicker.Set(hasPicker)
	if hasPicker {
		s.CurrentModelSig.Set(hub.Transcript.Snapshot.Model)
		levels := hub.ThinkingOptionsForActive()
		s.ThinkingLevelsSig.Set(levels)
		curLevel := hub.Transcript.Snapshot.ThinkingLevel
		if len(levels) > 0 && curLevel == "" {
			curLevel = levels[0]
		}
		s.CurrentThinkingSig.Set(curLevel)
	} else {
		s.CurrentModelSig.Set(gateway.ModelRef{})
		s.ThinkingLevelsSig.Set(nil)
		s.CurrentThinkingSig.Set("")
	}
	s.ModelRev.Update(func(v uint64) uint64 { return v + 1 })
	s.UpdateMultiline(ts, hub)
}

func (st *State) UpdateMultiline(ts *theme.ThemeState, hub *session.Hub) {
	next := shouldUseMultiline(ts, st, hub)
	if next != st.Multiline.Peek() {
		if st.InputFocused {
			st.RefocusInput = true
		}
		st.Multiline.Set(next)
	}
}

func shouldUseMultiline(ts *theme.ThemeState, st *State, hub *session.Hub) bool {
	if len(hub.Attachments) > 0 || hub.EditingQueueID != "" {
		return true
	}
	draft := st.Draft()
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
		maxW = max(360, 1200*(ts.ChatWidth.Peek()/100))
		uiFont = ts.UIFont.Peek()
		uiSize = ts.UISize.Peek()
	}
	slotW := st.SingleLineWidth
	if slotW < 120 {
		slotW = max(180, maxW-260)
	}
	textW := ui.ShapeText(draft, s.Of(s.Font(uiFont), s.FontSize(uiSize)), 0).Width
	if st.Multiline.Peek() {
		return textW > slotW-40
	}
	return textW > slotW-12
}

func DetectTrigger(text string) *MentionTrigger {
	if text == "" {
		return nil
	}
	if strings.HasPrefix(text, "/") && !strings.ContainsAny(text, " \t\n\r") {
		return &MentionTrigger{
			Kind:      "slash",
			Query:     strings.TrimPrefix(text, "/"),
			StartRune: 0,
			EndRune:   utf8.RuneCountInString(text),
		}
	}
	runes := []rune(text)
	for i := len(runes) - 1; i >= 0; i-- {
		r := runes[i]
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return nil
		}
		if r == '@' {
			if i == 0 || runes[i-1] == ' ' || runes[i-1] == '\t' || runes[i-1] == '\n' {
				return &MentionTrigger{
					Kind:      "file",
					Query:     string(runes[i+1:]),
					StartRune: i,
					EndRune:   len(runes),
				}
			}
			return nil
		}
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

func (s *State) UpdateTrigger(hub *session.Hub) {
	trig := DetectTrigger(hub.Draft)
	s.Trigger.Set(trig)
	if trig == nil {
		s.MentionResults.Set(nil)
		s.LastMentionQuery = ""
		return
	}
	if trig.Kind == "file" {
		cwd := hub.ActiveCwd()
		key := cwd + "\x00" + trig.Query
		if key == s.LastMentionQuery || cwd == "" || hub.Client == nil {
			return
		}
		s.LastMentionQuery = key
		query := trig.Query
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			entries, err := hub.Client.SearchFiles(ctx, cwd, query)
			if err != nil {
				return
			}
			hub.RunUI(func() {
				if s.LastMentionQuery == key {
					if len(entries) > 8 {
						entries = entries[:8]
					}
					s.MentionResults.Set(entries)
				}
			})
		}()
	}
}

func SlashCandidates(hub *session.Hub, query string) []gateway.ComposerCommand {
	q := strings.ToLower(strings.TrimSpace(query))
	all := []gateway.ComposerCommand{
		{Name: "compact", Description: "压缩当前会话上下文"},
		{Name: "reload", Description: "重新加载扩展、技能和提示词"},
		{Name: "new", Description: "在当前目录新建会话"},
	}
	for _, s := range hub.WorkspaceSkills {
		all = append(all, gateway.ComposerCommand{
			Name:        "skill:" + s.Name,
			Description: s.Description,
		})
	}
	for _, p := range hub.WorkspacePrompts {
		all = append(all, p)
	}
	out := make([]gateway.ComposerCommand, 0, 8)
	for _, cmd := range all {
		if q == "" || strings.Contains(strings.ToLower(cmd.Name), q) || strings.Contains(strings.ToLower(cmd.Description), q) {
			out = append(out, cmd)
			if len(out) >= 8 {
				break
			}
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
