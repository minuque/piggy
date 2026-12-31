package session

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestDescribeToolReadsInputAndSubject(t *testing.T) {
	cases := []struct {
		tool, input, details, target string
		files                              []string
		failed                             bool
	}{
		{tool: "model_list", input: `{"type":"image","query":"gemini"}`, target: "生图模型 · gemini"},
		{tool: "model_list", input: `{}`, details: `{"type":"classifier","count":3}`, target: "分类模型 · 3 个模型"},
		{tool: "generate_images", input: `{"provider":"p","model":"painter","prompt":"灯塔"}`, target: "painter"},
		{tool: "generate_images", input: `{}`, details: `{"model":"painter","stopReason":"stop","images":[{"path":"/a.png","mimeType":"image/png"},{"path":""},{"path":"/b.png"}]}`, target: "painter · 2 张图片", files: []string{"/a.png", "/b.png"}},
		{tool: "generate_images", input: `{}`, details: `{"model":"painter","stopReason":"error","errorMessage":"429\n稍后再试","images":[]}`, target: "painter · 429", failed: true},
		{tool: "generate_images", input: `{"model":"painter"}`, details: `{"images":"x"}`, target: "painter"},
		{tool: "classify", input: `{"model":"judge","questions":{"a":{},"b":{}}}`, target: "judge · 2 个问题"},
		{tool: "classify", input: `{}`, details: `{"model":"judge","stopReason":"aborted","count":1}`, target: "judge · 1 个问题", failed: true},

		{tool: "subagent_spawn", input: `{"name":"reviewer","task":"审查登录\n细节"}`, target: "reviewer · 审查登录"},
		{tool: "subagent_spawn", input: `{"name":"reviewer","task":"审查登录","wait":true}`, details: `{"name":"reviewer","state":"failed"}`, target: "reviewer · 审查登录 · 失败"},
		{tool: "subagent_send", input: `{"to":"main","message":"用哪个分支"}`, target: "主代理 · 用哪个分支"},
		{tool: "subagent_stop", input: `{"name":"reviewer"}`, details: `{"name":"reviewer","state":"stopped"}`, target: "reviewer"},
		{tool: "subagent_list", input: `{}`, details: `{"count":2}`, target: "2 个"},

		{tool: "terminal_open", input: `{"command":"npm run dev"}`, details: `{"terminalId":"t1","title":"站点","command":"npm run dev","ports":[5173]}`, target: "站点 · npm run dev · :5173"},
		{tool: "terminal_read", input: `{"terminalId":"t1"}`, details: `{"terminalId":"t1","title":"npm run","command":"npm run dev","exitCode":1}`, target: "npm run dev · 退出码 1"},
		{tool: "terminal_send", input: `{"terminalId":"t1","text":"npm test","keys":["Enter"]}`, details: `{"terminalId":"t1","title":"站点"}`, target: "站点 · npm test Enter"},
		{tool: "terminal_send", input: `{"terminalId":"t1","data":"y"}`, target: "t1 · y"},
		{tool: "terminal_close", input: `{"terminalId":"t1"}`, details: `{"terminalId":"t1","status":"closed","missing":true}`, target: "t1 · 终端早已关闭"},
	}
	for _, c := range cases {
		entry := &ToolCallEntry{ToolName: c.tool, Input: json.RawMessage(c.input)}
		if c.details != "" {
			entry.Details = json.RawMessage(`{"subject":` + c.details + `}`)
		}
		describe := describeTool
		if strings.HasPrefix(c.tool, "terminal_") {
			describe = describeTerminal
		}
		got := describe(entry)
		if got.Target != c.target || got.IsError != c.failed || got.LiveVerb == "" {
			t.Errorf("%s %s: got %q error=%v", c.tool, c.input, got.Target, got.IsError)
		}
		if !slices.Equal(got.ImageFiles, c.files) || got.ImageTotal() != len(c.files) {
			t.Errorf("%s: files = %v", c.tool, got.ImageFiles)
		}
	}
	for _, of := range []func(*ToolCallEntry) bool{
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

func TestCodemodeAndAskRowsSummarizeInsteadOfDumpingInput(t *testing.T) {
	cases := []struct{ tool, input, details, target string }{
		{"codemode", `{"code":"// @options: {}\nawait tools.read({})"}`, ``, "await tools.read({})"},
		{"codemode", `{"code":"x"}`, `{"calls":[{"name":"read","status":"ok"},{"name":"grep","status":"error"},{"name":"read","status":"ok"}]}`, "read ×2 · grep · 失败 1 次"},
		{"ask_user_question", `{"questions":[{"question":"先修哪项？"},{"question":"何时？"}]}`, ``, "先修哪项？"},
	}
	for _, c := range cases {
		got := describeTool(&ToolCallEntry{ToolName: c.tool, Input: json.RawMessage(c.input), Details: json.RawMessage(c.details)})
		if got.Target != c.target {
			t.Errorf("%s row summary = %q, want %q", c.tool, got.Target, c.target)
		}
	}
}
