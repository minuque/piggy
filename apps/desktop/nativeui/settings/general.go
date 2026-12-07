package settings

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
)

var chatWidthValues = []string{"comfortable", "wide", "full"}
var chatWidthLabels = []string{"舒适", "宽幅", "满宽"}

func viewGeneral(st *State, hub *session.Hub, act Actions) {
	notify := ui.NewSignal(st.Prefs.Notify)
	widthIdx := ui.NewSignal(max(0, slices.Index(chatWidthValues, st.Prefs.ChatWidth)))
	ui.Watch(st.PrefsRev.Get, func(_, _ uint64) {
		p := st.PrefsSig.Peek()
		notify.Set(p.Notify)
		if idx := slices.Index(chatWidthValues, p.ChatWidth); idx >= 0 {
			widthIdx.Set(idx)
		}
	})

	prefs := []func(){
		func() {
			row("row-notify", "完成通知", "回合完成或需要确认时发送系统提醒", func() {
				ui.Switch(notify, "").Key("pref-notify").Label("完成通知").OnChange(func() {
					v := notify.Peek()
					st.Prefs.Notify = v
					st.PatchPreferences(hub, map[string]any{"notify": v})
				})
			})
		},
		func() {
			row("row-chat-width", "对话内容宽度", "控制消息流与输入区的最大阅读宽度", func() {
				ui.Segmented(widthIdx, chatWidthLabels...).Key("pref-chat-width").OnChange(func() {
					idx := widthIdx.Peek()
					if idx >= 0 && idx < len(chatWidthValues) {
						next := chatWidthValues[idx]
						st.Prefs.ChatWidth = next
						st.PatchPreferences(hub, map[string]any{"chatWidth": next})
					}
				})
			})
		},
	}
	if act.ShowMetrics != nil {
		prefs = append(prefs, func() {
			row("row-metrics", "性能指标栏", "在顶栏显示 Go 堆内存与单帧耗时", func() {
				ui.Switch(act.ShowMetrics, "").Key("pref-metrics").Label("性能指标栏")
			})
		})
	}
	group("通用偏好", nil, prefs, "")
}
