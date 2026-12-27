package extensions

import (
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestSplitReadmeDetails(t *testing.T) {
	md := strings.Join([]string{
		"## 能力",
		"",
		"普通段落。",
		"",
		"<details>",
		"<summary><b>工具参考</b></summary>",
		"",
		"- `foo`: 说明",
		"",
		"</details>",
		"",
		"```html",
		"<details>",
		"<summary>示例</summary>",
		"</details>",
		"```",
		"",
		"<details>",
		"<summary>高级用法</summary>",
		"第二段折叠内容",
		"</details>",
	}, "\n")

	segs := splitReadmeDetails(md)
	if len(segs) != 4 {
		t.Fatalf("expected 4 segments, got %d: %+v", len(segs), segs)
	}
	if segs[0].isDetails || !strings.Contains(segs[0].body, "普通段落") {
		t.Fatalf("unexpected seg[0]: %+v", segs[0])
	}
	if !segs[1].isDetails || segs[1].summary != "工具参考" || !strings.Contains(segs[1].body, "`foo`") {
		t.Fatalf("unexpected seg[1]: %+v", segs[1])
	}
	if segs[2].isDetails || !strings.Contains(segs[2].body, "```html") {
		t.Fatalf("expected fenced code block kept as plain segment, got %+v", segs[2])
	}
	if !segs[3].isDetails || segs[3].summary != "高级用法" || segs[3].body != "第二段折叠内容" {
		t.Fatalf("unexpected seg[3]: %+v", segs[3])
	}
}

func TestSplitReadmeDetailsEmptySummaryAndUnclosed(t *testing.T) {
	segs := splitReadmeDetails("<details>\n内容\n</details>\n\n<details>\n未闭合")
	if len(segs) != 2 {
		t.Fatalf("expected 2 segments, got %d: %+v", len(segs), segs)
	}
	if !segs[0].isDetails || segs[0].summary != "" || segs[0].body != "内容" {
		t.Fatalf("unexpected seg[0]: %+v", segs[0])
	}
	if segs[1].isDetails || !strings.Contains(segs[1].body, "未闭合") {
		t.Fatalf("expected unclosed details kept plain, got %+v", segs[1])
	}
}

func TestCleanReadmeForOverview(t *testing.T) {
	item := gateway.ExtensionItem{Name: "ask", DisplayName: "提问板"}
	raw := "# 提问板\n\n这是首段重复简介，会被 Overview 顶栏替代。\n\n![架构图](./diagram.svg)\n\n## 使用场景\n\n保留这段正文。\n\n<details>\n<summary>工具列表</summary>\n\n- `ask_user_question`\n\n</details>\n"
	got := cleanReadmeForOverview(item, raw)
	if strings.Contains(got, "首段重复简介") {
		t.Fatalf("expected leading intro removed, got %q", got)
	}
	if strings.Contains(got, "./diagram.svg") {
		t.Fatalf("expected static diagram image removed, got %q", got)
	}
	if !strings.HasPrefix(got, "## 使用场景") {
		t.Fatalf("expected remaining readme to start with ## 使用场景, got %q", got)
	}
	if !strings.Contains(got, "<details>") {
		t.Fatalf("expected <details> block preserved, got %q", got)
	}

	inlined := cleanReadmeForOverview(item, "# 提问板\n\n![提问](data:image/svg+xml;base64,PHN2Zz48L3N2Zz4=)\n\n## 正文")
	if inlined != "## 正文" {
		t.Fatalf("expected inlined diagram data URL to be stripped, got %q", inlined)
	}

	otherTitle := "# Custom Heading\n\n![flow](./flow.png)\n\nIntro paragraph.\n\n## Details\n\nKept."
	gotOther := cleanReadmeForOverview(item, otherTitle)
	if !strings.HasPrefix(gotOther, "## Details") {
		t.Fatalf("expected cleaned readme to start with ## Details, got %q", gotOther)
	}
}
