package nativeui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/contextview"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/onboarding"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/sessiontree"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/terminalpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

type WorkbenchOptions struct {
	Client         GatewayClient
	PickDirectory  func() (string, error)
	PickFiles      func() ([]string, error)
	PickImageFile  func() (string, error)
	SaveFile       func(defaultName, filterName, ext string, data []byte) error
	OpenExternal   func(string)
	OpenPath       func(string)
	DefaultCwd     string
	OnCloseGuard   func(bool)
	ForceClose     func()
	InterruptClose func()
	StopGateway    func()
	Reconnect      func(manual bool)
	WindowControls bool
	RuntimeSetup   RuntimeSetupPort
	Updater        UpdaterPort
	PiUpdater      PiUpdaterPort
	Notifications  bool
	Splash         bool
	ProcessUsage   ProcessUsageFunc
}

type Workbench struct {
	win               *mygo.Window
	uiCtx             *ui.Context
	ownControls       bool
	notifications     bool
	window            *kit.WindowActions
	forceClose        func()
	interruptClose    func()
	stopGateway       func()
	pickDirectory     func() (string, error)
	pickFiles         func() ([]string, error)
	pickImageFile     func() (string, error)
	saveFile          func(defaultName, filterName, ext string, data []byte) error
	openExternal      func(string)
	openPath          func(string)
	runtimeSetup      RuntimeSetupPort
	updater           UpdaterPort
	updateInfo        *ui.Signal[AppUpdateInfo]
	piUpdater         PiUpdaterPort
	piUpdateInfo      *ui.Signal[PiUpdateInfo]
	updateToastSynced bool
	changelogOpen     *ui.Signal[bool]
	changelogVersion  *ui.Signal[string]

	themeState  *theme.ThemeState
	hub         *session.Hub
	sidebar     *sidebar.State
	transcript  *transcript.State
	composer    *composer.State
	contextView *contextview.State
	chatArea    ui.Element
	board       *board.State
	sessionTree *sessiontree.State
	settings    *settings.State
	onboarding  *onboarding.State
	splash      *splashState
	workspace   *workspace.State
	terminal    *terminalpanel.State
	browser     *browserpanel.State

	connError        *ui.Signal[string]
	headerTitle      *ui.Signal[string]
	headerFlash      *ui.Signal[bool]
	headerName       string
	headerSession    string
	headerTimer      *time.Timer
	headerCwd        *ui.Signal[string]
	headerCwdPath    *ui.Signal[string]
	shownPanel       panelView
	keybindingsSig   *ui.Signal[string]
	activeSessionID  *ui.Signal[string]
	phase            *ui.Signal[string]
	showMetrics      *ui.Signal[bool]
	metricsText      *ui.Signal[string]
	alwaysOnTop      *ui.Signal[bool]
	closeConfirmOpen *ui.Signal[bool]
	outdatedOpen     *ui.Signal[bool]
	gatewayOutdated  bool
	notices          *ui.Signal[[]ui.Toast]
	processUsage     ProcessUsageFunc
}

func NewWorkbench(opts WorkbenchOptions) *Workbench {
	w := &Workbench{
		pickDirectory:    opts.PickDirectory,
		pickFiles:        opts.PickFiles,
		pickImageFile:    opts.PickImageFile,
		saveFile:         opts.SaveFile,
		openExternal:     opts.OpenExternal,
		openPath:         opts.OpenPath,
		runtimeSetup:     opts.RuntimeSetup,
		updater:          opts.Updater,
		updateInfo:       ui.NewSignal(initialUpdateInfo(opts.Updater)),
		piUpdater:        opts.PiUpdater,
		processUsage:     opts.ProcessUsage,
		piUpdateInfo:     ui.NewSignal(initialPiUpdateInfo(opts.PiUpdater)),
		changelogOpen:    ui.NewSignal(false),
		changelogVersion: ui.NewSignal(""),
		ownControls:      opts.WindowControls,
		notifications:    opts.Notifications,
		forceClose:       opts.ForceClose,
		interruptClose:   opts.InterruptClose,
		stopGateway:      opts.StopGateway,
		themeState:       theme.NewThemeState(),
		sidebar:          sidebar.NewState(),
		composer:         composer.NewState(),
		contextView:      contextview.NewState(),
		board:            board.NewState(),
		sessionTree:      sessiontree.NewState(),
		onboarding:       onboarding.NewState(),
		splash:           newSplashState(opts.Splash),
		workspace:        workspace.NewState(),
		connError:        ui.NewSignal(""),
		headerTitle:      ui.NewSignal(locales.NoSessionSelected()),
		headerFlash:      ui.NewSignal(false),
		headerCwd:        ui.NewSignal(""),
		headerCwdPath:    ui.NewSignal(""),
		activeSessionID:  ui.NewSignal(""),
		phase:            ui.NewSignal("idle"),
		showMetrics:      ui.NewSignal(false),
		metricsText:      ui.NewSignal(""),
		alwaysOnTop:      ui.NewSignal(false),
		closeConfirmOpen: ui.NewSignal(false),
		outdatedOpen:     ui.NewSignal(false),
		notices:          ui.NewSignalFunc[[]ui.Toast](nil, nil),
	}
	w.window = &kit.WindowActions{
		AlwaysOnTop: w.alwaysOnTop,
		SetAlwaysOnTop: func(v bool) {
			if w.win == nil {
				return
			}
			w.win.SetAlwaysOnTop(v)
			w.alwaysOnTop.Set(w.win.IsAlwaysOnTop())
		},
		ShowFrameControls: w.ownControls,
		Minimize: func() {
			if w.win != nil {
				w.win.Minimize()
			}
		},
		ToggleMaximize: func() {
			if w.win != nil {
				w.win.ToggleMaximize()
			}
		},
		RequestClose: func() {
			if w.win != nil {
				w.win.Close()
			}
		},
	}
	w.settings = settings.NewState(session.DefaultPreferences())
	w.hub = session.NewHub(opts.Client, opts.DefaultCwd, w.buildHubHooks(opts))
	w.transcript = transcript.NewState(w.hub, opts.OpenExternal)
	w.composer.Images = w.transcript.Images
	w.transcript.OnOpenFile = func(p string, line int) { w.workspace.OpenFile(w.hub, p, line) }
	w.transcript.HasSessions = func() bool { return w.sidebar.RootCountSig.Get() > 0 }
	w.composer.Answers = w.boardAnswers()
	w.initHostPanels()
	w.bindHostRPC(opts.Client)
	w.bindKeybindings()
	w.hub.ThemeOverride = w.themeState.RestoreOverride()
	w.syncThemePrefs()
	return w
}

func (w *Workbench) AttachWindow(win *mygo.Window) {
	w.win = win
	if w.browser != nil {
		w.browser.SetWindow(win)
	}
	w.alwaysOnTop.Set(win.IsAlwaysOnTop())
	mygo.App.OnLocaleChanged(func(string) {
		w.sidebar.Rebuild(w.hub)
		if w.transcript != nil {
			w.transcript.SyncRows(w.hub)
		}
		w.syncHubState()
	})
}

func (w *Workbench) RequestCloseConfirm() {
	w.runUI(func() {
		w.closeConfirmOpen.Set(true)
	})
}

func (w *Workbench) AttachClient(client GatewayClient) {
	w.bindHostRPC(client)
	w.hub.AttachClient(client)
}

func (w *Workbench) ConnectClient(client GatewayClient, replaced bool) {
	w.runUI(func() {
		if replaced {
			w.hub.MarkRunsLost()
		}
		w.AttachClient(client)
		w.hub.Connecting = false
		w.syncHubState()
		w.Start()
	})
}

func (w *Workbench) ShowConnectionLost(reason string) {
	w.runUI(func() { w.hub.ShowConnectionLost(locales.GatewayConnectFailed(reason)) })
}

func (w *Workbench) SetBooting(booting bool) {
	w.runUI(func() {
		w.hub.Connecting = booting
		w.syncHubState()
	})
}

func (w *Workbench) Start() {
	w.hub.Start()
}

func (w *Workbench) composerStash() bool {
	if w.composer.Answering() || w.hub.EditingQueue() {
		return false
	}
	if w.hub.ActiveDraftHasContent() {
		w.composer.CloseMenu()
		w.hub.StashActiveDraft()
		return true
	}
	w.composer.CloseMenu()
	w.composer.StashOpen.Set(!w.composer.StashOpen.Peek())
	return true
}

func (w *Workbench) SelectSession(id string) {
	w.runUI(func() {
		w.hub.SelectSession(id)
	})
}

func (w *Workbench) Close() {
	if w.terminal != nil {
		w.terminal.CloseAll()
	}
	if w.browser != nil {
		w.browser.CloseAll()
	}
	w.hub.Close()
}
