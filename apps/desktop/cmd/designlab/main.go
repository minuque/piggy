package main

import (
	"errors"
	"flag"
	"fmt"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"log"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui"
)

type scenario struct {
	key    string
	group  string
	title  string
	desc   string
	splash bool
	setup  func(opts *nativeui.WorkbenchOptions)
	start  func(wb *nativeui.Workbench)
}

type updateState struct {
	key   string
	label string
	info  *nativeui.AppUpdateInfo
}

var updateStates = []updateState{
	{key: "none", label: "无更新"},
	{key: "available", label: "有新版本", info: &nativeui.AppUpdateInfo{Supported: true, Auto: true, Checked: true, Version: "0.2.2", Latest: "0.3.0"}},
	{key: "installed", label: "更新后首启", info: &nativeui.AppUpdateInfo{Supported: true, Auto: true, Checked: true, Version: "0.2.7", UpdatedFrom: "0.2.6"}},
}

var updateIdx = ui.NewSignal(0)

func startFull(wb *nativeui.Workbench) {
	wb.Start()
	wb.SelectSession("s-rich")
}

var scenarios = []scenario{
	{
		key:   "full",
		group: "工作台",
		title: "完整工作台",
		desc:  "18 个会话覆盖消息、工具、流式、队列、提问、重试、压缩、上下文、后台任务、子代理、扩展与出错；设置页含 Pi Core 更新。",
		setup: func(opts *nativeui.WorkbenchOptions) {
			opts.Client = newLabClient(fullWorld())
			opts.PiUpdater = newLabPiUpdater()
			if info := updateStates[updateIdx.Peek()].info; info != nil {
				opts.Updater = &labUpdater{info: *info}
			}
		},
		start: startFull,
	},
	{
		key:   "empty-states",
		group: "组件与空状态",
		title: "空状态分类预览",
		desc:  "按五大类与四种尺寸集中预览 Kubai 双色图标、线框、骨架屏与浅深色切换。",
	},
	{
		key:   "empty",
		group: "工作台",
		title: "空工作区",
		desc:  "已连接，没有会话。",
		setup: withClient(emptyWorld),
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "connect-failed",
		group: "工作台",
		title: "连接失败",
		desc:  "网关拒绝连接。",
		setup: withClient(failedWorld),
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:    "splash",
		group:  "启动与引导",
		title:  "启动页",
		splash: true,
		desc:   "网关 1.5 秒后就绪，启动页淡出到完整工作台。",
		start: func(wb *nativeui.Workbench) {
			wb.SetBooting(true)
			time.AfterFunc(1500*time.Millisecond, func() {
				wb.ConnectClient(newLabClient(fullWorld()))
				wb.SelectSession("s-rich")
			})
		},
	},
	{
		key:   "onboarding-fresh",
		group: "启动与引导",
		title: "首启引导 · 全新环境",
		desc:  "5 步，含模拟安装 Pi；装完连上内存网关。",
		setup: withRuntime(nativeui.RuntimeStatus{}),
		start: func(wb *nativeui.Workbench) {},
	},
	{
		key:   "onboarding-existing",
		group: "启动与引导",
		title: "首启引导 · 已有 Pi 环境",
		desc:  "跳过运行环境，4 步接管已有供应商、会话与项目。",
		setup: func(opts *nativeui.WorkbenchOptions) {
			opts.Client = newLabClient(firstRunWorld())
			opts.PiUpdater = newLabPiUpdater()
		},
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "onboarding-installing",
		group: "启动与引导",
		title: "首启引导 · 安装中",
		desc:  "停在 45%，预览终端显示安装日志。",
		setup: withRuntime(nativeui.RuntimeStatus{Installing: true, ActiveTarget: "pi", Progress: 45, Logs: []nativeui.RuntimeLog{
			{Level: "cmd", Text: `$ powershell -c "irm https://pi.dev/install.ps1 | iex"`, Target: "pi"},
			{Level: "info", Text: "resolving packages…", Target: "pi"},
			{Level: "info", Text: "added 148 packages in 3.8s", Target: "pi"},
		}}),
		start: func(wb *nativeui.Workbench) {},
	},
}

func withClient(world func() labWorld) func(*nativeui.WorkbenchOptions) {
	return func(opts *nativeui.WorkbenchOptions) {
		opts.Client = newLabClient(world())
	}
}

func withRuntime(base nativeui.RuntimeStatus) func(*nativeui.WorkbenchOptions) {
	return func(opts *nativeui.WorkbenchOptions) {
		opts.RuntimeSetup = newLabRuntime(base)
	}
}

func main() {
	only := flag.String("scenario", "", "直接打开的场景")
	update := flag.String("update", "none", "完整工作台的更新状态：none、available、installed")
	flag.Parse()
	if i := slices.IndexFunc(updateStates, func(u updateState) bool { return u.key == *update }); i >= 0 {
		updateIdx.Set(i)
	}

	mygo.App.SetName("piggy-designlab")
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	mygo.App.WhenReady(func() {
		if *only != "" {
			i := slices.IndexFunc(scenarios, func(sc scenario) bool { return sc.key == *only })
			if i < 0 {
				log.Printf("未知场景 %q", *only)
				mygo.App.Quit()
				return
			}
			openScenario(scenarios[i])
			return
		}
		mygo.NewWindow(mygo.WindowOptions{
			Title:    "Piggy Design Lab",
			Width:    560,
			Height:   720,
			StateKey: "designlab-launcher",
			Content:  ui.View(launcherView),
		})
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func launcherView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Padding(24), s.Gap(20), s.Width(s.Fill)).Children(func() {
			ui.Text("Piggy Design Lab").Style(s.FontSize(20), s.FontWeight(600))
			for i, sc := range scenarios {
				if i == 0 || scenarios[i-1].group != sc.group {
					ui.Text(sc.group).Key("group-"+sc.group).Style(s.Opacity(0.5), s.FontSize(12), s.FontWeight(600))
				}
				ui.Column().Key(sc.key).Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						kit.PrimaryButton(sc.title).OnClick(func() { openScenario(sc) })
						if sc.key == "full" {
							ui.Segmented(updateIdx, updateLabels()...).Key("update-state")
						}
					})
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Text(sc.desc).Style(s.Opacity(0.7), s.FontSize(13))
						ui.Text(sc.key).Style(s.Opacity(0.4), s.FontSize(12))
					})
				})
			}
		})
	})
}

func updateLabels() []string {
	labels := make([]string, len(updateStates))
	for i, u := range updateStates {
		labels[i] = u.label
	}
	return labels
}

func openScenario(sc scenario) {
	if sc.key == "empty-states" {
		openEmptyStatesGallery()
		return
	}
	opts := nativeui.WorkbenchOptions{
		DefaultCwd:     labCwdMain,
		WindowControls: runtime.GOOS != "darwin",
		OpenExternal:   func(raw string) { _ = mygo.Shell.OpenExternal(raw) },
		OpenPath:       func(path string) { _ = mygo.Shell.OpenPath(path) },
		PickDirectory:  func() (string, error) { return labCwdOther, nil },
		PickFiles: func() ([]string, error) {
			return mygo.Dialog.Open(mygo.OpenDialogOptions{Multiple: true})
		},
		PickImageFile: func() (string, error) {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Filters: []mygo.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg", "jpeg", "webp", "svg"}}}})
			if err != nil || len(paths) == 0 {
				return "", err
			}
			return paths[0], nil
		},
		SaveFile: func(defaultName, filterName, ext string, data []byte) error {
			target, err := mygo.Dialog.Save(mygo.SaveDialogOptions{DefaultPath: defaultName, Filters: []mygo.FileFilter{{Name: filterName, Extensions: []string{ext}}}})
			if err != nil {
				return err
			}
			if target == "" {
				return errors.New("cancelled")
			}
			return os.WriteFile(target, data, 0o644)
		},
	}
	opts.Splash = sc.splash
	var rt *labRuntime
	if sc.setup != nil {
		sc.setup(&opts)
		rt, _ = opts.RuntimeSetup.(*labRuntime)
	}
	wb := nativeui.NewWorkbench(opts)

	titleBarStyle := mygo.TitleBarHidden
	var trafficLight *mygo.Point
	if runtime.GOOS == "darwin" {
		titleBarStyle = mygo.TitleBarHiddenInset
		trafficLight = &mygo.Point{X: 14, Y: 14}
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:                "Design Lab · " + sc.title,
		Width:                1200,
		Height:               800,
		MinWidth:             800,
		MinHeight:            560,
		StateKey:             "designlab-" + sc.key,
		TitleBarStyle:        titleBarStyle,
		Vibrancy:             nativeui.WindowVibrancy,
		HideWindowButtons:    runtime.GOOS != "darwin",
		TrafficLightPosition: trafficLight,
		Content:              ui.View(wb.View),
	})
	wb.AttachWindow(win)
	if fu, ok := opts.PiUpdater.(*labPiUpdater); ok {
		fu.bind(wb)
	}
	if rt != nil {
		rt.bind(wb)
		wb.ShowOnboarding(rt.Snapshot())
	}
	sc.start(wb)
}

type labUpdater struct {
	mu   sync.Mutex
	info nativeui.AppUpdateInfo
}

func (u *labUpdater) State() nativeui.AppUpdateInfo {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.info
}

func (u *labUpdater) SetAuto(auto bool) {
	u.mu.Lock()
	u.info.Auto = auto
	u.mu.Unlock()
}

func (u *labUpdater) Check() {}

type labPiUpdater struct {
	mu      sync.Mutex
	info    nativeui.PiUpdateInfo
	watcher func(nativeui.PiUpdateInfo)
}

func newLabPiUpdater() *labPiUpdater {
	return &labPiUpdater{info: nativeui.PiUpdateInfo{
		CurrentVersion: "1.7.0",
		LatestVersion:  "1.8.0",
		Source:         "managed",
		Root:           "~/.pi/agent/install/releases/1.7.0/node_modules/@earendil-works/pi-coding-agent",
		NodeVersion:    "v24.22.1",
		Status:         "available",
		Checked:        true,
	}}
}

func (u *labPiUpdater) bind(wb *nativeui.Workbench) {
	u.mu.Lock()
	u.watcher = wb.SetPiUpdateInfo
	info := u.info
	watcher := u.watcher
	u.mu.Unlock()
	watcher(info)
}

func (u *labPiUpdater) emit() {
	u.mu.Lock()
	info := u.info
	watcher := u.watcher
	u.mu.Unlock()
	if watcher != nil {
		watcher(info)
	}
}

func (u *labPiUpdater) State() nativeui.PiUpdateInfo {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.info
}

func (u *labPiUpdater) Watch(onChange func(nativeui.PiUpdateInfo)) func() {
	u.mu.Lock()
	u.watcher = onChange
	info := u.info
	u.mu.Unlock()
	onChange(info)
	return func() {}
}

func (u *labPiUpdater) Check() {
	go func() {
		u.mu.Lock()
		u.info.Status = "checking"
		u.info.Stage = ""
		u.mu.Unlock()
		u.emit()
		time.Sleep(600 * time.Millisecond)
		u.mu.Lock()
		u.info.Checked = true
		if u.info.LatestVersion > u.info.CurrentVersion {
			u.info.Status = "available"
		} else {
			u.info.Status = "latest"
		}
		u.mu.Unlock()
		u.emit()
	}()
}

func (u *labPiUpdater) CheckSilent() { u.Check() }

func (u *labPiUpdater) Update() {
	go func() {
		u.mu.Lock()
		u.info.Status = "updating"
		u.info.Stage = "updating"
		u.mu.Unlock()
		u.emit()
		time.Sleep(900 * time.Millisecond)
		u.mu.Lock()
		u.info.Stage = "verifying"
		u.mu.Unlock()
		u.emit()
		time.Sleep(700 * time.Millisecond)
		u.mu.Lock()
		u.info.Status = "pending-restart"
		u.info.Stage = ""
		u.mu.Unlock()
		u.emit()
	}()
}

func (u *labPiUpdater) Restart() {
	go func() {
		u.mu.Lock()
		u.info.Status = "updating"
		u.info.Stage = "restarting"
		u.mu.Unlock()
		u.emit()
		time.Sleep(800 * time.Millisecond)
		u.mu.Lock()
		u.info.CurrentVersion = u.info.LatestVersion
		u.info.Status = "latest"
		u.info.Stage = ""
		u.mu.Unlock()
		u.emit()
	}()
}

type labRuntime struct {
	mu     sync.Mutex
	status nativeui.RuntimeStatus
	wb     *nativeui.Workbench
	cancel chan struct{}
	world  func() labWorld
}

func newLabRuntime(base nativeui.RuntimeStatus) *labRuntime {
	base.NodeVersion = "v22.12.0"
	base.Mirror = "official"
	base.Checks = []nativeui.RuntimeCheck{
		{ID: "node", OK: true, Summary: "Node v22.12.0", Detail: `C:\Program Files\nodejs\node.exe`},
		{ID: "pi", OK: false, Summary: "未安装 Pi", Detail: "npm 全局目录中没有 @earendil-works/pi-coding-agent"},
	}
	base.Commands = map[string]string{
		"pi": `powershell -c "irm https://pi.dev/install.ps1 | iex"`,
	}
	return &labRuntime{status: base, world: freshWorld}
}

func (r *labRuntime) bind(wb *nativeui.Workbench) { r.wb = wb }

func (r *labRuntime) Snapshot() nativeui.RuntimeStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

func (r *labRuntime) Check() nativeui.RuntimeStatus { return r.Snapshot() }

func (r *labRuntime) Install(targets []string, mirror string) nativeui.RuntimeStatus {
	r.mu.Lock()
	if r.cancel != nil {
		close(r.cancel)
	}
	cancel := make(chan struct{})
	r.cancel = cancel
	r.status.Installing = true
	r.status.Error = ""
	r.status.Progress = 0
	r.status.Mirror = mirror
	snap := r.status
	r.mu.Unlock()
	go r.simulate(targets, cancel)
	return snap
}

func (r *labRuntime) simulate(targets []string, cancel chan struct{}) {
	if len(targets) == 0 {
		r.mu.Lock()
		for _, c := range r.status.Checks {
			if !c.OK {
				targets = append(targets, c.ID)
			}
		}
		r.mu.Unlock()
	}
	for _, target := range targets {
		for p := 0; p <= 100; p += 10 {
			select {
			case <-cancel:
				return
			case <-time.After(150 * time.Millisecond):
			}
			r.mu.Lock()
			r.status.ActiveTarget = target
			r.status.Progress = p
			if p == 0 {
				r.status.Logs = append(r.status.Logs, nativeui.RuntimeLog{Level: "cmd", Text: "$ " + r.status.Commands[target], Target: target})
			} else {
				r.status.Logs = append(r.status.Logs, nativeui.RuntimeLog{Level: "info", Text: fmt.Sprintf("%s · %d%%", target, p), Target: target})
			}
			snap := r.status
			r.mu.Unlock()
			r.wb.UpdateRuntimeStatus(snap)
		}
		r.mu.Lock()
		for i := range r.status.Checks {
			if r.status.Checks[i].ID == target {
				r.status.Checks[i].OK = true
				r.status.Checks[i].Summary = target + " 已安装"
			}
		}
		r.mu.Unlock()
	}
	r.mu.Lock()
	r.status.Installing = false
	r.status.ActiveTarget = ""
	r.status.OK = !slices.ContainsFunc(r.status.Checks, func(c nativeui.RuntimeCheck) bool { return !c.OK })
	r.status.JustInstalled = true
	snap := r.status
	r.mu.Unlock()
	r.wb.UpdateRuntimeStatus(snap)
}

func (r *labRuntime) Cancel() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		close(r.cancel)
		r.cancel = nil
	}
	r.status.Installing = false
	r.status.ActiveTarget = ""
}

func (r *labRuntime) Launch() error {
	r.wb.ConnectClient(newLabClient(r.world()))
	return nil
}
