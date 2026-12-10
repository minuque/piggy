package main

import (
	"context"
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
)

type scenario struct {
	key   string
	title string
	desc  string
	setup func(wb *nativeui.Workbench, opts *nativeui.WorkbenchOptions)
	start func(wb *nativeui.Workbench)
}

var scenarios = []scenario{
	{
		key:   "full",
		title: "完整工作台",
		desc:  "12 个会话覆盖全部状态：Markdown 与工具全集、流式、提问浮板、重试、压缩、后台任务、子代理、扩展弹板、出错与中止、历史读取失败、长会话、空会话。可发送、中止、切模型、开设置。",
		setup: withClient(fullWorld),
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "update-available",
		title: "完整工作台 · 有新版本",
		desc:  "检查到 0.3.0，侧栏显示下载按钮。点下载会模拟进度，完成后变成重启安装。",
		setup: withUpdate("available", 0),
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "update-downloading",
		title: "完整工作台 · 下载中",
		desc:  "更新下载到 60%，侧栏按钮显示进度圆环，并继续走到下载完成。",
		setup: withUpdate("downloading", 0.6),
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "update",
		title: "完整工作台 · 待重启安装",
		desc:  "更新已下载完成，侧栏与关于页显示重启安装。",
		setup: withUpdate("ready", 1),
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "update-installed",
		title: "完整工作台 · 更新完成后首启",
		desc:  "从 0.2.6 升到 0.2.7 后首次启动，右上角提示查看更新，点开弹框预览更新日志，左侧大纲可跳转。",
		setup: func(wb *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
			withClient(fullWorld)(wb, opts)
			opts.Updater = &labUpdater{info: nativeui.AppUpdateInfo{Supported: true, Auto: true, Phase: "idle", Version: "0.2.7", UpdatedFrom: "0.2.6", Notes: labReleaseNotes}}
		},
		start: func(wb *nativeui.Workbench) { wb.Start() },
	},
	{
		key:   "empty",
		title: "空工作区",
		desc:  "已连接但没有任何会话。",
		setup: withClient(emptyWorld),
		start: func(wb *nativeui.Workbench) { wb.Start() },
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
		key:   "onboarding",
		title: "运行环境引导",
		desc:  "Node 已就绪，Git 与 Pi 缺失。点安装会模拟进度，完成后进入完整工作台。",
		setup: withRuntime(nativeui.RuntimeStatus{}),
		start: func(wb *nativeui.Workbench) {},
	},
	{
		key:   "onboarding-installing",
		title: "运行环境引导 · 安装中",
		desc:  "安装进行到 45%，带日志。",
		setup: withRuntime(nativeui.RuntimeStatus{Installing: true, ActiveTarget: "pi", Progress: 45, Logs: []nativeui.RuntimeLog{
			{Level: "info", Text: "下载 Git for Windows 2.47.1", Target: "git"},
			{Level: "info", Text: "Git 安装完成", Target: "git"},
			{Level: "info", Text: "npm install -g @mariozechner/pi-coding-agent", Target: "pi"},
		}}),
		start: func(wb *nativeui.Workbench) {},
	},
}

func withClient(world func() labWorld) func(*nativeui.Workbench, *nativeui.WorkbenchOptions) {
	return func(_ *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
		opts.Client = newLabClient(world())
	}
}

func withUpdate(phase string, progress float64) func(*nativeui.Workbench, *nativeui.WorkbenchOptions) {
	return func(wb *nativeui.Workbench, opts *nativeui.WorkbenchOptions) {
		withClient(fullWorld)(wb, opts)
		opts.Updater = &labUpdater{info: nativeui.AppUpdateInfo{Supported: true, Auto: true, Phase: phase, Version: "0.2.2", Latest: "0.3.0", Progress: progress}}
	}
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
						ui.PrimaryButton(sc.title).OnClick(func() { openScenario(sc) })
						ui.Text("-scenario "+sc.key).Style(s.Opacity(0.5), s.FontSize(12))
					})
					ui.Text(sc.desc).Style(s.Opacity(0.7), s.FontSize(13))
				})
			}
		})
	})
}

func openScenario(sc scenario) {
	opts := nativeui.WorkbenchOptions{
		DefaultCwd:     labCwdMain,
		WindowControls: runtime.GOOS != "darwin",
		OpenExternal:   func(raw string) { _ = mygo.Shell.OpenExternal(raw) },
		OpenPath:       func(path string) { _ = mygo.Shell.OpenPath(path) },
		PickDirectory:  func() (string, error) { return labCwdOther, nil },
	}
	var rt *labRuntime
	if sc.setup != nil {
		sc.setup(nil, &opts)
		rt, _ = opts.RuntimeSetup.(*labRuntime)
	}
	wb := nativeui.NewWorkbench(opts)
	if u, ok := opts.Updater.(*labUpdater); ok {
		u.wb = wb
		if u.info.Phase == "downloading" {
			go u.Download(context.Background())
		}
	}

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
	if rt != nil {
		rt.bind(wb)
		wb.ShowOnboarding(rt.Snapshot())
	}
	sc.start(wb)
}

type labUpdater struct {
	mu          sync.Mutex
	info        nativeui.AppUpdateInfo
	wb          *nativeui.Workbench
	downloading bool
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

func (u *labUpdater) set(fn func(*nativeui.AppUpdateInfo)) {
	u.mu.Lock()
	fn(&u.info)
	info := u.info
	u.mu.Unlock()
	u.wb.SetUpdateInfo(info)
}

func (u *labUpdater) Check(context.Context) {}

func (u *labUpdater) Download(ctx context.Context) {
	u.mu.Lock()
	if u.downloading || u.info.Phase == "ready" {
		u.mu.Unlock()
		return
	}
	u.downloading = true
	u.mu.Unlock()
	defer func() {
		u.mu.Lock()
		u.downloading = false
		u.mu.Unlock()
	}()
	u.set(func(i *nativeui.AppUpdateInfo) { i.Phase = "downloading" })
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(300 * time.Millisecond):
		}
		done := false
		u.set(func(i *nativeui.AppUpdateInfo) {
			i.Progress = min(1, i.Progress+0.01)
			if i.Progress >= 1 {
				i.Phase = "ready"
				done = true
			}
		})
		if done {
			return
		}
	}
}

func (u *labUpdater) Install() {}

type labRuntime struct {
	mu     sync.Mutex
	status nativeui.RuntimeStatus
	wb     *nativeui.Workbench
	cancel chan struct{}
}

func newLabRuntime(base nativeui.RuntimeStatus) *labRuntime {
	base.NodeVersion = "v22.12.0"
	base.Mirror = "npmmirror"
	base.Checks = []nativeui.RuntimeCheck{
		{ID: "node", OK: true, Summary: "Node v22.12.0", Detail: `C:\Program Files\nodejs\node.exe`},
		{ID: "git", OK: false, Summary: "未找到 Git Bash", Detail: "PATH 中没有 bash.exe"},
		{ID: "pi", OK: false, Summary: "未安装 Pi", Detail: "npm 全局目录中没有 @mariozechner/pi-coding-agent"},
	}
	base.Commands = map[string]string{
		"git": "winget install --id Git.Git -e",
		"pi":  "npm install -g @mariozechner/pi-coding-agent",
	}
	return &labRuntime{status: base}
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
				r.status.Logs = append(r.status.Logs, nativeui.RuntimeLog{Level: "info", Text: "开始安装 " + target, Target: target})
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
	r.wb.ExitOnboarding()
	r.wb.ConnectClient(newLabClient(fullWorld()))
	return nil
}
