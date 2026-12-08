package settings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/locales"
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
		group(locales.PiCoreSettings(), trailing, []func(){
			func() {
				row("row-pi-compact", locales.PiAutoCompact(), locales.PiAutoCompactDesc(), func() {
					en := ui.NewSignal(st.Pi.Compaction.Enabled)
					ui.Switch(en, "").Key("pi-compact").Label(locales.PiAutoCompact()).OnChange(func() {
						v := en.Peek()
						st.Pi.Compaction.Enabled = v
						st.PatchPiSettings(hub, map[string]any{"compaction": map[string]any{"enabled": v}})
					})
				})
			},
			func() {
				row("row-pi-transport", locales.PiTransport(), locales.PiTransportDesc(), func() {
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
				row("row-pi-steer", locales.PiSteerMode(), locales.PiSteerModeDesc(), func() {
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
				row("row-pi-hide-think", locales.PiHideThinking(), locales.PiHideThinkingDesc(), func() {
					hide := ui.NewSignal(st.Pi.HideThinkingBlock)
					ui.Switch(hide, "").Key("pi-hide-think").Label(locales.PiHideThinking()).OnChange(func() {
						v := hide.Peek()
						st.Pi.HideThinkingBlock = v
						st.PatchPiSettings(hub, map[string]any{"hideThinkingBlock": v})
					})
				})
			},
			func() {
				row("row-pi-proxy", locales.PiProxy(), locales.PiProxyDesc(), func() {
					ui.TextInput(st.PiProxySig).
						Placeholder("http://127.0.0.1:7890").
						Key("pi-proxy").
						Style(s.Width(240))
					ui.Button(locales.CommonSave()).Key("pi-proxy-save").OnClick(func() {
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
