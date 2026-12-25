package main

import (
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func labUsage(used, window, reserve int, auto bool, last *gateway.ContextCompaction, seg gateway.ContextUsageSegments) *gateway.ContextUsageEstimate {
	seg.Idle = max(0, window-used)
	duration, ttft, tps := 9800, 1240, 86
	totalTokens := used/3 + used/20 + used*2 + used/8
	return &gateway.ContextUsageEstimate{
		Used: used, Window: window, ReserveTokens: reserve, AutoCompact: auto, LastCompaction: last,
		McpToolCount: 14,
		Counts: &gateway.ContextUsageCounts{
			SystemPrompt: 2, Memory: 2, Skills: 2, Tools: 6, McpActive: 2, McpOnDemand: 12, Messages: 8,
		},
		SessionStats: &gateway.ContextSessionStats{
			Turns: 3, Steps: 44, Tps: &tps,
		},
		LastResponse: &gateway.ContextResponse{
			Input: used / 80, Output: 724, CacheRead: used * 95 / 100, CacheWrite: used / 40,
			DurationMs: &duration, TtftMs: &ttft,
		},
		Tokens:   &gateway.ContextUsageTokens{Input: used / 3, Output: used / 20, CacheRead: used * 2, CacheWrite: used / 8, Total: totalTokens, Cost: float64(used) / 1e6 * 3},
		Segments: &seg,
	}
}

func contextNearSession() *labSession {
	return &labSession{
		meta: meta("s-ctx-near", "上下文接近压缩线", labCwdMain, 7),
		history: []gateway.TranscriptItem{
			userAt("cn-u1", ts(50), "把 gateway 的估算改成按上报值校准"),
			assistantAt("cn-a1", ts(51), text("已改为等比校准，分类之和与上报值一致。")),
		},
		usage: labUsage(165000, 200000, 16384, true, nil, gateway.ContextUsageSegments{
			SystemPrompt: 4100, Memory: 7100, Skills: 3000, Tools: 10600, McpTools: 16500,
			ToolResults: 73200, Conversation: 50500,
		}),
	}
}

func contextOverSession() *labSession {
	return &labSession{
		meta: meta("s-ctx-over", "超过自动压缩线", labCwdMain, 8),
		history: []gateway.TranscriptItem{
			userAt("co-u1", ts(52), "继续排查 MCP 工具加载"),
			systemAt("co-e1", ts(53), gateway.SystemEvent{Kind: "compaction", TokensBefore: 198000}),
			assistantAt("co-a1", ts(54), text("MCP 工具定义本身就占了一半窗口。")),
		},
		usage: labUsage(186900, 200000, 16384, true, nil,
			gateway.ContextUsageSegments{
				SystemPrompt: 3400, Memory: 40000, Skills: 2500, Tools: 9000, McpTools: 100000,
				ToolResults: 9000, Summary: 12000, Conversation: 11000,
			}),
	}
}

func contextAutoOffSession() *labSession {
	sess := &labSession{
		meta: meta("s-ctx-off", "自动压缩已关闭", labCwdMain, 9),
		history: []gateway.TranscriptItem{
			userAt("cf-u1", ts(55), "整理一下发布清单"),
			assistantAt("cf-a1", ts(56), text("发布清单已整理。")),
		},
		usage: labUsage(120000, 200000, 16384, false, nil,
			gateway.ContextUsageSegments{
				SystemPrompt: 3900, Memory: 6900, Skills: 2900, Tools: 10300, McpTools: 16000,
				ToolResults: 41000, Summary: 9000, Conversation: 30000,
			}),
	}
	sess.usage.LastResponse.TtftMs = nil
	return sess
}

func contextFreedSession() *labSession {
	usage := labUsage(76700, 1000000, 33000, true, &gateway.ContextCompaction{TokensBefore: 604100},
		gateway.ContextUsageSegments{
			SystemPrompt: 12300, Tools: 16000, Memory: 4600, McpTools: 21300, Skills: 8300,
			Summary: 9200, Conversation: 5000,
		})
	usage.Previous = &gateway.ContextPrevious{
		Used: 604100,
		Delta: gateway.ContextUsageSegments{
			ToolResults:  -380000,
			Conversation: -156600,
			Summary:      9200,
		},
		Reasons: []string{"compaction"},
	}
	return &labSession{
		meta: meta("s-ctx-freed", "刚压缩完上下文", labCwdMain, 10),
		history: []gateway.TranscriptItem{
			userAt("cd-u1", ts(57), "先压缩一下再继续"),
			systemAt("cd-e1", ts(58), gateway.SystemEvent{Kind: "compaction", TokensBefore: 604100}),
		},
		usage: usage,
	}
}

func labContextPreview() *gateway.ContextUsagePreview {
	return &gateway.ContextUsagePreview{
		Requests: []gateway.ContextPreviewRequest{{Tokens: 31000, Measured: true}, {Tokens: 4200, Measured: true}, {Tokens: 900, Measured: false}},
		Items: []gateway.ContextPreviewItem{
			{Bucket: "systemPrompt", Kind: "section", Label: "preamble", Source: "builtin", Tokens: 6200, Exact: true, Content: "You are a coding assistant running inside pi."},
			{Bucket: "memory", Kind: "file", Label: "G:/AICode/piggy/AGENTS.md", Subtitle: "AGENTS.md", Source: "project", SourceDetail: "G:/AICode/piggy/AGENTS.md", Tokens: 1800, Exact: true, Change: "changed", Before: "<project_instructions path=\"G:/AICode/piggy/AGENTS.md\">\n# AGENTS.md\n\n- 旧规则。\n</project_instructions>", Content: "<project_instructions path=\"G:/AICode/piggy/AGENTS.md\">\n# AGENTS.md\n\n- 改 UI 前读 `docs/DESIGN.md`。\n- 复用 `mygo/ui` 原生原语。\n</project_instructions>"},
			{Bucket: "skills", Kind: "skill", Label: "grill-me", Subtitle: "追问计划直到消除歧义", Source: "user", SourceDetail: "~/.agents/skills/grill-me/SKILL.md", Tokens: 2400, Content: "<skill>\n  <name>grill-me</name>\n  <description>追问计划直到消除歧义</description>\n  <location>~/.agents/skills/grill-me/SKILL.md</location>\n</skill>"},
			{Bucket: "tools", Kind: "tool", Label: "read", Subtitle: "Read a file from disk", Source: "builtin", SourceDetail: "builtin:read", Tokens: 9100, Exact: true, Content: "{\n  \"name\": \"read\",\n  \"description\": \"Read a file from disk\",\n  \"parameters\": {\"type\": \"object\", \"properties\": {\"path\": {\"type\": \"string\", \"description\": \"File path\"}}, \"required\": [\"path\"]}\n}"},
			{Bucket: "tools", Kind: "tool", Label: "ask_user_question", Subtitle: "向用户弹出问答板", Source: "piggy", SourceDetail: "@piggy/extensions/ask", Tokens: 1400, Content: "{\n  \"name\": \"ask_user_question\",\n  \"description\": \"向用户弹出问答板\"\n}"},
			{Bucket: "mcpTools", Kind: "tool", Label: "mcp__docs__search", Subtitle: "Search docs", SourceDetail: "MCP: mcp__docs", Tokens: 1200, Content: "{\n  \"name\": \"mcp__docs__search\",\n  \"description\": \"Search docs\"\n}"},
			{Bucket: "mcpTools", Kind: "onDemand", Label: "mcp__docs", SourceDetail: "MCP: mcp__docs", Content: "- mcp__docs__fetch\n- mcp__docs__list"},
			{Bucket: "conversation", Kind: "user", Tokens: 3200, Request: 1, Content: "修复上下文预览"},
			{Bucket: "conversation", Kind: "thinking", Tokens: 800, Request: 1, Content: "先看预览接口。"},
			{Bucket: "conversation", Kind: "toolCall", Label: "read", Subtitle: "packages/gateway/src/domains/session/context-usage.ts", Tokens: 120, Request: 1, Content: "{\n  \"path\": \"packages/gateway/src/domains/session/context-usage.ts\"\n}"},
			{Bucket: "toolResults", Kind: "toolResult", Label: "read", Subtitle: "packages/gateway/src/domains/session/context-usage.ts", Tokens: 3280, Request: 1, Content: strings.Repeat("const x = 1\n", 200), Omitted: 1200},
			{Bucket: "summary", Kind: "summary", Label: "compaction", Tokens: 900, Exact: true, Request: 2, Content: "### Goal\n\n- 让上下文用量各分类之和与模型上报的 used 一致。"},
		},
		Removed: []gateway.ContextPreviewItem{
			{Bucket: "skills", Kind: "skill", Label: "old-helper", Subtitle: "已移除的旧技能", Source: "user", SourceDetail: "~/.agents/skills/old-helper/SKILL.md", Tokens: 1100, Content: "<skill>\n  <name>old-helper</name>\n</skill>"},
			{Bucket: "toolResults", Kind: "toolResult", Label: "read", Subtitle: "apps/desktop/nativeui/legacy.go", Tokens: 6400, Request: 1, Content: "package legacy\n"},
		},
	}
}
