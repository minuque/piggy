package settings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
)

func viewPi(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		var trailing func()
		if st.Pi.File != "" {
			file := st.Pi.File
			trailing = func() {
				ui.Text(file).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			}
		}
		group("Pi 核心运行设置", trailing, []func(){
			func() {
				row("row-pi-compact", "自动上下文压缩", "接近上下文窗口阈值时自动总结旧消息", func() {
					en := ui.NewSignal(st.Pi.Compaction.Enabled)
					ui.Switch(en, "").Key("pi-compact").Label("自动上下文压缩").OnChange(func() {
						v := en.Peek()
						st.Pi.Compaction.Enabled = v
						st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": v}})
					})
				})
			},
			func() {
				row("row-pi-transport", "传输协议", "与模型接口通信的传输通道", func() {
					initTr := st.Pi.Transport
					if initTr == "" {
						initTr = "auto"
					}
					tr := ui.NewSignal(initTr)
					ui.Select(tr, []string{"auto", "sse", "websocket", "websocket-cached"}).
						Key("pi-transport").Style(s.Width(180)).OnChange(func() {
						v := tr.Peek()
						st.Pi.Transport = v
						st.PatchPiSettings(hub, map[string]any{"transport": v})
					})
				})
			},
			func() {
				row("row-pi-steer", "插队模式", "回复进行中连续插队消息的投递方式", func() {
					initSm := st.Pi.SteeringMode
					if initSm == "" {
						initSm = "one-at-a-time"
					}
					sm := ui.NewSignal(initSm)
					ui.Select(sm, []string{"one-at-a-time", "all"}).
						Key("pi-steer").Style(s.Width(180)).OnChange(func() {
						v := sm.Peek()
						st.Pi.SteeringMode = v
						st.PatchPiSettings(hub, map[string]any{"steeringMode": v})
					})
				})
			},
			func() {
				row("row-pi-hide-think", "隐藏思考块", "默认不在会话里展开模型思考内容", func() {
					hide := ui.NewSignal(st.Pi.HideThinkingBlock)
					ui.Switch(hide, "").Key("pi-hide-think").Label("隐藏思考块").OnChange(func() {
						v := hide.Peek()
						st.Pi.HideThinkingBlock = v
						st.PatchPiSettings(hub, map[string]any{"hideThinkingBlock": v})
					})
				})
			},
			func() {
				row("row-pi-proxy", "HTTP 代理", "模型请求经过的代理地址，留空不使用", func() {
					ui.TextInput(st.PiProxySig).
						Placeholder("http://127.0.0.1:7890").
						Key("pi-proxy").
						Style(s.Width(240))
					ui.Button("保存").Key("pi-proxy-save").OnClick(func() {
						val := strings.TrimSpace(st.PiProxySig.Peek())
						st.Pi.HTTPProxy = val
						var patchVal any = val
						if val == "" {
							patchVal = nil
						}
						st.PatchPiSettings(hub, map[string]any{"httpProxy": patchVal})
					})
				})
			},
		}, "")
	})
}
