package theme

import (
	"path"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type fileGlyph uint8

const (
	glyphCode fileGlyph = iota
	glyphText
	glyphData
	glyphShell
	glyphImage
	glyphArchive
	glyphAudio
	glyphVideo
	glyphFont
	glyphBinary
	glyphLock
	glyphJSON
	glyphConfig
	glyphMarkdown
	glyphDocker
	glyphGit
	glyphLicense
	glyphInfo
	glyphKey
	glyphPackage
	glyphTable
	glyphDatabase
	glyphTS
	glyphETS
	glyphJS
	glyphPY
	glyphGO
	glyphRS
	glyphC
	glyphC3
	glyphCPP
	glyphCSharp
	glyphKT
	glyphRB
	glyphSW
	glyphTEX
	glyphJava
	glyphZig
	glyphProject
	glyphPlain
	glyphCount
)

var (
	fileGrey    = s.LightDark(s.Hex("#5F6570"), s.Hex("#9AA0AA"))
	fileDim     = s.LightDark(s.Hex("#8A8F99"), s.Hex("#80858F"))
	fileYellow  = s.LightDark(s.Hex("#93700F"), s.Hex("#E0BD6A"))
	fileOrange  = s.LightDark(s.Hex("#B04F24"), s.Hex("#E68C66"))
	fileTan     = s.LightDark(s.Hex("#9A5A25"), s.Hex("#D89A6A"))
	fileRed     = s.LightDark(s.Hex("#B23A3A"), s.Hex("#E57373"))
	fileGit     = s.LightDark(s.Hex("#C4442E"), s.Hex("#F0806A"))
	fileGreen   = s.LightDark(s.Hex("#2E8540"), s.Hex("#7CC38A"))
	fileTeal    = s.LightDark(s.Hex("#16806F"), s.Hex("#5CC6B8"))
	fileGo      = s.LightDark(s.Hex("#1C7F99"), s.Hex("#6CC4DC"))
	fileReact   = s.LightDark(s.Hex("#0E8AA8"), s.Hex("#61D0EC"))
	fileDocker  = s.LightDark(s.Hex("#1D63B8"), s.Hex("#5AA9E6"))
	fileBlue    = s.LightDark(s.Hex("#2F68A8"), s.Hex("#72A8E0"))
	fileTSBlue  = s.LightDark(s.Hex("#2D62B0"), s.Hex("#6C9FE0"))
	fileDoc     = s.LightDark(s.Hex("#44709E"), s.Hex("#8FB3D9"))
	fileC       = s.LightDark(s.Hex("#4A65A0"), s.Hex("#8FA6D6"))
	fileDotnet  = s.LightDark(s.Hex("#5A47B0"), s.Hex("#9B8BE0"))
	filePurple  = s.LightDark(s.Hex("#7246B5"), s.Hex("#B38BE6"))
	filePink    = s.LightDark(s.Hex("#A83E7F"), s.Hex("#E38AC0"))
	fileZig     = s.LightDark(s.Hex("#C4770B"), s.Hex("#F7A41D"))
	fileProject = s.LightDark(s.Hex("#1769FC"), s.Hex("#6FA3FF"))
)

type fileKind struct {
	glyph fileGlyph
	color s.Color
}

type fileRule struct {
	kind  fileKind
	names string
}

func indexFileRules(rules []fileRule) map[string]fileKind {
	index := map[string]fileKind{}
	for _, rule := range rules {
		for _, name := range strings.Fields(rule.names) {
			index[name] = rule.kind
		}
	}
	return index
}

var fileNameKinds = indexFileRules([]fileRule{
	{fileKind{glyphDocker, fileDocker}, "dockerfile containerfile .dockerignore"},
	{fileKind{glyphGit, fileGit}, ".gitignore .gitattributes .gitmodules .gitkeep .gitconfig .mailmap .git-blame-ignore-revs"},
	{fileKind{glyphLock, fileDim}, "package-lock.json npm-shrinkwrap.json pnpm-lock.yaml yarn.lock bun.lockb bun.lock deno.lock cargo.lock poetry.lock pdm.lock pipfile.lock pixi.lock composer.lock gemfile.lock podfile.lock package.resolved cartfile.resolved pubspec.lock mix.lock rebar.lock shard.lock go.sum go.work.sum flake.lock uv.lock gradle.lockfile packages.lock.json conan.lock manifest.toml .terraform.lock.hcl"},
	{fileKind{glyphPackage, fileRed}, "package.json gemfile podfile"},
	{fileKind{glyphPackage, fileGrey}, "deno.json deno.jsonc"},
	{fileKind{glyphPackage, fileOrange}, "cargo.toml"},
	{fileKind{glyphPackage, fileGo}, "go.mod go.work pubspec.yaml"},
	{fileKind{glyphPackage, fileBlue}, "pyproject.toml setup.py setup.cfg pipfile constraints.txt"},
	{fileKind{glyphPackage, filePurple}, "composer.json mix.exs rebar.config dune-project build.sbt build.gradle build.gradle.kts settings.gradle settings.gradle.kts pom.xml"},
	{fileKind{glyphPackage, fileGit}, "package.swift cartfile"},
	{fileKind{glyphPackage, fileC}, "project.toml conanfile.txt conanfile.py vcpkg.json"},
	{fileKind{glyphPackage, fileYellow}, "build.zig.zon shard.yml"},
	{fileKind{glyphShell, fileGreen}, "makefile gnumakefile justfile rakefile vagrantfile brewfile procfile jenkinsfile cmakelists.txt meson.build meson_options.txt build build.bazel workspace workspace.bazel module.bazel buck sconstruct sconscript dune configure gradlew mvnw tiltfile earthfile"},
	{fileKind{glyphConfig, fileGrey}, ".python-version .node-version .ruby-version .java-version .go-version .terraform-version .tool-versions rust-toolchain"},
	{fileKind{glyphText, fileDoc}, "authors changelog contributing changes history"},
	{fileKind{glyphData, fileGrey}, "codeowners owners"},
})

var fileExtKinds = indexFileRules([]fileRule{
	{fileKind{glyphPY, fileBlue}, "py pyi pyw pyx ipynb"},
	{fileKind{glyphRS, fileOrange}, "rs"},
	{fileKind{glyphJS, fileYellow}, "js mjs cjs"},
	{fileKind{glyphJS, fileReact}, "jsx"},
	{fileKind{glyphTS, fileTSBlue}, "ts mts cts"},
	{fileKind{glyphTS, fileReact}, "tsx"},
	{fileKind{glyphETS, fileTSBlue}, "ets"},
	{fileKind{glyphCode, fileYellow}, "wxs jai nim odin d di cj pas pp dpr lpr cr coffee litcoffee"},
	{fileKind{glyphGO, fileGo}, "go"},
	{fileKind{glyphJava, fileTan}, "java"},
	{fileKind{glyphKT, filePurple}, "kt kts"},
	{fileKind{glyphCode, filePurple}, "scala sc groovy gradle ex exs heex erl hrl gleam hs lhs elm purs ml mli re res tf tfvars hcl nix dhall bicep"},
	{fileKind{glyphSW, fileGit}, "swift"},
	{fileKind{glyphC, fileC}, "c h"},
	{fileKind{glyphC3, fileDotnet}, "c3 c3i"},
	{fileKind{glyphCPP, fileC}, "cpp cc hpp cxx hh hxx ino cu"},
	{fileKind{glyphCode, fileC}, "m mm php phtml r rmd jl"},
	{fileKind{glyphCSharp, fileDotnet}, "cs csx"},
	{fileKind{glyphCode, fileDotnet}, "fs fsx vb"},
	{fileKind{glyphCode, fileOrange}, "html htm xhtml vue svelte astro wxml hbs handlebars mustache ejs pug jade njk nunjucks liquid twig j2 jinja jinja2 haml slim tmpl tpl gohtml cshtml razor xml xsd xsl xslt plist props targets xib storyboard wsdl xaml axaml rss atom kml gpx manifest xcscheme xcworkspacedata hx nv nvm nvc"},
	{fileKind{glyphPackage, fileDotnet}, "sln csproj fsproj vbproj nuspec"},
	{fileKind{glyphPackage, fileGit}, "pbxproj"},
	{fileKind{glyphPackage, fileRed}, "podspec"},
	{fileKind{glyphPackage, filePurple}, "cabal opam nimble"},
	{fileKind{glyphCode, fileBlue}, "css scss less sass styl pcss wxss pl pm tcl awk sed f for f77 f90 f95 f03 f08 cob cbl cpy"},
	{fileKind{glyphDatabase, fileYellow}, "sql psql mysql pgsql sqlite sqlite3 db mdb duckdb"},
	{fileKind{glyphCode, filePink}, "prisma graphql gql"},
	{fileKind{glyphRB, fileRed}, "rb erb rake gemspec"},
	{fileKind{glyphCode, fileTSBlue}, "lua luau"},
	{fileKind{glyphCode, fileGo}, "dart"},
	{fileKind{glyphCode, fileGreen}, "clj cljs cljc edn lisp el scm rkt vim vimrc ada adb ads"},
	{fileKind{glyphZig, fileZig}, "zig"},
	{fileKind{glyphCode, fileTeal}, "proto thrift capnp fbs wgsl glsl hlsl metal frag vert shader gd gdshader v vh sv svh vhd vhdl dts dtsi mmd mermaid puml plantuml dot gv d2"},
	{fileKind{glyphCode, fileGrey}, "asm s sol move cairo"},
	{fileKind{glyphShell, fileGreen}, "sh bash zsh fish ksh csh bashrc zshrc profile bash_profile zprofile envrc mk mak cmake just nu"},
	{fileKind{glyphShell, fileBlue}, "ps1 psm1 psd1 bat cmd vbs vbe wsf"},
	{fileKind{glyphShell, fileGrey}, "applescript scpt ahk ahk2 ah2"},
	{fileKind{glyphProject, fileProject}, "winc-project code-workspace sublime-project ipr"},
	{fileKind{glyphJSON, fileYellow}, "json jsonc json5 jsonl ndjson geojson topojson jsonld har webmanifest"},
	{fileKind{glyphConfig, fileRed}, "yaml yml"},
	{fileKind{glyphConfig, fileTan}, "toml"},
	{fileKind{glyphConfig, fileGrey}, "ini tscn tres godot cfg conf config properties editorconfig npmrc yarnrc nvmrc prettierrc eslintrc babelrc browserslistrc stylelintrc reg desktop service xcconfig cnf htaccess entitlements"},
	{fileKind{glyphKey, fileYellow}, "env"},
	{fileKind{glyphData, fileDim}, "keep"},
	{fileKind{glyphTable, fileGreen}, "csv tsv psv xls xlsx numbers ods"},
	{fileKind{glyphBinary, fileYellow}, "parquet arrow feather avro orc h5 hdf5 npy npz pkl pickle"},
	{fileKind{glyphMarkdown, fileDoc}, "md markdown mdx qmd"},
	{fileKind{glyphTEX, fileGreen}, "tex ltx sty cls dtx"},
	{fileKind{glyphText, fileDoc}, "rst adoc asciidoc org bib typ"},
	{fileKind{glyphText, fileGrey}, "txt text log out rtf nfo"},
	{fileKind{glyphText, fileRed}, "pdf"},
	{fileKind{glyphText, fileBlue}, "doc docx pages odt epub"},
	{fileKind{glyphText, fileOrange}, "ppt pptx odp"},
	{fileKind{glyphText, fileGreen}, "diff patch"},
	{fileKind{glyphImage, filePurple}, "png apng jpg jpeg jpe jfif gif webp bmp dib ico cur icns heic heif avif tif tiff psd raw cr2 nef dng tga exr hdr jxl qoi"},
	{fileKind{glyphImage, fileYellow}, "svg svgz ai eps sketch fig xcf drawio excalidraw"},
	{fileKind{glyphAudio, filePink}, "mp3 wav flac aac m4a ogg oga opus aiff aif mid midi wma caf"},
	{fileKind{glyphVideo, fileRed}, "mp4 m4v mov mkv webm avi wmv flv mpg mpeg 3gp ogv"},
	{fileKind{glyphFont, fileRed}, "ttf otf woff woff2 ttc eot pfb"},
	{fileKind{glyphArchive, fileTan}, "zip tar gz tgz bz2 tbz2 xz txz zst lz4 7z rar br lz lzma zstd tzst tbz z lzh lha cab jar war ear whl egg crate gem nupkg vsix apk aab ipa xpi deb rpm pkg dmg iso img msi snap appimage"},
	{fileKind{glyphBinary, fileGrey}, "exe dll so dylib a lib o obj bin class pyc pyo pyd wasm elf pdb node rlib rmeta dat beam elc ko jmod"},
	{fileKind{glyphLock, fileDim}, "lock lockb"},
	{fileKind{glyphLock, fileYellow}, "pem crt cer der p12 pfx pub asc gpg sig keystore jks csr key p7b p7c crl kdbx"},
	{fileKind{glyphData, fileTeal}, "ftl po pot mo strings stringsdict xcstrings arb resx xlf xliff"},
})

func fileKindOf(name string) fileKind {
	lower := strings.ToLower(name)
	stem, _, _ := strings.Cut(lower, ".")
	if kind, ok := wholeFileKind(lower, stem); ok {
		return kind
	}
	ext := lower
	if rest, ok := strings.CutPrefix(lower, "."); ok && !strings.Contains(rest, ".") {
		ext = rest
	} else if i := strings.LastIndexByte(lower, '.'); i >= 0 {
		ext = lower[i+1:]
	}
	kind, known := fileExtKinds[ext]
	if !known && strings.HasSuffix(ext, "ignore") {
		kind, known = fileKind{glyphData, fileDim}, true
	}
	if !known || kind.glyph == glyphText || kind.glyph == glyphMarkdown {
		if doc, ok := documentFileKind(stem); ok {
			return doc
		}
	}
	if !known {
		return fileKind{glyphPlain, fileGrey}
	}
	return kind
}

func wholeFileKind(lower, stem string) (fileKind, bool) {
	if kind, ok := fileNameKinds[lower]; ok {
		return kind, true
	}
	yaml := strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml")
	switch {
	case strings.HasPrefix(lower, "dockerfile."), strings.HasSuffix(lower, ".dockerfile"),
		(stem == "docker-compose" || stem == "compose") && yaml:
		return fileKind{glyphDocker, fileDocker}, true
	case strings.HasPrefix(stem, "requirements") && (strings.HasSuffix(lower, ".txt") || strings.HasSuffix(lower, ".in")):
		return fileKind{glyphPackage, fileBlue}, true
	case strings.HasPrefix(lower, ".env."):
		return fileKind{glyphKey, fileYellow}, true
	}
	return fileKind{}, false
}

func documentFileKind(stem string) (fileKind, bool) {
	switch {
	case strings.HasPrefix(stem, "license"), strings.HasPrefix(stem, "licence"), stem == "copying":
		return fileKind{glyphLicense, fileYellow}, true
	case stem == "notice":
		return fileKind{glyphText, fileDoc}, true
	case strings.HasPrefix(stem, "readme"):
		return fileKind{glyphInfo, fileDoc}, true
	}
	return fileKind{}, false
}

const filePage = `<path d="M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2z"/><path d="M14 2v5a1 1 0 0 0 1 1h5"/>`

var fileGlyphBodies = map[fileGlyph]string{
	glyphCode:     `<path d="m8 6-6 6 6 6"/><path d="m16 6 6 6-6 6"/>`,
	glyphText:     filePage + `<path d="M8 9h2"/><path d="M8 13h8"/><path d="M8 17h8"/>`,
	glyphData:     `<path d="M3 8h5"/><path d="M12 8h9"/><path d="M3 16h5"/><path d="M12 16h9"/>`,
	glyphShell:    `<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>`,
	glyphImage:    `<circle cx="8" cy="7" r="2.5"/><path d="m3 20 6-8 4.5 5.5 2.5-3 5 5.5z"/>`,
	glyphArchive:  `<path d="M9 3h3"/><path d="M12 6h3"/><path d="M9 9h3"/><path d="M12 12h3"/><rect x="9" y="15" width="6" height="6" rx="2"/>`,
	glyphAudio:    `<path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/>`,
	glyphVideo:    `<rect x="3" y="3" width="18" height="18" rx="3"/><path d="m10 8 6 4-6 4z"/>`,
	glyphFont:     `<path d="m5 20 7-16 7 16"/><path d="M7.5 14h9"/>`,
	glyphBinary:   filePage + `<path d="M8 13h.01"/><path d="M12 13h.01"/><path d="M16 13h.01"/><path d="M8 17h.01"/><path d="M12 17h.01"/><path d="M16 17h.01"/>`,
	glyphLock:     `<rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/>`,
	glyphJSON:     `<path d="M8 3H7a2 2 0 0 0-2 2v5a2 2 0 0 1-2 2 2 2 0 0 1 2 2v5c0 1.1.9 2 2 2h1"/><path d="M16 21h1a2 2 0 0 0 2-2v-5c0-1.1.9-2 2-2a2 2 0 0 1-2-2V5a2 2 0 0 0-2-2h-1"/>`,
	glyphMarkdown: `<path d="M4 9h16"/><path d="M4 15h16"/><path d="M10 3 8 21"/><path d="m16 3-2 18"/>`,
	glyphDocker:   `<path d="M3 13h18v7H3z"/><path d="M6 13V6h12v7"/><path d="M9 13v7"/><path d="M15 13v7"/><path d="M12 6v7"/>`,
	glyphGit:      `<path d="M6 3v12"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/>`,
	glyphLicense:  `<circle cx="12" cy="8" r="6"/><path d="M15.5 13 17 22l-5-3-5 3 1.5-9"/>`,
	glyphInfo:     `<circle cx="12" cy="5" r="1"/><path d="M9.5 10H12v10"/><path d="M9.5 20h5"/>`,
	glyphKey:      `<path d="m15.5 7.5 2.3 2.3a1 1 0 0 0 1.4 0l2.1-2.1a1 1 0 0 0 0-1.4L19 4"/><path d="m21 2-9.6 9.6"/><circle cx="7.5" cy="15.5" r="5.5"/>`,
	glyphPackage:  `<path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/>`,
	glyphTable:    `<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/><path d="M3 15h18"/><path d="M12 3v18"/>`,
	glyphDatabase: `<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/><path d="M3 12a9 3 0 0 0 18 0"/>`,
	glyphJava:     `<path d="M4 10h13v6a5 5 0 0 1-5 5H9a5 5 0 0 1-5-5z"/><path d="M17 11h1a3 3 0 0 1 0 6h-1"/><path d="M6 3v3"/><path d="M10.5 3v3"/><path d="M15 3v3"/>`,
	glyphZig:      `<path d="M3 9.5V5h18L3 19h18v-4.5"/>`,
	glyphProject:  `<rect x="3" y="12" width="18" height="9" rx="2"/><path d="M5 8h14"/><path d="M7 4h10"/>`,
	glyphPlain:    filePage,
}

var fileMonograms = map[fileGlyph]string{
	glyphTS:     "TS",
	glyphETS:    "ETS",
	glyphJS:     "JS",
	glyphPY:     "PY",
	glyphGO:     "GO",
	glyphRS:     "RS",
	glyphC:      "C",
	glyphC3:     "C3",
	glyphCPP:    "C++",
	glyphCSharp: "C#",
	glyphKT:     "KT",
	glyphRB:     "RB",
	glyphSW:     "SW",
	glyphTEX:    "TEX",
}

var monogramLetters = map[rune][][]float64{
	'T': {{0, 0, 4, 0}, {2, 0, 2, 6}},
	'S': {{4, .9, 3.1, 0, .9, 0, 0, .9, 0, 2.1, .9, 3, 3.1, 3, 4, 3.9, 4, 5.1, 3.1, 6, .9, 6, 0, 5.1}},
	'J': {{4, 0, 4, 4.8, 2.8, 6, 1.2, 6, 0, 4.8}},
	'P': {{0, 6, 0, 0, 3, 0, 4, 1, 4, 2, 3, 3, 0, 3}},
	'Y': {{0, 0, 2, 3, 4, 0}, {2, 3, 2, 6}},
	'G': {{4, 1, 3, 0, 1, 0, 0, 1, 0, 5, 1, 6, 3, 6, 4, 5, 4, 3, 2.25, 3}},
	'O': {{1, 0, 3, 0, 4, 1, 4, 5, 3, 6, 1, 6, 0, 5, 0, 1, 1, 0}},
	'R': {{0, 6, 0, 0, 3, 0, 4, 1, 4, 2, 3, 3, 0, 3}, {2, 3, 4, 6}},
	'C': {{4, 1, 3, 0, 1, 0, 0, 1, 0, 5, 1, 6, 3, 6, 4, 5}},
	'3': {{.2, .9, 1.1, 0, 3.1, 0, 4, .9, 4, 2.1, 3.1, 3, 1.6, 3}, {3.1, 3, 4, 3.9, 4, 5.1, 3.1, 6, 1.1, 6, .2, 5.1}},
	'K': {{0, 0, 0, 6}, {4, 0, 0, 4}, {1.5, 2.5, 4, 6}},
	'B': {{0, 3, 0, 0, 2.8, 0, 3.7, .9, 3.7, 2.1, 2.8, 3, 0, 3}, {0, 3, 0, 6, 3.1, 6, 4, 5.1, 4, 3.9, 3.1, 3}},
	'W': {{0, 0, 1, 6, 2, 2.5, 3, 6, 4, 0}},
	'E': {{4, 0, 0, 0, 0, 6, 4, 6}, {0, 3, 3, 3}},
	'X': {{0, 0, 4, 6}, {4, 0, 0, 6}},
	'+': {{0, 3, 2.5, 3}, {1.25, 1.75, 1.25, 4.25}},
	'#': {{1, 1.25, .6, 5.25}, {2.4, 1.25, 2, 5.25}, {0, 2.5, 3, 2.5}, {0, 4, 3, 4}},
}

func monogramWidth(letter rune) float64 {
	switch letter {
	case '+':
		return 2.5
	case '#':
		return 3
	}
	return 4
}

func monogramBody(text string) string {
	const gap, span, maxScale = 1.5, 20.0, 2.3
	width := -gap
	for _, letter := range text {
		width += monogramWidth(letter) + gap
	}
	scale := min(span/width, maxScale)
	left, top := 12-width*scale/2, 12-3*scale
	coord := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
	var body strings.Builder
	x := 0.0
	for _, letter := range text {
		for _, line := range monogramLetters[letter] {
			body.WriteString(`<polyline points="`)
			for i := 0; i < len(line); i += 2 {
				body.WriteString(coord(left+(x+line[i])*scale) + "," + coord(top+line[i+1]*scale) + " ")
			}
			body.WriteString(`"/>`)
		}
		x += monogramWidth(letter) + gap
	}
	return body.String()
}

var fileIcons iconCache[*ui.SVG]

func fileGlyphSVG(glyph fileGlyph) *ui.SVG {
	return fileIcons.get(strconv.Itoa(int(glyph)), func() *ui.SVG {
		body := fileGlyphBodies[glyph]
		if text, ok := fileMonograms[glyph]; ok {
			body = monogramBody(text)
		}
		if glyph == glyphConfig {
			body = staticIconBodies["settings"]
		}
		if body == "" {
			panic("file glyph not defined: " + strconv.Itoa(int(glyph)))
		}
		return ui.MustParseSVG([]byte(lineSVG(body)))
	})
}

func fileBaseName(filePath string) string {
	return path.Base(strings.TrimSuffix(strings.ReplaceAll(filePath, "\\", "/"), "/"))
}

func FileIconSVG(filePath string) *ui.SVG {
	return fileGlyphSVG(fileKindOf(fileBaseName(filePath)).glyph)
}

func FileIcon(filePath string, dir bool, size float32) ui.Element {
	if dir {
		return FolderIcon(func() bool { return false }, size)
	}
	kind := fileKindOf(fileBaseName(filePath))
	return svgIcon(fileGlyphSVG(kind.glyph), size, kind.color)
}

func FolderIcon(open func() bool, size float32) ui.Element {
	folderSVGs := [2]*ui.SVG{lookupStaticIcon("folder"), lookupStaticIcon("folder-open")}
	shown := 0
	box := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Icon(folderSVGs[shown], r, s.Palette.TextMuted)
	})
	ui.Effect(func() {
		next := 0
		if open() {
			next = 1
		}
		if next != shown {
			shown = next
			box.Repaint()
		}
	})
	return box
}
