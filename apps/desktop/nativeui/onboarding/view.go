package onboarding

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type Actions struct {
	Port          RuntimeSetupPort
	RunUI         func(func())
	UpdateStatus  func(RuntimeStatus)
	ToggleTheme   func(dark bool)
	Window        *theme.WindowActions
}

func View(c *ui.Context, pal theme.Palette, st *State, act Actions) {
	t := c.Theme()
	rt := st.Status
	mirror := "official"
	if st.MirrorIdx == 1 {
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
				if act.ToggleTheme != nil {
					act.ToggleTheme(t.Dark)
				}
			}
			theme.WindowControls(c, act.Window)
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
						ui.Segmented(c, &st.MirrorIdx, "官方源", "国内镜像")
						if ui.Button(c, "重新检测").Key("setup-recheck").Disabled(rt.Installing).Padding(4, 10).Clicked() {
							if act.Port != nil {
								go func() {
									next := act.Port.Check()
									if act.UpdateStatus != nil {
										act.UpdateStatus(next)
									}
								}()
							}
						}
					})

					for _, chk := range rt.Checks {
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
								if cmdText := rt.Commands[chk.ID]; cmdText != "" {
									if ui.Button(c, "复制命令").Key("copy-cmd:" + chk.ID).Padding(3, 8).Clicked() {
										mygo.Clipboard.WriteText(cmdText)
										st.CopyHint = "已复制 " + chk.ID + " 安装命令"
									}
								}
							}
						})
					}

					if st.CopyHint != "" {
						ui.Text(c, st.CopyHint).FontSize(12).TextColor(pal.Cyan)
					}
					if rt.Error != "" {
						ui.Text(c, rt.Error).FontSize(12.5).TextColor(pal.DangerSolid)
					}
					if st.LaunchErr != "" {
						ui.Text(c, st.LaunchErr).FontSize(12.5).TextColor(pal.DangerSolid)
					}

					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						if rt.Installing {
							ui.Text(c, fmt.Sprintf("正在安装 %s（%d%%）…", rt.ActiveTarget, rt.Progress)).
								FontSize(12.5).TextColor(pal.Cyan)
							ui.Spacer(c)
							if ui.Button(c, "取消安装").Key("setup-cancel").Padding(5, 12).Clicked() {
								if act.Port != nil {
									act.Port.Cancel()
								}
							}
						} else {
							ui.Spacer(c)
							if !rt.OK {
								if ui.PrimaryButton(c, "一键安装缺失组件").Key("setup-install").Padding(6, 16).Clicked() {
									if act.Port != nil {
										go func() {
											next := act.Port.Install(nil, mirror)
											if act.UpdateStatus != nil {
												act.UpdateStatus(next)
											}
										}()
									}
								}
							}
							if rt.OK {
								if ui.PrimaryButton(c, "启动工作台").Key("setup-launch").Padding(6, 16).Clicked() {
									if act.Port != nil {
										go func() {
											if err := act.Port.Launch(); err != nil {
												if act.RunUI != nil {
													act.RunUI(func() {
														st.LaunchErr = "启动失败：" + err.Error()
													})
												}
											}
										}()
									}
								}
							}
						}
					})
				})

				if len(rt.Logs) > 0 {
					ui.Column(c).FillWidth().Padding(12, 14).Gap(6).Radius(10).
						Background(pal.CodeSurfaceBg).Border(1, pal.BorderSubtle).Children(func() {
						ui.Text(c, "安装日志").FontSize(12).FontWeight(600).TextColor(t.TextMuted)
						var lines strings.Builder
						start := 0
						if len(rt.Logs) > 80 {
							start = len(rt.Logs) - 80
						}
						for _, l := range rt.Logs[start:] {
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
