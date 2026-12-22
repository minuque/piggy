package nativeui

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const nativeUIPkgPrefix = "github.com/minuque/piggy/apps/desktop/nativeui"

var nativeUILayers = map[string]int{
	"gateway":             1,
	"theme":               1,
	"kit":                 2,
	"session":             2,
	"sessiontree":         3,
	"sidebar":             3,
	"transcript":          3,
	"composer":            3,
	"contextview":         3,
	"board":               3,
	"settings":            3,
	"settings/shared":     3,
	"settings/providers":  3,
	"settings/mcp":        3,
	"settings/extensions": 3,
	"settings/app":        3,
	"onboarding":          3,
	"workspace":           3,
	"terminalpanel":       3,
	"browserpanel":        3,
	"changelog":           3,
	"header":              3,
	"notices":             3,
	"splash":              3,
	"telemetry":           3,
	"":                    4,
}

func settingsPeerAllowed(dir, rel string) bool {
	if dir == "settings" {
		return strings.HasPrefix(rel, "settings/")
	}
	switch dir {
	case "settings/providers", "settings/mcp", "settings/extensions", "settings/app":
		return rel == "settings/shared"
	}
	return false
}

func nativeUILayer(dir string) (int, bool) {
	if layer, ok := nativeUILayers[dir]; ok {
		return layer, true
	}
	return 0, false
}

func TestNativeUILayerBoundaries(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		dir := filepath.ToSlash(filepath.Dir(path))
		if dir == "." {
			dir = ""
		}
		srcLayer, known := nativeUILayer(dir)
		if !known {
			t.Errorf("unregistered nativeui package directory %q: register it in nativeUILayers", dir)
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Errorf("parse %s: %v", path, parseErr)
			return nil
		}
		for _, imp := range file.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			if srcLayer <= 2 && dir != "theme" && dir != "kit" && strings.HasPrefix(importPath, "github.com/egoist/mygo") {
				t.Errorf("%s (layer %d) must not import mygo UI package %s", path, srcLayer, importPath)
			}
			if dir == "kit" && importPath == nativeUIPkgPrefix+"/gateway" {
				t.Errorf("%s (layer %d) must not import gateway", path, srcLayer)
			}
			if !strings.HasPrefix(importPath, nativeUIPkgPrefix) {
				continue
			}
			rel := strings.TrimPrefix(importPath, nativeUIPkgPrefix)
			rel = strings.TrimPrefix(rel, "/")
			dstLayer, ok := nativeUILayer(rel)
			if !ok {
				t.Errorf("%s imports unregistered nativeui package %q", path, rel)
				continue
			}
			if dstLayer > srcLayer {
				t.Errorf("%s (layer %d) cannot import upper layer %q (layer %d)", path, srcLayer, rel, dstLayer)
			}
			allowedEdge := settingsPeerAllowed(dir, rel)
			if dstLayer == srcLayer && rel != dir && !allowedEdge {
				t.Errorf("%s (layer %d, %q) cannot import peer package %q", path, srcLayer, dir, rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}
