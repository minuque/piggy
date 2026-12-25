package contextview

import (
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestContextFreedPrefersMeasuredDiff(t *testing.T) {
	u := &gateway.ContextUsageEstimate{
		Used:           20_000,
		LastCompaction: &gateway.ContextCompaction{TokensBefore: 500_000},
		Previous: &gateway.ContextPrevious{
			Reasons: []string{"compaction"},
			Delta:   gateway.ContextUsageSegments{Conversation: -470_000, ToolResults: -12_000, Summary: 6_000},
		},
	}
	if got := contextFreed(u); got != 476_000 {
		t.Fatalf("freed = %d, want 476000", got)
	}

	u.Previous = nil
	if got := contextFreed(u); got != 480_000 {
		t.Fatalf("freed without measured diff = %d, want 480000", got)
	}

	u.LastCompaction.TokensBefore = 10_000
	if got := contextFreed(u); got != 0 {
		t.Fatalf("freed = %d, want 0", got)
	}
}

func TestContextDeltaKeepsPartsWithoutPrevious(t *testing.T) {
	for _, u := range []*gateway.ContextUsageEstimate{nil, {}} {
		for _, g := range contextGroups(nil) {
			d := contextDelta(u, g.key)
			if len(d.parts) != len(g.parts) || d.tokens() != 0 {
				t.Fatalf("%s: delta = %+v", g.key, d)
			}
		}
	}
}

func TestPreviewMarkdownStripsMemoryAndSkillXML(t *testing.T) {
	mem := gateway.ContextPreviewItem{
		Bucket:  "memory",
		Kind:    "file",
		Label:   "G:/repo/AGENTS.md",
		Content: "<project_instructions path=\"G:/repo/AGENTS.md\">\n# Rules\n- Keep clean\n</project_instructions>",
	}
	if got := previewMarkdown(mem); got != "# Rules\n- Keep clean" {
		t.Fatalf("memory markdown = %q", got)
	}
	if got := previewTitle(mem); got != "AGENTS.md" {
		t.Fatalf("memory title = %q", got)
	}

	sk := gateway.ContextPreviewItem{
		Bucket:  "skills",
		Kind:    "skill",
		Label:   "show-me",
		Content: "<skill>\n<name>show-me</name>\n<description>Explain visually</description>\n<location>/skills/show-me/SKILL.md</location>\n</skill>",
	}
	md := previewMarkdown(sk)
	if !strings.Contains(md, "### show-me") || !strings.Contains(md, "Explain visually") || !strings.Contains(md, "/skills/show-me/SKILL.md") {
		t.Fatalf("skill markdown = %q", md)
	}
}

func TestPreviewRowsAllTabAndSearch(t *testing.T) {
	p := &gateway.ContextUsagePreview{
		Items: []gateway.ContextPreviewItem{
			{Bucket: "tools", Kind: "tool", Label: "read", Source: "builtin", Tokens: 200, Content: "{}"},
			{Bucket: "tools", Kind: "tool", Label: "ask_user", Source: "piggy", Tokens: 500, Content: "{}"},
			{Bucket: "mcpTools", Kind: "onDemand", Label: "mcp__docs", Tokens: 0, Content: "- mcp__docs__a\n- mcp__docs__b"},
		},
	}
	all := previewRows(newPreviewIndex(p), previewTabAll, previewBySize, "")
	if len(all) != 3 || all[0].item.Label != "ask_user" || !all[0].showDot {
		t.Fatalf("all by size = %+v", all)
	}
	filtered := previewRows(newPreviewIndex(p), previewTabAll, previewInOrder, "piggy")
	if len(filtered) != 1 || filtered[0].item.Label != "ask_user" {
		t.Fatalf("filtered by source = %+v", filtered)
	}
}

func TestPreviewMarkdownFormatsSectionsAndToolCalls(t *testing.T) {
	sec := gateway.ContextPreviewItem{
		Bucket:  "skills",
		Kind:    "section",
		Label:   "skills",
		Content: "<skills>\nUse the read tool.\n\n<available_skills>\n\n</available_skills>\n</skills>",
	}
	if got := previewMarkdown(sec); got != "Use the read tool." {
		t.Fatalf("skills section markdown = %q", got)
	}

	cwd := gateway.ContextPreviewItem{
		Bucket:  "systemPrompt",
		Kind:    "section",
		Label:   "cwd",
		Content: "<cwd>\nG:/AICode/piggy\n</cwd>",
	}
	if got := previewMarkdown(cwd); got != "`G:/AICode/piggy`" {
		t.Fatalf("cwd markdown = %q", got)
	}

	call := gateway.ContextPreviewItem{
		Bucket:  "conversation",
		Kind:    "toolCall",
		Label:   "codemode",
		Content: `{"code":"const x = 1\nreturn x"}`,
	}
	md := previewMarkdown(call)
	if !strings.Contains(md, "```js\nconst x = 1\nreturn x\n```") {
		t.Fatalf("codemode call markdown = %q", md)
	}

	p := &gateway.ContextUsagePreview{
		Items: []gateway.ContextPreviewItem{
			sec,
			{Bucket: "skills", Kind: "skill", Label: "show-me", Tokens: 50, Content: "<skill><name>show-me</name></skill>"},
		},
	}
	ordered := previewRows(newPreviewIndex(p), "skills", previewInOrder, "")
	if len(ordered) != 2 || ordered[0].item.Kind != "skill" || ordered[1].item.Kind != "section" {
		t.Fatalf("skills order should put actual skills before preamble: %+v", ordered)
	}
}

func TestContextSessionStatsAndCacheHit(t *testing.T) {
	tps := 129
	u := &gateway.ContextUsageEstimate{
		Used:         364406,
		Window:       1_000_000,
		SessionStats: &gateway.ContextSessionStats{Turns: 9, Steps: 163, Tps: &tps},
		Tokens:       &gateway.ContextUsageTokens{Input: 702_709, Output: 100_537, CacheRead: 29_146_496, CacheWrite: 1_000_000, Total: 30_949_742, Cost: 0.25},
	}
	if got := contextSessionTPSLabel(u); got != "129 tok/s" {
		t.Fatalf("session TPS = %q", got)
	}
	if got := contextSessionCacheHit(u); got != "94.48%" {
		t.Fatalf("session cache hit = %q", got)
	}
	if got := contextTTFT(u.LastResponse); got != "—" {
		t.Fatalf("missing last response TTFT = %q", got)
	}
	if got := contextSummary(u); !strings.Contains(got, "129 tok/s") || !strings.Contains(got, "94.48%") {
		t.Fatalf("contextSummary = %q", got)
	}
}
