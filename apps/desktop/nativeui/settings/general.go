package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

var chatWidthValues = []string{"comfortable", "wide", "full"}
var chatWidthLabels = []string{"舒适", "宽幅", "满宽"}

func viewGeneral(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, act Actions) {
	widthIdx := 0
	for i, v := range chatWidthValues {
		if v == st.Prefs.ChatWidth {
			widthIdx = i
			break
		}
	}

	prefs := []func(){
		func() {
			row(c, "row-notify", "完成通知", "回合完成或需要确认时发送系统提醒", func() {
				notify := st.Prefs.Notify
				c.Key("pref-notify")
				if ui.Switch(c, &notify).Changed() {
					st.Prefs.Notify = notify
					st.PatchPreferences(hub, map[string]any{"notify": notify})
				}
			})
		},
		func() {
			row(c, "row-chat-width", "对话内容宽度", "控制消息流与输入区的最大阅读宽度", func() {
				idx := widthIdx
				c.Key("pref-chat-width")
				if ui.Segmented(c, &idx, chatWidthLabels...).Changed() {
					next := chatWidthValues[idx]
					st.Prefs.ChatWidth = next
					st.PatchPreferences(hub, map[string]any{"chatWidth": next})
				}
			})
		},
	}
	if act.ShowMetrics != nil {
		prefs = append(prefs, func() {
			row(c, "row-metrics", "性能指标栏", "在顶栏显示 Go 堆内存与单帧耗时", func() {
				c.Key("pref-metrics")
				ui.Switch(c, act.ShowMetrics)
			})
		})
	}
	group(c, pal, "通用偏好", nil, prefs, "")
}
