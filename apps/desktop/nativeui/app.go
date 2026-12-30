package nativeui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/changelog"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/contextview"
	"github.com/minuque/piggy/apps/desktop/nativeui/dailynotes"
	"github.com/minuque/piggy/apps/desktop/nativeui/header"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/notices"
	"github.com/minuque/piggy/apps/desktop/nativeui/onboarding"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/sessiontree"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/splash"
	"github.com/minuque/piggy/apps/desktop/nativeui/terminalpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
	"github.com/minuque/piggy/apps/desktop/nativeui/usage"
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
	RevealPath     func(string)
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
	BetaEntries    bool
	ProcessUsage   ProcessUsageFunc
}

type Workbench struct {
	win               *mygo.Window
	uiCtx             *ui.Context
	uiTasks           uiQueue
	ownControls       bool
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
	revealPath        func(string)
	runtimeSetup      RuntimeSetupPort
	updater           UpdaterPort
	updateInfo        *ui.Signal[AppUpdateInfo]
	piUpdater         PiUpdaterPort
	piUpdateInfo      *ui.Signal[PiUpdateInfo]
	updateToastSynced bool
	changelog         *changelog.State

	themeState  *theme.ThemeState
	hub         *session.Hub
	sidebar     *sidebar.State
	cites       *kit.CiteDrags
	transcript  *transcript.State
	stopConfirm stopConfirm
	composer    *composer.State
	contextView *contextview.State
	chatArea    ui.Element
	board       *board.State
	sessionTree *sessiontree.State
	settings    *settings.State
	usage       *usage.State
	onboarding  *onboarding.State
	splash      *splash.State
	workspace   *workspace.State
	terminal    *terminalpanel.State
	browser     *browserpanel.State
	boardPanel  *boardpanel.State
	daily       *dailynotes.State
	side        *sideChatState

	connError          *ui.Signal[string]
	header             *header.State
	dock               dockState
	keybindingsSig     *ui.Signal[string]
	activeSessionID    *ui.Signal[string]
	phase              *ui.Signal[string]
	showMetrics        *ui.Signal[bool]
	metricsText        *ui.Signal[string]
	closeConfirmOpen   *ui.Signal[bool]
	outdatedOpen       *ui.Signal[bool]
	homeProjectPopOpen *ui.Signal[bool]
	homeProjectQuery   *ui.Signal[string]
	homeGreetingSeed   *ui.Signal[int]
	sessionPreview     *ui.Signal[string]
	gatewayOutdated    bool
	notices            *notices.State
	processUsage       ProcessUsageFunc
}

func NewWorkbench(opts WorkbenchOptions) *Workbench {
	w := &Workbench{
		stopConfirm:        newStopConfirm(),
		pickDirectory:      opts.PickDirectory,
		pickFiles:          opts.PickFiles,
		pickImageFile:      opts.PickImageFile,
		saveFile:           opts.SaveFile,
		openExternal:       opts.OpenExternal,
		openPath:           opts.OpenPath,
		revealPath:         opts.RevealPath,
		runtimeSetup:       opts.RuntimeSetup,
		updater:            opts.Updater,
		updateInfo:         ui.NewSignal(initialUpdateInfo(opts.Updater)),
		piUpdater:          opts.PiUpdater,
		processUsage:       opts.ProcessUsage,
		piUpdateInfo:       ui.NewSignal(initialPiUpdateInfo(opts.PiUpdater)),
		changelog:          changelog.NewState(),
		ownControls:        opts.WindowControls,
		forceClose:         opts.ForceClose,
		interruptClose:     opts.InterruptClose,
		stopGateway:        opts.StopGateway,
		themeState:         theme.NewThemeState(),
		sidebar:            sidebar.NewState(),
		cites:              kit.NewCiteDrags(),
		composer:           composer.NewState(),
		contextView:        contextview.NewState(),
		usage:              usage.NewState(),
		board:              board.NewState(),
		sessionTree:        sessiontree.NewState(),
		onboarding:         onboarding.NewState(),
		splash:             splash.NewState(opts.Splash),
		workspace:          workspace.NewState(),
		connError:          ui.NewSignal(""),
		header:             header.NewState(),
		dock:               newDockState(),
		activeSessionID:    ui.NewSignal(""),
		phase:              ui.NewSignal("idle"),
		showMetrics:        ui.NewSignal(false),
		metricsText:        ui.NewSignal(""),
		closeConfirmOpen:   ui.NewSignal(false),
		sessionPreview:     ui.NewSignal(""),
		outdatedOpen:       ui.NewSignal(false),
		homeProjectPopOpen: ui.NewSignal(false),
		homeProjectQuery:   ui.NewSignal(""),
		homeGreetingSeed:   ui.NewSignal(int(time.Now().Unix() / 60)),
	}
	w.notices = notices.NewState(notices.Host{
		Context: func() *ui.Context { return w.uiCtx },
		Window:  func() *mygo.Window { return w.win },
		Hub:     func() *session.Hub { return w.hub },
		RunUI:   w.runUI,
		Desktop: opts.Notifications,
	})
	w.window = &kit.WindowActions{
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
	w.contextView.OnOpenUsage = w.usage.OpenDialog
	w.hub = session.NewHub(opts.Client, opts.DefaultCwd, w.buildHubHooks(opts))
	w.daily = dailynotes.NewState(w.hub, dailynotes.Actions{
		RunUI: w.runUI,
		OpenSession: func(id string) {
			w.hub.SelectSession(id)
			w.showChat()
		},
		OpenExternal: opts.OpenExternal,
	})
	w.sidebar.DailyOpen = w.daily.Open.Get
	w.sidebar.BetaEntries = opts.BetaEntries
	w.transcript = transcript.NewState(w.hub, opts.OpenExternal)
	w.composer.Images = w.transcript.Images
	w.transcript.OnOpenFile = func(p string, line int) { w.workspace.OpenFilePreview(w.hub, p, line, 0) }
	w.transcript.OnOpenFileRange = func(p string, line, endLine int) { w.workspace.OpenFilePreview(w.hub, p, line, endLine) }
	w.transcript.OnOpenFilePanel = func(p string, line int) {
		w.closeOtherPanels(dockFiles)
		w.workspace.OpenFile(w.hub, p, line)
	}
	w.transcript.OnOpenDiffPreview = func(p string) { w.workspace.OpenDiffPreview(w.hub, p) }
	w.transcript.OnOpenGitPanel = func(p string) {
		w.closeOtherPanels(dockFiles)
		w.workspace.FocusAndExpandGitFile(w.hub, p)
	}
	w.transcript.IsGitRepo = func() bool { return w.workspace != nil && w.workspace.GitRepo.Peek() }
	w.transcript.OnOpenDir = w.openDir
	w.transcript.OnOpenAttachment = func(p string) { w.workspace.OpenAttachmentPreview(w.hub, w.hub, p) }
	w.transcript.OnAttachFile = func(p string) {
		workspace.AttachLocalFile(w.hub, p, w.transcript.CanAttach, w.notifyToast)
	}
	w.transcript.OnCiteFile = func(relPath string, dir bool) {
		w.citeInto(kit.CiteDest{}, func(c *composer.State, hub *session.Hub) { c.AppendReference(hub, relPath, dir) })
	}
	w.transcript.OpenPath = opts.OpenPath
	w.transcript.RevealPath = opts.RevealPath
	w.transcript.CanAttach = func() bool {
		if w.hub == nil || w.hub.ActiveSessionID == "" {
			return false
		}
		a := w.composer.AnswerSig.Get()
		return a.Key == "" || a.AllowAttachments
	}
	w.transcript.OnOpenTerminal = func(id string) { w.openSessionChild(w.hub.ActiveSessionID, sidebar.ChildTerminal, id) }
	w.transcript.HasTerminal = func(id string) bool { return w.terminal.HasPane(w.activeSessionID.Get(), id) }
	w.transcript.ReadTerminalMeta = func(id string) (session.TerminalSnapshot, bool) {
		_ = w.terminal.Rev.Get()
		rec, ok := w.terminal.MetaOf(w.activeSessionID.Get(), id)
		if !ok {
			return session.TerminalSnapshot{}, false
		}
		return session.TerminalSnapshot{
			ID: rec.ID, SessionID: rec.SessionID, Title: rec.Title, Command: rec.Command,
			Status: rec.Status, ExitCode: rec.ExitCode, Ports: rec.Ports, Closed: rec.Closed,
		}, true
	}
	w.transcript.ReadTerminal = func(id string) (session.TerminalSnapshot, bool) {
		_ = w.terminal.Rev.Get()
		_ = w.terminal.Synced.Get()
		rec, ok := w.terminal.SnapshotOf(w.activeSessionID.Get(), id)
		if !ok {
			return session.TerminalSnapshot{}, false
		}
		return session.TerminalSnapshot{
			ID: rec.ID, SessionID: rec.SessionID, Title: rec.Title, Command: rec.Command,
			Status: rec.Status, ExitCode: rec.ExitCode, Ports: rec.Ports, Output: rec.Output, Closed: rec.Closed,
		}, true
	}
	w.transcript.OpenURL = func(raw string) {
		if w.browser != nil {
			w.closeOtherPanels(dockBrowser)
			w.browser.OpenURL(w.activeSessionID.Peek(), raw)
			return
		}
		if opts.OpenExternal != nil {
			opts.OpenExternal(raw)
		}
	}
	w.transcript.OnOpenSession = w.hub.SelectSession
	w.transcript.OnOpenDaily = w.daily.Show
	w.transcript.OnOpenBoard = w.openBoard
	w.transcript.OnEditMermaid = w.editMermaid
	w.transcript.FindSubagent = func(subject session.SubagentSubject) string {
		w.sidebar.SessionsRev.Get()
		return w.hub.SubagentFor(w.activeSessionID.Get(), subject)
	}
	w.transcript.FindPeer = func(subject session.PeerSubject) string {
		w.sidebar.SessionsRev.Get()
		return w.hub.PeerSession(subject)
	}
	w.transcript.FindDispatch = func(subject session.DispatchSubject) string {
		w.sidebar.SessionsRev.Get()
		return w.hub.DispatchSession(subject)
	}
	w.transcript.HasSessions = func() bool { return w.sidebar.RootCountSig.Get() > 0 }
	w.transcript.CanAnnotate = func() bool { return !w.composer.DisabledSig.Peek() && !w.composer.Answering() }
	w.transcript.OnNote = w.addNote
	w.composer.Theme = w.themeState
	w.composer.OnOpenBoard = w.openBoard
	w.composer.OnOpenQuote = func(q session.ReplyQuote) { w.openQuote(q.SessionID, q.EntryID, q.Quote) }
	w.initSideChat(opts)
	w.composer.Answers = w.boardAnswers()
	w.board.KeysLive = func() bool { return w.composer.AnswerSig.Get().Key != "" }
	w.initHostPanels()
	w.bindHostRPC(opts.Client)
	w.bindKeybindings()
	w.hub.ThemeOverride = w.themeState.RestoreOverride()
	ids := w.themeState.SchemeIDs()
	w.hub.Prefs.LightTheme, w.hub.Prefs.DarkTheme = ids.Light, ids.Dark
	w.syncThemePrefs()
	return w
}

func (w *Workbench) AttachWindow(win *mygo.Window) {
	w.win = win
	w.uiTasks.attach(win.Update)
	if w.browser != nil {
		w.browser.SetWindow(win)
	}
	w.boardPanel.SetWindow(win)
	mygo.App.OnLocaleChanged(func(string) {
		w.boardPanel.SyncLocale()
		w.sidebar.Rebuild(w.hub)
		if w.transcript != nil {
			w.transcript.SyncRows(w.hub)
		}
		w.side.transcript.SyncRows(w.side.hub)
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

func (w *Workbench) SelectSession(id string) {
	w.runUI(func() {
		w.hub.SelectSession(id)
	})
}

func (w *Workbench) Close() {
	w.daily.FlushSync()
	if w.terminal != nil {
		w.terminal.CloseAll()
	}
	if w.browser != nil {
		w.browser.CloseAll()
	}
	w.hub.Close()
}

func (w *Workbench) DetachClient() {
	if w.win == nil || w.win.IsDestroyed() {
		w.daily.FlushSync()
		w.AttachClient(nil)
		return
	}
	w.boardPanel.FlushSync()
	done := make(chan struct{})
	w.win.Update(func() {
		w.daily.FlushSync()
		w.AttachClient(nil)
		close(done)
	})
	<-done
}
