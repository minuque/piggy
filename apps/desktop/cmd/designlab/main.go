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
	title    string
	splash   bool
	setup    func(opts *nativeui.WorkbenchOptions)
	start    func(wb *nativeui.Workbench)
	variants []variant
	pick     *ui.Signal[int]
	page     string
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
	labTheme       = "auto"
	labLightTheme  string
	labDarkTheme   string
	labLocale      string
	labSidebarMode string
	labNoNotices   bool
	startSession   = "s-rich"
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
		title: "工作台",
		pick:  ui.NewSignal(0),
		variants: []variant{
			{
				key:   "full",
				label: "完整数据",
				desc:  "覆盖消息/回复引用/Shell/工具/流式/队列/提问/生成式UI/重试/压缩/上下文/外部跟随/扩展待重载/后台任务/子代理/会话画板/用量统计/模型工具/出错；设置页含 Pi Core 更新。",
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
		title: "设计 Token",
		page:  "token-color",
	},
	{
		key:   "empty-states",
		title: "空状态",
		page:  "empty-first",
	},
	{
		key:   "components",
		title: "基础组件",
		page:  "buttons",
	},
}

func (sc scenario) current() scenario {
	if len(sc.variants) == 0 {
		return sc
	}
	v := sc.variants[sc.pick.Peek()]
	return scenario{key: v.key, title: sc.title + " · " + v.label, splash: v.splash, setup: v.setup, start: v.start}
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
	only := flag.String("scenario", "", "直接打开的场景或页面")
	renderPlanPath := flag.String("render", "", "使用离屏渲染清单批量直出 PNG")
	liveMode := flag.Bool("live", false, "启动交互试玩模式（stdin/stdout NDJSON 驱动 ui.Tester）")
	update := flag.String("update", "none", "完整工作台的更新状态：none、available、installed")
	flag.StringVar(&labTheme, "theme", labTheme, "界面主题：auto、light、dark")
	flag.StringVar(&startSession, "session", startSession, "完整工作台打开的会话 id")
	flag.IntVar(&labWidth, "width", 0, "窗口宽度，0 用场景默认值")
	flag.IntVar(&labHeight, "height", 0, "窗口高度，0 用场景默认值")
	posX := flag.Int("x", -1, "窗口左上角 X 坐标")
	posY := flag.Int("y", -1, "窗口左上角 Y 坐标")
	flag.IntVar(&labScale, "scale", 1, "截图像素倍率，窗口按倍率放大、布局不变")
	flag.BoolVar(&labHeadless, "headless", false, "离屏渲染，不创建系统窗口；需要 -tags e2e")
	flag.BoolVar(&labHidden, "hidden", false, "创建窗口但不显示")
	flag.BoolVar(&labNoState, "no-state", false, "不读写窗口位置与尺寸记录")
	flag.BoolVar(&labNoNotices, "no-notices", false, "隐藏其他后台会话启动时自动弹出的输入通知")
	flag.BoolVar(&labBare, "bare", false, "隐藏顶栏和侧栏，仅渲染内容区")
	flag.BoolVar(&labPlay, "play", false, "原型试玩模式：裸内容区保留主题切换与重置微条")
	flag.StringVar(&labTitlePrefix, "title-prefix", "", "窗口标题前缀，用于改前改后并排试玩")
	flag.StringVar(&labPartFilter, "part", "", "仅渲染标题包含该关键字的小节")
	flag.StringVar(&labControl, "control", "", "自动化控制监听地址，如 tcp:127.0.0.1:12345")
	flag.StringVar(&labLightTheme, "light-theme", theme.DefaultLightScheme, "浅色主题 id")
	flag.StringVar(&labDarkTheme, "dark-theme", theme.DefaultDarkScheme, "深色主题 id")
	flag.StringVar(&labLocale, "locale", "", "界面语言：zh-Hans 或 en")
	flag.StringVar(&labSidebarMode, "sidebar-mode", "", "侧栏模式：folders 或 inbox")
	freeze := flag.Bool("freeze-time", false, "假数据时间固定在 2026-06-15 14:30")
	flag.Parse()
	initLabLocaleEnv()
	if *posX >= 0 || *posY >= 0 {
		labHasPos = true
		labX = max(*posX, 0)
		labY = max(*posY, 0)
	}
	if *liveMode {
		if err := installHeadless(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if *freeze {
			freezeLabClock()
		}
		var liveErr error
		mygo.App.WhenReady(func() {
			go func() {
				liveErr = runLiveLoop()
				mygo.RunOnMain(func() { mygo.App.Quit() })
			}()
		})
		if err := mygo.App.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if liveErr != nil {
			fmt.Fprintln(os.Stderr, liveErr)
			os.Exit(1)
		}
		return
	}
	if *renderPlanPath != "" {
		if err := runRenderPlanFile(*renderPlanPath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if labHeadless {
		if err := installHeadless(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if labScale < 1 || labScale > 4 {
		fmt.Fprintln(os.Stderr, "-scale 只支持 1 到 4")
		os.Exit(1)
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
		applyLabLocale()
		if *only != "" {
			sc, ok := findScenario(*only)
			if !ok {
				opened, err := openPageWithError(*only)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				if opened {
					if labControl != "" {
						if err := startLabControl(labControl); err != nil {
							fmt.Fprintln(os.Stderr, err)
							os.Exit(1)
						}
					}
					return
				}
				log.Printf("未知场景 %q", *only)
				mygo.App.Quit()
				return
			}
			openScenario(sc)
			if labControl != "" {
				if err := startLabControl(labControl); err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
			}
			return
		}
		openPage("scene-workbench")
		if labControl != "" {
			if err := startLabControl(labControl); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func updateLabels() []string {
	labels := make([]string, len(updateStates))
	for i, u := range updateStates {
		labels[i] = u.label
	}
	return labels
}

func newLabWorkbench(sc scenario) (*nativeui.Workbench, *labRuntime) {
	opts := nativeui.WorkbenchOptions{
		DefaultCwd:     labCwdMain,
		WindowControls: runtime.GOOS != "darwin",
		OpenExternal:   func(raw string) { _ = mygo.Shell.OpenExternal(raw) },
		OpenPath: func(path string) {
			norm, ok := kit.NormalizeLocalPath(path)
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
		},
		RevealPath: func(path string) {
			if norm, ok := kit.NormalizeLocalPath(path); ok {
				_ = mygo.Shell.RevealItem(norm)
			}
		},
		PickDirectory: func() (string, error) { return labCwdOther, nil },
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
	if fu, ok := opts.PiUpdater.(*labPiUpdater); ok {
		fu.bind(wb)
	}
	if rt != nil {
		rt.bind(wb)
	}
	return wb, rt
}

func openScenario(sc scenario) {
	if sc.page != "" {
		if _, err := openPageWithError(sc.page); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	wb, rt := newLabWorkbench(sc)

	titleBarStyle := mygo.TitleBarHidden
	var trafficLight *mygo.Point
	if runtime.GOOS == "darwin" {
		titleBarStyle = mygo.TitleBarHiddenInset
		trafficLight = &mygo.Point{X: 14, Y: 14}
	}
	winOpts := labWindow(sc.key, 1200, 800, 800, 560)
	winOpts.Title = labWindowTitle("Design Lab · " + sc.title)
	winOpts.TitleBarStyle = titleBarStyle
	winOpts.Vibrancy = nativeui.WindowVibrancy
	winOpts.HideWindowButtons = runtime.GOOS != "darwin"
	winOpts.TrafficLightPosition = trafficLight
	winOpts.Content = labContent(wb.View)
	win := mygo.NewWindow(winOpts)
	wb.AttachWindow(win)
	if rt != nil {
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
