package board

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestAttentionSummary(t *testing.T) {
	waiting := session.AttentionRow{Title: "选方案", Group: session.AttentionWaiting}
	failed := session.AttentionRow{Title: "跑测试", Group: session.AttentionFailed}
	done := session.AttentionRow{Title: "登录页", Group: session.AttentionDone}
	stopped := session.AttentionRow{Title: "旧任务", Group: session.AttentionDone, Stopped: true}
	running := session.AttentionRow{Title: "升级", Group: session.AttentionRunning}
	cases := []struct {
		name  string
		rows  []session.AttentionRow
		want  string
		shown bool
	}{
		{"只有一个写标题", []session.AttentionRow{waiting}, "选方案 · 等待回答", true},
		{"停止", []session.AttentionRow{stopped}, "旧任务 · 已停止", true},
		{"按优先级计数", []session.AttentionRow{waiting, failed, done, stopped, running}, "1 等待回答 · 1 失败 · 2 待收尾 · 1 运行中", true},
		{"只有运行中不打扰", []session.AttentionRow{running, running}, "2 运行中", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := attentionSummary(c.rows); got != c.want || needsAttention(c.rows) != c.shown {
				t.Fatalf("got %q shown %v", got, needsAttention(c.rows))
			}
		})
	}
	if needsAttention(nil) {
		t.Fatal("an empty inbox must stay hidden")
	}
}
