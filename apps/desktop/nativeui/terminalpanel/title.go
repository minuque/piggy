package terminalpanel

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const tabTitleWidth = 150

func programName(title string) string {
	at := strings.LastIndexAny(title, `\/`)
	if at < 0 || !strings.EqualFold(title[max(0, len(title)-4):], ".exe") {
		return ""
	}
	return title[at+1 : len(title)-4]
}

func (s *State) numberedNameLocked(pane *Pane, program string) string {
	taken := make(map[string]bool)
	for _, p := range s.panes[pane.SessionID] {
		if p != pane {
			taken[p.numbered] = true
			taken[p.Title] = true
		}
	}
	if pane.program == program && !taken[pane.numbered] {
		return pane.numbered
	}
	name := program
	for n := 2; taken[name]; n++ {
		name = fmt.Sprintf("%s %d", program, n)
	}
	pane.program, pane.numbered = program, name
	return name
}

func (s *State) setProgramTitle(pane *Pane, title string) {
	title = strings.TrimSpace(title)
	if title == "" || pane.ByAgent {
		return
	}
	s.mu.Lock()
	if program := programName(title); program != "" {
		pane.ProgramPath = title
		title = s.numberedNameLocked(pane, program)
	}
	pane.autoTitle = title
	changed := !pane.renamed && pane.Title != title
	if changed {
		pane.Title = title
	}
	s.mu.Unlock()
	if changed {
		s.bump()
	}
}

func (s *State) RenameTab(sessionID, id, name string) {
	pane := s.findPane(sessionID, id)
	if pane == nil {
		return
	}
	name = strings.TrimSpace(name)
	s.mu.Lock()
	if name == pane.Title {
		s.mu.Unlock()
		return
	}
	pane.renamed = name != ""
	if !pane.renamed {
		name = pane.autoTitle
	}
	pane.Title = name
	s.mu.Unlock()
	s.bump()
}

func (s *State) startRename(pane *Pane) {
	s.renameDraft.Set(pane.Title)
	s.renamingID.Set(pane.ID)
}

func (s *State) Renaming() bool { return s.renamingID.Peek() != "" }

func (s *State) tabItems() []*Pane {
	if s.renamingID.Get() == "" {
		return s.ActivePanes()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*Pane(nil), s.panes[s.ActiveSession.Get()]...)
}

func viewRenameInput(ts *theme.ThemeState, st *State, pane *Pane) {
	finish := func(save bool) {
		if st.renamingID.Peek() != pane.ID {
			return
		}
		name := st.renameDraft.Peek()
		st.renamingID.Set("")
		if save {
			st.RenameTab(pane.SessionID, pane.ID, name)
		}
	}
	input := kit.TextInput(st.renameDraft).
		Placeholder(locales.RenamePlaceholder()).
		OnSubmit(func() { finish(true) }).
		OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				finish(false)
				return true
			}
			return false
		})
	input.Key("term-rename:"+pane.ID).Label(locales.CommonRename()).Style(
		s.Width(tabTitleWidth),
		s.Height(theme.ControlSM),
		s.MinHeight(theme.ControlSM),
		s.Padding(0, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.Font(ts.MonoFont),
		theme.Text(theme.TextSM),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Accent),
	)
	input.SetTextSelection(0, utf8.RuneCountInString(st.renameDraft.Peek()))
	input.AutoFocus()
	input.OnFocusLeave(func() { finish(true) })
}
