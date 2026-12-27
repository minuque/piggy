package transcript

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func TestRenderMermaidCommonDiagramsAndTheme(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "flowchart_with_subgraph_and_cjk",
			src: `flowchart LR
	subgraph 渲染链路
		A[用户提问] --> B{是否 Mermaid}
		B -->|是| C[Pele 生成 SVG]
		B -->|否| D[默认代码块]
	end`,
		},
		{
			name: "sequence",
			src: `sequenceDiagram
	participant U as 用户
	participant A as 助手
	U->>A: 发送需求
	A-->>U: 返回流程图`,
		},
		{
			name: "state",
			src: `stateDiagram-v2
	[*] --> Streaming
	Streaming --> Rendered: 围栏闭合
	Rendered --> Source: 切换源码`,
		},
		{
			name: "class",
			src: `classDiagram
	class State {
		+MDOpts Options
		+renderMermaid(code string)
	}`,
		},
		{
			name: "er",
			src: `erDiagram
	SESSION ||--o{ MESSAGE : contains`,
		},
		{
			name: "pie",
			src: `pie title 语言分布
	"Go" : 65
	"TypeScript" : 35`,
		},
		{
			name: "gantt",
			src: `gantt
	title 发布节奏
	dateFormat YYYY-MM-DD
	section 开发
	接入 Pele :a1, 2026-12-01, 2d
	验证测试 :after a1, 1d`,
		},
		{
			name: "gitgraph",
			src: `gitGraph
	commit id: "init"
	branch feat
	checkout feat
	commit id: "mermaid"
	checkout main
	merge feat`,
		},
		{
			name: "mindmap",
			src: `mindmap
	root((Piggy))
		桌面端
			mygo
			pele-go
		网关
			Node`,
		},
		{
			name: "timeline",
			src: `timeline
	title 演进路线
	2026-Q3 : 原生窗口
	2026-Q4 : Mermaid 图表`,
		},
		{
			name: "xychart",
			src: `xychart-beta
	title "帧耗时对比"
	x-axis [v1, v2, v3]
	y-axis "ms" 0 --> 20
	bar [14, 9, 6]`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := kit.RenderMermaidSourceSVG(tc.src, "monospace", 13)
			if err != nil {
				t.Fatalf("render %s failed: %v", tc.name, err)
			}
			w, h := doc.Size()
			if w <= 0 || h <= 0 {
				t.Fatalf("render %s returned invalid size %vx%v", tc.name, w, h)
			}
			if unsup := doc.Unsupported(); len(unsup) > 0 {
				t.Errorf("render %s has unsupported SVG features: %v", tc.name, unsup)
			}
		})
	}
}

func TestMarkdownMermaidStreamingToggleAndFallback(t *testing.T) {
	st := NewState(nil, nil)
	text := ui.NewSignal("```mermaid\nflowchart LR\n  A[开始] --> B[结束]\n")
	done := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		markdown.Stream(text, done, &st.MDOpts)
	}, 800, 600)

	tt.Advance(500 * time.Millisecond)
	if st.mermaidCache.Len() != 0 {
		t.Fatalf("open streaming fence should not invoke pele render yet, cache=%d", st.mermaidCache.Len())
	}

	text.Set("```mermaid\nflowchart LR\n  A[开始] --> B[结束]\n```\n")
	done.Set(true)
	tt.Advance(time.Second)

	if st.mermaidCache.Len() != 1 {
		t.Fatalf("closed mermaid fence should render and cache once, cache=%d", st.mermaidCache.Len())
	}
	if err := tt.Click("查看源码"); err != nil {
		t.Fatalf("toggle to source view: %v", err)
	}
	if err := tt.Click("查看图表"); err != nil {
		t.Fatalf("toggle back to diagram view: %v", err)
	}

	invalid := NewState(nil, nil)
	ttInvalid := ui.NewTester(func() {
		markdown.View("```mermaid\nthis is definitely not valid mermaid\n```\n", &invalid.MDOpts)
	}, 800, 600)
	ttInvalid.Frame()
	if err := ttInvalid.Click("查看源码"); err == nil {
		t.Fatalf("invalid mermaid should fall back to default code block without diagram toggle")
	}
}

func TestMarkdownMermaidDialectFences(t *testing.T) {
	src := "4. 状态图：TUI 模式切换\n\n" +
		"```statediagram\n" +
		"stateDiagram-v2\n" +
		"    state \"Default\" as DefaultMode\n" +
		"    [*] --> DefaultMode\n" +
		"    DefaultMode --> Compact: /ccstyle 选 compact\n" +
		"    Compact --> DefaultMode: /ccstyle 选 on\n" +
		"    DefaultMode --> Off: /ccstyle 选 off\n" +
		"    Compact --> Off: /ccstyle 选 off\n" +
		"    Off --> DefaultMode: /ccstyle 选 on\n" +
		"    DefaultMode --> Fullscreen: --tui-mode fullscreen\n" +
		"    Fullscreen --> DefaultMode: 退出全屏\n" +
		"```\n\n" +
		"5. 类图：渲染链路\n\n" +
		"```classdiagram\n" +
		"classDiagram\n" +
		"    class MarkdownEnhance {\n" +
		"        +protectFences(lines)\n" +
		"        +collectFence(lines, i)\n" +
		"        +framedSource(src, width)\n" +
		"    }\n" +
		"    class PiRenderer {\n" +
		"        +renderMermaid(src)\n" +
		"    }\n" +
		"    class GrokMermaid {\n" +
		"        +render(src)\n" +
		"        +sourceBox(src)\n" +
		"    }\n" +
		"    MarkdownEnhance --> PiRenderer : 标准 fence\n" +
		"    MarkdownEnhance --> GrokMermaid : 方言 fence\n" +
		"```\n\n" +
		"```statediagram\n" +
		"[*] --> Ready\n" +
		"Ready --> Done\n" +
		"```\n"

	st := NewState(nil, nil)
	tt := ui.NewTester(func() {
		markdown.View(src, &st.MDOpts)
	}, 900, 900)
	tt.Frame()

	if st.mermaidCache.Len() != 3 {
		t.Fatalf("expected all 3 dialect mermaid fences to render and cache, got %d", st.mermaidCache.Len())
	}
	for k, entry := range st.mermaidCache.Entries() {
		if entry.Err != nil || entry.SVG == nil {
			t.Fatalf("dialect fence failed to render: key=%q err=%v", k, entry.Err)
		}
		if unsup := entry.SVG.Unsupported(); len(unsup) > 0 {
			t.Fatalf("dialect fence produced unsupported SVG features %v", unsup)
		}
	}

	reserved := NewState(nil, nil)
	ttReserved := ui.NewTester(func() {
		markdown.View("```statediagram\nstateDiagram-v2\n    [*] --> Default\n```\n", &reserved.MDOpts)
	}, 800, 400)
	ttReserved.Frame()
	if !strings.Contains(strings.Join(ttReserved.Texts(), " "), "语法错误 · 第 2 行") {
		t.Fatalf("expected syntax error badge for reserved state keyword, got texts=%v", ttReserved.Texts())
	}
}

func TestDiagramZoomIsCappedAtDoubleSize(t *testing.T) {
	for _, fit := range []float32{0.25, 1, 1.6} {
		if got := clampDiagramZoom(99, fit) * fit; got > 2.001 {
			t.Errorf("fit %v: zoom reached %v", fit, got)
		}
	}
}
