package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestEveryFileGlyphHasAnSVG(t *testing.T) {
	if glyphCount != 40 {
		t.Fatalf("Winc defines 40 file glyphs, got %d", glyphCount)
	}
	for glyph := range glyphCount {
		if fileGlyphSVG(glyph) == nil {
			t.Errorf("glyph %d has no SVG", glyph)
		}
	}
}

func TestFileKindRouting(t *testing.T) {
	for _, c := range []struct {
		name  string
		glyph fileGlyph
		color s.Color
	}{
		{"Dockerfile", glyphDocker, fileDocker},
		{"dockerfile.dev", glyphDocker, fileDocker},
		{"api.Dockerfile", glyphDocker, fileDocker},
		{"docker-compose.prod.yaml", glyphDocker, fileDocker},
		{"compose.yml", glyphDocker, fileDocker},
		{".gitignore", glyphGit, fileGit},
		{".npmignore", glyphData, fileDim},
		{"pnpm-lock.yaml", glyphLock, fileDim},
		{"go.work.sum", glyphLock, fileDim},
		{"package.json", glyphPackage, fileRed},
		{"go.mod", glyphPackage, fileGo},
		{"requirements-dev.txt", glyphPackage, fileBlue},
		{"CMakeLists.txt", glyphShell, fileGreen},
		{"Makefile", glyphShell, fileGreen},
		{".env", glyphKey, fileYellow},
		{".env.local", glyphKey, fileYellow},
		{".bashrc", glyphShell, fileGreen},
		{"LICENSE", glyphLicense, fileYellow},
		{"LICENSE-MIT.txt", glyphLicense, fileYellow},
		{"COPYING", glyphLicense, fileYellow},
		{"NOTICE.md", glyphText, fileDoc},
		{"README.md", glyphInfo, fileDoc},
		{"README-zh", glyphInfo, fileDoc},
		{"copying.rs", glyphRS, fileOrange},
		{"notes.md", glyphMarkdown, fileDoc},
		{"App.TSX", glyphTS, fileReact},
		{"main.zig", glyphZig, fileZig},
		{"unknown.xyz", glyphPlain, fileGrey},
	} {
		if got := fileKindOf(c.name); got != (fileKind{c.glyph, c.color}) {
			t.Errorf("%s: got glyph %d color %v, want glyph %d color %v", c.name, got.glyph, got.color, c.glyph, c.color)
		}
	}
	if FileIconSVG(`src\web\go.mod`) != fileGlyphSVG(glyphPackage) {
		t.Error("Windows separators should not hide the base name")
	}
}

func TestFileColorsAreDarkerOnLight(t *testing.T) {
	light := BuildTheme(SchemeFor(false, ""))
	dark := BuildTheme(SchemeFor(true, ""))
	brightness := func(c s.Color) int { return 2126*int(c.R) + 7152*int(c.G) + 722*int(c.B) }
	for _, index := range []map[string]fileKind{fileNameKinds, fileExtKinds} {
		for name, kind := range index {
			if kind.color != fileDim && brightness(light.Resolve(kind.color)) > brightness(dark.Resolve(kind.color)) {
				t.Errorf("%s: LightDark arguments are reversed", name)
			}
		}
	}
}

func TestFileDimFollowsWincOrder(t *testing.T) {
	for dark, want := range map[bool]s.Color{false: s.Hex("#8A8F99"), true: s.Hex("#80858F")} {
		if got := BuildTheme(SchemeFor(dark, "")).Resolve(fileDim); got != want {
			t.Errorf("dark=%v: fileDim resolves to %v, want %v", dark, got, want)
		}
	}
}
