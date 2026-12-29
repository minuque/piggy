package gateway

import (
	"encoding/json"
	"testing"
)

func TestPiggyUICardArtifactsUnmarshal(t *testing.T) {
	raw := `{
		"version": 1,
		"kind": "diff_summary",
		"title": "本轮改动",
		"files": [{"path": "apps/desktop/main.go", "add": 12, "del": 3}],
		"artifacts": [
			{"kind": "file", "label": "设计文档", "target": "docs/design.md"},
			{"kind": "image", "label": "预览截图", "target": "/tmp/shot.png"},
			{"kind": "board", "label": "流程图", "target": "board"}
		]
	}`
	var card PiggyUICard
	if err := json.Unmarshal([]byte(raw), &card); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if card.Kind != "diff_summary" || len(card.Files) != 1 || len(card.Artifacts) != 3 {
		t.Fatalf("unexpected card: %+v", card)
	}
	want := []PiggyUITurnArtifact{
		{Kind: "file", Label: "设计文档", Target: "docs/design.md"},
		{Kind: "image", Label: "预览截图", Target: "/tmp/shot.png"},
		{Kind: "board", Label: "流程图", Target: "board"},
	}
	for i, w := range want {
		if card.Artifacts[i] != w {
			t.Fatalf("artifact[%d] = %+v, want %+v", i, card.Artifacts[i], w)
		}
	}
}
