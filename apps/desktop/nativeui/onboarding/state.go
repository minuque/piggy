package onboarding

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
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
	stepWelcome    = "welcome"
	stepRuntime    = "runtime"
	stepModels     = "models"
	stepAppearance = "appearance"
	stepProject    = "project"
)

type stepDef struct {
	id     string
	label  func() string
	script func() string
}

var (
	themeValues   = []string{"auto", "light", "dark"}
	sidebarValues = []string{"folders", "inbox"}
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
	reached   *ui.Signal[int]
	sketchRev *ui.Signal[uint64]

	manualOpen *ui.Signal[bool]
	connected  *ui.Signal[bool]
	scan       *ui.Signal[scanInfo]
	themeIdx   *ui.Signal[int]
	sidebarIdx *ui.Signal[int]

	providers        *ui.Signal[[]gateway.ProviderItem]
	providersLoading *ui.Signal[bool]
	providersErr     *ui.Signal[string]
	providersState   int
	defaultModel     *ui.Signal[gateway.DefaultModelView]
	activeProvider   *ui.Signal[string]
	keyDraft         *ui.Signal[string]
	keyVisible       *ui.Signal[bool]
	baseURLDraft     *ui.Signal[string]
	modelDraft       *ui.Signal[string]
	ping             *ui.Signal[pingState]
	login            *ui.Signal[loginState]
	promptInput      *ui.Signal[string]

	projects        *ui.Signal[[]projectRow]
	selectedProject *ui.Signal[string]
	hoverFolder     *ui.Signal[bool]

	pv *previewState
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
		reached:          ui.NewSignal(0),
		sketchRev:        ui.NewSignal(uint64(1)),
		manualOpen:       ui.NewSignal(false),
		connected:        ui.NewSignal(false),
		scan:             ui.NewSignal(scanInfo{}),
		themeIdx:         ui.NewSignal(0),
		sidebarIdx:       ui.NewSignal(0),
		providers:        ui.NewSignalFunc([]gateway.ProviderItem(nil), nil),
		providersLoading: ui.NewSignal(false),
		providersErr:     ui.NewSignal(""),
		defaultModel:     ui.NewSignal(gateway.DefaultModelView{}),
		activeProvider:   ui.NewSignal(""),
		keyDraft:         ui.NewSignal(""),
		keyVisible:       ui.NewSignal(false),
		baseURLDraft:     ui.NewSignal(""),
		modelDraft:       ui.NewSignal(""),
		ping:             ui.NewSignal(pingState{}),
		login:            ui.NewSignalFunc(loginState{phase: "idle"}, nil),
		promptInput:      ui.NewSignal(""),
		projects:         ui.NewSignalFunc([]projectRow(nil), nil),
		selectedProject:  ui.NewSignal(""),
		hoverFolder:      ui.NewSignal(false),
		pv:               newPreviewState(),
	}
}

func (s *State) Show(status RuntimeStatus) {
	s.open(ModeFresh, status, 0)
}

func (s *State) ShowGuide() {
	s.open(ModeExisting, s.Status.Peek(), 0)
}

func (s *State) ShowFirstRun() bool {
	if s.dismissed || s.Active.Peek() {
		return false
	}
	s.ShowGuide()
	return true
}

func (s *State) open(mode Mode, status RuntimeStatus, step int) {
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
	s.stepIdx.Set(step)
	s.reached.Set(step)
	s.providersState = 0
	s.ping.Set(pingState{})
	s.bumpSketch()
	s.Active.Set(true)
}

func (s *State) UpdateStatus(status RuntimeStatus) {
	s.Status.Set(status)
}

func (s *State) Exit() {
	s.Active.Set(false)
	s.LaunchErr.Set("")
	s.launching.Set(false)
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
	s.themeIdx.Set(max(0, indexOf(themeValues, hub.Prefs.Theme)))
	s.sidebarIdx.Set(max(0, indexOf(sidebarValues, hub.Prefs.SidebarMode)))
}

func indexOf(values []string, v string) int {
	for i, item := range values {
		if item == v {
			return i
		}
	}
	return -1
}

func (s *State) steps() []stepDef {
	script := func(i int, name func() string) func() string {
		return func() string { return locales.OnboardingStepScript(fmt.Sprintf("%02d", i), name()) }
	}
	if s.mode.Get() == ModeExisting {
		return []stepDef{
			{id: stepWelcome, label: locales.OnboardingStepWelcome, script: script(1, locales.OnboardingScriptWelcome)},
			{id: stepModels, label: locales.OnboardingStepModels, script: script(2, locales.OnboardingScriptModels)},
			{id: stepAppearance, label: locales.OnboardingStepAppearance, script: script(3, locales.OnboardingScriptAppearance)},
			{id: stepProject, label: locales.OnboardingStepEnter, script: script(4, locales.OnboardingScriptWorkspace)},
		}
	}
	return []stepDef{
		{id: stepWelcome, label: locales.OnboardingStepWelcome, script: script(1, locales.OnboardingScriptWelcome)},
		{id: stepRuntime, label: locales.OnboardingStepRuntime, script: script(2, locales.OnboardingScriptRuntime)},
		{id: stepModels, label: locales.OnboardingStepModels, script: script(3, locales.OnboardingScriptModels)},
		{id: stepAppearance, label: locales.OnboardingStepAppearance, script: script(4, locales.OnboardingScriptAppearance)},
		{id: stepProject, label: locales.OnboardingStepProject, script: script(5, locales.OnboardingScriptWorkspace)},
	}
}

func (s *State) currentStep() stepDef {
	steps := s.steps()
	idx := s.stepIdx.Get()
	if idx < 0 || idx >= len(steps) {
		return steps[0]
	}
	return steps[idx]
}

func (s *State) currentStepID() string {
	return s.currentStep().id
}

func (s *State) existing() bool {
	return s.mode.Get() == ModeExisting
}

func (s *State) goStep(next int) {
	steps := s.steps()
	next = min(max(next, 0), len(steps)-1)
	s.stepIdx.Set(next)
	if next > s.reached.Peek() {
		s.reached.Set(next)
	}
	s.hoverFolder.Set(false)
	s.bumpSketch()
}

func (s *State) bumpSketch() {
	s.sketchRev.Update(func(v uint64) uint64 { return v + 1 })
}
