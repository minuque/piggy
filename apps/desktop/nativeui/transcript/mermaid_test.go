package transcript

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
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
	root((Pig))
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
			doc, err := renderMermaidSVG(tc.src, "", "")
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
			iw, ih := int(w), int(h)
			lightImg := doc.WithDark(false).Image(iw, ih, color.Black)
			darkImg := doc.WithDark(true).Image(iw, ih, color.White)
			diff := 0
			for y := 0; y < ih; y += 3 {
				for x := 0; x < iw; x += 3 {
					if lightImg.RGBAAt(x, y) != darkImg.RGBAAt(x, y) {
						diff++
					}
				}
			}
			if diff == 0 {
				t.Errorf("render %s produced identical pixels for light and dark themes", tc.name)
			}
		})
	}
}

func TestAdaptMermaidSVGExpandsColorMixAndRadius(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80" style="--_bg:var(--pele-bg,#fff);--_a:var(--pele-surface-alt,#e6e6e6)">` +
		`<rect x="0" y="0" width="120" height="80" fill="color-mix(in srgb,var(--_a) 50%,var(--_bg))" style="rx:var(--_r)"/>` +
		`<rect x="10" y="10" width="40" height="20" style="rx:var(--_r);fill:var(--_bg)"/></svg>`
	adapted := adaptMermaidSVG(raw)
	if strings.Contains(adapted, "color-mix(") {
		t.Fatalf("expected color-mix to be expanded, got: %s", adapted)
	}
	if strings.Contains(adapted, "rx:var(--_r)") {
		t.Fatalf("expected rx:var(--_r) to be converted to rx attribute, got: %s", adapted)
	}
	doc, err := ui.ParseSVG([]byte(adapted))
	if err != nil {
		t.Fatalf("ParseSVG failed: %v", err)
	}
	if unsup := doc.Unsupported(); len(unsup) > 0 {
		t.Fatalf("unexpected unsupported SVG features: %v", unsup)
	}
	light := doc.WithDark(false).Image(120, 80, color.Black)
	dark := doc.WithDark(true).Image(120, 80, color.White)
	lc := light.RGBAAt(60, 40)
	dc := dark.RGBAAt(60, 40)
	if lc == (color.RGBA{0, 0, 0, 255}) || lc.A == 0 {
		t.Fatalf("light subgraph fill fell back to invalid color %v", lc)
	}
	if dc == (color.RGBA{0, 0, 0, 255}) || dc.A == 0 {
		t.Fatalf("dark subgraph fill fell back to invalid color %v", dc)
	}
	if lc == dc {
		t.Fatalf("expected distinct light and dark subgraph fills, both were %v", lc)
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
	if len(st.mermaidCache) != 0 {
		t.Fatalf("open streaming fence should not invoke pele render yet, cache=%d", len(st.mermaidCache))
	}

	text.Set("```mermaid\nflowchart LR\n  A[开始] --> B[结束]\n```\n")
	done.Set(true)
	tt.Advance(time.Second)

	if len(st.mermaidCache) != 1 {
		t.Fatalf("closed mermaid fence should render and cache once, cache=%d", len(st.mermaidCache))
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
