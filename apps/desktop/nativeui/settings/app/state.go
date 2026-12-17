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
	PiProxySig           *ui.Signal[string]
	PiShellPathSig       *ui.Signal[string]
	PiShellPrefixSig     *ui.Signal[string]
	FontsRev             *ui.Signal[uint64]
	Pi                   gateway.PiSettingsPayload
	ProjectInstructions  []gateway.ProjectInstructionFile
	InstructionDrafts    map[string]*ui.Signal[string]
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
		PiProxySig:           ui.NewSignal(""),
		PiShellPathSig:       ui.NewSignal(""),
		PiShellPrefixSig:     ui.NewSignal(""),
		FontsRev:             ui.NewSignal(uint64(0)),
		InstructionDrafts: map[string]*ui.Signal[string]{
			"agents":        ui.NewSignal(""),
			"append-system": ui.NewSignal(""),
		},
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

func (s *State) syncPiSignals(resp gateway.PiSettingsPayload) {
	s.Pi = resp
	s.PiProxySig.Set(resp.HTTPProxy)
	s.PiShellPathSig.Set(resp.ShellPath)
	s.PiShellPrefixSig.Set(resp.ShellCommandPrefix)
}

func (s *State) syncInstructionDrafts(files []gateway.ProjectInstructionFile) {
	s.ProjectInstructions = files
	if s.InstructionDrafts == nil {
		s.InstructionDrafts = make(map[string]*ui.Signal[string])
	}
	for _, f := range files {
		sig, ok := s.InstructionDrafts[f.ID]
		if !ok {
			sig = ui.NewSignal(f.Content)
			s.InstructionDrafts[f.ID] = sig
		} else {
			sig.Set(f.Content)
		}
	}
}

func (s *State) PatchPiSettings(hub *session.Hub, patch map[string]any) {
	if hub.Client == nil {
		return
	}
	scope := s.Scope(hub)
	body := make(map[string]any, len(patch)+1)
	for k, v := range patch {
		body[k] = v
	}
	if scope != "global" {
		body["scope"] = scope
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.PiSettingsPayload
		if err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/pi-settings", body, &resp); err != nil {
			hub.RunUI(func() {
				s.Toast("settings-pi", "error", locales.SettingsSavePiFailed(err.Error()), "")
			})
			return
		}
		hub.RunUI(func() {
			s.syncPiSignals(resp)
			if scope == "global" {
				hub.SetHideThinkingBlock(resp.HideThinkingBlock)
			}
			s.Toast("settings-pi", "success", locales.SettingsSaved(), locales.SettingsWrote(resp.File))
			s.BumpData()
		})
	}()
}

func (s *State) SaveProjectInstruction(hub *session.Hub, cwd, id, content string) {
	if hub.Client == nil || strings.TrimSpace(cwd) == "" {
		return
	}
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
			if err != nil {
				s.Toast("settings-instr", "error", err.Error(), "")
				return
			}
			for i := range s.ProjectInstructions {
				if s.ProjectInstructions[i].ID == resp.ID {
					s.ProjectInstructions[i] = resp
					break
				}
			}
			s.Toast("settings-instr", "success", locales.SettingsSaved(), locales.SettingsWrote(resp.Path))
			s.BumpData()
		})
	}()
}
