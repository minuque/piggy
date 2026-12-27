package session

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestDescribeToolReadsInputAndSubject(t *testing.T) {
	cases := []struct {
		tool, input, details, verb, target string
		files                              []string
		failed                             bool
	}{
		{tool: "a2a_send", input: `{"session":"s1","message":"看下接口\n细节"}`, target: "看下接口"},
		{tool: "a2a_send", input: `{"message":"好了"}`, details: `{"sessionId":"s1","title":"后端","as":"reply"}`, verb: "已回复会话", target: "后端 · 好了"},
		{tool: "a2a_answer", input: `{}`, details: `{"sessionId":"s1","title":"后端","count":2}`, target: "后端"},
		{tool: "a2a_list", input: `{}`, details: `{"count":3}`, target: "3 个"},
		{tool: "a2a_inbox", input: `{"inbox":"replies"}`, details: `{"inbox":"replies"}`, target: "仅收回信"},

		{tool: "daily_read", input: `{}`, details: `{"date":"2026-03-04","exists":true,"comments":2}`, target: "2026-03-04"},
		{tool: "daily_list", input: `{}`, details: `{"query":"缓存","count":1}`, verb: "已搜索每日笔记", target: "缓存 · 1 篇"},
		{tool: "daily_edit", input: `{"date":"2026-03-04","mode":"append","text":"- [ ] 甲\n- [ ] 乙"}`, target: "2026-03-04 · - [ ] 甲"},
		{tool: "daily_edit", input: `{}`, details: `{"date":"2026-03-04","status":"human_editing_paragraph"}`, verb: "每日笔记未修改", target: "2026-03-04 · 你正在编辑这一段"},
		{tool: "daily_edit", input: `{}`, details: `{"date":"2026-03-04","status":"rev_mismatch"}`, verb: "每日笔记未修改", target: "2026-03-04 · 笔记已有新改动"},
		{tool: "daily_comment_resolve", input: `{"comment":"c1"}`, details: `{"date":"2026-03-04","quote":"这句"}`, target: "2026-03-04 · 这句"},

		{tool: "dispatch_task", input: `{"title":"登录页","prompt":"重写"}`, target: "登录页"},
		{tool: "dispatch_task", input: `{}`, details: `{"title":"登录页","status":"blocked"}`, verb: "任务未派发", target: "登录页 · 目录被占用"},
		{tool: "dispatch_list", input: `{}`, details: `{"count":0}`, target: "0 个任务"},
		{tool: "dispatch_ack", input: `{"tasks":["a","b"]}`, details: `{"count":2}`, target: "2 个任务"},
		{tool: "dispatch_cleanup", input: `{"task":"t"}`, details: `{"taskId":"t","title":"登录页"}`, target: "登录页"},
		{tool: "dispatch_handoff_worktree", input: `{"session":"s","branch":"fix/a"}`, details: `{"sessionId":"n"}`, target: "fix/a"},

		{tool: "model_list", input: `{"type":"image","query":"gemini"}`, target: "生图模型 · gemini"},
		{tool: "model_list", input: `{}`, details: `{"type":"classifier","count":3}`, target: "分类模型 · 3 个模型"},
		{tool: "generate_images", input: `{"provider":"p","model":"painter","prompt":"灯塔"}`, target: "painter"},
		{tool: "generate_images", input: `{}`, details: `{"model":"painter","stopReason":"stop","images":[{"path":"/a.png","mimeType":"image/png"},{"path":""},{"path":"/b.png"}]}`, target: "painter · 2 张图片", files: []string{"/a.png", "/b.png"}},
		{tool: "generate_images", input: `{}`, details: `{"model":"painter","stopReason":"error","errorMessage":"429\n稍后再试","images":[]}`, verb: "未生成图片", target: "painter · 429", failed: true},
		{tool: "generate_images", input: `{"model":"painter"}`, details: `{"images":"x"}`, target: "painter"},
		{tool: "classify", input: `{"model":"judge","questions":{"a":{},"b":{}}}`, target: "judge · 2 个问题"},
		{tool: "classify", input: `{}`, details: `{"model":"judge","stopReason":"aborted","count":1}`, verb: "未完成分类", target: "judge · 1 个问题", failed: true},

		{tool: "subagent_spawn", input: `{"name":"reviewer","task":"审查登录\n细节"}`, target: "reviewer · 审查登录"},
		{tool: "subagent_spawn", input: `{"name":"reviewer","task":"审查登录","wait":true}`, details: `{"name":"reviewer","state":"failed"}`, target: "reviewer · 审查登录 · 失败"},
		{tool: "subagent_send", input: `{"to":"main","message":"用哪个分支"}`, target: "主代理 · 用哪个分支"},
		{tool: "subagent_stop", input: `{"name":"reviewer"}`, details: `{"name":"reviewer","state":"stopped"}`, target: "reviewer"},
		{tool: "subagent_list", input: `{}`, details: `{"count":2}`, target: "2 个"},

		{tool: "terminal_open", input: `{"command":"npm run dev"}`, details: `{"terminalId":"t1","title":"站点","command":"npm run dev","ports":[5173]}`, target: "站点 · npm run dev · :5173"},
		{tool: "terminal_read", input: `{"terminalId":"t1"}`, details: `{"terminalId":"t1","title":"npm run","command":"npm run dev","exitCode":1}`, target: "npm run dev · 退出码 1"},
		{tool: "terminal_send", input: `{"terminalId":"t1","text":"npm test","keys":["Enter"]}`, details: `{"terminalId":"t1","title":"站点"}`, target: "站点 · npm test Enter"},
		{tool: "terminal_send", input: `{"terminalId":"t1","data":"y"}`, target: "t1 · y"},
		{tool: "terminal_close", input: `{"terminalId":"t1"}`, details: `{"terminalId":"t1","status":"closed","missing":true}`, verb: "终端早已关闭", target: "t1"},
	}
	for _, c := range cases {
		entry := &ToolCallEntry{ToolName: c.tool, Verb: c.tool, Input: json.RawMessage(c.input)}
		if c.details != "" {
			entry.Details = json.RawMessage(`{"subject":` + c.details + `}`)
		}
		describe := describeTool
		if strings.HasPrefix(c.tool, "terminal_") {
			describe = describeTerminal
		}
		got := describe(entry)
		if got.Target != c.target || got.IsError != c.failed || c.verb != "" && got.Verb != c.verb || got.Verb == c.tool {
			t.Errorf("%s %s: got %q %q error=%v", c.tool, c.input, got.Verb, got.Target, got.IsError)
		}
		if !slices.Equal(got.ImageFiles, c.files) || got.ImageTotal() != len(c.files) {
			t.Errorf("%s: files = %v", c.tool, got.ImageFiles)
		}
	}
	for _, of := range []func(*ToolCallEntry) bool{
		func(e *ToolCallEntry) bool { _, ok := DailyOf(e); return ok },
		func(e *ToolCallEntry) bool { _, ok := ModelToolOf(e); return ok },
	} {
		if of(&ToolCallEntry{ToolName: "read"}) {
			t.Fatal("read must not be claimed")
		}
	}
}

func TestModelToolInputText(t *testing.T) {
	for tool, want := range map[string]string{"generate_images": "灯塔", "classify": `{"prompt":" 灯塔 "}`, "model_list": ""} {
		if got := ModelToolInputText(&ToolCallEntry{ToolName: tool, Input: json.RawMessage(`{"prompt":" 灯塔 "}`)}); got != want {
			t.Fatalf("%s = %q", tool, got)
		}
	}
}
