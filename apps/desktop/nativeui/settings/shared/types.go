package shared

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type AppUpdateInfo struct {
	Supported   bool
	Auto        bool
	Checked     bool
	Version     string
	Latest      string
	UpdatedFrom string
}

type UpdaterPort interface {
	State() AppUpdateInfo
	SetAuto(auto bool)
	Check()
}

type ModelPickerBinding struct {
	KeyPrefix   string
	Current     func() gateway.ModelRef
	Thinking    func() string
	Levels      func() []string
	Rev         func()
	Open        *ui.Signal[bool]
	Filter      *ui.Signal[string]
	OnPick      func(gateway.ModelRef)
	OnThinking  func(string)
	OnReset     func()
	OnConfigure func()
	IsDefault   func() bool
	Placement   ui.Placement
	Trigger     []style.Attr
	TitleSize   float32
	TitleWeight style.Weight
	Chevron     bool
}

type Actions struct {
	Updater                  UpdaterPort
	Update                   *ui.Signal[AppUpdateInfo]
	PiUpdater                PiUpdaterPort
	PiUpdate                 *ui.Signal[PiUpdateInfo]
	ShowMetrics              *ui.Signal[bool]
	OpenExternal             func(string)
	OpenPath                 func(string)
	Toast                    func(ui.Toast)
	SendTestNotification     func()
	PreviewNotificationSound func(soundID string, volume int)
	OnNotifyPref             func()
	OpenChangelog            func()
	OpenGuide                func()
	OnThemePref              func()
	OnSidebarPref            func()
	PickDirectory            func()
	PickImageFile            func() (string, error)
	ListProjects             func() []session.ProjectItem
	CopyText                 func(string)
	DeleteProject            func(cwd string)
	DeleteSessions           func(ids []string, discardFiles bool, done func(session.DeleteOutcome))
	OpenSession              func(id string)
	PreviewSession           func(id string)
	Keybindings              *ui.Signal[string]
	ModelPicker              func(ModelPickerBinding)
}

func (act Actions) PiUpdateState() PiUpdateInfo {
	if act.PiUpdate != nil {
		return act.PiUpdate.Get()
	}
	if act.PiUpdater != nil {
		return act.PiUpdater.State()
	}
	return PiUpdateInfo{}
}
