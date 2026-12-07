package onboarding

import "github.com/egoist/mygo/ui"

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

type State struct {
	Active    *ui.Signal[bool]
	Status    *ui.Signal[RuntimeStatus]
	MirrorIdx *ui.Signal[int]
	CopyHint  *ui.Signal[string]
	LaunchErr *ui.Signal[string]
}

func NewState() *State {
	return &State{
		Active:    ui.NewSignal(false),
		Status:    ui.NewSignalFunc(RuntimeStatus{}, nil),
		MirrorIdx: ui.NewSignal(0),
		CopyHint:  ui.NewSignal(""),
		LaunchErr: ui.NewSignal(""),
	}
}

func (s *State) Show(status RuntimeStatus) {
	s.Active.Set(true)
	s.Status.Set(status)
	if status.Mirror == "cn" {
		s.MirrorIdx.Set(1)
	} else {
		s.MirrorIdx.Set(0)
	}
}

func (s *State) UpdateStatus(status RuntimeStatus) {
	s.Status.Set(status)
}

func (s *State) Exit() {
	s.Active.Set(false)
	s.LaunchErr.Set("")
}
