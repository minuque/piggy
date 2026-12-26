package main

import (
	"errors"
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
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type variant struct {
	key    string
	label  string
	desc   string
	splash bool
	setup  func(opts *nativeui.WorkbenchOptions)
	start  func(wb *nativeui.Workbench)
}

type scenario struct {
	key      string
	group    string
	title    string
	desc     string
	splash   bool
	setup    func(opts *nativeui.WorkbenchOptions)
	start    func(wb *nativeui.Workbench)
	variants []variant
	pick     *ui.Signal[int]
	open     func()
}

type updateState struct {
	key   string
	label string
	info  *nativeui.AppUpdateInfo
}

var updateStates = []updateState{
	{key: "none", label: "无更新"},
	{key: "available", label: "有新版本", info: &nativeui.AppUpdateInfo{Supported: true, Auto: true, Checked: true, Version: "0.6.0", Latest: "0.7.0"}},
	{key: "installed", label: "更新后首启", info: &nativeui.AppUpdateInfo{Supported: true, Auto: true, Checked: true, Version: "0.6.0", UpdatedFrom: "0.5.0"}},
}

var updateIdx = ui.NewSignal(0)

var (
	labTheme     = "auto"
	startSession = "s-rich"
)

func startFull(wb *nativeui.Workbench) {
	wb.Start()
	wb.SelectSession(startSession)
}

func startWorkbench(wb *nativeui.Workbench) { wb.Start() }

func setupFullWorld(opts *nativeui.WorkbenchOptions) {
	opts.Client = newLabClient(fullWorld())
	opts.PiUpdater = newLabPiUpdater()
	if info := updateStates[updateIdx.Peek()].info; info != nil {
		opts.Updater = &labUpdater{info: *info}
	}
}

var scenarios = []scenario{
	{
		key:   "workbench",
		group: "工作台",
		title: "工作台",
		pick:  ui.NewSignal(0),
		variants: []variant{
			{
				key:   "full",
				label: "完整数据",
				desc:  "覆盖消息/回复引用/Shell/工具/流式/队列/提问/生成式界面/重试/压缩/上下文/外部跟随/扩展待重载/后台任务/子代理/Piggy 调度/每日笔记/会话画板/用量统计/模型工具/出错；设置页含 Pi Core 更新。",
				setup: setupFullWorld,
				start: startFull,
			},
			{
				key:   "home",
				label: "新会话首页",
				desc:  "完整项目与供应商数据，打开空白新会话欢迎页，可切换项目与选模型。",
				setup: setupFullWorld,
				start: startWorkbench,
			},
			{
				key:   "suggestion",
				label: "下一句建议",
				desc:  "空输入框显示建议：Tab 或点键帽填入，Esc 关掉，清空后恢复；发一条消息，回复结束约 1 秒后出下一条。含短句、超长、无建议三个会话。",
				setup: withClient(suggestionWorld),
				start: func(wb *nativeui.Workbench) {
					wb.Start()
					wb.SelectSession("s-suggest-short")
				},
			},
			{
				key:   "empty",
				label: "全空",
				desc:  "没有会话、供应商、MCP、扩展、技能与提示词；目录为空且不是 Git 仓库。",
				setup: withClient(blankWorld),
				start: startWorkbench,
			},
			{
				key:   "read-failed",
				label: "读取失败",
				desc:  "会话正常；设置各页、Git、目录、文件与上下文预览读取失败，文件报无权限。",
				setup: withClient(brokenWorld),
				start: startFull,
			},
			{
				key:   "connect-failed",
				label: "连接失败",
				desc:  "网关拒绝连接。",
				setup: withClient(failedWorld),
				start: startWorkbench,
			},
		},
	},
	{
		key:   "onboarding",
		group: "启动与引导",
		title: "启动与引导",
		pick:  ui.NewSignal(0),
		variants: []variant{
			{
				key:    "splash",
				label:  "启动页",
				splash: true,
				desc:   "网关 1.5 秒后就绪，启动页淡出到完整工作台。",
				start: func(wb *nativeui.Workbench) {
					wb.SetBooting(true)
					time.AfterFunc(1500*time.Millisecond, func() {
						wb.ConnectClient(newLabClient(fullWorld()), false)
						wb.SelectSession("s-rich")
					})
				},
			},
			{
				key:   "onboarding-fresh",
				label: "全新环境",
				desc:  "3 步：运行环境（含模拟安装 Pi）→ 模型配置 → 选项目。",
				setup: withRuntime(nativeui.RuntimeStatus{}),
				start: func(wb *nativeui.Workbench) {},
			},
			{
				key:   "onboarding-existing",
				label: "已有 Pi",
				desc:  "已有 Pi 且已配模型，1 步直接接管已有项目与会话。",
				setup: func(opts *nativeui.WorkbenchOptions) {
					opts.Client = newLabClient(firstRunWorld())
					opts.PiUpdater = newLabPiUpdater()
				},
				start: startWorkbench,
			},
			{
				key:   "onboarding-models",
				label: "已有 Pi 未配模型",
				desc:  "跳过运行环境，2 步完成模型配置与项目选择。",
				setup: func(opts *nativeui.WorkbenchOptions) {
					opts.Client = newLabClient(unconfiguredWorld())
					opts.PiUpdater = newLabPiUpdater()
				},
				start: startWorkbench,
			},
			{
				key:   "onboarding-outdated",
				label: "Pi 过旧待升级",
				desc:  "已有旧版 Pi，进入升级运行环境流程。",
				setup: withRuntime(nativeui.RuntimeStatus{PiOutdated: true}),
				start: func(wb *nativeui.Workbench) {},
			},
			{
				key:   "onboarding-installing",
				label: "安装中",
				desc:  "停在 45%，预览终端显示安装日志。",
				setup: withRuntime(nativeui.RuntimeStatus{Installing: true, ActiveTarget: "pi", Progress: 45, Logs: []nativeui.RuntimeLog{
					{Level: "cmd", Text: `$ powershell -c "irm https://pi.dev/install.ps1 | iex"`, Target: "pi"},
					{Level: "info", Text: "resolving packages…", Target: "pi"},
					{Level: "info", Text: "added 148 packages in 3.8s", Target: "pi"},
				}}),
				start: func(wb *nativeui.Workbench) {},
			},
		},
	},
	{
		key:   "tokens",
		group: "设计规范",
		title: "设计 Token",
		desc:  "颜色、字体、圆角与阴影、间距与尺寸、动效，直接读 nativeui/theme。",
		open:  openTokenGallery,
	},
	{
		key:   "empty-states",
		group: "设计规范",
		title: "空状态",
		desc:  "首次使用、无结果、全部完成、失败与离线、无权限五类。",
		open:  openEmptyStatesGallery,
	},
	{
		key:   "components",
		group: "设计规范",
		title: "基础组件",
		desc:  "按钮、徽标、状态图标、数字滚动、浮板通知、列表弹层与确认弹框。",
		open:  openComponentsGallery,
	},
}

func (sc scenario) current() scenario {
	if len(sc.variants) == 0 {
		return sc
	}
	v := sc.variants[sc.pick.Peek()]
	return scenario{key: v.key, title: sc.title + " · " + v.label, desc: v.desc, splash: v.splash, setup: v.setup, start: v.start}
}

func findScenario(key string) (scenario, bool) {
	for _, sc := range scenarios {
		if sc.key == key {
			return sc.current(), true
		}
		for i, v := range sc.variants {
			if v.key == key {
				sc.pick.Set(i)
				return sc.current(), true
			}
		}
	}
	return scenario{}, false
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
	flag.StringVar(&labTheme, "theme", labTheme, "界面主题：auto、light、dark")
	flag.StringVar(&startSession, "session", startSession, "完整工作台打开的会话 id")
	flag.IntVar(&labWidth, "width", 0, "窗口宽度，0 用场景默认值")
	flag.IntVar(&labHeight, "height", 0, "窗口高度，0 用场景默认值")
	flag.BoolVar(&labHeadless, "headless", false, "离屏渲染，不创建系统窗口；需要 -tags e2e")
	flag.BoolVar(&labHidden, "hidden", false, "创建窗口但不显示")
	flag.BoolVar(&labNoState, "no-state", false, "不读写窗口位置与尺寸记录")
	freeze := flag.Bool("freeze-time", false, "假数据时间固定在 2026-06-15 14:30")
	flag.Parse()
	if labHeadless {
		if err := installHeadless(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if *freeze {
		freezeLabClock()
	}
	if i := slices.IndexFunc(updateStates, func(u updateState) bool { return u.key == *update }); i >= 0 {
		updateIdx.Set(i)
	}

	mygo.App.SetName("piggy-designlab")
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	mygo.App.WhenReady(func() {
		if *only != "" {
			sc, ok := findScenario(*only)
			if !ok {
				log.Printf("未知场景 %q", *only)
				mygo.App.Quit()
				return
			}
			openScenario(sc)
			return
		}
		opts := labWindow("launcher", 560, 720, 0, 0)
		opts.Title = "Piggy Design Lab"
		opts.Content = ui.View(launcherView)
		mygo.NewWindow(opts)
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func launcherView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Padding(theme.Space6), s.Gap(theme.Space5), s.Width(s.Fill)).Children(func() {
			ui.Text("Piggy Design Lab").Style(theme.Text(theme.TextDisplay), s.FontWeight(theme.WeightSemibold))
			for i, sc := range scenarios {
				if i == 0 || scenarios[i-1].group != sc.group {
					ui.Text(sc.group).Key("group-"+sc.group).Style(s.Opacity(0.5), theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold))
				}
				ui.Column().Key(sc.key).Style(s.Gap(theme.Space2), s.Width(s.Fill)).Children(func() {
					ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						kit.PrimaryButton(sc.title).OnClick(func() { openScenario(sc.current()) })
						if len(sc.variants) > 0 {
							labels := make([]string, len(sc.variants))
							for j, v := range sc.variants {
								labels[j] = v.label
							}
							ui.Segmented(sc.pick, labels...).Key(sc.key + "-variant")
						}
					})
					if sc.key == "workbench" {
						ui.Show(func() bool { return sc.pick.Get() == 0 }, func() {
							ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
								ui.Text("更新状态").Style(s.Opacity(0.6), theme.Text(theme.TextSM))
								ui.Segmented(updateIdx, updateLabels()...).Key("update-state")
							})
						})
					}
					ui.Dynamic(func() {
						desc, key := sc.desc, sc.key
						if len(sc.variants) > 0 {
							v := sc.variants[sc.pick.Get()]
							desc, key = v.desc, v.key
						}
						ui.Row().Style(s.Gap(theme.Space2)).Children(func() {
							ui.Text(desc).Style(s.Opacity(0.7), theme.Text(theme.TextMD))
							ui.Text(key).Style(s.Opacity(0.4), theme.Text(theme.TextSM))
						})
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
	if sc.open != nil {
		sc.open()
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
	opts.BetaEntries = true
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
	winOpts := labWindow(sc.key, 1200, 800, 800, 560)
	winOpts.Title = "Design Lab · " + sc.title
	winOpts.TitleBarStyle = titleBarStyle
	winOpts.Vibrancy = nativeui.WindowVibrancy
	winOpts.HideWindowButtons = runtime.GOOS != "darwin"
	winOpts.TrafficLightPosition = trafficLight
	winOpts.Content = ui.View(wb.View)
	win := mygo.NewWindow(winOpts)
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
	base.NodeVersion = "v24.22.1"
	base.Mirror = "official"
	piCheck := nativeui.RuntimeCheck{ID: "pi", OK: false, Summary: "未安装 Pi", Detail: "npm 全局目录中没有 @earendil-works/pi-coding-agent"}
	base.Commands = map[string]string{
		"pi": `powershell -c "irm https://pi.dev/install.ps1 | iex"`,
	}
	if base.PiOutdated {
		piCheck = nativeui.RuntimeCheck{ID: "pi-version", OK: false, Summary: "Pi 版本过旧（1.4.0）", Detail: "需要升级到 1.7.0 以上"}
		base.Commands["pi-version"] = base.Commands["pi"]
	}
	base.Checks = []nativeui.RuntimeCheck{
		{ID: "node", OK: true, Summary: "Node v24.22.1", Detail: `C:\Program Files\nodejs\node.exe`},
		piCheck,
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
	r.wb.ConnectClient(newLabClient(r.world()), false)
	return nil
}
