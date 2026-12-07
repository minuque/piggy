package nativeui

import (
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/board"
	"github.com/pig-agent/pig/apps/desktop/nativeui/composer"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/onboarding"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/settings"
	"github.com/pig-agent/pig/apps/desktop/nativeui/sidebar"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
	"github.com/pig-agent/pig/apps/desktop/nativeui/transcript"
)

type WorkbenchOptions struct {
	Client         GatewayClient
	PickDirectory  func() (string, error)
	PickFiles      func() ([]string, error)
	OpenExternal   func(string)
	DefaultCwd     string
	OnCloseGuard   func(bool)
	WindowControls bool
	RuntimeSetup   RuntimeSetupPort
	Updater        UpdaterPort
}

type Workbench struct {
	win           *mygo.Window
	ownControls   bool
	window        *theme.WindowActions
	pickDirectory func() (string, error)
	pickFiles     func() ([]string, error)
	openExternal  func(string)
	runtimeSetup  RuntimeSetupPort
	updater       UpdaterPort

	hub        *session.Hub
	sidebar    *sidebar.State
	transcript *transcript.State
	composer   *composer.State
	board      *board.State
	settings   *settings.State
	onboarding *onboarding.State

	sidebarSlotW float32
	noticeText   string
	dockHeight   float32
	noticeKind   string
	frameCount   uint64
	lastFrameAt  time.Time
	lastFrameMs  float64
	showMetrics  bool
	memStatsAt   time.Time
	heapMB       float64
	sysMB        float64
}

func NewWorkbench(opts WorkbenchOptions) *Workbench {
	w := &Workbench{
		pickDirectory: opts.PickDirectory,
		pickFiles:     opts.PickFiles,
		openExternal:  opts.OpenExternal,
		runtimeSetup:  opts.RuntimeSetup,
		updater:       opts.Updater,
		ownControls:   opts.WindowControls,
		sidebar:       sidebar.NewState(),
		composer:      composer.NewState(),
		board:         board.NewState(),
		onboarding:    onboarding.NewState(),
		showMetrics:   true,
	}
	w.settings = settings.NewState(session.DefaultPreferences())
	w.hub = session.NewHub(opts.Client, opts.DefaultCwd, session.HubHooks{
		RunUI:        w.runUI,
		OnCloseGuard: opts.OnCloseGuard,
		OnSessionsChange: func() {
			w.sidebar.Rebuild(w.hub)
		},
		OnActiveChange: func(_ string) {
			if w.transcript != nil {
				w.transcript.ResetScroll()
			}
		},
		OnTimelineChange: func() {
			if w.transcript != nil {
				w.transcript.InvalidateRows()
			}
		},
		OnComposerReset: func() {
			w.composer.Reset(w.hub.Draft)
		},
		ReadDraft: w.composer.Draft,
		OnPrefsChange: func(p gateway.UserPreferences) {
			w.settings.SyncPrefs(p)
		},
		OnNotice: func(kind, text string) {
			w.noticeKind = kind
			w.noticeText = text
		},
	})
	w.transcript = transcript.NewState(w.hub, opts.OpenExternal)
	return w
}

func (w *Workbench) AttachWindow(win *mygo.Window) {
	w.win = win
	if w.ownControls {
		w.window = &theme.WindowActions{Minimize: win.Minimize, ToggleMaximize: win.ToggleMaximize, Close: win.Close}
	}
}

func (w *Workbench) AttachClient(client GatewayClient) {
	w.hub.AttachClient(client)
}

func (w *Workbench) ConnectClient(client GatewayClient) {
	w.runUI(func() {
		w.AttachClient(client)
		w.hub.Connecting = false
		w.Start()
	})
}

func (w *Workbench) SetBootError(msg string) {
	w.runUI(func() {
		w.hub.Connecting = false
		w.hub.Connected = false
		w.hub.ConnError = msg
	})
}

func (w *Workbench) SetBooting(booting bool) {
	w.runUI(func() {
		w.hub.Connecting = booting
	})
}

func (w *Workbench) ShowOnboarding(status RuntimeStatus) {
	w.runUI(func() {
		w.onboarding.Show(status)
	})
}

func (w *Workbench) UpdateRuntimeStatus(status RuntimeStatus) {
	w.runUI(func() {
		w.onboarding.Status = status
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

func (w *Workbench) pickAndCreateSession() {
	if w.pickDirectory == nil {
		w.hub.CreateSession("")
		return
	}
	go func() {
		dir, err := w.pickDirectory()
		if err != nil || strings.TrimSpace(dir) == "" {
			return
		}
		w.runUI(func() {
			w.hub.CreateSession(dir)
		})
	}()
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

func (w *Workbench) updateTelemetry() {
	now := time.Now()
	w.frameCount++
	if !w.lastFrameAt.IsZero() {
		dt := now.Sub(w.lastFrameAt)
		if dt > 0 && dt < 2*time.Second {
			w.lastFrameMs = float64(dt.Microseconds()) / 1000.0
		}
	}
	w.lastFrameAt = now
	if w.memStatsAt.IsZero() || now.Sub(w.memStatsAt) >= time.Second {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		w.heapMB = float64(ms.HeapAlloc) / (1024 * 1024)
		w.sysMB = float64(ms.Sys) / (1024 * 1024)
		w.memStatsAt = now
	}
}

func (w *Workbench) View(c *ui.Context) {
	w.updateTelemetry()

	dark := c.Theme().Dark
	if w.hub.ThemeOverride == 1 {
		dark = false
	} else if w.hub.ThemeOverride == 2 {
		dark = true
	}
	pal := theme.BuildPalette(dark, theme.FontPrefs{
		UIFont:   w.hub.Prefs.UIFont,
		UISize:   w.hub.Prefs.UISize,
		CodeFont: w.hub.Prefs.CodeFont,
		CodeSize: w.hub.Prefs.CodeSize,
	})
	c.SetTheme(pal.Theme)

	if w.onboarding.Active {
		onboarding.View(c, pal, w.onboarding, onboarding.Actions{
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
			},
		})
		return
	}

	w.handleGlobalShortcuts(c)

	w.viewFrame(c, pal)

	if w.sidebar.SearchModalOpen {
		sidebar.ViewSearchModal(c, pal, w.sidebar, w.hub)
	}

	if w.settings.Open {
		settings.View(c, pal, w.settings, w.hub, settings.Actions{
			Updater:      w.updater,
			ShowMetrics:  &w.showMetrics,
			OpenExternal: w.openExternal,
		})
	}
}

const (
	dockFade    = 40
	framePad    = 8
	panelBorder = 1
	toggleInset = 6
)

func (w *Workbench) viewFrame(c *ui.Context, pal theme.Palette) {
	sb := w.sidebar
	bar := c.TitleBar()
	frame := ui.Box(c).Key("app-frame").Fill().Background(pal.FrameBg)
	target := float32(0)
	if sb.Open {
		target = sb.Width + framePad
	}
	slotW := frame.AnimateTo("sidebar-w", target, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})
	if sb.Resizing() {
		slotW = target
	}
	w.sidebarSlotW = slotW

	frame.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Padding(framePad).Children(func() {
			if slotW > 0.5 {
				ui.Box(c).Key("sidebar-slot").Width(slotW).Shrink(0).FillHeight().Clip().Children(func() {
					ui.Box(c).Width(sb.Width).FillHeight().Children(func() {
						sidebar.View(c, pal, sb, w.hub, sidebar.Actions{
							HasPickDirectory: w.pickDirectory != nil,
							PickAndCreate:    w.pickAndCreateSession,
							OpenSettings: func() {
								w.settings.OpenPage(w.hub)
							},
							Reconnect: w.Start,
							SetTheme: func(val string, override int) {
								w.hub.ThemeOverride = override
								w.hub.Prefs.Theme = val
								w.settings.PatchPreferences(w.hub, map[string]any{"theme": val})
							},
							DeleteSession: w.deleteSession,
						})
					})
				})
			}
			w.viewMain(c, pal)
		})

		if sb.Open {
			handle := ui.Box(c).Key("sidebar-resize").Absolute().Left(framePad + sb.Width).Top(0).Bottom(0).
				Width(framePad).ZIndex(25).Cursor(ui.CursorResizeEW).Label("调整侧栏宽度")
			if dx, _, ok := handle.Dragged(); ok {
				sb.ResizeBy(dx)
			}
			if _, _, ended := handle.DragEnded(); ended && sb.Resizing() {
				sb.EndResize()
			}
			if handle.DoubleClicked() {
				sb.ResetWidth()
			}
		}

		icon, label := "panel-left-open", "展开侧栏"
		if sb.Open {
			icon, label = "panel-left-close", "收起侧栏"
		}
		c.Key("sidebar-toggle")
		toggle := ui.Toolbar(c, func() {
			if theme.IconButton(c, icon, label).Key("toggle-sidebar").Clicked() {
				sb.Open = !sb.Open
			}
		}).Label("侧栏").Absolute().Left(w.toggleLeft(bar)).Top(framePad + panelBorder).
			Height(max(bar.Height, 42)).ZIndex(30)
		sb.ToggleWidth = toggle.Bounds().W
	})
}

func (w *Workbench) toggleLeft(bar ui.TitleBar) float32 {
	return framePad + panelBorder + bar.Left + toggleInset
}

func (w *Workbench) viewMain(c *ui.Context, pal theme.Palette) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillHeight().Background(t.Background).Radius(12).Border(1, t.Border).Clip().Children(func() {
		w.viewHeader(c, pal)
		w.viewBanners(c, pal)

		ui.Box(c).Grow(1).FillWidth().Children(func() {
			transcript.View(c, pal, w.transcript, w.hub, w.dockHeight)

			dock := ui.Column(c).Key("dock").Absolute().Left(0).Right(0).Bottom(0)
			dock.Children(func() {
				ui.Box(c).FillWidth().Height(dockFade).Gradient(t.Background.Alpha(0), t.Background, 180)
				ui.Column(c).FillWidth().Background(t.Background).Children(func() {
					activeBoard, ext := w.board.ActiveBoard(w.hub)
					if activeBoard != nil {
						board.View(c, pal, w.board, w.hub, activeBoard, ext)
					} else if w.composer.Trigger != nil {
						composer.ViewPopup(c, pal, w.composer, w.hub)
					} else {
						composer.ViewQueuedPrompts(c, pal, w.hub)
					}

					board.ViewExtensionStatus(c, pal, w.hub)
					composer.View(c, pal, w.composer, w.hub, activeBoard != nil && activeBoard.Source == "extension", composer.Actions{
						HasPickFiles: w.pickFiles != nil,
						PickFiles:    w.pickAndStageFiles,
					})
				})
			})
			if h := dock.Bounds().H; h > 0 && h != w.dockHeight {
				w.dockHeight = h
				c.Invalidate()
			}
		})
	})
}
