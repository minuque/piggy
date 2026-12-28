package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestAllIndexedFileIconsParse(t *testing.T) {
	idx := fileIconIdx()
	seen := map[string]bool{"default": true}
	for _, tok := range idx.Names {
		seen[tok] = true
	}
	for _, tok := range idx.Extensions {
		seen[tok] = true
	}
	for tok := range seen {
		data, err := fileIconFS.ReadFile("fileicons/" + tok + ".svg")
		if err != nil {
			t.Errorf("missing svg for token %q: %v", tok, err)
			continue
		}
		if _, ok := lookupFileIcon("a." + tok); !ok && len(data) == 0 {
			t.Errorf("empty svg for token %q", tok)
		}
	}
}

func TestFileIconRouting(t *testing.T) {
	cases := []struct {
		name string
		tok  string
	}{
		{"package.json", "npm"},
		{".npmrc", "npm"},
		{"go.mod", "go"},
		{"go.sum", "go"},
		{"Cargo.toml", "rust"},
		{"Dockerfile.prod", "docker"},
		{"compose.prod.yml", "docker"},
		{".env.local", "text"},
		{"requirements-dev.txt", "python"},
		{"Makefile", "bash"},
		{"README.md", "markdown"},
		{"config.toml", "yml"},
		{"main.go", "go"},
		{"app.tsx", "react"},
		{"unknown.xyz", "default"},
	}
	for _, c := range cases {
		if got := fileIconToken(c.name); got != c.tok {
			t.Errorf("%s: token = %q, want %q", c.name, got, c.tok)
		}
		if FileIconSVG(c.name) == nil {
			t.Errorf("%s: nil svg", c.name)
		}
	}
	if FileIconSVG(`src\web\go.mod`) != FileIconSVG("go.mod") {
		t.Error("Windows separators should resolve the base name")
	}
}

func TestFileIconColorsDarkerOnLight(t *testing.T) {
	light := BuildTheme(SchemeFor(false, ""))
	dark := BuildTheme(SchemeFor(true, ""))
	brightness := func(c s.Color) int { return 2126*int(c.R) + 7152*int(c.G) + 722*int(c.B) }
	for tok, pair := range fileIconIdx().Colors {
		col := fileIconColor(pair)
		l, d := light.Resolve(col), dark.Resolve(col)
		if brightness(l) >= brightness(d) {
			t.Errorf("token %s: light %v should be darker than dark %v", tok, l, d)
		}
	}
}
