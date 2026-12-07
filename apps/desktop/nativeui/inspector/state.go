package inspector

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
)

const fetchTimeout = 15 * time.Second

type State struct {
	Open bool

	cwd       string
	lastPhase string
	seq       int

	Diff     *gateway.GitDiff
	Loading  bool
	Err      string
	Files    ui.ListState
	Selected int

	File     *gateway.GitFileDiff
	FileView *editor.DiffState
}

func NewState() *State {
	return &State{Selected: -1}
}

func (s *State) Sync(hub *session.Hub) {
	if !s.Open {
		return
	}
	phase := hub.CurrentPhase()
	cwd := hub.ActiveCwd()
	turnEnded := s.lastPhase == "turn" && phase != "turn"
	s.lastPhase = phase
	if cwd != s.cwd || turnEnded {
		s.Refresh(hub)
	}
}

func (s *State) Refresh(hub *session.Hub) {
	s.cwd = hub.ActiveCwd()
	s.seq++
	if hub.Client == nil || s.cwd == "" {
		s.Diff, s.Loading, s.Err = nil, false, ""
		s.clearFile()
		return
	}
	seq, cwd, client := s.seq, s.cwd, hub.Client
	s.Loading = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		diff, err := client.GitDiff(ctx, cwd)
		hub.RunUI(func() {
			if seq != s.seq {
				return
			}
			s.Loading = false
			s.Err = ""
			if err != nil {
				s.Err = err.Error()
			}
			s.Diff = diff
			s.reselect(hub)
		})
	}()
}

func (s *State) reselect(hub *session.Hub) {
	path := ""
	if s.File != nil {
		path = s.File.Path
	}
	s.Selected = -1
	if s.Diff != nil {
		for i, f := range s.Diff.Files {
			if f.Path == path {
				s.Selected = i
				break
			}
		}
	}
	if s.Selected < 0 {
		s.clearFile()
		return
	}
	s.LoadFile(hub, s.Selected)
}

func (s *State) clearFile() {
	s.Selected = -1
	s.File = nil
	s.FileView = nil
}

func (s *State) LoadFile(hub *session.Hub, idx int) {
	if s.Diff == nil || idx < 0 || idx >= len(s.Diff.Files) || hub.Client == nil {
		return
	}
	s.Selected = idx
	seq, cwd, path, client := s.seq, s.cwd, s.Diff.Files[idx].Path, hub.Client
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		file, err := client.GitFileDiff(ctx, cwd, path)
		hub.RunUI(func() {
			if seq != s.seq || s.Selected != idx {
				return
			}
			if err != nil || file == nil {
				s.File, s.FileView = nil, nil
				if err != nil {
					s.Err = err.Error()
				}
				return
			}
			s.File = file
			s.FileView = &editor.DiffState{
				Old:    editor.NewBuffer(file.OldText),
				New:    editor.NewBuffer(file.NewText),
				Layout: editor.DiffUnified,
				Wrap:   true,
			}
		})
	}()
}
