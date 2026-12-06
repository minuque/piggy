package main

import (
	_ "embed"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

//go:embed preload.js
var preloadScript string

const fallbackMissingWebHTML = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>pig</title></head><body style="font-family:sans-serif;padding:40px"><h2>缺少前端构建产物</h2><p>请先运行 pnpm build:desktop 或重新安装 pig。</p></body></html>`

var appVersion = "0.1.21"

type AppController struct {
	mu           sync.Mutex
	win          *mygo.Window
	gateway      *GatewayProcess
	runtimePaths RuntimePaths
	devURL       string
	service      *DesktopService
	updater      *UpdaterController
	installer    *RuntimeInstaller
	allowedHost  string
	frontendSet  bool
}

func (a *AppController) window() *mygo.Window {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.win
}

func (a *AppController) stopAll() {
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
		Title:             "选择工作目录",
		Directory:         true,
		CreateDirectories: true,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (a *AppController) tryStartGateway() (string, PreflightReport, error) {
	refreshSystemPath()
	nodePath, report := runPreflight(a.runtimePaths)
	a.installer.SetReport(report)
	if !report.OK {
		return "", report, nil
	}
	a.mu.Lock()
	existing := a.gateway
	a.mu.Unlock()
	if existing != nil {
		if a.devURL != "" {
			return a.devURL, report, nil
		}
		return existing.AuthenticatedURL(), report, nil
	}
	gw, err := startGatewayProcess(
		nodePath,
		a.runtimePaths,
		a.devURL != "",
		a.pickDirectory,
		func(exitErr error) {
			log.Printf("gateway exited unexpectedly: %v", exitErr)
			a.stopGateway()
			mygo.Dialog.Error("网关已退出", fmt.Sprintf("后台网关进程意外退出（%v），应用将关闭。", exitErr))
			mygo.App.Quit()
		},
	)
	if err != nil {
		report.OK = false
		report.Checks = append(report.Checks, RuntimeCheckItem{
			ID:      "pi",
			OK:      false,
			Summary: "启动本机网关失败",
			Detail:  err.Error(),
		})
		a.installer.SetReport(report)
		return "", report, err
	}
	a.mu.Lock()
	a.gateway = gw
	a.mu.Unlock()

	if a.devURL != "" {
		return a.devURL, report, nil
	}
	return gw.AuthenticatedURL(), report, nil
}

func originOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func (a *AppController) ensureOfflineFrontend() bool {
	if a.frontendSet {
		return true
	}
	if a.runtimePaths.WebRoot == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(a.runtimePaths.WebRoot, "index.html")); err != nil {
		return false
	}
	mygo.SetFrontend(os.DirFS(a.runtimePaths.WebRoot))
	a.frontendSet = true
	return true
}

func (a *AppController) isAllowedNavigation(rawURL string) bool {
	if rawURL == "about:blank" {
		return true
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	if u.Scheme == "mygo" || (u.Scheme == "http" && u.Hostname() == "mygo.localhost") {
		return true
	}
	a.mu.Lock()
	allowed := a.allowedHost
	a.mu.Unlock()
	return allowed != "" && originOf(rawURL) == allowed
}

func (a *AppController) createWindow(targetURL string) {
	trustedOrigins := []string{"http://127.0.0.1:41739"}
	if origin := originOf(targetURL); origin != "" {
		trustedOrigins = append(trustedOrigins, origin)
		a.mu.Lock()
		a.allowedHost = origin
		a.mu.Unlock()
	}

	titleBarStyle := mygo.TitleBarHidden
	hideButtons := true
	var trafficLight *mygo.Point
	if runtime.GOOS == "darwin" {
		titleBarStyle = mygo.TitleBarHiddenInset
		hideButtons = false
		trafficLight = &mygo.Point{X: 14, Y: 14}
	}

	devTools := mygo.DevToolsAuto
	if os.Getenv("PIG_DEVTOOLS") == "1" || a.devURL != "" {
		devTools = mygo.DevToolsEnabled
	}

	loadFallback := false
	if targetURL == "" {
		if a.ensureOfflineFrontend() {
			targetURL = "/setup"
		} else {
			loadFallback = true
		}
	}

	opts := mygo.WindowOptions{
		Title:                "pig",
		Width:                1200,
		Height:               800,
		MinWidth:             800,
		MinHeight:            560,
		StateKey:             "main",
		TitleBarStyle:        titleBarStyle,
		HideWindowButtons:    hideButtons,
		TrafficLightPosition: trafficLight,
		BackgroundColor:      "light-dark(#fcfcfd, #121216)",
		Page: mygo.PageOptions{
			PreloadScript:  preloadScript,
			TrustedOrigins: trustedOrigins,
			DevTools:       devTools,
		},
	}
	if targetURL != "" {
		opts.URL = targetURL
	}

	win := mygo.NewWindow(opts)
	a.mu.Lock()
	a.win = win
	a.mu.Unlock()

	win.OnMaximize(func() {
		_ = eventWindowMaximized.Emit(win, true)
	})
	win.OnUnmaximize(func() {
		_ = eventWindowMaximized.Emit(win, false)
	})
	win.OnClose(func(e *mygo.CloseEvent) {
		if a.service.ShouldBlockClose() {
			e.PreventDefault()
			_ = eventWindowCloseRequested.Emit(win, struct{}{})
		}
	})

	win.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		if a.isAllowedNavigation(e.URL) {
			return
		}
		e.PreventDefault()
		if validateExternalURL(e.URL) {
			_ = mygo.Shell.OpenExternal(e.URL)
		}
	})

	if loadFallback {
		win.Page().LoadHTML(fallbackMissingWebHTML, "")
	}
}

func (a *AppController) launchAfterSetup() error {
	targetURL, report, err := a.tryStartGateway()
	if err != nil {
		return err
	}
	if !report.OK || targetURL == "" {
		return errors.New("本机运行环境尚未就绪")
	}
	a.installer.MarkJustInstalled(true)
	origin := originOf(targetURL)
	a.mu.Lock()
	a.allowedHost = origin
	oldWin := a.win
	a.mu.Unlock()
	if origin != "http://127.0.0.1:41739" {
		a.createWindow(targetURL)
		if oldWin != nil && !oldWin.IsDestroyed() {
			oldWin.Destroy()
		}
		return nil
	}
	if oldWin != nil && !oldWin.IsDestroyed() {
		return oldWin.Page().LoadURL(targetURL)
	}
	return nil
}

func main() {
	mygo.App.SetName("pig")
	mygo.App.SetVersion(appVersion)

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	paths, pathErr := resolveRuntimePaths()
	controller := &AppController{
		runtimePaths: paths,
		devURL:       strings.TrimSpace(os.Getenv("PIG_DEV_URL")),
	}
	controller.updater = newUpdaterController(appVersion, controller.window, controller.stopAll)
	controller.installer = newRuntimeInstaller(paths, controller.window)
	controller.service = &DesktopService{
		win:       controller.window,
		updater:   controller.updater,
		installer: controller.installer,
		onLaunch:  controller.launchAfterSetup,
	}

	mygo.BindAs("Desktop", controller.service)

	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		if w := controller.window(); w != nil && !w.IsDestroyed() {
			if w.IsMinimized() {
				w.Restore()
			}
			w.Show()
			w.Focus()
		}
	})

	mygo.App.OnWindowAllClosed(func() {
		controller.stopAll()
		mygo.App.Quit()
	})

	mygo.App.OnQuit(func() {
		controller.stopAll()
	})

	mygo.App.WhenReady(func() {
		if pathErr != nil {
			controller.installer.SetReport(PreflightReport{
				OK: false,
				Checks: []RuntimeCheckItem{
					{
						ID:      "pi",
						OK:      false,
						Summary: "缺少桌面运行时文件",
						Detail:  pathErr.Error(),
					},
				},
			})
			controller.createWindow("")
			return
		}
		if os.Getenv("PIG_FORCE_SETUP") == "1" {
			controller.installer.Check()
			controller.createWindow("")
			return
		}
		targetURL, _, _ := controller.tryStartGateway()
		controller.createWindow(targetURL)
	})

	if err := mygo.App.Run(); err != nil {
		controller.stopAll()
		log.Fatal(err)
	}
}
