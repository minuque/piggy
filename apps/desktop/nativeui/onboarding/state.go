package onboarding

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
	Active    bool
	Status    RuntimeStatus
	MirrorIdx int
	CopyHint  string
	LaunchErr string
}

func NewState() *State {
	return &State{}
}

func (s *State) Show(status RuntimeStatus) {
	s.Active = true
	s.Status = status
	if status.Mirror == "cn" {
		s.MirrorIdx = 1
	} else {
		s.MirrorIdx = 0
	}
}

func (s *State) Exit() {
	s.Active = false
	s.LaunchErr = ""
}
