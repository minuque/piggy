package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
)

func viewGeneral(st *State, hub *session.Hub, act Actions) {
	notify := ui.NewSignal(st.Prefs.Notify)
	ui.Watch(st.PrefsRev.Get, func(_, _ uint64) {
		notify.Set(st.PrefsSig.Peek().Notify)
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
