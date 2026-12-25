package extensions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var reMermaidBlock = regexp.MustCompile("(?s)```mermaid\\s*\\n(.*?)\\n```")

func TestBuiltinExtensionAssetsRenderInNativeEngine(t *testing.T) {
	extRoot := filepath.Join("..", "..", "..", "..", "..", "packages", "extensions", "src")
	entries, err := os.ReadDir(extRoot)
	if err != nil {
		t.Fatalf("read extensions src: %v", err)
	}

	checked := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		dir := filepath.Join(extRoot, name)
		checked++

		svgBytes, err := os.ReadFile(filepath.Join(dir, "diagram.svg"))
		if err != nil {
			t.Fatalf("%s: read diagram.svg: %v", name, err)
		}
		parsedSVG, err := ui.ParseSVG(svgBytes)
		if err != nil {
			t.Fatalf("%s: ui.ParseSVG(diagram.svg) failed: %v", name, err)
		}
		if unsup := parsedSVG.Unsupported(); len(unsup) > 0 {
			t.Errorf("%s: diagram.svg has unsupported SVG features in mygo: %v", name, unsup)
		}

		rawOverview, err := os.ReadFile(filepath.Join(dir, "overview.json"))
		if err != nil {
			t.Fatalf("%s: read overview.json: %v", name, err)
		}
		var doc struct {
			Architecture struct {
				Mermaid map[string]string `json:"mermaid"`
			} `json:"architecture"`
		}
		if err := json.Unmarshal(rawOverview, &doc); err != nil {
			t.Fatalf("%s: parse overview.json: %v", name, err)
		}
		for _, lang := range []string{"zh", "en"} {
			src := strings.TrimSpace(doc.Architecture.Mermaid[lang])
			if src == "" {
				t.Errorf("%s: missing architecture.mermaid.%s", name, lang)
				continue
			}
			mSVG, err := kit.RenderMermaidSVG("mermaid", src, theme.DefaultUIFont)
			if err != nil || mSVG == nil {
				t.Errorf("%s: overview.json architecture.mermaid.%s failed to render: %v", name, lang, err)
			}
		}

		for _, mdFile := range []string{"README.md", "README.en.md"} {
			mdBytes, err := os.ReadFile(filepath.Join(dir, mdFile))
			if err != nil {
				t.Fatalf("%s: read %s: %v", name, mdFile, err)
			}
			matches := reMermaidBlock.FindAllStringSubmatch(string(mdBytes), -1)
			for i, m := range matches {
				mSVG, err := kit.RenderMermaidSVG("mermaid", m[1], theme.DefaultUIFont)
				if err != nil || mSVG == nil {
					t.Errorf("%s/%s mermaid block #%d failed to render: %v", name, mdFile, i+1, err)
				}
			}
		}
	}

	if checked < 11 {
		t.Fatalf("expected at least 11 builtin extensions, got %d", checked)
	}
}

func TestCleanReadmeForOverviewStripsInlinedDataImage(t *testing.T) {
	item := gateway.ExtensionItem{Name: "ask", DisplayName: "提问"}
	raw := "# 提问\n\n一句话简介。\n\n![提问](data:image/svg+xml;base64,PHN2Zz48L3N2Zz4=)\n\n## 正文\n\n<details>\n<summary>工具</summary>\n内容\n</details>\n"
	got := cleanReadmeForOverview(item, raw)
	if strings.Contains(got, "data:image/svg+xml") {
		t.Errorf("expected inlined diagram data URL to be stripped, got:\n%s", got)
	}
	if !strings.Contains(got, "## 正文") || !strings.Contains(got, "<details>") {
		t.Errorf("expected body and details to remain, got:\n%s", got)
	}
}

func TestViewExtOverviewRenderAndSwitchMode(t *testing.T) {
	ts := theme.NewThemeState()
	eui := newExtensionsUIState()
	item := gateway.ExtensionItem{Path: "builtin:auto-rename", Name: "auto-rename", DisplayName: "自动重命名会话", Enabled: true, Loaded: true}
	detail := &gateway.ExtensionDetailPayload{
		Readme: "# 自动重命名会话\n\n首轮对话自动命名。\n\n![自动重命名会话](./diagram.svg)\n\n## 正文\n\n<details>\n<summary>命令与扩展设置速查</summary>\n\n| 列 |\n| --- |\n| 值 |\n\n</details>\n",
		Loaded: true,
		Overview: &gateway.ExtensionOverview{
			Summary: "首轮对话自动命名。",
			Interactive: &gateway.ExtensionOverviewInteractive{
				Kind: "walkthrough",
				Steps: []gateway.ExtensionOverviewStep{
					{
						ID:          "s1",
						Label:       "1. 结束后起名",
						Title:       "标题",
						Description: "说明",
						Preview: &gateway.ExtensionOverviewPreview{
							Kind:   "chat",
							Header: "预览",
							Lines:  []gateway.ExtensionOverviewPreviewLine{{Text: "行 1"}},
						},
					},
				},
				Sandbox: &gateway.ExtensionOverviewSandbox{
					Kind:   "actions",
					Prompt: "试试看",
					Options: []gateway.ExtensionOverviewSandboxOption{
						{ID: "a1", Label: "动作 1", ResultTitle: "结果", ResultText: "成功", ResultTone: "success"},
					},
				},
			},
			Architecture: &gateway.ExtensionOverviewArchitecture{
				Title:   "架构图",
				Caption: "说明",
				Mermaid: "flowchart LR\n  A[Start] --> B[End]",
			},
			Highlights: []gateway.ExtensionOverviewHighlight{
				{Kicker: "快", Title: "自动起名", Description: "不覆盖手动标题"},
			},
		},
	}

	tt := ui.NewTester(func() {
		ui.Column().Style().Children(func() {
			viewExtOverview(ts, eui, item, detail)
		})
	}, 900, 700)
	tt.Frame()
	eui.OverviewUI.SandboxActionID.Set("a1")
	tt.Frame()
	eui.OverviewUI.Mode.Set(1)
	tt.Frame()
	eui.OverviewUI.ArchZoomOpen.Set(true)
	tt.Frame()
	eui.OverviewUI.ArchZoomOpen.Set(false)
	tt.Frame()

	euiFlow := newExtensionsUIState()
	flowDetail := &gateway.ExtensionDetailPayload{
		Readme: "# Piggy\n\n调度器。\n",
		Loaded: true,
		Overview: &gateway.ExtensionOverview{
			Summary: "调度器",
			Interactive: &gateway.ExtensionOverviewInteractive{
				Kind: "flow",
				Nodes: []gateway.ExtensionOverviewNode{
					{ID: "a", Col: 0, Row: 0, Title: "A", Detail: "A detail", Tone: "accent"},
					{ID: "b", Col: 1, Row: 0, Title: "B", Detail: "B detail", Tone: "success"},
				},
				Edges: []gateway.ExtensionOverviewEdge{
					{From: "a", To: "b", Label: "send"},
					{From: "b", To: "a", Label: "reply", Dashed: true},
				},
				Steps: []gateway.ExtensionOverviewStep{
					{ID: "s1", Label: "1", Title: "T", Description: "D", ActiveNodes: []string{"a", "b"}},
				},
			},
		},
	}
	ttFlow := ui.NewTester(func() {
		ui.Column().Style().Children(func() {
			viewExtOverview(ts, euiFlow, gateway.ExtensionItem{Path: "builtin:dispatcher", Name: "dispatcher"}, flowDetail)
		})
	}, 900, 700)
	ttFlow.Frame()
	euiFlow.OverviewUI.SelectedNode.Set("a")
	ttFlow.Frame()

	var opened string
	ttHeader := ui.NewTester(func() {
		ui.Column().Style().Children(func() {
			viewExtDetailHeader(ts, item, true, "", `G:\AICode\piggy\packages\extensions\dist\model-tools\index.js`, func(p string) {
				opened = p
			})
		})
	}, 800, 120)
	ttHeader.Frame()
	ttHeader.Click(`G:\AICode\piggy\packages\extensions\dist\model-tools\index.js`)
	if opened == "" {
		t.Fatalf("expected clicking path ghost link to call openPath")
	}
}
