package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type RuntimeCheck struct {
	ID      string
	OK      bool
	Summary string
	Detail  string
}

type RuntimeLog struct {
	Level  string
	Text   string
	Target string
}

type RuntimeStatus struct {
	OK            bool
	NodeVersion   string
	Installing    bool
	ActiveTarget  string
	Progress      int
	Mirror        string
	Error         string
	JustInstalled bool
	Checks        []RuntimeCheck
	Commands      map[string]string
	Logs          []RuntimeLog
}

type RuntimeSetupPort interface {
	Snapshot() RuntimeStatus
	Check() RuntimeStatus
	Install(targets []string, mirror string) RuntimeStatus
	Cancel()
	Launch() error
}

func (w *Workbench) ShowOnboarding(status RuntimeStatus) {
	w.runUI(func() {
		w.onboardingMode = true
		w.runtimeStatus = status
		if status.Mirror == "cn" {
			w.setupMirrorIdx = 1
		} else {
			w.setupMirrorIdx = 0
		}
	})
}

func (w *Workbench) UpdateRuntimeStatus(status RuntimeStatus) {
	w.runUI(func() {
		w.runtimeStatus = status
	})
}

func (w *Workbench) ExitOnboarding() {
	w.runUI(func() {
		w.onboardingMode = false
		w.setupLaunchErr = ""
	})
}

func (w *Workbench) viewOnboarding(c *ui.Context, pal Palette) {
	t := c.Theme()
	st := w.runtimeStatus
	mirror := "official"
	if w.setupMirrorIdx == 1 {
		mirror = "cn"
	}

	ui.Column(c).Fill().Background(t.Background).Children(func() {
		bar := c.TitleBar()
		h := max(bar.Height, float32(42))
		ui.Row(c).Height(h).Padding(0, bar.Right+16, 0, 16).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
			ui.Text(c, "pig · 本机运行环境检查").FontSize(14).FontWeight(600)
			ui.Spacer(c)
			themeLabel := "暗色"
			if t.Dark {
				themeLabel = "亮色"
			}
			if ui.Button(c, themeLabel).Key("setup-theme").Padding(4, 8).Clicked() {
				if t.Dark {
					w.themeOverride = 1
				} else {
					w.themeOverride = 2
				}
			}
		})

		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).MaxWidth(760).FillWidth().Margin(ui.Auto).Padding(24, 24).Gap(16).Children(func() {
				ui.Column(c).Gap(6).Children(func() {
					ui.Text(c, "首次启动环境准备").FontSize(22).FontWeight(600)
					ui.Text(c, "pig 直接复用本机 Node.js 与 Pi CLI 会话资产，不绑定云端也不自带私有工具链。").
						FontSize(13.5).TextColor(t.TextMuted)
				})

				ui.Column(c).FillWidth().Padding(14, 16).Gap(10).Radius(10).
					Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Text(c, "检测项").FontSize(14).FontWeight(600)
						ui.Spacer(c)
						c.Key("setup-mirror")
						ui.Segmented(c, &w.setupMirrorIdx, "官方源", "国内镜像")
						if ui.Button(c, "重新检测").Key("setup-recheck").Disabled(st.Installing).Padding(4, 10).Clicked() {
							if w.runtimeSetup != nil {
								go func() {
									next := w.runtimeSetup.Check()
									w.UpdateRuntimeStatus(next)
								}()
							}
						}
					})

					for _, chk := range st.Checks {
						ui.Row(c).FillWidth().Padding(10, 12).Gap(10).Radius(8).
							Background(t.Surface).Border(1, pal.BorderSubtle).AlignItems(ui.Center).Children(func() {
							dot := pal.DangerSolid
							badge := "缺失"
							if chk.OK {
								dot = t.Success
								badge = "就绪"
							}
							ui.Box(c).Size(8, 8).Radius(4).Background(dot)
							ui.Column(c).Grow(1).Gap(2).Children(func() {
								ui.Text(c, chk.Summary).FontSize(13.5).FontWeight(500)
								if chk.Detail != "" {
									ui.Text(c, chk.Detail).FontSize(12).TextColor(t.TextMuted)
								}
							})
							ui.Text(c, badge).FontSize(12).TextColor(dot).FontWeight(600)
							if !chk.OK {
								if cmdText := st.Commands[chk.ID]; cmdText != "" {
									if ui.Button(c, "复制命令").Key("copy-cmd:" + chk.ID).Padding(3, 8).Clicked() {
										mygo.Clipboard.WriteText(cmdText)
										w.setupCopyHint = "已复制 " + chk.ID + " 安装命令"
									}
								}
							}
						})
					}

					if w.setupCopyHint != "" {
						ui.Text(c, w.setupCopyHint).FontSize(12).TextColor(pal.Cyan)
					}
					if st.Error != "" {
						ui.Text(c, st.Error).FontSize(12.5).TextColor(pal.DangerSolid)
					}
					if w.setupLaunchErr != "" {
						ui.Text(c, w.setupLaunchErr).FontSize(12.5).TextColor(pal.DangerSolid)
					}

					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						if st.Installing {
							ui.Text(c, fmt.Sprintf("正在安装 %s（%d%%）…", st.ActiveTarget, st.Progress)).
								FontSize(12.5).TextColor(pal.Cyan)
							ui.Spacer(c)
							if ui.Button(c, "取消安装").Key("setup-cancel").Padding(5, 12).Clicked() {
								if w.runtimeSetup != nil {
									w.runtimeSetup.Cancel()
								}
							}
						} else {
							ui.Spacer(c)
							if !st.OK {
								if ui.PrimaryButton(c, "一键安装缺失组件").Key("setup-install").Padding(6, 16).Clicked() {
									if w.runtimeSetup != nil {
										go func() {
											next := w.runtimeSetup.Install(nil, mirror)
											w.UpdateRuntimeStatus(next)
										}()
									}
								}
							}
							if st.OK {
								if ui.PrimaryButton(c, "启动工作台").Key("setup-launch").Padding(6, 16).Clicked() {
									if w.runtimeSetup != nil {
										go func() {
											if err := w.runtimeSetup.Launch(); err != nil {
												w.runUI(func() {
													w.setupLaunchErr = "启动失败：" + err.Error()
												})
											}
										}()
									}
								}
							}
						}
					})
				})

				if len(st.Logs) > 0 {
					ui.Column(c).FillWidth().Padding(12, 14).Gap(6).Radius(10).
						Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Children(func() {
						ui.Text(c, "安装日志").FontSize(12).FontWeight(600).TextColor(t.TextMuted)
						var lines strings.Builder
						start := 0
						if len(st.Logs) > 80 {
							start = len(st.Logs) - 80
						}
						for _, l := range st.Logs[start:] {
							lines.WriteString(l.Text)
							lines.WriteByte('\n')
						}
						ui.Text(c, strings.TrimRight(lines.String(), "\n")).Selectable().FontSize(12).TextColor(t.TextMuted)
					})
				}
			})
		})
	})
}
