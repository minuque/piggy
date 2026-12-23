package board

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestAttentionRowExplainsUncommittedAndNewFiles(t *testing.T) {
	row := session.AttentionRow{Title: "登录页", Group: session.AttentionDone, Detail: "写好了", Workspace: "独立工作树 · repo", Worktree: true, Files: 2, Untracked: 2, Unmerged: true, Dirty: true}
	if got := attentionRowLabel(row); got != "登录页 · 已完成 · 独立工作树 · repo · 2 个新文件 · 改动还没提交，提交后才能合入" {
		t.Fatalf("label = %q", got)
	}
	if got := attentionDetail(row); got != "改动还没提交，提交后才能合入" {
		t.Fatalf("detail = %q", got)
	}
	row.Dirty, row.Untracked, row.Added = false, 1, 3
	if got := attentionRowLabel(row); got != "登录页 · 已完成 · 独立工作树 · repo · +3 -0 · 2 个文件" {
		t.Fatalf("label = %q", got)
	}
	if got := attentionDetail(row); got != "写好了" {
		t.Fatalf("detail = %q", got)
	}
}

func TestDismissAllLeavesUnmergedWorkAlone(t *testing.T) {
	rows := []session.AttentionRow{
		{TaskID: "ask", Group: session.AttentionWaiting},
		{TaskID: "fail", Group: session.AttentionFailed},
		{TaskID: "fail-wt", Group: session.AttentionFailed, Worktree: true, Unmerged: true},
		{TaskID: "wt", Group: session.AttentionDone, Worktree: true},
		{TaskID: "busy", Group: session.AttentionDone, Busy: true},
		{TaskID: "done", Group: session.AttentionDone},
		{TaskID: "run", Group: session.AttentionRunning},
	}
	if got := dismissibleTasks(rows); !slices.Equal(got, []string{"fail", "done"}) {
		t.Fatalf("got %v", got)
	}
}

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
