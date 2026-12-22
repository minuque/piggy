package onboarding

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type RuntimeCheck struct {
	ID      string
	OK      bool
	Summary string
	Detail  string
}

type RuntimeLog struct {
	Level  string
	Text   string
	Target string
}

type RuntimeStatus struct {
	OK            bool
	NodeVersion   string
	Installing    bool
	ActiveTarget  string
	Progress      int
	Mirror        string
	Error         string
	JustInstalled bool
	PiOutdated    bool
	Checks        []RuntimeCheck
	Commands      map[string]string
	Logs          []RuntimeLog
}

type RuntimeSetupPort interface {
	Snapshot() RuntimeStatus
	Check() RuntimeStatus
	Install(targets []string, mirror string) RuntimeStatus
	Cancel()
	Launch() error
}

type Mode int

const (
	ModeFresh Mode = iota
	ModeExisting
)

const (
	stepRuntime = "runtime"
	stepModels  = "models"
	stepProject = "project"
)

type projectRow struct {
	name     string
	cwd      string
	sessions int
	latestID string
}

type scanInfo struct {
	piVersion string
	providers int
	sessions  int
}

type pingState struct {
	phase string
	text  string
}

type loginState struct {
	phase       string
	kind        string
	providerID  string
	loginID     string
	seq         int
	links       []string
	deviceCodes []string
	instruction string
	prompt      *gateway.LoginPrompt
	errText     string
	apiKey      string
	answered    bool
	cancel      context.CancelFunc
}

type State struct {
	Active    *ui.Signal[bool]
	Status    *ui.Signal[RuntimeStatus]
	MirrorIdx *ui.Signal[int]
	LaunchErr *ui.Signal[string]

	mode      *ui.Signal[Mode]
	dismissed bool
	launching *ui.Signal[bool]
	stepIdx   *ui.Signal[int]
	leaving   *ui.Signal[bool]

	manualOpen *ui.Signal[bool]
	connected  *ui.Signal[bool]
	scan       *ui.Signal[scanInfo]

	providers        *ui.Signal[[]gateway.ProviderItem]
	providersLoading *ui.Signal[bool]
	providersErr     *ui.Signal[string]
	providersState   int
	needsModels      *ui.Signal[bool]
	defaultModel     *ui.Signal[gateway.DefaultModelView]
	wantedModel      *ui.Signal[gateway.DefaultModelView]
	modelPalette     *kit.PaletteState
	activeProvider   *ui.Signal[string]
	advanceOnOK      bool
	keyDraft         *ui.Signal[string]
	keyFocused       *ui.Signal[bool]
	keyVisible       *ui.Signal[bool]
	baseURLDraft     *ui.Signal[string]
	modelDraft       *ui.Signal[string]
	ping             *ui.Signal[pingState]
	login            *ui.Signal[loginState]
	promptInput      *ui.Signal[string]

	projects        *ui.Signal[[]projectRow]
	selectedProject *ui.Signal[string]
	folderOver      *ui.Signal[bool]
}

func NewState() *State {
	return &State{
		Active:           ui.NewSignal(false),
		Status:           ui.NewSignalFunc(RuntimeStatus{}, nil),
		MirrorIdx:        ui.NewSignal(0),
		LaunchErr:        ui.NewSignal(""),
		mode:             ui.NewSignal(ModeFresh),
		launching:        ui.NewSignal(false),
		stepIdx:          ui.NewSignal(0),
		leaving:          ui.NewSignal(false),
		manualOpen:       ui.NewSignal(false),
		connected:        ui.NewSignal(false),
		scan:             ui.NewSignal(scanInfo{}),
		providers:        ui.NewSignalFunc([]gateway.ProviderItem(nil), nil),
		providersLoading: ui.NewSignal(false),
		providersErr:     ui.NewSignal(""),
		needsModels:      ui.NewSignal(false),
		defaultModel:     ui.NewSignal(gateway.DefaultModelView{}),
		wantedModel:      ui.NewSignal(gateway.DefaultModelView{}),
		modelPalette:     kit.NewPaletteState(),
		activeProvider:   ui.NewSignal(""),
		keyDraft:         ui.NewSignal(""),
		keyFocused:       ui.NewSignal(false),
		keyVisible:       ui.NewSignal(false),
		baseURLDraft:     ui.NewSignal(""),
		modelDraft:       ui.NewSignal(""),
		ping:             ui.NewSignal(pingState{}),
		login:            ui.NewSignalFunc(loginState{phase: "idle"}, nil),
		promptInput:      ui.NewSignal(""),
		projects:         ui.NewSignalFunc([]projectRow(nil), nil),
		selectedProject:  ui.NewSignal(""),
		folderOver:       ui.NewSignal(false),
	}
}

func (s *State) Show(status RuntimeStatus) {
	s.open(ModeFresh, status)
}

func (s *State) ShowGuide() {
	s.open(ModeExisting, s.Status.Peek())
}

func (s *State) ShowFirstRun() bool {
	if s.dismissed || s.Active.Peek() {
		return false
	}
	s.ShowGuide()
	return true
}

func (s *State) open(mode Mode, status RuntimeStatus) {
	s.mode.Set(mode)
	s.Status.Set(status)
	if status.Mirror == "cn" {
		s.MirrorIdx.Set(1)
	} else {
		s.MirrorIdx.Set(0)
	}
	s.LaunchErr.Set("")
	s.launching.Set(false)
	s.manualOpen.Set(false)
	s.stepIdx.Set(0)
	s.leaving.Set(false)
	s.folderOver.Set(false)
	s.keyFocused.Set(false)
	s.needsModels.Set(false)
	s.providersState = 0
	s.wantedModel.Set(gateway.DefaultModelView{})
	s.advanceOnOK = false
	s.ping.Set(pingState{})
	s.Active.Set(true)
}

func (s *State) UpdateStatus(status RuntimeStatus) {
	s.Status.Set(status)
}

func (s *State) Exit() {
	s.Active.Set(false)
	s.LaunchErr.Set("")
	s.launching.Set(false)
	s.modelPalette.Open.Set(false)
	if l := s.login.Peek(); l.cancel != nil {
		l.cancel()
	}
	s.login.Set(loginState{phase: "idle"})
}

func (s *State) SyncHub(hub *session.Hub, workspaces []string, piVersion string) {
	if hub == nil || !s.Active.Peek() {
		return
	}
	s.connected.Set(hub.Client != nil && hub.Connected)
	var sessions []gateway.SessionMetadata
	for _, sess := range hub.AllSessions() {
		if !session.IsDraftSessionID(sess.ID) && !sess.Subagent {
			sessions = append(sessions, sess)
		}
	}
	counts := make(map[string]int, len(sessions))
	latest := make(map[string]gateway.SessionMetadata, len(sessions))
	for _, sess := range sessions {
		key := session.CanonicalProjectKey(sess.Cwd)
		counts[key]++
		if prev, ok := latest[key]; !ok || sess.UpdatedAt > prev.UpdatedAt {
			latest[key] = sess
		}
	}
	known := session.KnownProjects(hub, workspaces)
	rows := make([]projectRow, 0, len(known))
	for _, p := range known {
		key := session.CanonicalProjectKey(p.Cwd)
		rows = append(rows, projectRow{name: p.Name, cwd: p.Cwd, sessions: counts[key], latestID: latest[key].ID})
	}
	s.projects.Set(rows)
	if s.selectedProject.Peek() == "" && len(rows) > 0 {
		best := rows[0]
		for _, r := range rows {
			if r.sessions > best.sessions {
				best = r
			}
		}
		s.selectedProject.Set(best.cwd)
	}
	scan := s.scan.Peek()
	scan.piVersion = piVersion
	scan.sessions = len(sessions)
	s.scan.Set(scan)
}

func (s *State) steps() []string {
	if s.mode.Get() == ModeFresh {
		return []string{stepRuntime, stepModels, stepProject}
	}
	if s.needsModels.Get() {
		return []string{stepModels, stepProject}
	}
	return []string{stepProject}
}

func (s *State) currentStepID() string {
	steps := s.steps()
	return steps[min(max(s.stepIdx.Get(), 0), len(steps)-1)]
}

func (s *State) existing() bool {
	return s.mode.Get() == ModeExisting
}

func (s *State) goStep(next int) {
	s.keyFocused.Set(false)
	s.folderOver.Set(false)
	s.stepIdx.Set(min(max(next, 0), len(s.steps())-1))
}
