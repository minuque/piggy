package main

import (
	_ "embed"
	"fmt"
	"log"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
)

//go:embed preload.js
var preloadScript string

//go:embed preflight.html
var preflightHTML string

var appVersion = "0.1.21"

type AppController struct {
	mu           sync.Mutex
	win          *mygo.Window
	gateway      *GatewayProcess
	runtimePaths RuntimePaths
	devURL       string
	service      *DesktopService
	updater      *UpdaterController
	allowedHost  string
}

func (a *AppController) window() *mygo.Window {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.win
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
	nodePath, report := runPreflight(a.runtimePaths)
	a.service.SetPreflightState(report)
	if !report.OK {
		return "", report, nil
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
		a.service.SetPreflightState(report)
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
		if e.URL == "about:blank" {
			return
		}
		a.mu.Lock()
		allowed := a.allowedHost
		a.mu.Unlock()
		if allowed != "" && originOf(e.URL) == allowed {
			return
		}
		e.PreventDefault()
		if validateExternalURL(e.URL) {
			_ = mygo.Shell.OpenExternal(e.URL)
		}
	})

	if targetURL == "" {
		win.Page().LoadHTML(preflightHTML, "")
	}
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
	controller.updater = newUpdaterController(appVersion, controller.window, controller.stopGateway)
	controller.service = &DesktopService{
		win:     controller.window,
		updater: controller.updater,
	}
	controller.service.onRetry = func() PreflightReport {
		targetURL, report, err := controller.tryStartGateway()
		if err == nil && report.OK && targetURL != "" {
			origin := originOf(targetURL)
			controller.mu.Lock()
			controller.allowedHost = origin
			oldWin := controller.win
			controller.mu.Unlock()
			if origin != "http://127.0.0.1:41739" {
				controller.createWindow(targetURL)
				if oldWin != nil && !oldWin.IsDestroyed() {
					oldWin.Destroy()
				}
			} else if oldWin != nil && !oldWin.IsDestroyed() {
				_ = oldWin.Page().LoadURL(targetURL)
			}
		}
		return report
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
		controller.stopGateway()
		mygo.App.Quit()
	})

	mygo.App.OnQuit(func() {
		controller.stopGateway()
	})

	mygo.App.WhenReady(func() {
		if pathErr != nil {
			controller.service.SetPreflightState(PreflightReport{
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
		targetURL, _, _ := controller.tryStartGateway()
		controller.createWindow(targetURL)
	})

	if err := mygo.App.Run(); err != nil {
		controller.stopGateway()
		log.Fatal(err)
	}
}
