package main

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/internal/platform"
	appruntime "github.com/minuque/piggy/apps/desktop/internal/runtime"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui"
	"github.com/minuque/piggy/apps/desktop/resources"
)

const appName = "piggy"

var appIconPNG = resources.AppIconPNG()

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
	gateway      *appruntime.GatewayProcess
	runtimePaths appruntime.RuntimePaths
	updater      *appruntime.UpdateTracker
	updateOff    func()
	piUpdater    *appruntime.PiUpdater
	piUpdateOff  func()
	restarting   bool
	installer    *appruntime.RuntimeInstaller
	sampler      *platform.ProcessSampler
	workbench    *nativeui.Workbench
	tray         *mygo.Tray
	closeGuarded bool
	closeAllowed bool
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
	a.mu.Unlock()
	if win != nil && !win.IsDestroyed() {
		win.Close()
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
	a.stopGateway()
}

func (a *AppController) stopGateway() {
	a.mu.Lock()
	gw := a.gateway
	a.gateway = nil
	a.mu.Unlock()
	if gw != nil {
		_ = gw.Stop()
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

func (a *AppController) hasRunningSession() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.closeGuarded
}

func (a *AppController) isRestarting() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.restarting
}

func (a *AppController) processUsage() (nativeui.ProcessUsage, bool) {
	gateway := 0
	a.mu.Lock()
	if gw := a.gateway; gw != nil {
		gateway = gw.PID()
	}
	a.mu.Unlock()
	usage, ok := a.sampler.Sample(platform.AppProcessIDs(os.Getpid(), gateway))
	return nativeui.ProcessUsage{CPU: usage.CPU, Memory: usage.Memory}, ok
}

func (a *AppController) tryStartGateway() (appruntime.PreflightReport, error) {
	platform.RefreshSystemPath()
	a.mu.Lock()
	existing := a.gateway
	a.mu.Unlock()
	if existing != nil {
		return readyReport(existing), nil
	}
	if nodePath, err := appruntime.ResolveNodeExecutable(); err == nil {
		gw, startErr := a.launchGateway(nodePath)
		if startErr == nil {
			report := readyReport(gw)
			a.installer.SetReport(report)
			a.adoptGateway(gw)
			return report, nil
		}
		log.Printf("gateway start failed, running preflight: %v", startErr)
	}
	nodePath, report := appruntime.RunPreflight(a.runtimePaths)
	a.installer.SetReport(report)
	if !report.OK {
		return report, nil
	}
	gw, err := a.launchGateway(nodePath)
	if err != nil {
		report.OK = false
		report.Checks = append(report.Checks, appruntime.RuntimeCheckItem{
			ID:      "pi",
			OK:      false,
			Summary: locales.GatewayStartFailed(),
			Detail:  err.Error(),
		})
		a.installer.SetReport(report)
		return report, err
	}
	a.adoptGateway(gw)
	return report, nil
}

func readyReport(gw *appruntime.GatewayProcess) appruntime.PreflightReport {
	info := gw.Info()
	nodePath := gw.NodePath()
	return appruntime.PreflightReport{
		OK:          true,
		NodeVersion: info.NodeVersion,
		NodePath:    nodePath,
		Checks: []appruntime.RuntimeCheckItem{
			{ID: "node", OK: true, Summary: "Node " + info.NodeVersion, Detail: nodePath},
			{ID: "pi", OK: true, Summary: "Pi " + info.PiVersion, Detail: info.PiRoot},
		},
	}
}

func (a *AppController) launchGateway(nodePath string) (*appruntime.GatewayProcess, error) {
	return appruntime.StartGatewayProcess(
		nodePath,
		a.runtimePaths,
		func(exitErr error) {
			if a.isRestarting() {
				log.Printf("gateway stopped for Pi core restart: %v", exitErr)
				return
			}
			log.Printf("gateway exited unexpectedly: %v", exitErr)
			a.stopGateway()
			mygo.Dialog.Error(locales.GatewayStoppedTitle(), locales.GatewayStoppedDetail(fmt.Sprint(exitErr)))
			mygo.App.Quit()
		},
	)
}

func (a *AppController) adoptGateway(gw *appruntime.GatewayProcess) {
	a.mu.Lock()
	a.gateway = gw
	a.mu.Unlock()
	if a.piUpdater != nil {
		a.piUpdater.SyncReady(gw.Info())
	}
}

func (a *AppController) restartGatewayForPiUpdate() (appruntime.GatewayReadyInfo, error) {
	a.mu.Lock()
	a.restarting = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.restarting = false
		a.mu.Unlock()
	}()
	a.mu.Lock()
	wb := a.workbench
	a.mu.Unlock()
	if wb != nil {
		wb.DetachClient()
	}
	a.stopGateway()
	report, err := a.tryStartGateway()
	if err != nil {
		return appruntime.GatewayReadyInfo{}, err
	}
	if !report.OK {
		return appruntime.GatewayReadyInfo{}, errors.New(locales.RuntimeNotReady())
	}
	a.mu.Lock()
	gw := a.gateway
	wb = a.workbench
	a.mu.Unlock()
	if gw == nil {
		return appruntime.GatewayReadyInfo{}, errors.New(locales.GatewayStartFailed())
	}
	info := gw.Info()
	if wb != nil {
		wb.ConnectClient(nativeui.NewWSGatewayClient(gw.Origin(), info.LaunchToken))
	}
	return info, nil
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
	a.mu.Lock()
	running := a.gateway != nil
	a.mu.Unlock()
	if running {
		return nil
	}
	report, err := a.tryStartGateway()
	if err != nil {
		return err
	}
	if !report.OK {
		return errors.New(locales.RuntimeNotReady())
	}
	a.installer.MarkJustInstalled(true)
	a.mu.Lock()
	gw := a.gateway
	wb := a.workbench
	a.mu.Unlock()
	if wb != nil && gw != nil {
		wb.ConnectClient(nativeui.NewWSGatewayClient(gw.Origin(), gw.Info().LaunchToken))
		if a.piUpdater != nil {
			a.piUpdater.CheckSilent()
		}
	}
	return nil
}

func (a *AppController) createNativeWindow(origin, token string) *nativeui.Workbench {
	cwd, _ := os.Getwd()
	var client nativeui.GatewayClient
	if origin != "" {
		client = nativeui.NewWSGatewayClient(origin, token)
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
		OpenPath: func(path string) {
			if strings.TrimSpace(path) != "" {
				_ = mygo.Shell.OpenPath(path)
			}
		},
		DefaultCwd:     cwd,
		OnCloseGuard:   a.setCloseGuard,
		ForceClose:     a.forceClose,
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
	if !mygo.App.IsPackaged() && len(appIconPNG) > 0 {
		_ = platform.ApplyWindowIcon(win, appIconPNG)
	}

	win.OnClose(func(e *mygo.CloseEvent) {
		if !a.shouldBlockClose() {
			return
		}
		e.PreventDefault()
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
	controller := &AppController{
		runtimePaths: paths,
		sampler:      platform.NewProcessSampler(),
	}
	controller.piUpdater = appruntime.NewPiUpdater(paths, appruntime.PiUpdaterOptions{
		AnyRunning:     controller.hasRunningSession,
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
	controller.installer = appruntime.NewRuntimeInstaller(paths, controller.window)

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
			if tray, err := mygo.NewTray(mygo.TrayOptions{
				Icon:    platform.ScaleIconPNG(appIconPNG, 32),
				ToolTip: name,
			}); err == nil {
				tray.OnClick(func() { controller.showWindow() })
				controller.tray = tray
			}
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
			report, err := controller.tryStartGateway()
			if err != nil || !report.OK {
				wb.SetBooting(false)
				wb.ShowOnboarding(toNativeRuntimeStatus(controller.installer.Snapshot()))
				return
			}
			controller.mu.Lock()
			gw := controller.gateway
			controller.mu.Unlock()
			wb.ConnectClient(nativeui.NewWSGatewayClient(gw.Origin(), gw.Info().LaunchToken))
			controller.piUpdater.CheckSilent()
		}()
	})

	if err := mygo.App.Run(); err != nil {
		controller.stopAll()
		log.Fatal(err)
	}
}
