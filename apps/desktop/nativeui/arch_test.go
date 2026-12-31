package nativeui

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const nativeUIPkgPrefix = "github.com/minuque/piggy/apps/desktop/nativeui"

var nativeUILayers = map[string]int{
	"gateway":              1,
	"theme":                1,
	"hairline":             1,
	"kit":                  2,
	"session":              2,
	"sessiontree":          3,
	"sidebar":              3,
	"transcript":           3,
	"transcript/genui":     3,
	"composer":             3,
	"contextview":          3,
	"board":                3,
	"settings":             3,
	"settings/shared":      3,
	"settings/providers":   3,
	"settings/mcp":         3,
	"settings/extensions":  3,
	"settings/app":         3,
	"settings/archive":     3,
	"onboarding":           3,
	"workspace":            3,
	"terminalpanel":        3,
	"browserpanel":         3,
	"boardpanel":           3,
	"boardpanel/boarddraw": 3,
	"boardpanel/boardedit": 3,
	"changelog":            3,
	"header":               3,
	"notices":              3,
	"splash":               3,
	"telemetry":            3,
	"usage":                3,
	"":                     4,
}

func settingsPeerAllowed(dir, rel string) bool {
	if dir == "settings" {
		return strings.HasPrefix(rel, "settings/")
	}
	switch dir {
	case "settings/providers", "settings/mcp", "settings/extensions", "settings/app", "settings/archive":
		return rel == "settings/shared"
	}
	return false
}

func transcriptPeerAllowed(dir, rel string) bool {
	return dir == "transcript" && rel == "transcript/genui"
}

func boardPeerAllowed(dir, rel string) bool {
	return dir == "boardpanel" && strings.HasPrefix(rel, "boardpanel/")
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
			allowedEdge := settingsPeerAllowed(dir, rel) || transcriptPeerAllowed(dir, rel) || boardPeerAllowed(dir, rel)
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

var rawTokenPatterns = map[string]*regexp.Regexp{
	"font size":      regexp.MustCompile(`\b(?:s|style)\.FontSize\(\d`),
	"font weight":    regexp.MustCompile(`\b(?:s|style)\.(?:(?:FontWeight|Weight)\(\d|(?:Thin|Light|Regular|Medium|Semibold|Bold|Black)\b)`),
	"letter spacing": regexp.MustCompile(`\b(?:s|style)\.LetterSpacing\(-?\d`),
	"line height":    regexp.MustCompile(`\b(?:s|style)\.LineHeight\(\d`),
	"radius":         regexp.MustCompile(`\b(?:s|style)\.Radius\([1-9]`),
	"gap":            regexp.MustCompile(`\b(?:s|style)\.Gap\([1-9]`),
	"spacing":        regexp.MustCompile(`\b(?:s|style)\.(?:Padding|Margin|Pad)\((?:[^()]*,\s*)?-?[1-9]\d*\s*[,)]`),
	"color":          regexp.MustCompile(`\b(?:s|style)\.(?:Hex\("|RGBA?\()`),
	"icon size":      regexp.MustCompile(`\b(?:(?:Static|Still|Muted|Danger)?(?:Icon|Glyph)(?:For|Func|ForFunc)?|GlyphDynamic|ProjectIcon|ProjectGlyph|VendorLogo|ModelLogo|FileIcon|FolderIcon|DisclosureChevron|ExpandChevron)\((?:[^()]|\([^()]*\))*,\s*\d+(?:\.\d+)?\s*[,)]`),
	"shadow":         regexp.MustCompile(`\bBoxShadow\{`),
}

func TestDesignTokensComeFromTheme(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if path == "theme" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			for kind, pattern := range rawTokenPatterns {
				if pattern.MatchString(line) {
					t.Errorf("%s:%d: raw %s, use a token from theme/tokens.go or theme/palette.go: %s", path, i+1, kind, strings.TrimSpace(line))
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}

func TestFieldsComeFromKit(t *testing.T) {
	raw := regexp.MustCompile(`\bui\.(SearchField|TextInput|TextArea|Select)\(`)
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if path == "kit" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if raw.Match(src) {
			t.Errorf("%s: 输入控件外观只在 kit 维护，改用 kit.TextInput、kit.TextArea、kit.Select，搜索框用 kit.SearchField、kit.SmallSearchField 或 kit.PopoverSearch", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}

func TestKubaiIconsAreVendored(t *testing.T) {
	direct := regexp.MustCompile(`\btheme\.(?:(?:Small)?IconButton(?:Label)?|SmallToneButton|Glyph)\(\s*"([^"]+)"`)
	forTrigger := regexp.MustCompile(`\btheme\.(?:(?:Muted|Tone|Danger|Still)?GlyphFor)\([^,]+,\s*"([^"]+)"`)
	banned := regexp.MustCompile(`\bSmallStaticIconButton\b`)
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(src)
		if banned.MatchString(text) {
			t.Errorf("%s: 纯图标工具栏按钮统一用 kubai（theme.SmallIconButton），禁止引入 SmallStaticIconButton 与 kubai 混排", path)
		}
		for _, re := range []*regexp.Regexp{direct, forTrigger} {
			for _, m := range re.FindAllStringSubmatch(text, -1) {
				func() {
					defer func() {
						if recover() != nil {
							t.Errorf("%s: kubai 图标 %q 未导入；先跑 node scripts/sync-kubai-icons.mjs %s 导入，上游无则换用已有近义 kubai 图标", path, m[1], m[1])
						}
					}()
					theme.GlyphSVG(m[1])
				}()
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}

func isKitMenuItemCall(call *ast.CallExpr, dir string) bool {
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		id, ok := fn.X.(*ast.Ident)
		return ok && id.Name == "kit" && (fn.Sel.Name == "MenuItem" || fn.Sel.Name == "DangerItem")
	case *ast.Ident:
		return dir == "kit" && (fn.Name == "MenuItem" || fn.Name == "DangerItem")
	}
	return false
}

func TestMenuItemIconsAreVendored(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		dir := filepath.ToSlash(filepath.Dir(path))
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 3 || !isKitMenuItemCall(call, dir) {
				return true
			}
			lit, ok := call.Args[2].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			name := strings.Trim(lit.Value, `"`)
			pos := fset.Position(lit.Pos())
			if name == "" {
				t.Errorf("%s:%d: kit.MenuItem / kit.DangerItem 必须传非空图标名，避免同一菜单出现缺图标断层；若要追加到原生纯文字菜单，改用 m.Item", path, pos.Line)
				return true
			}
			func() {
				defer func() {
					if recover() != nil {
						t.Errorf("%s:%d: 菜单图标 %q 不在 kubai 图标集里，打开菜单时应用会崩溃", path, pos.Line, name)
					}
				}()
				theme.GlyphSVG(name)
			}()
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}

func TestEmptyStateIconsAreVendored(t *testing.T) {
	data, err := os.ReadFile("theme/icons/duotone.json")
	if err != nil {
		t.Fatal(err)
	}
	var vendored map[string]json.RawMessage
	if err := json.Unmarshal(data, &vendored); err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || !isEmptyStateSpec(lit.Type) {
				return true
			}
			for _, elt := range lit.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, _ := kv.Key.(*ast.Ident)
				value, _ := kv.Value.(*ast.BasicLit)
				if key == nil || key.Name != "Icon" || value == nil {
					continue
				}
				if name := strings.Trim(value.Value, `"`); vendored[name] == nil {
					t.Errorf("%s: 空状态图标 %q 不在双色图标集里，画空状态时应用会崩溃；用 scripts/sync-kubai-icons.mjs --duotone %s 补上", path, name, name)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}

func TestEmptyPagesUseFigures(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || !isEmptyStateSpec(lit.Type) {
				return true
			}
			page := true
			icon := false
			for _, elt := range lit.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, _ := kv.Key.(*ast.Ident)
				if key == nil {
					continue
				}
				switch key.Name {
				case "Size":
					sel, ok := kv.Value.(*ast.SelectorExpr)
					page = ok && sel.Sel.Name == "EmptyPage"
				case "Icon":
					icon = true
				}
			}
			if page && icon {
				t.Errorf("%s:%d: 整页空状态用 Figure（nativeui/hairline 里的图形），不要写 Icon", path, fset.Position(lit.Pos()).Line)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}

func isEmptyStateSpec(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		return e.Sel.Name == "EmptyStateSpec"
	case *ast.Ident:
		return e.Name == "EmptyStateSpec"
	}
	return false
}

func TestOverlaysUseKitMotion(t *testing.T) {
	rules := []struct {
		opens, motion *regexp.Regexp
		want          string
	}{
		{regexp.MustCompile(`\bkit\.DialogBase\(`), regexp.MustCompile(`\bkit\.DialogPanelMotion\(\)`), "kit.DialogPanelMotion()，自绘遮罩再加 kit.DialogBackdropMotion()"},
		{regexp.MustCompile(`\bkit\.DialogBase\(`), regexp.MustCompile(`\bkit\.DialogBackdropMotion\(\)`), "kit.DialogBackdropMotion()"},
		{regexp.MustCompile(`\bui\.Popover(?:Base)?\(`), regexp.MustCompile(`\b(?:kit\.)?PopoverMotion\(`), "kit.PopoverMotion(side)"},
	}
	rawDialog := regexp.MustCompile(`\bui\.(?:Alert)?Dialog(?:Base|For)?[\[(]`)
	unsizedDialog := regexp.MustCompile(`\bkit\.DialogBase\(`)
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if filepath.ToSlash(path) != "kit/dialog.go" && rawDialog.Match(src) {
			t.Errorf("%s: 弹窗统一用 kit.Dialog、kit.DialogBase、kit.DialogFor 打开，否则弹窗里发出的通知不会按窗口居中", path)
		}
		if filepath.ToSlash(path) != "transcript/lightbox.go" && unsizedDialog.Match(src) {
			t.Errorf("%s: 弹窗尺寸、遮罩和底色由 kit.Dialog、kit.DialogFor 的档位决定，kit.DialogBase 只留给全屏灯箱", path)
		}
		for _, rule := range rules {
			if opens, moves := len(rule.opens.FindAll(src, -1)), len(rule.motion.FindAll(src, -1)); moves < opens {
				t.Errorf("%s: %d 个弹窗或弹层只有 %d 个接了入场出场动画，统一用 %s", path, opens, moves, rule.want)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}

func TestMarkdownFollowsBodySettings(t *testing.T) {
	ownTheme := regexp.MustCompile(`\bmarkdown\.(?:Theme\{|DefaultTheme\(|HeadingStyle\{|DefaultCodeBlock\()`)
	options := regexp.MustCompile(`\bmarkdown\.Options\{`)
	bodyTheme := regexp.MustCompile(`\.MarkdownTheme\(`)
	building, themed := map[string]string{}, map[string]bool{}
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasPrefix(filepath.ToSlash(path), "theme/") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if ownTheme.Match(src) {
			t.Errorf("%s: Markdown 排版只有正文设置一套，用 ts.MarkdownOptions 或 ts.MarkdownTheme，不另建主题", path)
		}
		dir := filepath.Dir(path)
		if options.Match(src) {
			building[dir] = path
		}
		if bodyTheme.Match(src) {
			themed[dir] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for dir, path := range building {
		if !themed[dir] {
			t.Errorf("%s: markdown.Options 没接 ts.MarkdownTheme，字体、字号和行高不会跟随正文设置；改用 ts.MarkdownOptions", path)
		}
	}
}

var accentFillAsInk = regexp.MustCompile(`(?:TextColor\(|(?:Icon|Glyph)\w*\([^)]*)(?:s|style)\.Palette\.Accent\b`)

func TestAccentTextAndIconsUseAccentInk(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			if accentFillAsInk.MatchString(line) {
				t.Errorf("%s:%d: Palette.Accent is a fill and too dim for text, use theme.AccentInk: %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

var themeTokenSlots = regexp.MustCompile(`\bPalette\.Inverse(?:Text)?\b`)

func TestInversePaletteSlotsBelongToTheme(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasPrefix(filepath.ToSlash(path), "theme/") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			if themeTokenSlots.MatchString(line) {
				t.Errorf("%s:%d: Palette.Inverse and InverseText carry theme.AccentInk and theme.SurfaceCard, use those: %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
