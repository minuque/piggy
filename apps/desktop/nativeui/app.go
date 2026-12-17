package nativeui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/contextview"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/onboarding"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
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
	pickDirectory     func() (string, error)
	pickFiles         func() ([]string, error)
	pickImageFile     func() (string, error)
	saveFile          func(defaultName, filterName, ext string, data []byte) error
	openExternal      func(string)
	openPath          func(string)
	runtimeSetup      RuntimeSetupPort
	updater           UpdaterPort
	updateInfo        *ui.Signal[AppUpdateInfo]
	aboutRuntime      *ui.Signal[settings.AboutRuntimeInfo]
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
	closeGuarded     *ui.Signal[bool]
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
		aboutRuntime:     ui.NewSignal(settings.AboutRuntimeInfo{}),
		piUpdater:        opts.PiUpdater,
		processUsage:     opts.ProcessUsage,
		piUpdateInfo:     ui.NewSignal(initialPiUpdateInfo(opts.PiUpdater)),
		changelogOpen:    ui.NewSignal(false),
		changelogVersion: ui.NewSignal(""),
		ownControls:      opts.WindowControls,
		notifications:    opts.Notifications,
		forceClose:       opts.ForceClose,
		themeState:       theme.NewThemeState(),
		sidebar:          sidebar.NewState(),
		composer:         composer.NewState(),
		contextView:      contextview.NewState(),
		board:            board.NewState(),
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
		closeGuarded:     ui.NewSignal(false),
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
			w.closeConfirmOpen.Set(true)
		},
	}
	w.settings = settings.NewState(session.DefaultPreferences())
	w.hub = session.NewHub(opts.Client, opts.DefaultCwd, session.HubHooks{
		RunUI: w.runUI,
		OnCloseGuard: func(guarded bool) {
			w.closeGuarded.Set(guarded)
			if opts.OnCloseGuard != nil {
				opts.OnCloseGuard(guarded)
			}
		},
		OnSessionsChange: func() {
			w.sidebar.Rebuild(w.hub)
			w.syncHeader()
		},
		OnActiveChange: func(id string, promoted bool) {
			if w.transcript != nil && !promoted {
				w.transcript.ResetScroll()
			}
			if cwd := w.hub.ActiveCwd(); cwd != "" && id != "" {
				if w.sidebar.EnsureProjectExpanded(session.ProjectName(cwd)) {
					w.sidebar.Rebuild(w.hub)
				}
			}
			w.syncHeader()
		},
		OnTimelineChange: func() {
			if w.transcript != nil {
				w.transcript.SyncRows(w.hub)
			}
			w.syncBoardAndComposer()
			w.syncHeader()
		},
		OnStreamDelta: func() {
			if w.transcript != nil {
				w.transcript.SyncStream(w.hub)
			}
		},
		OnStateChange: func() {
			w.syncHubState()
		},
		OnComposerReset: func() {
			w.composer.Reset(w.hub.Draft)
		},
		OnScrollToEnd: func() {
			if w.transcript != nil {
				w.transcript.ScrollToEnd()
			}
		},
		ReadDraft: w.readDraft,
		AttachmentOwner: func() string {
			if a := w.composer.AnswerSig.Peek(); a.AllowAttachments {
				return a.Key
			}
			return ""
		},
		OnPrefsChange: func(p gateway.UserPreferences) {
			w.maybeShowFirstRun(p)
			w.settings.SyncPrefs(p)
			w.showMetrics.Set(p.ShowMetrics)
			w.syncThemePrefs()
			w.sidebar.SyncStatus(w.hub)
			w.sidebar.BumpIcons()
			w.sidebar.Rebuild(w.hub)
			w.composer.SyncHub(w.themeState, w.hub)
		},
		OnNotice:       w.handleHubNotice,
		OnActionNotice: w.handleActionNotice,
		OnSessionEvent: w.handleSessionEvent,
	})
	w.transcript = transcript.NewState(w.hub, opts.OpenExternal)
	w.transcript.OnOpenFile = func(p string, line int) { w.workspace.OpenFile(w.hub, p, line) }
	w.composer.Answers = w.boardAnswers()
	w.initHostPanels()
	w.bindHostRPC(opts.Client)
	w.bindKeybindings()
	w.hub.ThemeOverride = w.themeState.RestoreOverride()
	w.syncThemePrefs()
	w.refreshAboutRuntime()
	return w
}

func (w *Workbench) refreshAboutRuntime() {
	info := settings.AboutRuntimeInfo{Connected: w.hub.Connected}
	if a, ok := w.hub.Client.(interface{ Address() string }); ok {
		info.GatewayAddress = a.Address()
	}
	if w.runtimeSetup != nil {
		info.NodeVersion = w.runtimeSetup.Snapshot().NodeVersion
	}
	pi := w.piUpdateInfo.Peek()
	if info.NodeVersion == "" {
		info.NodeVersion = pi.NodeVersion
	}
	info.PiVersion = pi.CurrentVersion
	w.aboutRuntime.Set(info)
}

func (w *Workbench) syncThemePrefs() {
	p := w.hub.Prefs
	w.themeState.Sync(w.hub.ThemeOverride, theme.FontPrefs{
		UIFont:             p.UIFont,
		UISize:             p.UISize,
		MarkdownFont:       p.MarkdownFont,
		MarkdownSize:       p.MarkdownSize,
		MarkdownLineHeight: p.MarkdownLineHeight,
		CodeFont:           p.CodeFont,
		CodeSize:           p.CodeSize,
	}, float32(session.NormalizeChatMaxWidth(p.ChatMaxWidth)))
	w.themeState.Glass.Set(p.Glass)
}

func (w *Workbench) syncHeader() {
	title := locales.NoSessionSelected()
	if session.IsDraftSessionID(w.hub.ActiveSessionID) {
		if s, ok := w.hub.SessionByID(w.hub.ActiveSessionID); ok {
			title = w.hub.SessionTitle(s)
		}
	} else if w.hub.Transcript != nil && w.hub.Transcript.Snapshot.Name != "" {
		title = w.hub.Transcript.Snapshot.Name
	} else if s, ok := w.hub.SessionByID(w.hub.ActiveSessionID); ok {
		title = w.hub.SessionTitle(s)
	}
	w.syncHeaderTitle(title)
	w.activeSessionID.Set(w.hub.ActiveSessionID)
	cwd := w.hub.ActiveCwd()
	w.headerCwdPath.Set(cwd)
	w.headerCwd.Set(session.ProjectName(cwd))
	prevPhase := w.phase.Peek()
	nextPhase := w.hub.CurrentPhase()
	w.phase.Set(nextPhase)
	w.syncWorkspaceState(cwd, prevPhase, nextPhase)
	if w.terminal != nil {
		w.terminal.SyncSession(w.hub.ActiveSessionID, cwd)
	}
	if w.browser != nil {
		w.browser.SyncSession(w.hub.ActiveSessionID)
	}
}

func (w *Workbench) syncBoardAndComposer() {
	w.board.SyncHub(w.hub)
	w.composer.SyncHub(w.themeState, w.hub)
	w.contextView.Sync(w.hub)
}

func (w *Workbench) syncHubState() {
	w.connError.Set(w.hub.ConnError)
	w.refreshAboutRuntime()
	w.sidebar.SyncStatus(w.hub)
	if w.transcript != nil {
		w.transcript.SyncStatus(w.hub)
	}
	w.syncBoardAndComposer()
	w.syncHeader()
	w.syncSplash()
	w.syncOnboarding()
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

func (w *Workbench) ConnectClient(client GatewayClient) {
	w.runUI(func() {
		w.AttachClient(client)
		w.hub.Connecting = false
		w.syncHubState()
		w.Start()
	})
}

func (w *Workbench) SetBootError(msg string) {
	w.runUI(func() {
		w.hub.Connecting = false
		w.hub.Connected = false
		w.hub.ConnError = msg
		w.syncHubState()
	})
}

func (w *Workbench) SetBooting(booting bool) {
	w.runUI(func() {
		w.hub.Connecting = booting
		w.syncHubState()
	})
}

func (w *Workbench) runUI(fn func()) {
	if w.win != nil {
		w.win.Update(fn)
		return
	}
	fn()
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
	if w.terminal != nil {
		w.terminal.CloseAll()
	}
	if w.browser != nil {
		w.browser.CloseAll()
	}
	w.hub.Close()
}

func (w *Workbench) pickAndStageFiles() {
	if w.pickFiles == nil {
		return
	}
	go func() {
		paths, err := w.pickFiles()
		if err != nil || len(paths) == 0 {
			return
		}
		w.hub.StageFilePaths(paths)
	}()
}

func (w *Workbench) deleteSession(id string) {
	w.hub.DeleteSession(id, func(deletedID string) {
		w.sidebar.RemovePinned(deletedID)
		w.sidebar.Rebuild(w.hub)
		if w.hub.ActiveSessionID == "" && len(w.sidebar.Filtered) > 0 {
			w.hub.SelectSession(w.sidebar.Filtered[0].ID)
		}
	})
}

func (w *Workbench) View() {
	c := ui.Current()
	w.uiCtx = c
	ui.Effect(func() {
		w.themeState.Apply(c)
	})
	kit.ToastViewport(w.themeState, locales.CommonClose)
	w.syncInitialUpdateToasts()
	w.startTelemetry(c)

	ui.Show(w.onboarding.Active, func() {
		onboarding.View(w.onboarding, w.onboardingActions())
	}, func() {
		ui.Current().SetMenuPresentation(ui.PopoverMenus)
		w.handleGlobalShortcuts()
		w.viewFrame()
		sidebar.ViewCommandPalette(w.themeState, w.sidebar, w.hub, w.sidebarActions())
		settings.View(w.themeState, w.settings, w.hub, w.settingsActions())
		w.viewChangelog()
	})
	w.viewNotices()

	w.viewSplash()
	w.viewCloseConfirm()
}

const WindowVibrancy = mygo.VibrancyGlass

const (
	dockFade    = 40
	framePad    = 6
	panelBorder = 1
	toggleInset = 6
)

func (w *Workbench) viewFrame() {
	c := ui.Current()
	sb := w.sidebar
	bar := c.TitleBar()
	theme.ClearRootForMaterial()
	ui.Watch(w.sessionChildrenKey, func(_, _ string) {
		sb.Rebuild(w.hub)
	})
	ui.Watch(w.currentSessionChild, func(_, _ string) {
		sb.SyncSelection(w.hub)
	})
	if w.terminal != nil && w.browser != nil {
		ui.Watch(w.terminal.Open.Get, func(open, _ bool) {
			if open {
				w.browser.Open.Set(false)
			}
		})
		ui.Watch(w.browser.Open.Get, func(open, _ bool) {
			if open {
				w.terminal.Open.Set(false)
			}
		})
	}

	slotAnim := ui.AnimateTo(func() float32 {
		if sb.Open.Get() {
			return sb.Width.Get() + framePad
		}
		return 0
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})

	slotW := slotAnim.Get

	frame := ui.Box().Key("app-frame").Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(theme.GroundColor(theme.GlassShowing(w.themeState))),
	)

	frame.Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Align(style.Stretch),
			style.Padding(framePad),
		).Children(func() {
			ui.Show(func() bool { return slotW() > 0.5 }, func() {
				ui.Box().Key("sidebar-slot").Style(
					style.Width(func() style.Length { return style.Px(slotW()) }),
					style.NoShrink(true),
					style.Height(style.Fill),
					style.Overflow(style.Clip),
				).Children(func() {
					ui.Box().Style(
						style.Width(func() style.Length { return style.Px(sb.Width.Get()) }),
						style.Height(style.Fill),
					).Children(func() {
						sidebar.View(w.themeState, sb, w.hub, w.sidebarActions())
					})
				})
			})
			w.viewMainWithWorkspace(slotW)
		})

		ui.Show(sb.Open, func() {
			var dragging bool
			var lastX float32
			ui.Box().Key("sidebar-resize").Label(locales.SidebarResize()).Style(
				style.Position(style.Absolute),
				style.Left(func() style.Length { return style.Px(framePad + sb.Width.Get()) }),
				style.Top(0),
				style.Bottom(0),
				style.Width(framePad),
				style.ZIndex(25),
				style.Cursor(style.CursorResizeEW),
			).OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Clicks == 2 {
						sb.ResetWidth()
						return
					}
					dragging = true
					lastX = ev.Window.X
				case ui.PointerMove:
					if dragging {
						dx := ev.Window.X - lastX
						lastX = ev.Window.X
						sb.ResizeBy(dx)
						target := float32(0)
						if sb.Open.Peek() {
							target = sb.Width.Peek() + framePad
						}
						slotAnim.Jump(target)
					}
				case ui.PointerRelease, ui.PointerCancel:
					if dragging {
						dragging = false
						if sb.Resizing() {
							sb.EndResize()
						}
					}
				}
			})
		})

		toggle := ui.Toolbar(func() {
			theme.IconButtonLabel(
				"sidebar",
				func() string {
					if sb.Open.Get() {
						return locales.SidebarCollapse()
					}
					return locales.SidebarExpand()
				},
			).Key("toggle-sidebar").OnClick(func() {
				sb.Open.Set(!sb.Open.Peek())
			})
		}).Key("sidebar-toggle").Label(locales.SidebarLabel()).Style(
			style.Position(style.Absolute),
			style.Left(func() style.Length { return style.Px(w.toggleLeft(bar.Get())) }),
			style.Top(framePad+panelBorder),
			style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
			style.ZIndex(30),
		)
		toggleSize := toggle.Size()
		ui.Watch(func() float32 { return toggleSize.Get().Width }, func(val, _ float32) {
			sb.ToggleWidth.Set(val)
		})
	})
}

func (w *Workbench) toggleLeft(bar ui.TitleBar) float32 {
	return framePad + panelBorder + bar.Left + toggleInset
}
