package session

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestDescribeModelTool(t *testing.T) {
	cases := []struct {
		name, tool, input, details, verb, live, target string
		files                                          []string
		failed                                         bool
	}{
		{name: "列出中", tool: "model_list", input: `{"type":"image","query":"gemini"}`, verb: "列出模型", live: "正在列出模型", target: "生图模型 · gemini"},
		{name: "列出", tool: "model_list", input: `{}`, details: `{"subject":{"type":"classifier","count":3}}`, verb: "列出模型", live: "正在列出模型", target: "分类模型 · 3 个模型"},
		{name: "生图中", tool: "generate_images", input: `{"provider":"p","model":"painter","prompt":"灯塔"}`, verb: "生成图片", live: "正在生成图片", target: "painter"},
		{name: "生图", tool: "generate_images", input: `{}`, details: `{"subject":{"model":"painter","stopReason":"stop","images":[{"path":"/a.png","mimeType":"image/png"},{"path":""},{"path":"/b.png"}]}}`, verb: "生成图片", live: "正在生成图片", target: "painter · 2 张图片", files: []string{"/a.png", "/b.png"}},
		{name: "生图失败", tool: "generate_images", input: `{}`, details: `{"subject":{"model":"painter","stopReason":"error","errorMessage":"429\n稍后再试","images":[]}}`, verb: "未生成图片", live: "正在生成图片", target: "painter · 429", failed: true},
		{name: "元数据损坏", tool: "generate_images", input: `{"model":"painter"}`, details: `{"subject":{"images":"x"}}`, verb: "生成图片", live: "正在生成图片", target: "painter"},
		{name: "分类中", tool: "classify", input: `{"model":"judge","questions":{"a":{},"b":{}}}`, verb: "分类判断", live: "正在分类", target: "judge · 2 个问题"},
		{name: "分类失败", tool: "classify", input: `{}`, details: `{"subject":{"model":"judge","stopReason":"aborted","count":1}}`, verb: "未完成分类", live: "正在分类", target: "judge · 1 个问题", failed: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := describeTool(&ToolCallEntry{ToolName: c.tool, Verb: c.tool, Input: json.RawMessage(c.input), Details: json.RawMessage(c.details)})
			if got.Verb != c.verb || got.LiveVerb != c.live || got.Target != c.target || got.IsError != c.failed {
				t.Fatalf("got %q %q %q error=%v", got.Verb, got.LiveVerb, got.Target, got.IsError)
			}
			if !slices.Equal(got.ImageFiles, c.files) || got.ImageTotal() != len(c.files) {
				t.Fatalf("files = %v", got.ImageFiles)
			}
		})
	}
	if _, ok := ModelToolOf(&ToolCallEntry{ToolName: "read"}); ok {
		t.Fatal("read is not a model tool")
	}
}

func TestModelToolInputText(t *testing.T) {
	for tool, want := range map[string]string{"generate_images": "灯塔", "classify": `{"prompt":" 灯塔 "}`, "model_list": ""} {
		if got := ModelToolInputText(&ToolCallEntry{ToolName: tool, Input: json.RawMessage(`{"prompt":" 灯塔 "}`)}); got != want {
			t.Fatalf("%s = %q", tool, got)
		}
	}
}
