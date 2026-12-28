package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokenGalleryListsEveryThemeToken(t *testing.T) {
	listed := map[string]bool{}
	for _, group := range colorTokens {
		for _, tk := range group.tokens {
			listed[tk.name] = true
		}
	}
	for _, list := range [][]string{names(textTokens), names(weightTokens), names(trackingTokens), names(lineHeightTokens), names(radiusTokens), names(shadowTokens), names(spaceTokens), names(controlTokens), names(iconTokens), names(motionTokens)} {
		for _, name := range list {
			listed[name] = true
		}
	}
	for _, file := range []string{"palette.go", "tokens.go", "glass.go", "raised.go"} {
		parsed, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "..", "nativeui", "theme", file), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || (gen.Tok != token.VAR && gen.Tok != token.CONST) {
				continue
			}
			for _, spec := range gen.Specs {
				for _, name := range spec.(*ast.ValueSpec).Names {
					if name.IsExported() && !strings.HasSuffix(name.Name, "Hex") && !listed[name.Name] {
						t.Errorf("theme/%s: %s is missing from token_gallery.go", file, name.Name)
					}
				}
			}
		}
	}
}

func TestTokenGalleryHasNoDuplicateTokens(t *testing.T) {
	seen := map[string]string{}
	check := func(group, name string) {
		if prev, dup := seen[name]; dup {
			t.Errorf("duplicate token %q in %s (already registered in %s)", name, group, prev)
			return
		}
		seen[name] = group
	}
	for _, group := range colorTokens {
		for _, tk := range group.tokens {
			check("colorTokens/"+group.title, tk.name)
		}
	}
	lists := []struct {
		group string
		items []string
	}{
		{"textTokens", names(textTokens)},
		{"weightTokens", names(weightTokens)},
		{"trackingTokens", names(trackingTokens)},
		{"lineHeightTokens", names(lineHeightTokens)},
		{"radiusTokens", names(radiusTokens)},
		{"shadowTokens", names(shadowTokens)},
		{"spaceTokens", names(spaceTokens)},
		{"controlTokens", names(controlTokens)},
		{"iconTokens", names(iconTokens)},
		{"motionTokens", names(motionTokens)},
	}
	for _, list := range lists {
		for _, name := range list.items {
			check(list.group, name)
		}
	}
}

func names[T any](tokens []themeToken[T]) []string {
	out := make([]string, len(tokens))
	for i, tk := range tokens {
		out[i] = tk.name
	}
	return out
}
