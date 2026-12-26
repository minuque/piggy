package kit

import (
	"errors"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestIsMermaidLanguage(t *testing.T) {
	for _, lang := range []string{"mermaid", "MMD", "flowchart", "sequenceDiagram", " stateDiagram-v2 "} {
		if !IsMermaidLanguage(lang) {
			t.Errorf("expected %q to be recognized as mermaid", lang)
		}
	}
	for _, lang := range []string{"", "go", "typescript", "json", "svg"} {
		if IsMermaidLanguage(lang) {
			t.Errorf("expected %q not to be recognized as mermaid", lang)
		}
	}
}

func TestNormalizeMermaidSource(t *testing.T) {
	got := NormalizeMermaidSource("stateDiagram", "[*] --> Ready\nReady --> Done")
	if !strings.HasPrefix(got, "stateDiagram-v2\n") {
		t.Fatalf("expected stateDiagram-v2 header, got %q", got)
	}
	already := "flowchart LR\n  A --> B"
	if norm := NormalizeMermaidSource("flowchart", already); norm != already {
		t.Fatalf("expected supported source unchanged, got %q", norm)
	}
}

func TestRenderMermaidSVGAndCache(t *testing.T) {
	if doc, err := RenderMermaidSVG("mermaid", "   \n  ", "monospace"); doc != nil || err != nil {
		t.Fatalf("expected nil,nil for empty source, got doc=%v err=%v", doc, err)
	}
	doc, err := RenderMermaidSVG("mermaid", "flowchart LR\n  A[Start] --> B[End]", "monospace")
	if err != nil || doc == nil {
		t.Fatalf("expected valid svg, got doc=%v err=%v", doc, err)
	}
	w, h := doc.Size()
	if w <= 0 || h <= 0 {
		t.Fatalf("expected positive svg size, got %vx%v", w, h)
	}

	cache := NewMermaidCache(2)
	s1, err := cache.Render("mermaid", "flowchart LR\n  A --> B", "monospace", 14)
	if err != nil || s1 == nil {
		t.Fatalf("cache render 1 failed: %v", err)
	}
	s2, err := cache.Render("mermaid", "flowchart LR\n  A --> B", "monospace", 14)
	if err != nil || s2 != s1 {
		t.Fatalf("expected cached svg pointer match")
	}
	if cache.Len() != 1 {
		t.Fatalf("expected cache len 1, got %d", cache.Len())
	}
	_, _ = cache.Render("mermaid", "flowchart LR\n  B --> C", "monospace", 14)
	_, _ = cache.Render("mermaid", "flowchart LR\n  C --> D", "monospace", 14)
	if cache.Len() != 1 {
		t.Fatalf("expected cache eviction reset to 1, got %d", cache.Len())
	}
}

func TestFormatMermaidErrorAndAdaptSVG(t *testing.T) {
	badge, detail := FormatMermaidError(errors.New("boom"))
	if badge == "" || detail != "boom" {
		t.Fatalf("unexpected formatted error: badge=%q detail=%q", badge, detail)
	}
	raw := `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40"><rect style="rx:var(--_r);fill:color-mix(in srgb,var(--_a) 30%,var(--_bg))"/></svg>`
	adapted := AdaptMermaidSVG(raw)
	if strings.Contains(adapted, "color-mix(") {
		t.Fatalf("expected color-mix expanded, got %s", adapted)
	}
	if !strings.Contains(adapted, "--pele-bg:"+theme.Mermaid(theme.SchemeFor(false, "")).Bg) || !strings.Contains(adapted, "--pele-bg:"+theme.Mermaid(theme.SchemeFor(true, "")).Bg) {
		t.Fatalf("expected light and dark mermaid palettes, got %s", adapted)
	}
}
