package main

import (
	"errors"
	"log"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/internal/platform"
	appruntime "github.com/minuque/piggy/apps/desktop/internal/runtime"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/resources"
)

const appName = "piggy"

func validateExternalURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

type AppController struct {
	mu           sync.Mutex
	win          *mygo.Window
	gateway      *appruntime.GatewayInfo
	gatewayLink  sync.Mutex
	recoveries   int
	connectedAt  time.Time
	runtimePaths func() appruntime.RuntimePaths
	updater      *appruntime.UpdateTracker
	updateOff    func()
	piUpdater    *appruntime.PiUpdater
	piUpdateOff  func()
	installer    *appruntime.RuntimeInstaller
	sampler      *platform.ProcessSampler
	workbench    *nativeui.Workbench
	tray         *mygo.Tray
	closeGuarded bool
	closeAllowed bool
	relaunch     bool
}

func (a *AppController) window() *mygo.Window {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.win
}

func (a *AppController) setCloseGuard(guarded bool) {
	a.mu.Lock()
	a.closeGuarded = guarded
	a.mu.Unlock()
}

func (a *AppController) shouldBlockClose() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.closeGuarded && !a.closeAllowed
}

func (a *AppController) forceClose() {
	a.mu.Lock()
	a.closeAllowed = true
	win := a.win
	relaunch := a.relaunch
	a.mu.Unlock()
	if relaunch {
		mygo.App.Relaunch()
		return
	}
	if win != nil && !win.IsDestroyed() {
		win.Close()
	}
}

func (a *AppController) interruptAndClose() {
	go func() {
		a.workbench.DetachClient()
		a.stopGateway()
		a.forceClose()
	}()
}

func (a *AppController) stopGateway() {
	if err := appruntime.StopGateway(); err != nil {
		log.Printf("stopping the gateway failed: %v", err)
	}
}

func (a *AppController) showWindow() {
	if w := a.window(); w != nil && !w.IsDestroyed() {
		if w.IsMinimized() {
			w.Restore()
		}
		w.Show()
		w.Focus()
	}
}

func (a *AppController) stopAll() {
	if a.tray != nil {
		a.tray.Destroy()
		a.tray = nil
	}
	if a.piUpdateOff != nil {
		a.piUpdateOff()
		a.piUpdateOff = nil
	}
	if a.workbench != nil {
		a.workbench.Close()
	}
	if a.installer != nil {
		a.installer.Cancel()
	}
}

func (a *AppController) pickDirectory() (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:            a.window(),
		Title:             locales.DialogPickFolder(),
		Directory:         true,
		CreateDirectories: true,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (a *AppController) pickFiles() ([]string, error) {
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:   a.window(),
		Title:    locales.DialogPickAttachments(),
		Multiple: true,
	})
}

func (a *AppController) pickImageFile() (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.window(),
		Title:  locales.DialogPickIconImage(),
		Filters: []mygo.FileFilter{
			{Name: "Images", Extensions: []string{"png", "jpg", "jpeg", "webp", "svg"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (a *AppController) saveFile(defaultName, filterName, ext string, data []byte) error {
	target, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.window(),
		Title:       locales.DialogExportSession(),
		DefaultPath: defaultName,
		Filters: []mygo.FileFilter{
			{Name: filterName, Extensions: []string{ext}},
		},
	})
	if err != nil {
		return err
	}
	if strings.TrimSpace(target) == "" {
		return errors.New("cancelled")
	}
	return os.WriteFile(target, data, 0o644)
}

func (a *AppController) addTray(iconPNG []byte, toolTip string) {
	icon := platform.ScaleIconPNG(iconPNG, 32)
	mygo.RunOnMain(func() {
		if tray, err := mygo.NewTray(mygo.TrayOptions{Icon: icon, ToolTip: toolTip}); err == nil {
			tray.OnClick(func() { a.showWindow() })
			a.tray = tray
		}
	})
}

func gatewayWorking() bool {
	info, err := appruntime.IdentifyGateway()
	return err == nil && info.Working
}

func (a *AppController) processUsage() (nativeui.ProcessUsage, bool) {
	gateway := 0
	a.mu.Lock()
	if gw := a.gateway; gw != nil {
		gateway = gw.PID
	}
	a.mu.Unlock()
	usage, ok := a.sampler.Sample(platform.AppProcessIDs(os.Getpid(), gateway))
	return nativeui.ProcessUsage{CPU: usage.CPU, Memory: usage.Memory}, ok
}

type nativeRuntimeAdapter struct {
	installer *appruntime.RuntimeInstaller
	launch    func() error
}

func toNativeRuntimeStatus(s appruntime.RuntimeStateSnapshot) nativeui.RuntimeStatus {
	checks := make([]nativeui.RuntimeCheck, 0, len(s.Report.Checks))
	for _, c := range s.Report.Checks {
		checks = append(checks, nativeui.RuntimeCheck{
			ID:      c.ID,
			OK:      c.OK,
			Summary: c.Summary,
			Detail:  c.Detail,
		})
	}
	logs := make([]nativeui.RuntimeLog, 0, len(s.Logs))
	for _, l := range s.Logs {
		logs = append(logs, nativeui.RuntimeLog{
			Level:  l.Level,
			Text:   l.Text,
			Target: l.Target,
		})
	}
	return nativeui.RuntimeStatus{
		OK:            s.Report.OK,
		NodeVersion:   s.Report.NodeVersion,
		Installing:    s.Installing,
		ActiveTarget:  s.ActiveTarget,
		Progress:      s.Progress,
		Mirror:        s.Mirror,
		Error:         s.Error,
		JustInstalled: s.JustInstalled,
		PiOutdated:    s.Report.OutdatedPi() != nil,
		Checks:        checks,
		Commands:      s.Commands,
		Logs:          logs,
	}
}

func (n *nativeRuntimeAdapter) Snapshot() nativeui.RuntimeStatus {
	return toNativeRuntimeStatus(n.installer.Snapshot())
}

func (n *nativeRuntimeAdapter) Check() nativeui.RuntimeStatus {
	return toNativeRuntimeStatus(n.installer.Check())
}

func (n *nativeRuntimeAdapter) Install(targets []string, mirror string) nativeui.RuntimeStatus {
	return toNativeRuntimeStatus(n.installer.StartInstall(targets, mirror))
}

func (n *nativeRuntimeAdapter) Cancel() {
	n.installer.Cancel()
}

func (n *nativeRuntimeAdapter) Launch() error {
	if n.launch == nil {
		return nil
	}
	return n.launch()
}

func (a *AppController) launchNativeAfterSetup() error {
	if _, err := a.connectGateway(); err != nil {
		return err
	}
	a.installer.MarkJustInstalled(true)
	a.piUpdater.CheckSilent()
	return nil
}

func openLocalPathSafely(raw string) {
	norm, ok := kit.NormalizeLocalPath(raw)
	if !ok {
		return
	}
	info, err := os.Stat(norm)
	if err != nil {
		return
	}
	if info.IsDir() || kit.CanOpenExternally(norm) {
		_ = mygo.Shell.OpenPath(norm)
		return
	}
	_ = mygo.Shell.RevealItem(norm)
}

func revealLocalPathSafely(raw string) {
	norm, ok := kit.NormalizeLocalPath(raw)
	if !ok {
		return
	}
	_ = mygo.Shell.RevealItem(norm)
}

func (a *AppController) createNativeWindow(origin, token string) *nativeui.Workbench {
	cwd, _ := os.Getwd()
	var client nativeui.GatewayClient
	if origin != "" {
		client = nativeui.NewWSGatewayClient(origin, token)
	}
	var reconnect func(manual bool)
	if client == nil {
		reconnect = a.recoverGateway
	}
	adapter := &nativeRuntimeAdapter{
		installer: a.installer,
		launch:    a.launchNativeAfterSetup,
	}
	wb := nativeui.NewWorkbench(nativeui.WorkbenchOptions{
		Client:        client,
		PickDirectory: a.pickDirectory,
		PickFiles:     a.pickFiles,
		PickImageFile: a.pickImageFile,
		SaveFile:      a.saveFile,
		RuntimeSetup:  adapter,
		Updater:       a.updater,
		PiUpdater:     a.piUpdater,
		Notifications: platform.DesktopNotifications,
		OpenExternal: func(raw string) {
			if validateExternalURL(raw) {
				_ = mygo.Shell.OpenExternal(raw)
			}
		},
		OpenPath:   openLocalPathSafely,
		RevealPath: revealLocalPathSafely,
		DefaultCwd:     cwd,
		OnCloseGuard:   a.setCloseGuard,
		ForceClose:     a.forceClose,
		InterruptClose: a.interruptAndClose,
		StopGateway:    a.stopGateway,
		BetaEntries:    !mygo.App.IsPackaged(),
		Reconnect:      reconnect,
		WindowControls: runtime.GOOS != "darwin",
		Splash:         true,
		ProcessUsage:   a.processUsage,
	})

	titleBarStyle := mygo.TitleBarHidden
	var trafficLight *mygo.Point
	if runtime.GOOS == "darwin" {
		titleBarStyle = mygo.TitleBarHiddenInset
		trafficLight = &mygo.Point{X: 14, Y: 14}
	}

	win := mygo.NewWindow(mygo.WindowOptions{
		Title:                appName,
		Width:                1200,
		Height:               800,
		MinWidth:             800,
		MinHeight:            560,
		StateKey:             "main",
		TitleBarStyle:        titleBarStyle,
		Vibrancy:             nativeui.WindowVibrancy,
		HideWindowButtons:    runtime.GOOS != "darwin",
		TrafficLightPosition: trafficLight,
		Hidden:               platform.StartHidden,
		Content:              ui.View(wb.View),
	})
	if !mygo.App.IsPackaged() {
		_ = platform.ApplyWindowIcon(win, resources.AppIconPNG())
	}

	win.OnClose(func(e *mygo.CloseEvent) {
		if !a.shouldBlockClose() {
			return
		}
		e.PreventDefault()
		a.mu.Lock()
		a.relaunch = e.Quitting && runtime.GOOS != "darwin"
		a.mu.Unlock()
		wb.RequestCloseConfirm()
	})

	a.mu.Lock()
	a.win = win
	a.workbench = wb
	a.mu.Unlock()

	if a.updateOff != nil {
		a.updateOff()
	}
	a.updateOff = a.updater.Watch(wb.SetUpdateInfo)
	if a.piUpdater != nil {
		if a.piUpdateOff != nil {
			a.piUpdateOff()
		}
		a.piUpdateOff = a.piUpdater.Watch(wb.SetPiUpdateInfo)
	}
	a.installer.SetOnChange(func(snap appruntime.RuntimeStateSnapshot) {
		wb.UpdateRuntimeStatus(toNativeRuntimeStatus(snap))
	})

	wb.AttachWindow(win)
	if client != nil {
		wb.Start()
	}
	return wb
}

func main() {
	name := strings.TrimSpace(os.Getenv("PIGGY_APP_NAME"))
	if name == "" {
		name = appName
	}
	mygo.App.SetName(name)

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	paths, pathErr := appruntime.ResolveRuntimePaths()
	stagedPaths := sync.OnceValue(paths.Staged)
	appIconPNG := resources.AppIconPNG()
	controller := &AppController{
		runtimePaths: stagedPaths,
		sampler:      platform.NewProcessSampler(),
	}
	controller.piUpdater = appruntime.NewPiUpdater(stagedPaths, appruntime.PiUpdaterOptions{
		AnyRunning:     gatewayWorking,
		RestartGateway: controller.restartGatewayForPiUpdate,
		OnInstalled: func(version string) {
			controller.mu.Lock()
			wb := controller.workbench
			controller.mu.Unlock()
			if wb != nil {
				wb.ShowPiCoreUpdated(version)
			}
		},
	})
	mygo.Use(appruntime.UpdaterPlugin(appIconPNG))
	controller.updater = appruntime.NewUpdateTracker(mygo.App.Version())
	controller.installer = appruntime.NewRuntimeInstaller(stagedPaths)

	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		controller.showWindow()
	})

	mygo.App.OnWindowAllClosed(func() {
		controller.stopAll()
		mygo.App.Quit()
	})

	mygo.App.OnQuit(func() {
		controller.stopAll()
	})

	mygo.App.WhenReady(func() {
		if runtime.GOOS == "windows" && len(appIconPNG) > 0 {
			go controller.addTray(appIconPNG, name)
		}
		if !mygo.App.IsPackaged() && len(appIconPNG) > 0 {
			_ = mygo.App.Dock.SetIcon(appIconPNG)
		}
		if extOrigin := strings.TrimSpace(os.Getenv("PIGGY_GATEWAY_URL")); extOrigin != "" {
			controller.createNativeWindow(extOrigin, strings.TrimSpace(os.Getenv("PIGGY_GATEWAY_TOKEN")))
			return
		}
		wb := controller.createNativeWindow("", "")
		if pathErr != nil {
			controller.installer.SetReport(appruntime.PreflightReport{
				OK: false,
				Checks: []appruntime.RuntimeCheckItem{{
					ID:      "pi",
					OK:      false,
					Summary: locales.RuntimeFilesMissing(),
					Detail:  pathErr.Error(),
				}},
			})
			wb.ShowOnboarding(toNativeRuntimeStatus(controller.installer.Snapshot()))
			return
		}
		if os.Getenv("PIGGY_FORCE_SETUP") == "1" {
			snap := controller.installer.Check()
			wb.ShowOnboarding(toNativeRuntimeStatus(snap))
			return
		}
		wb.SetBooting(true)
		go func() {
			if _, err := controller.connectGateway(); err != nil {
				wb.SetBooting(false)
				wb.ShowOnboarding(toNativeRuntimeStatus(controller.installer.Snapshot()))
				return
			}
			controller.piUpdater.CheckSilent()
		}()
	})

	if err := mygo.App.Run(); err != nil {
		controller.stopAll()
		log.Fatal(err)
	}
}
