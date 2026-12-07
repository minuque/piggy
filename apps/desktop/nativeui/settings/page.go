package settings

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type Actions struct {
	Updater      UpdaterPort
	ShowMetrics  *bool
	OpenExternal func(string)
}

var tabs = []string{"通用", "外观", "供应商与模型", "Pi 引擎", "MCP 服务", "扩展", "技能与提示词", "关于"}

func View(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, act Actions) {
	t := c.Theme()
	ui.DialogBase(c, &st.Open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.5))
		panel.Width(1040).Height(720).MaxWidthPercent(94).MaxHeightPercent(90).Radius(14).
			Background(pal.SidebarBg).Border(1, t.Border).
			Shadow(0, 20, 48, 0, ui.RGBA(0, 0, 0, 0.32)).Clip().Label("设置")
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			viewNav(c, pal, st, hub, act)
			viewPane(c, pal, st, hub, act)
		})
	})
}

func viewNav(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, act Actions) {
	t := c.Theme()
	updatePending := false
	if act.Updater != nil {
		phase := act.Updater.State().Phase
		updatePending = phase == "available" || phase == "ready"
	}
	ui.Column(c).Width(232).FillHeight().Padding(18, 12, 14, 12).Gap(4).Children(func() {
		ui.Text(c, "设置").FontSize(pal.FontPx(16)).FontWeight(600).Padding(0, 12, 12, 12)
		for idx, label := range tabs {
			active := st.Tab == idx
			bg, fg, dot := ui.Transparent, t.TextMuted, t.TextMuted.Alpha(0.5)
			if active {
				bg, fg, dot = pal.SelectedBg, t.Text, t.Accent
			}
			btn := ui.ButtonBase(c).Key(fmt.Sprintf("stab:%d", idx)).FillWidth().
				Padding(10, 12).Radius(8).Background(bg).Label(label)
			btn.Draw(func(p *ui.Painter, r ui.Rect) {
				if !active && btn.Hovered() {
					p.Fill(r, pal.HoverBg, 8)
				}
			})
			btn.Children(func() {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(dot)
					lbl := ui.Text(c, label).FontSize(pal.FontPx(14)).TextColor(fg)
					if active {
						lbl.FontWeight(600)
					}
					if idx == 7 && updatePending {
						ui.Spacer(c)
						ui.Box(c).Size(7, 7).Radius(4).Background(t.Accent)
					}
				})
			})
			if btn.Clicked() && !active {
				st.LoadTab(hub, idx)
			}
		}
	})
}

func viewPane(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, act Actions) {
	t := c.Theme()
	ui.Box(c).Grow(1).FillHeight().Padding(8, 8, 8, 0).Children(func() {
		ui.Column(c).Fill().Radius(11).Background(t.Background).Border(1, t.Border).Clip().Children(func() {
			ui.Row(c).FillWidth().Padding(12, 14, 12, 28).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tabs[st.Tab]).FontSize(pal.FontPx(16)).FontWeight(600)
				ui.Spacer(c)
				if st.Tab >= 4 && st.Tab <= 6 {
					c.Key("settings-scope")
					if ui.Segmented(c, &st.ScopeIdx, "全局", "当前工作区").Changed() {
						st.LoadTab(hub, st.Tab)
					}
				}
				ui.Toolbar(c, func() {
					if st.Tab != 7 {
						if theme.IconButton(c, "rotate-cw", "刷新", t.TextMuted).Key("settings-refresh").Clicked() {
							st.LoadTab(hub, st.Tab)
						}
					}
					if theme.IconButton(c, "x", "关闭", t.TextMuted).Key("settings-close").Clicked() {
						st.Open = false
					}
				}).Label("设置操作").Padding(0).Gap(2).Shrink(0)
			})
			ui.Divider(c)

			ui.Scroll(c).Key(fmt.Sprintf("settings-scroll:%d", st.Tab)).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Padding(22, 28, 32, 28).Gap(24).Children(func() {
					if st.StatusMsg != "" {
						fg := t.Success
						if st.StatusError {
							fg = pal.DangerSolid
						}
						ui.Text(c, st.StatusMsg).FontSize(pal.FontPx(12.5)).TextColor(fg)
					}
					if st.Loading {
						ui.Text(c, "正在加载配置…").FontSize(pal.FontPx(13.5)).TextColor(t.TextMuted)
						return
					}
					switch st.Tab {
					case 0:
						viewGeneral(c, pal, st, hub, act)
					case 1:
						viewAppearance(c, pal, st, hub)
					case 2:
						viewProviders(c, pal, st, hub)
					case 3:
						viewPi(c, pal, st, hub)
					case 4:
						viewMcp(c, pal, st, hub)
					case 5:
						viewExtensions(c, pal, st, hub)
					case 6:
						viewSkillsAndPrompts(c, pal, st, hub)
					case 7:
						viewAbout(c, pal, act)
					}
				})
			})
		})
	})
}

func group(c *ui.Context, pal theme.Palette, title string, trailing func(), rows []func(), empty string) {
	t := c.Theme()
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		ui.Row(c).FillWidth().MinHeight(26).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(13).FontWeight(500).TextColor(t.TextMuted)
			ui.Spacer(c)
			if trailing != nil {
				trailing()
			}
		})
		ui.Column(c).FillWidth().Radius(10).Background(pal.SurfaceCard).Border(1, t.Border).Clip().Children(func() {
			if len(rows) == 0 {
				ui.Text(c, empty).FontSize(13).TextColor(t.TextMuted).Padding(18)
				return
			}
			for i, row := range rows {
				if i > 0 {
					ui.Box(c).FillWidth().Padding(0, 18).Children(func() { ui.Divider(c) })
				}
				row()
			}
		})
	})
}

func row(c *ui.Context, key, title, desc string, control func()) {
	rowWithReset(c, theme.Palette{}, key, title, desc, false, nil, control)
}

func rowWithReset(c *ui.Context, pal theme.Palette, key, title, desc string, showReset bool, onReset func(), control func()) {
	t := c.Theme()
	ui.Row(c).Key(key).FillWidth().Padding(14, 18).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(13.5).FontWeight(500).MaxLines(1)
				if showReset && onReset != nil {
					reset := ui.ButtonBase(c).Key(key+"-reset").Label("恢复默认").Tooltip("恢复默认").
						Size(22, 22).Radius(6).Justify(ui.Center).AlignItems(ui.Center).Shrink(0)
					reset.Draw(func(p *ui.Painter, r ui.Rect) {
						if reset.Hovered() {
							p.Fill(r, pal.HoverBg, 6)
						}
					})
					reset.Children(func() {
						theme.GlyphFor(c, reset, "undo-2", 14, t.TextMuted)
					})
					if reset.Clicked() {
						onReset()
					}
				}
			})
			if desc != "" {
				ui.Text(c, desc).FontSize(12).TextColor(t.TextMuted).MaxLines(2)
			}
		})
		if control != nil {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(control)
		}
	})
}
