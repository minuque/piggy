package app

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type instructionDraft struct {
	Text *ui.Signal[string]
	Base *ui.Signal[string]
}

func (d *instructionDraft) dirty() bool {
	return d.Text.Get() != d.Base.Get()
}

type State struct {
	*shared.Host
	IconPopOpen          *ui.Signal[bool]
	IconPopTab           *ui.Signal[int]
	PiPopOpen            *ui.Signal[bool]
	PendingDeleteProject *ui.Signal[string]
	DeleteConfirmOpen    *ui.Signal[bool]
	UIFontInput          *ui.Signal[string]
	MarkdownFontInput    *ui.Signal[string]
	CodeFontInput        *ui.Signal[string]
	PiAdvancedOpen       *ui.Signal[bool]
	ProjectQuery         *ui.Signal[string]
	ProjectTab           *ui.Signal[int]
	ProjectFilter        *ui.Signal[int]
	ProjectFile          *ui.Signal[int]
	FontsRev             *ui.Signal[uint64]
	SkillCommands        bool
	ProjectInstructions  []gateway.ProjectInstructionFile
	instructionCwd       string
	instructionDrafts    map[string]*instructionDraft
	globalPi             *piStore
	projectPi            *piStore
	projectStores        map[string]*piStore
	skillQueue           serialQueue
	skillWrites          writeGate
	instructionWrites    writeGate
}

func NewState(host *shared.Host, prefs gateway.UserPreferences) *State {
	return &State{
		Host:                 host,
		IconPopOpen:          ui.NewSignal(false),
		IconPopTab:           ui.NewSignal(0),
		PiPopOpen:            ui.NewSignal(false),
		PendingDeleteProject: ui.NewSignal(""),
		DeleteConfirmOpen:    ui.NewSignal(false),
		UIFontInput:          ui.NewSignal(prefs.UIFont),
		MarkdownFontInput:    ui.NewSignal(prefs.MarkdownFont),
		CodeFontInput:        ui.NewSignal(prefs.CodeFont),
		PiAdvancedOpen:       ui.NewSignal(false),
		ProjectQuery:         ui.NewSignal(""),
		ProjectTab:           ui.NewSignal(0),
		ProjectFilter:        ui.NewSignal(0),
		ProjectFile:          ui.NewSignal(0),
		FontsRev:             ui.NewSignal(uint64(0)),
		instructionDrafts:    map[string]*instructionDraft{},
		globalPi:             newPiStore(globalScope),
		projectPi:            newPiStore(""),
		projectStores:        map[string]*piStore{},
	}
}

func (s *State) SyncPrefs(p gateway.UserPreferences) {
	s.Host.SyncPrefs(p)
	s.UIFontInput.Set(p.UIFont)
	s.MarkdownFontInput.Set(p.MarkdownFont)
	s.CodeFontInput.Set(p.CodeFont)
}

func (s *State) RequestDeleteProject(cwd string) {
	if strings.TrimSpace(cwd) == "" {
		return
	}
	s.PendingDeleteProject.Set(cwd)
	s.DeleteConfirmOpen.Set(true)
}

func (s *State) instructionDraft(cwd string, f gateway.ProjectInstructionFile) *instructionDraft {
	key := cwd + "\x00" + f.ID
	d, ok := s.instructionDrafts[key]
	if !ok {
		d = &instructionDraft{Text: ui.NewSignal(f.Content), Base: ui.NewSignal(f.Content)}
		s.instructionDrafts[key] = d
	}
	return d
}

func (s *State) loadInstructions(cwd string, files []gateway.ProjectInstructionFile) {
	s.instructionCwd, s.ProjectInstructions = cwd, files
	for _, f := range files {
		d := s.instructionDraft(cwd, f)
		if d.Text.Peek() == d.Base.Peek() {
			d.Text.Set(f.Content)
		}
		d.Base.Set(f.Content)
	}
}

func (s *State) beginInstructionLoad() func(cwd string, files []gateway.ProjectInstructionFile) {
	fresh := s.instructionWrites.mark()
	return func(cwd string, files []gateway.ProjectInstructionFile) {
		if fresh() {
			s.loadInstructions(cwd, files)
		}
	}
}

func (s *State) SaveProjectInstruction(hub *session.Hub, cwd, id, content string) {
	if hub.Client == nil || strings.TrimSpace(cwd) == "" {
		return
	}
	s.instructionWrites.start()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.ProjectInstructionFile
		err := hub.Client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/project-instructions", map[string]any{
			"scope":   cwd,
			"id":      id,
			"content": content,
		}, &resp)
		hub.RunUI(func() {
			s.instructionWrites.finish()
			if err != nil {
				s.Toast("settings-instr", "error", err.Error(), "")
				return
			}
			s.instructionDraft(cwd, resp).Base.Set(content)
			if s.instructionCwd == cwd {
				for i := range s.ProjectInstructions {
					if s.ProjectInstructions[i].ID == resp.ID {
						s.ProjectInstructions[i] = resp
					}
				}
			}
			s.Toast("settings-instr", "success", locales.SettingsSaved(), locales.SettingsWrote(resp.Path))
			s.BumpData()
		})
	}()
}
