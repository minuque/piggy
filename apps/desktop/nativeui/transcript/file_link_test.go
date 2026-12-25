package transcript

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestInlineCodeFilePath(t *testing.T) {
	cases := map[string]string{
		"src/app.go":               "src/app.go",
		"src/app.go:12":            "src/app.go:12",
		"main.go:3":                "main.go:3",
		"./Makefile":               "./Makefile",
		`apps\desktop\main.go`:     "apps/desktop/main.go",
		`C:\repo\main.go:4`:        `C:\repo\main.go:4`,
		"/Users/me/repo/README":    "/Users/me/repo/README",
		"package.json":             "",
		"v1.0.25":                  "",
		"example.com/path":         "",
		"github.com/egoist/mygo":   "",
		"src/":                     "",
		"src/.../app.go":           "",
		"~/notes.md":               "",
		"pnpm check":               "",
		"lib/v1.2":                 "",
		"localhost:3000":           "",
		"apps/desktop/nativeui":    "",
		"docs/DESIGN.md#L10-L20":   "",
		"packages/a/b.test.ts:3:9": "packages/a/b.test.ts:3:9",
	}
	for in, want := range cases {
		got, ok := inlineCodeFilePath(in)
		if want == "" && ok || got != want {
			t.Errorf("inlineCodeFilePath(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

func TestFileLinkLabel(t *testing.T) {
	cases := map[string]string{
		"src/app.go":        "app.go",
		"src/app.go:12":     "app.go · L12",
		"src/app.go:12:4":   "app.go · L12:C4",
		"src/app.go:12-20":  "app.go · L12–20",
		"docs/a.md#L3-L5":   "a.md · L3–5",
		`C:\repo\main.go:4`: "main.go · L4",
		"src/app.go:0":      "app.go",
		"src/app.go:12-3":   "app.go · L12",
		"src/app.go#L7":     "app.go · L7",
	}
	for in, want := range cases {
		if got := fileLinkLabel(in); got != want {
			t.Errorf("fileLinkLabel(%q) = %q; want %q", in, got, want)
		}
	}
	if fp := parseFilePosition("src/app.go:12"); fp.path != "src/app.go" || fp.line != 12 {
		t.Errorf("parseFilePosition = %+v", fp)
	}
}

func TestLinkFileCodeSpans(t *testing.T) {
	src := "改了 `src/app.go:12` 和 `package.json`。\n\n" +
		"[`src/b.go`](https://x.dev) 不动\n\n" +
		"```go\n`src/c.go`\n```\n\n" +
		"| a |\n|---|\n| `d/e.ts` |\n"
	want := "改了 " + partLink("app.go · L12", "file", "src/app.go:12", "src/app.go:12") + " 和 `package.json`。\n\n" +
		"[`src/b.go`](https://x.dev) 不动\n\n" +
		"```go\n`src/c.go`\n```\n\n" +
		"| a |\n|---|\n| " + partLink("e.ts", "file", "d/e.ts", "d/e.ts") + " |\n"
	if got := fileLinkedSource(func() string { return src })(); got != want {
		t.Errorf("fileLinkedSource:\n got %q\nwant %q", got, want)
	}

	text := "see `src/a"
	read := fileLinkedSource(func() string { return text })
	if got := read(); got != text {
		t.Errorf("unclosed code rewritten: %q", got)
	}
	text += ".go` now"
	if got, want := read(), "see "+partLink("a.go", "file", "src/a.go", "src/a.go")+" now"; got != want {
		t.Errorf("streamed: got %q want %q", got, want)
	}
}

func TestStreamedFileLinksMatchWholeText(t *testing.T) {
	pieces := []string{
		"改了 `src/app.go:12`。", "\n", "\n\n", "- 列表 `pkg/a.go`\n", "  - `pkg/b.go`\n", "| a | b |\n|---|---|\n", "| `d/e.ts` | x |\n",
		"```go\n", "`src/c.go`\n```\n", "[`src/d.go`][ref] ", "[ref]: https://x.dev\n", "> 引用 `src/f.go`\n", "---\n", "# 标题 `src/g.go`\n", "`", "src/h", ".go", "<div>\n", "[^1]: 注 `src/i.go`\n", "文[^1]",
	}
	for seed := range uint64(300) {
		rng := rand.New(rand.NewPCG(seed, 3))
		text := ""
		streamed := fileLinkedSource(func() string { return text })
		for range 40 {
			text += pieces[rng.IntN(len(pieces))]
			got := streamed()
			if want := fileLinkedSource(func() string { return text })(); got != want {
				t.Fatalf("seed %d after %q:\n got %q\nwant %q", seed, text, got, want)
			}
		}
	}
}

func TestPartLinkEscapes(t *testing.T) {
	cases := map[string]string{
		"general.go":    "general.go",
		"file_link.go":  "file_link.go",
		"_private.go":   "\\_private.go",
		"a*b[c]`d`|e":   "a\\*b\\[c\\]\\`d\\`\\|e",
		"some-file.txt": "some-file.txt",
	}
	for in, want := range cases {
		if got := escapeMarkdownText(in); got != want {
			t.Errorf("escapeMarkdownText(%q) = %q; want %q", in, got, want)
		}
	}
	src := partLink("a.go", "file", "src/a.go", `C:\x "y"`)
	d := parser.Parse(src)
	inl := d.Inlines(1)
	if len(inl) == 0 || inl[0].Kind != parser.Link || inl[0].Title != `C:\x "y"` || inl[0].Dest != userPartDest("file", "src/a.go") {
		t.Fatalf("partLink parsed as %+v", inl)
	}
}

func TestPartLinkKeepsMultilineTitlesOnOneLine(t *testing.T) {
	title := "- a rectangle · \"甲\" & &lt;\n- b text\n\n- c \\ 路径\r\n- d"
	src := partLink("画板上的 4 个元素", "board", title, title)
	if strings.ContainsAny(src, "\r\n") {
		t.Fatalf("spans lines: %q", src)
	}
	inl := parser.Parse(src).Inlines(1)
	if len(inl) == 0 || inl[0].Kind != parser.Link || inl[0].Title != strings.ReplaceAll(title, "\r\n", "\n") || inl[0].Dest != userPartDest("board", title) {
		t.Fatalf("parsed as %+v", inl)
	}
}

func TestPartLinkIconWebLinks(t *testing.T) {
	for _, dest := range []string{"https://example.com", "HTTP://example.com/a", userPartDest("file", "a.go")} {
		obj, ok := partLinkIcon(dest, 14)
		if !ok || obj.Width <= 0 || obj.Draw == nil {
			t.Errorf("partLinkIcon(%q) = %+v, %v; want icon", dest, obj, ok)
		}
		if obj.Height+obj.Depth <= 14 {
			t.Errorf("partLinkIcon(%q) total height %v should exceed 14px text size", dest, obj.Height+obj.Depth)
		}
		large, ok := partLinkIcon(dest, 20)
		if !ok {
			t.Fatalf("partLinkIcon(%q, 20) returned false", dest)
		}
		ratio := float32(20) / float32(14)
		if got := large.Width / obj.Width; got < ratio-0.01 || got > ratio+0.01 {
			t.Errorf("partLinkIcon(%q) width ratio = %v, want %v", dest, got, ratio)
		}
		if got := (large.Height + large.Depth) / (obj.Height + obj.Depth); got < ratio-0.01 || got > ratio+0.01 {
			t.Errorf("partLinkIcon(%q) height ratio = %v, want %v", dest, got, ratio)
		}
	}
	for _, dest := range []string{"mailto:a@example.com", "#section", "relative/path"} {
		if _, ok := partLinkIcon(dest, 14); ok {
			t.Errorf("partLinkIcon(%q) unexpectedly returned an icon", dest)
		}
	}
}
