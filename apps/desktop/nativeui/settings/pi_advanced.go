package settings

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewPi(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(14, 16).Gap(12).Radius(10).
		Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
		ui.Text(c, "Pi 核心运行设置").FontSize(14).FontWeight(600)
		if st.Pi.File != "" {
			ui.Text(c, st.Pi.File).FontSize(11.5).TextColor(t.TextMuted)
		}

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "自动上下文压缩").FontSize(13.5).FontWeight(500)
				ui.Text(c, "接近上下文窗口阈值时自动总结旧消息").FontSize(12).TextColor(t.TextMuted)
			})
			en := st.Pi.Compaction.Enabled
			c.Key("pi-compact")
			if ui.Switch(c, &en).Changed() {
				st.Pi.Compaction.Enabled = en
				st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": en}})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "传输协议").FontSize(13.5).FontWeight(500)
				ui.Text(c, "与模型接口通信的传输通道").FontSize(12).TextColor(t.TextMuted)
			})
			tr := st.Pi.Transport
			if tr == "" {
				tr = "auto"
			}
			c.Key("pi-transport")
			if ui.Select(c, &tr, []string{"auto", "sse", "websocket", "websocket-cached"}).Changed() {
				st.Pi.Transport = tr
				st.PatchPiSettings(hub, map[string]any{"transport": tr})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "插队模式").FontSize(13.5).FontWeight(500)
				ui.Text(c, "回复进行中连续插队消息的投递方式").FontSize(12).TextColor(t.TextMuted)
			})
			sm := st.Pi.SteeringMode
			if sm == "" {
				sm = "one-at-a-time"
			}
			c.Key("pi-steer")
			if ui.Select(c, &sm, []string{"one-at-a-time", "all"}).Changed() {
				st.Pi.SteeringMode = sm
				st.PatchPiSettings(hub, map[string]any{"steeringMode": sm})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "隐藏思考块").FontSize(13.5).FontWeight(500)
				ui.Text(c, "默认不在会话里展开模型思考内容").FontSize(12).TextColor(t.TextMuted)
			})
			hide := st.Pi.HideThinkingBlock
			c.Key("pi-hide-think")
			if ui.Switch(c, &hide).Changed() {
				st.Pi.HideThinkingBlock = hide
				st.PatchPiSettings(hub, map[string]any{"hideThinkingBlock": hide})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "HTTP 代理").FontSize(13).FontWeight(500).Width(100)
			c.Key("pi-proxy")
			ui.TextInput(c, &st.Pi.HTTPProxy).Placeholder("http://127.0.0.1:7890").Grow(1)
			if ui.Button(c, "保存").Key("pi-proxy-save").Padding(4, 10).Clicked() {
				val := strings.TrimSpace(st.Pi.HTTPProxy)
				var patchVal any = val
				if val == "" {
					patchVal = nil
				}
				st.PatchPiSettings(hub, map[string]any{"httpProxy": patchVal})
			}
		})
	})
}
