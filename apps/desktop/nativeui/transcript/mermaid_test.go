package transcript

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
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
	adapted := kit.AdaptMermaidSVG(raw)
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

func TestTranscriptScrollbarDrag(t *testing.T) {
	slots := make([]*RowSlot, 40)
	for i := range slots {
		slots[i] = newRowSlot(session.TimelineRow{
			ID:   fmt.Sprintf("row-%d", i),
			Role: "user",
			Text: fmt.Sprintf("消息 #%d 内容用于验证滚动条拖动", i),
		})
	}
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.ActivePane().RowsSig.Set(slots)

	const bottomDock = float32(100)
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return bottomDock })
	}, 600, 400)

	tt.Frame()
	if st.ActivePane().listEl == nil || !st.ActivePane().listEl.AtEnd() {
		t.Fatalf("expected transcript list to start at end")
	}

	tt.MoveTo(ui.Point{X: 300, Y: 150})
	tt.Frame()

	thumbPoint := ui.Point{X: 594, Y: 390}
	tt.MoveTo(thumbPoint)
	tt.Press(thumbPoint, 0)
	tt.MoveTo(ui.Point{X: 594, Y: 10})
	tt.Release(ui.Point{X: 594, Y: 10})
	tt.Frame()

	firstAfterUp, _ := st.ActivePane().listEl.Visible()
	if st.ActivePane().listEl.AtEnd() || firstAfterUp != 0 {
		t.Fatalf("expected dragging scrollbar thumb to top to show row 0, got first=%d atEnd=%v", firstAfterUp, st.ActivePane().listEl.AtEnd())
	}

	tt.Wheel(ui.Point{X: 300, Y: 150}, 0, -120, false, 0)
	tt.Frame()

	dragStart := ui.Point{X: 594, Y: 12}
	tt.MoveTo(dragStart)
	tt.Press(dragStart, 0)
	tt.MoveTo(ui.Point{X: 594, Y: 399})
	tt.Release(ui.Point{X: 594, Y: 399})
	tt.Frame()

	if !st.ActivePane().listEl.AtEnd() {
		first, last := st.ActivePane().listEl.Visible()
		t.Fatalf("expected dragging scrollbar thumb downward after wheel-up to reach end, got visible=[%d,%d)", first, last)
	}
}

func TestMermaidFullscreenLightboxInteractions(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.OnEditMermaid = func(string) {}
	src := "```mermaid\nflowchart LR\n  A[Gateway] --> B[Usage] --> C[API] --> D[Panel] --> E[Store]\n```\n"
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() {
			ts.Apply(c)
		})
		markdown.View(src, &st.MDOpts)
		viewImageLightbox(ts, st)
	}, 900, 600)
	tt.Frame()

	if err := tt.Click("全屏预览"); err != nil {
		t.Fatalf("open mermaid fullscreen: %v", err)
	}
	tt.Advance(400 * time.Millisecond)

	if !st.LightboxOpen.Peek() {
		t.Fatalf("expected lightbox to open for mermaid diagram")
	}
	imgs := st.LightboxImages.Peek()
	if len(imgs) != 1 || !imgs[0].Diagram {
		t.Fatalf("expected diagram lightbox item, got %+v", imgs)
	}

	iw, ih := ui.ImageSize(imgs[0].Source)
	_, _, fitScale := computeFittedMediaSize(iw, ih, 900-128, 600-160, lightboxMaxFit(true))
	if clamped := clampDiagramZoom(99, fitScale); clamped*fitScale > 2.001 {
		t.Fatalf("diagram zoom exceeded 200%%: fit=%v clamped=%v", fitScale, clamped)
	}

	for range 10 {
		tt.KeyPress(ui.Shift, ui.KeyEqual)
	}
	tt.Advance(100 * time.Millisecond)
	joined := strings.Join(tt.Texts(), " ")
	if !strings.Contains(joined, "200%") {
		t.Fatalf("expected diagram zoom capped at 200%%, got texts=%v", tt.Texts())
	}

	tt.KeyPress(0, ui.KeyMinus)
	tt.Advance(100 * time.Millisecond)
	if strings.Contains(strings.Join(tt.Texts(), " "), "200%") {
		t.Fatalf("expected zoom out after pressing -, got texts=%v", tt.Texts())
	}

	tt.KeyPress(0, ui.Key0)
	tt.Advance(100 * time.Millisecond)
	expectedFit := fmt.Sprintf("%d%%", int(fitScale*100+0.5))
	if !strings.Contains(strings.Join(tt.Texts(), " "), expectedFit) {
		t.Logf("fit texts=%v (expected around %s)", tt.Texts(), expectedFit)
	}

	tt.Wheel(ui.Point{X: 300, Y: 260}, 0, 200, false, 0)
	tt.Advance(100 * time.Millisecond)

	tt.KeyPress(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	if st.LightboxOpen.Peek() {
		t.Fatalf("expected Esc to close diagram lightbox")
	}
}

func TestAdaptMermaidSVGUsesMermaidPaletteAndRadius4(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80" style="--_bg:var(--pele-bg,#fff);--_a:var(--pele-surface-alt,#e6e6e6)">` +
		`<rect x="10" y="10" width="40" height="20" style="rx:var(--_r);fill:var(--_bg)"/></svg>`
	adapted := kit.AdaptMermaidSVG(raw)
	if !strings.Contains(adapted, `rx="4"`) || !strings.Contains(adapted, `--pele-radius:4px;`) {
		t.Fatalf("expected radius 4 in adapted mermaid svg, got %s", adapted)
	}
	if !strings.Contains(adapted, "--pele-bg:"+theme.Mermaid(theme.SchemeFor(false, "")).Bg) || !strings.Contains(adapted, "--pele-surface:"+theme.Mermaid(theme.SchemeFor(false, "")).Bg) {
		t.Fatalf("expected light mermaid bg/surface, got %s", adapted)
	}
	if !strings.Contains(adapted, "--pele-bg:"+theme.Mermaid(theme.SchemeFor(true, "")).Bg) || !strings.Contains(adapted, "--pele-border:"+theme.Mermaid(theme.SchemeFor(true, "")).Border) {
		t.Fatalf("expected dark mermaid bg/border, got %s", adapted)
	}
}
