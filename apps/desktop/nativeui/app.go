package nativeui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/onboarding"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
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
}

type Workbench struct {
	win                *mygo.Window
	uiCtx              *ui.Context
	ownControls        bool
	window             *theme.WindowActions
	forceClose         func()
	pickDirectory      func() (string, error)
	pickFiles          func() ([]string, error)
	pickImageFile      func() (string, error)
	saveFile           func(defaultName, filterName, ext string, data []byte) error
	openExternal       func(string)
	openPath           func(string)
	runtimeSetup       RuntimeSetupPort
	updater            UpdaterPort
	updateInfo         *ui.Signal[AppUpdateInfo]
	updateToastSynced  bool
	changelogOpen      *ui.Signal[bool]
	lastUpdateToastPct int

	themeState *theme.ThemeState
	hub        *session.Hub
	sidebar    *sidebar.State
	transcript *transcript.State
	composer   *composer.State
	board      *board.State
	settings   *settings.State
	onboarding *onboarding.State
	workspace  *workspace.State

	connError        *ui.Signal[string]
	headerTitle      *ui.Signal[string]
	headerCwd        *ui.Signal[string]
	headerCwdPath    *ui.Signal[string]
	headerFamily     *ui.Signal[session.SessionFamilyInfo]
	lineageMenuOpen  *ui.Signal[bool]
	activeSessionID  *ui.Signal[string]
	phase            *ui.Signal[string]
	showMetrics      *ui.Signal[bool]
	metricsText      *ui.Signal[string]
	alwaysOnTop      *ui.Signal[bool]
	closeConfirmOpen *ui.Signal[bool]
	closeGuarded     *ui.Signal[bool]
	syncTelemetry    func()
}

func NewWorkbench(opts WorkbenchOptions) *Workbench {
	w := &Workbench{
		pickDirectory:    opts.PickDirectory,
		pickFiles:        opts.PickFiles,
		pickImageFile:    opts.PickImageFile,
		saveFile:           opts.SaveFile,
		openExternal:       opts.OpenExternal,
		openPath:           opts.OpenPath,
		runtimeSetup:       opts.RuntimeSetup,
		updater:            opts.Updater,
		updateInfo:         ui.NewSignal(initialUpdateInfo(opts.Updater)),
		lastUpdateToastPct: -1,
		changelogOpen:      ui.NewSignal(false),
		ownControls:        opts.WindowControls,
		forceClose:         opts.ForceClose,
		themeState:         theme.NewThemeState(),
		sidebar:            sidebar.NewState(),
		composer:           composer.NewState(),
		board:              board.NewState(),
		onboarding:         onboarding.NewState(),
		workspace:          workspace.NewState(),
		connError:          ui.NewSignal(""),
		headerTitle:        ui.NewSignal(locales.NoSessionSelected()),
		headerCwd:          ui.NewSignal(""),
		headerCwdPath:      ui.NewSignal(""),
		headerFamily:       ui.NewSignalFunc(session.SessionFamilyInfo{}, nil),
		lineageMenuOpen:    ui.NewSignal(false),
		activeSessionID:    ui.NewSignal(""),
		phase:              ui.NewSignal("idle"),
		showMetrics:        ui.NewSignal(false),
		metricsText:        ui.NewSignal(""),
		alwaysOnTop:        ui.NewSignal(false),
		closeConfirmOpen:   ui.NewSignal(false),
		closeGuarded:       ui.NewSignal(false),
	}
	w.window = &theme.WindowActions{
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
		OnActiveChange: func(id string) {
			if w.transcript != nil {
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
		OnPrefsChange: func(p gateway.UserPreferences) {
			w.settings.SyncPrefs(p)
			w.syncThemePrefs()
			w.sidebar.SyncStatus(w.hub)
			w.sidebar.BumpIcons()
			w.sidebar.Rebuild(w.hub)
			w.composer.SyncHub(w.themeState, w.hub)
		},
		OnNotice:       w.handleHubNotice,
		OnSessionEvent: w.handleSessionEvent,
	})
	w.transcript = transcript.NewState(w.hub, opts.OpenExternal)
	w.transcript.OnOpenFile = func(p string) { w.workspace.OpenFile(w.hub, p, 0) }
	w.composer.Answers = w.boardAnswers()
	w.syncThemePrefs()
	return w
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
	w.headerTitle.Set(title)
	w.activeSessionID.Set(w.hub.ActiveSessionID)
	cwd := w.hub.ActiveCwd()
	w.headerCwdPath.Set(cwd)
	w.headerCwd.Set(session.ProjectName(cwd))
	prevPhase := w.phase.Peek()
	nextPhase := w.hub.CurrentPhase()
	w.phase.Set(nextPhase)
	w.syncWorkspaceState(cwd, prevPhase, nextPhase)
	fam := w.hub.SessionFamily(w.hub.ActiveSessionID)
	w.headerFamily.Set(fam)
	if len(fam.Members) <= 1 {
		w.lineageMenuOpen.Set(false)
	}
}

func (w *Workbench) syncBoardAndComposer() {
	w.board.SyncHub(w.hub)
	w.composer.SyncHub(w.themeState, w.hub)
}

func (w *Workbench) syncHubState() {
	w.connError.Set(w.hub.ConnError)
	w.sidebar.SyncStatus(w.hub)
	if w.transcript != nil {
		w.transcript.SyncStatus(w.hub)
	}
	w.syncBoardAndComposer()
	w.syncHeader()
}

func (w *Workbench) AttachWindow(win *mygo.Window) {
	w.win = win
	w.alwaysOnTop.Set(win.IsAlwaysOnTop())
	if w.syncTelemetry != nil {
		w.syncTelemetry()
	}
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

func (w *Workbench) ShowOnboarding(status RuntimeStatus) {
	w.runUI(func() {
		w.onboarding.Show(status)
	})
}

func (w *Workbench) UpdateRuntimeStatus(status RuntimeStatus) {
	w.runUI(func() {
		w.onboarding.UpdateStatus(status)
	})
}

func (w *Workbench) ExitOnboarding() {
	w.runUI(func() {
		w.onboarding.Exit()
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
	w.hub.Start(func() {
		if len(w.sidebar.Filtered) > 0 {
			w.hub.SelectSession(w.sidebar.Filtered[0].ID)
		}
	})
}

func (w *Workbench) Close() {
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
	theme.ToastViewport(w.themeState, locales.CommonClose)
	w.syncInitialUpdateToasts()
	w.startTelemetry(c)

	ui.Show(w.onboarding.Active, func() {
		onboarding.View(w.onboarding, onboarding.Actions{
			Window:       w.window,
			Port:         w.runtimeSetup,
			RunUI:        w.runUI,
			UpdateStatus: w.UpdateRuntimeStatus,
			ToggleTheme: func(isDark bool) {
				if isDark {
					w.hub.ThemeOverride = 1
				} else {
					w.hub.ThemeOverride = 2
				}
				w.syncThemePrefs()
			},
		})
	}, func() {
		ui.Current().SetMenuPresentation(ui.PopoverMenus)
		w.handleGlobalShortcuts()
		w.viewFrame()
		sidebar.ViewCommandPalette(w.themeState, w.sidebar, w.hub, w.sidebarActions())
		settings.View(w.themeState, w.settings, w.hub, w.settingsActions())
		w.viewChangelog()
	})

	w.viewCloseConfirm()
}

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

	slotAnim := ui.AnimateTo(func() float32 {
		if sb.Open.Get() {
			return sb.Width.Get() + framePad
		}
		return 0
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})

	slotW := func() float32 {
		if sb.ResizingSig.Get() {
			if sb.Open.Get() {
				return sb.Width.Get() + framePad
			}
			return 0
		}
		return slotAnim.Get()
	}

	frame := ui.Box().Key("app-frame").Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(theme.FrameBg),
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
			theme.IconButtonFunc(
				func() string { return "sidebar" },
				func() string {
					if sb.Open.Get() {
						return locales.SidebarCollapse()
					}
					return locales.SidebarExpand()
				},
				nil,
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

func (w *Workbench) viewMain(slotW func() float32) {
	ui.Column().Style(
		style.Grow(1),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
		style.Radius(12),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Overflow(style.Clip),
	).Children(func() {
		w.viewHeader(slotW)
		w.viewBanners()

		ui.Box().Style(style.Grow(1), style.Width(style.Fill)).Children(func() {
			dockHeightSig := ui.NewSignal(float32(0))
			transcript.View(w.themeState, w.transcript, w.hub, dockHeightSig.Get)

			dock := ui.Column().Key("dock").Style(
				style.Position(style.Absolute),
				style.Left(theme.ScrollTrack),
				style.Right(theme.ScrollTrack),
				style.Bottom(0),
			)
			dock.Children(func() {
				ui.Box().Style(
					style.Width(style.Fill),
					style.Height(dockFade),
					style.Justify(style.Center),
					style.Align(style.Center),
					ui.GradientFill(ui.LinearGradient{
						Angle: 180,
						From:  style.Palette.Background.Alpha(0),
						To:    style.Palette.Background,
					}),
				).PassThrough(true).Children(func() {
					transcript.ScrollToEndButton(w.transcript)
				})
				ui.Column().Style(style.Width(style.Fill), style.Background(style.Palette.Background)).Children(func() {
					ui.Show(w.board.HasActive, func() {
						board.View(w.themeState, w.board, w.hub)
					}, func() {
						composer.ViewQueuedPrompts(w.themeState, w.composer, w.hub)
					})

					board.ViewExtensionStatus(w.themeState, w.board, w.hub)
					composer.View(w.themeState, w.composer, w.hub, composer.Actions{
						HasPickFiles: w.pickFiles != nil,
						PickFiles:    w.pickAndStageFiles,
					})
				})
			})
			dockSize := dock.Size()
			ui.Watch(func() float32 { return dockSize.Get().Height }, func(h, _ float32) {
				if h > 0 {
					dockHeightSig.Set(h)
				}
			})
		})
	})
}
