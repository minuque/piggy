package onboarding

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type Actions struct {
	Port         RuntimeSetupPort
	RunUI        func(func())
	UpdateStatus func(RuntimeStatus)
	ToggleTheme  func(dark bool)
	Window       *theme.WindowActions
}

func View(st *State, act Actions) {
	c := ui.Current()
	bar := c.TitleBar()

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(
			s.Height(func() s.Length { return s.Px(max(bar.Get().Height, float32(42))) }),
			s.Padding(func() s.Edges { return s.Pad(0, bar.Get().Right+16, 0, 16) }),
			s.Align(s.Center),
			s.BorderColor(s.Palette.Border),
			s.BorderWidth(0, 0, 1, 0),
		).DragWindow().Children(func() {
			ui.Text("pig · 本机运行环境检查").Style(s.FontSize(14), s.FontWeight(600))
			ui.Spacer()
			ui.Button(func() string {
				if c.Theme().Dark {
					return "亮色"
				}
				return "暗色"
			}).Key("setup-theme").Style(s.Padding(4, 8)).OnClick(func() {
				if act.ToggleTheme != nil {
					act.ToggleTheme(c.Theme().Dark)
				}
			})
			theme.WindowControls(act.Window)
		})

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.MaxWidth(760), s.Width(s.Fill), s.Margin(s.AutoMargin), s.Padding(24, 24), s.Gap(16)).Children(func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.Text("首次启动环境准备").Style(s.FontSize(22), s.FontWeight(600))
					ui.Text("pig 直接复用本机 Node.js 与 Pi CLI 会话资产，不绑定云端也不自带私有工具链。").
						Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
				})

				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(14, 16),
					s.Gap(10),
					s.Radius(10),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text("检测项").Style(s.FontSize(14), s.FontWeight(600))
						ui.Spacer()
						ui.Segmented(st.MirrorIdx, "官方源", "国内镜像").Key("setup-mirror")
						ui.Button("重新检测").Key("setup-recheck").Disabled(func() bool {
							return st.Status.Get().Installing
						}).Style(s.Padding(4, 10)).OnClick(func() {
							if act.Port != nil {
								go func() {
									next := act.Port.Check()
									if act.UpdateStatus != nil {
										act.UpdateStatus(next)
									}
								}()
							}
						})
					})

					ui.Dynamic(func() {
						rt := st.Status.Get()
						for _, chk := range rt.Checks {
							item := chk
							dot := theme.DangerSolid
							badge := "缺失"
							if item.OK {
								dot = s.Palette.Success
								badge = "就绪"
							}
							ui.Row().Key("chk:"+item.ID).Style(
								s.Width(s.Fill),
								s.Padding(10, 12),
								s.Gap(10),
								s.Radius(8),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1),
								s.BorderColor(theme.BorderSubtle),
								s.Align(s.Center),
							).Children(func() {
								ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(dot))
								ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
									ui.Text(item.Summary).Style(s.FontSize(13.5), s.FontWeight(500))
									if item.Detail != "" {
										ui.Text(item.Detail).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
									}
								})
								ui.Text(badge).Style(s.FontSize(12), s.TextColor(dot), s.FontWeight(600))
								if !item.OK {
									if cmdText := rt.Commands[item.ID]; cmdText != "" {
										ui.Button("复制命令").Key("copy-cmd:" + item.ID).Style(s.Padding(3, 8)).OnClick(func() {
											mygo.Clipboard.WriteText(cmdText)
											st.CopyHint.Set("已复制 " + item.ID + " 安装命令")
										})
									}
								}
							})
						}
					})

					ui.Show(func() bool { return st.CopyHint.Get() != "" }, func() {
						ui.Text(st.CopyHint).Style(s.FontSize(12), s.TextColor(theme.Cyan))
					})
					ui.Show(func() bool { return st.Status.Get().Error != "" }, func() {
						ui.Text(func() string { return st.Status.Get().Error }).Style(s.FontSize(12.5), s.TextColor(theme.DangerSolid))
					})
					ui.Show(func() bool { return st.LaunchErr.Get() != "" }, func() {
						ui.Text(st.LaunchErr).Style(s.FontSize(12.5), s.TextColor(theme.DangerSolid))
					})

					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Show(func() bool { return st.Status.Get().Installing }, func() {
							ui.Text(func() string {
								rt := st.Status.Get()
								return fmt.Sprintf("正在安装 %s（%d%%）…", rt.ActiveTarget, rt.Progress)
							}).Style(s.FontSize(12.5), s.TextColor(theme.Cyan))
							ui.Spacer()
							ui.Button("取消安装").Key("setup-cancel").Style(s.Padding(5, 12)).OnClick(func() {
								if act.Port != nil {
									act.Port.Cancel()
								}
							})
						}, func() {
							ui.Spacer()
							ui.Show(func() bool { return !st.Status.Get().OK }, func() {
								ui.PrimaryButton("一键安装缺失组件").Key("setup-install").Style(s.Padding(6, 16)).OnClick(func() {
									if act.Port != nil {
										mirror := "official"
										if st.MirrorIdx.Peek() == 1 {
											mirror = "cn"
										}
										go func() {
											next := act.Port.Install(nil, mirror)
											if act.UpdateStatus != nil {
												act.UpdateStatus(next)
											}
										}()
									}
								})
							})
							ui.Show(func() bool { return st.Status.Get().OK }, func() {
								ui.PrimaryButton("启动工作台").Key("setup-launch").Style(s.Padding(6, 16)).OnClick(func() {
									if act.Port != nil {
										go func() {
											if err := act.Port.Launch(); err != nil {
												if act.RunUI != nil {
													act.RunUI(func() {
														st.LaunchErr.Set("启动失败：" + err.Error())
													})
												}
											}
										}()
									}
								})
							})
						})
					})
				})

				ui.Show(func() bool { return len(st.Status.Get().Logs) > 0 }, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Padding(12, 14),
						s.Gap(6),
						s.Radius(10),
						s.Background(theme.CodeSurfaceBg),
						s.BorderWidth(1),
						s.BorderColor(theme.BorderSubtle),
					).Children(func() {
						ui.Text("安装日志").Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
						ui.Text(func() string {
							logs := st.Status.Get().Logs
							var lines strings.Builder
							start := 0
							if len(logs) > 80 {
								start = len(logs) - 80
							}
							for _, l := range logs[start:] {
								lines.WriteString(l.Text)
								lines.WriteByte('\n')
							}
							return strings.TrimRight(lines.String(), "\n")
						}).Selectable().Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					})
				})
			})
		})
	})
}
