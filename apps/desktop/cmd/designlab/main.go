package main

import (
	"flag"
	"fmt"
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
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type scenario struct {
	key    string
	title  string
	desc   string
	splash bool
	setup  func(wb *nativeui.Workbench, opts *nativeui.WorkbenchOptions)
	start  func(wb *nativeui.Workbench)
	view   func()
}

func startFull(wb *nativeui.Workbench) {
	wb.Start()
	wb.SelectSession("s-rich")
}

var scenarios = []scenario{
	{
		key:   "full",
		title: "完整工作台",
		desc:  "12 个会话覆盖全部状态：Markdown 与工具全集、流式、提问浮板、重试、压缩、后台任务、子代理、扩展弹板、出错与中止、历史读取失败、长会话、空会话。可发送、中止、切模型、开设置。",
		setup: withClient(fullWorld),
		start: startFull,
	},
	{
		key:   "update-available",
		title: "完整工作台 · 有新版本",
		desc:  "检查到 0.3.0，侧栏与关于页显示查看更新入口，点击打开 mygo 更新窗口（设计实验室里不连更新源）。",
		setup: withUpdate,
		start: startFull,
	},
	{
		key:   "update-installed",
		title: "完整工作台 · 更新完成后首启",
		desc:  "从 0.2.6 升到 0.2.7 后首次启动，右上角提示查看更新，点开弹框预览更新日志，左侧大纲可跳转。",
		setup: func(wb *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
			withClient(fullWorld)(wb, opts)
			opts.Updater = &labUpdater{info: nativeui.AppUpdateInfo{Supported: true, Auto: true, Checked: true, Version: "0.2.7", UpdatedFrom: "0.2.6"}}
		},
		start: startFull,
	},
	{
		key:   "pi-core-update",
		title: "完整工作台 · Pi Core 更新",
		desc:  "设置页核心标签顶行显示 Pi Core 版本与状态徽章，点开浮层可模拟更新中、待重启生效与完成。",
		setup: func(wb *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
			withClient(fullWorld)(wb, opts)
			opts.PiUpdater = newLabPiUpdater()
		},
		start: startFull,
	},
	{
		key:   "empty",
		title: "空工作区",
		desc:  "已连接但没有任何会话。",
		setup: withClient(emptyWorld),
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:    "splash",
		title:  "启动页",
		splash: true,
		desc:   "模拟网关 1.5 秒后才就绪：先显示 logo 启动页与入场动画，连上并读完当前会话后淡出到完整工作台。",
		start: func(wb *nativeui.Workbench) {
			wb.SetBooting(true)
			time.AfterFunc(1500*time.Millisecond, func() {
				wb.ConnectClient(newLabClient(fullWorld()))
				wb.SelectSession("s-rich")
			})
		},
	},
	{
		key:   "booting",
		title: "启动中",
		desc:  "网关还在启动，没有客户端。",
		start: func(wb *nativeui.Workbench) { wb.SetBooting(true) },
	},
	{
		key:   "connect-failed",
		title: "连接失败",
		desc:  "Connect 返回错误。",
		setup: withClient(failedWorld),
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "onboarding-fresh",
		title: "首启引导 · 全新环境",
		desc:  "5 步引导：欢迎 → 运行环境（模拟安装 Pi）→ 接入模型 → 外观与侧栏 → 第一个项目。安装完成后继续会连上内存网关，后续步骤读写真实接口。",
		setup: withRuntime(nativeui.RuntimeStatus{}),
		start: func(wb *nativeui.Workbench) {},
	},
	{
		key:   "onboarding-existing",
		title: "首启引导 · 已有 Pi 环境",
		desc:  "偏好未标记 onboarded：连上网关后跳过运行环境，4 步引导接管已有供应商、会话与项目。",
		setup: func(wb *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
			withClient(firstRunWorld)(wb, opts)
			opts.PiUpdater = newLabPiUpdater()
		},
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "buttons",
		title: "按钮变体 · 跟随系统",
		desc:  "三个变体（primary 跟主题强调色）× 静止、悬停、按下、禁用、键盘焦点，参数对齐 kero。纯静态展示窗，不连网关。",
		view:  buttonsView(0),
	},
	{
		key:   "buttons-light",
		title: "按钮变体 · 浅色",
		desc:  "同上，强制浅色主题。",
		view:  buttonsView(1),
	},
	{
		key:   "buttons-dark",
		title: "按钮变体 · 深色",
		desc:  "同上，强制深色主题。",
		view:  buttonsView(2),
	},
	{
		key:   "onboarding-installing",
		title: "运行环境引导 · 安装中",
		desc:  "安装进行到 45%，右侧预览终端显示实时日志。",
		setup: withRuntime(nativeui.RuntimeStatus{Installing: true, ActiveTarget: "pi", Progress: 45, Logs: []nativeui.RuntimeLog{
			{Level: "cmd", Text: `$ powershell -c "irm https://pi.dev/install.ps1 | iex"`, Target: "pi"},
			{Level: "info", Text: "resolving packages…", Target: "pi"},
			{Level: "info", Text: "added 148 packages in 3.8s", Target: "pi"},
		}}),
		start: func(wb *nativeui.Workbench) {},
	},
}

func withClient(world func() labWorld) func(*nativeui.Workbench, *nativeui.WorkbenchOptions) {
	return func(_ *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
		opts.Client = newLabClient(world())
	}
}

func withUpdate(wb *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
	withClient(fullWorld)(wb, opts)
	opts.Updater = &labUpdater{info: nativeui.AppUpdateInfo{Supported: true, Auto: true, Checked: true, Version: "0.2.2", Latest: "0.3.0"}}
}

func withRuntime(base nativeui.RuntimeStatus) func(*nativeui.Workbench, *nativeui.WorkbenchOptions) {
	return func(_ *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
		opts.RuntimeSetup = newLabRuntime(base)
	}
}

func main() {
	only := flag.String("scenario", "", "直接打开的场景")
	flag.Parse()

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
		ui.Column().Style(s.Padding(24), s.Gap(16), s.Width(s.Fill)).Children(func() {
			ui.Text("Piggy Design Lab").Style(s.FontSize(20), s.FontWeight(600))
			ui.Text("每个场景打开一个独立窗口，界面是真实的 Workbench，数据来自内存假网关。可以同时开多个窗口对照。").Style(s.Opacity(0.7))
			for _, sc := range scenarios {
				ui.Column().Key(sc.key).Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						theme.PrimaryButton(sc.title).OnClick(func() { openScenario(sc) })
						ui.Text("-scenario "+sc.key).Style(s.Opacity(0.5), s.FontSize(12))
					})
					ui.Text(sc.desc).Style(s.Opacity(0.7), s.FontSize(13))
				})
			}
		})
	})
}

func openScenario(sc scenario) {
	if sc.view != nil {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Design Lab · " + sc.title,
			Width:     980,
			Height:    640,
			MinWidth:  640,
			MinHeight: 420,
			StateKey:  "designlab-" + sc.key,
			Content:   ui.View(sc.view),
		})
		return
	}
	opts := nativeui.WorkbenchOptions{
		DefaultCwd:     labCwdMain,
		WindowControls: runtime.GOOS != "darwin",
		OpenExternal:   func(raw string) { _ = mygo.Shell.OpenExternal(raw) },
		OpenPath:       func(path string) { _ = mygo.Shell.OpenPath(path) },
		PickDirectory:  func() (string, error) { return labCwdOther, nil },
	}
	opts.Splash = sc.splash
	var rt *labRuntime
	if sc.setup != nil {
		sc.setup(nil, &opts)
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
