package composer

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
)

type MentionTrigger struct {
	Kind      string
	Query     string
	StartRune int
	EndRune   int
}

type State struct {
	ComposerKey      int
	Buf              *ui.TextBuffer
	LastBufVersion   uint64
	Trigger          *MentionTrigger
	MentionResults   []gateway.FileSearchEntry
	LastMentionQuery string
	ModelMenuOpen    bool
	ModelFilter      string
	Multiline        bool
	SingleLineWidth  float32
	InputFocused     bool
	RefocusInput     bool
}

func NewState() *State {
	buf := ui.NewTextBuffer("")
	return &State{
		Buf:            buf,
		LastBufVersion: buf.Version(),
	}
}

func (s *State) Draft() string {
	if s.Buf == nil {
		return ""
	}
	return s.Buf.String()
}

func (s *State) Reset(draft string) {
	s.ComposerKey++
	if s.Buf == nil {
		s.Buf = ui.NewTextBuffer(draft)
	} else {
		s.Buf.Set(draft)
	}
	s.LastBufVersion = s.Buf.Version()
	s.Trigger = nil
	s.MentionResults = nil
	s.LastMentionQuery = ""
	s.Multiline = strings.Contains(draft, "\n")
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
	s.Trigger = trig
	if trig == nil {
		s.MentionResults = nil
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
					s.MentionResults = entries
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
