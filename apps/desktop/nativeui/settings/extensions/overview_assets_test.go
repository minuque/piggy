package extensions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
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
