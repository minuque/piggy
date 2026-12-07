package settings

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewPi(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	var trailing func()
	if st.Pi.File != "" {
		trailing = func() {
			ui.Text(c, st.Pi.File).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
		}
	}
	group(c, pal, "Pi 核心运行设置", trailing, []func(){
		func() {
			row(c, "row-pi-compact", "自动上下文压缩", "接近上下文窗口阈值时自动总结旧消息", func() {
				en := st.Pi.Compaction.Enabled
				c.Key("pi-compact")
				if ui.Switch(c, &en).Changed() {
					st.Pi.Compaction.Enabled = en
					st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": en}})
				}
			})
		},
		func() {
			row(c, "row-pi-transport", "传输协议", "与模型接口通信的传输通道", func() {
				tr := st.Pi.Transport
				if tr == "" {
					tr = "auto"
				}
				c.Key("pi-transport")
				if ui.Select(c, &tr, []string{"auto", "sse", "websocket", "websocket-cached"}).Width(180).Changed() {
					st.Pi.Transport = tr
					st.PatchPiSettings(hub, map[string]any{"transport": tr})
				}
			})
		},
		func() {
			row(c, "row-pi-steer", "插队模式", "回复进行中连续插队消息的投递方式", func() {
				sm := st.Pi.SteeringMode
				if sm == "" {
					sm = "one-at-a-time"
				}
				c.Key("pi-steer")
				if ui.Select(c, &sm, []string{"one-at-a-time", "all"}).Width(180).Changed() {
					st.Pi.SteeringMode = sm
					st.PatchPiSettings(hub, map[string]any{"steeringMode": sm})
				}
			})
		},
		func() {
			row(c, "row-pi-hide-think", "隐藏思考块", "默认不在会话里展开模型思考内容", func() {
				hide := st.Pi.HideThinkingBlock
				c.Key("pi-hide-think")
				if ui.Switch(c, &hide).Changed() {
					st.Pi.HideThinkingBlock = hide
					st.PatchPiSettings(hub, map[string]any{"hideThinkingBlock": hide})
				}
			})
		},
		func() {
			row(c, "row-pi-proxy", "HTTP 代理", "模型请求经过的代理地址，留空不使用", func() {
				c.Key("pi-proxy")
				ui.TextInput(c, &st.Pi.HTTPProxy).Placeholder("http://127.0.0.1:7890").Width(240)
				if ui.Button(c, "保存").Key("pi-proxy-save").Clicked() {
					val := strings.TrimSpace(st.Pi.HTTPProxy)
					var patchVal any = val
					if val == "" {
						patchVal = nil
					}
					st.PatchPiSettings(hub, map[string]any{"httpProxy": patchVal})
				}
			})
		},
	}, "")
}
