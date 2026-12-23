package session

import "testing"

func TestErrorText(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{"主工作区脏", "busy: g:/repo has uncommitted changes; commit or clear them before merging", "主工作区有没提交的改动，先提交或清理掉"},
		{"worktree 脏", "busy: The worktree has uncommitted changes; commit them before merging: g:/w", "Worktree 里还有没提交的改动，先提交"},
		{"冲突列出文件", "invalid_request: Merge conflicts in a.txt, b.txt; the merge was aborted, g:/repo is unchanged", "a.txt, b.txt 有冲突，已撤销合并"},
		{"多行 git stderr", "invalid_request: Could not merge; g:/repo was left unchanged: error: a\nhint: b", "Git 没能完成合并，主工作区没有改动"},
		{"HTTP 错误取消息", `gateway http 409 on /api/v1/platform/boards/x: {"message":"The board changed since it was read (now rev 3). Read it again before editing."}`, "画板刚有新改动，要重新读取"},
		{"画板没有元素", `ids: no element "zz" on the board`, "画板上没有这个元素"},
		{"参数错误", "elements[0].points must list 2 to 200 [x, y] pairs", "参数不对"},
		{"未登录供应商", "Provider p has no credentials for m; the user has to sign in first", "还没登录这个供应商"},
		{"未知错误只留首行", "internal_error: boom\nat x.ts:1", "boom"},
		{"普通冒号不当错误码", "error: pathspec", "error: pathspec"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ErrorText(c.raw); got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestFailedToolSummaryExplainsItself(t *testing.T) {
	entry := describeTool(&ToolCallEntry{ToolName: "dispatch_cleanup", Input: []byte(`{"task":"t"}`), IsError: true, Output: "Task t is still running\nstack"})
	if entry.Target != "还在运行，等它结束或先停止" {
		t.Fatalf("target = %q", entry.Target)
	}
}
