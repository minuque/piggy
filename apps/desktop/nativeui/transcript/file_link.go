package transcript

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

var (
	filePositionSuffix = regexp.MustCompile(`:\d+(?::\d+|-\d+)?$`)
	filePositionParts  = regexp.MustCompile(`(?::(\d+)(?::(\d+)|-(\d+))?|#L(\d+)(?:-L?(\d+))?)$`)
	fileElidedSegment  = regexp.MustCompile(`(?:^|/)(?:\.{3,}|…)(?:/|$)`)
	fileExtension      = regexp.MustCompile(`\.[A-Za-z0-9_-]+$`)
	fileAnyExtension   = regexp.MustCompile(`\.[^./\\]+$`)
	fileVersionSuffix  = regexp.MustCompile(`\d\.\d[^.]*$`)
	fileNumericDotted  = regexp.MustCompile(`^\d+(?:\.\d+)+$`)
	fileWindowsAbs     = regexp.MustCompile(`^(?:[A-Za-z]:[\\/]|\\\\)`)
)

var standaloneFileExtensions = map[string]bool{
	".html": true,
	".htm":  true,
}

var extensionlessFiles = map[string]bool{
	"Makefile": true, "makefile": true, "GNUmakefile": true, "Dockerfile": true, "Containerfile": true,
	"Justfile": true, "justfile": true, "Rakefile": true, "Gemfile": true, "Procfile": true, "Brewfile": true,
	"Caddyfile": true, "Vagrantfile": true, "Jenkinsfile": true, "Podfile": true, "Fastfile": true,
	"BUILD": true, "WORKSPACE": true, "LICENSE": true, "LICENCE": true, "COPYING": true, "NOTICE": true,
	"AUTHORS": true, "CONTRIBUTORS": true, "CHANGELOG": true, "README": true, "CODEOWNERS": true,
}

var genericTLDs = map[string]bool{
	"com": true, "net": true, "org": true, "io": true, "dev": true, "app": true, "ai": true, "co": true,
	"edu": true, "gov": true, "mil": true, "info": true, "biz": true, "xyz": true, "me": true, "tv": true,
	"gg": true, "chat": true, "cloud": true, "site": true, "online": true, "tech": true, "store": true, "link": true,
}

var countryTLDs = map[string]bool{
	"uk": true, "de": true, "fr": true, "nl": true, "se": true, "no": true, "fi": true, "dk": true,
	"pl": true, "ch": true, "at": true, "be": true, "es": true, "it": true, "pt": true, "eu": true,
	"us": true, "ca": true, "au": true, "nz": true, "jp": true, "kr": true, "cn": true, "br": true,
	"ru": true, "mx": true, "ie": true, "cz": true, "tr": true, "sg": true, "hk": true, "cc": true,
}

type filePosition struct {
	path    string
	line    int
	column  int
	endLine int
}

func fileBasename(p string) string {
	p = strings.TrimRight(p, `/\`)
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

func looksLikeHostname(segment string, hasPosition bool) bool {
	if strings.HasPrefix(segment, ".") {
		return false
	}
	lowered := strings.ToLower(segment)
	if lowered == "localhost" || fileNumericDotted.MatchString(segment) {
		return true
	}
	labels := strings.Split(lowered, ".")
	if len(labels) < 2 {
		return false
	}
	last := labels[len(labels)-1]
	return genericTLDs[last] || !hasPosition && countryTLDs[last]
}

func inlineCodeFilePath(code string) (string, bool) {
	s := strings.TrimSpace(code)
	if s == "" || strings.ContainsAny(s, "`* \t\r\n") || strings.HasPrefix(s, "~") {
		return "", false
	}
	candidate := s
	if !fileWindowsAbs.MatchString(s) {
		candidate = strings.ReplaceAll(s, `\`, "/")
	}
	hasPosition := filePositionSuffix.MatchString(candidate)
	bare := filePositionSuffix.ReplaceAllString(candidate, "")
	if !hasPosition && !strings.ContainsAny(candidate, `/\`) {
		ext := strings.ToLower(filepath.Ext(bare))
		if !standaloneFileExtensions[ext] {
			return "", false
		}
	}
	if fileElidedSegment.MatchString(bare) || strings.HasSuffix(bare, "/") || strings.HasSuffix(bare, `\`) {
		return "", false
	}
	explicit := strings.HasPrefix(candidate, "./") || strings.HasPrefix(candidate, "../") ||
		strings.HasPrefix(candidate, "/") || fileWindowsAbs.MatchString(candidate)
	base := fileBasename(bare)
	if !explicit {
		first, _, _ := strings.Cut(bare, "/")
		if looksLikeHostname(first, hasPosition) || fileVersionSuffix.MatchString(base) {
			return "", false
		}
	}
	if fileExtension.MatchString(base) || extensionlessFiles[base] ||
		hasPosition && fileAnyExtension.MatchString(base) {
		return candidate, true
	}
	return "", false
}

func parseFilePosition(raw string) filePosition {
	m := filePositionParts.FindStringSubmatchIndex(raw)
	if m == nil {
		return filePosition{path: raw}
	}
	group := func(i int) int {
		if m[2*i] < 0 {
			return 0
		}
		n, _ := strconv.Atoi(raw[m[2*i]:m[2*i+1]])
		return n
	}
	fp := filePosition{path: raw[:m[0]], line: max(group(1), group(4))}
	if fp.line == 0 {
		return fp
	}
	fp.column = group(2)
	if end := max(group(3), group(5)); end > fp.line {
		fp.endLine = end
	}
	return fp
}

func fileLinkLabel(raw string) string {
	fp := parseFilePosition(raw)
	label := fileBasename(fp.path)
	switch {
	case fp.line == 0:
	case fp.endLine > 0:
		label += " · L" + strconv.Itoa(fp.line) + "–" + strconv.Itoa(fp.endLine)
	case fp.column > 0:
		label += " · L" + strconv.Itoa(fp.line) + ":C" + strconv.Itoa(fp.column)
	default:
		label += " · L" + strconv.Itoa(fp.line)
	}
	return label
}

type fileLinker struct {
	doc   *parser.Document
	src   string
	out   *strings.Builder
	head  int
	block int
	start int
}

func fileLinkedSource(raw func() string) func() string {
	l := fileLinker{doc: parser.New(parser.Default), out: new(strings.Builder), block: 1}
	return func() string { return l.link(raw()) }
}

func (l *fileLinker) link(src string) string {
	if src == l.src {
		return l.out.String()
	}
	streaming := l.src != ""
	grown := strings.HasPrefix(src, l.src)
	l.doc.Set(src)
	l.src = src
	if !grown || l.block > 1 && !l.settled() || strings.Contains(src[l.start:], "]:") {
		l.head, l.block, l.start = 0, 1, 0
	}
	last := l.block
	for last < l.doc.Len() && l.doc.Block(last).Next < l.doc.Len() {
		last = l.doc.Block(last).Next
	}
	var fresh strings.Builder
	settled := 0
	if last > l.block {
		end := l.doc.Block(last).Start
		linkFileCodeSpans(l.doc, &fresh, l.block, last, l.start, end)
		l.block, l.start, settled = last, end, fresh.Len()
	}
	linkFileCodeSpans(l.doc, &fresh, l.block, l.doc.Len(), l.start, len(src))
	if more, ok := strings.CutPrefix(fresh.String(), l.out.String()[l.head:]); ok {
		l.out.WriteString(more)
	} else {
		head := l.out.String()[:l.head]
		l.out = new(strings.Builder)
		size := len(head) + fresh.Len()
		if streaming && grown {
			size *= 2
		}
		l.out.Grow(size)
		l.out.WriteString(head)
		l.out.WriteString(fresh.String())
	}
	l.head += settled
	return l.out.String()
}

func (l *fileLinker) settled() bool {
	if l.block >= l.doc.Len() {
		return false
	}
	b := l.doc.Block(l.block)
	return b.Parent == 0 && b.Start == l.start
}

func linkFileCodeSpans(d *parser.Document, b *strings.Builder, from, to, start, end int) {
	src := d.Source()
	last := start
	for i := from; i < to; i++ {
		switch d.Block(i).Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
		default:
			continue
		}
		inl := d.Inlines(i)
		for k := 0; k < len(inl); k++ {
			n := &inl[k]
			switch n.Kind {
			case parser.Link, parser.Image:
				k = n.Next - 1
			case parser.Code:
				target, ok := inlineCodeFilePath(n.Text)
				if !ok || n.Start < last {
					continue
				}
				b.WriteString(src[last:n.Start])
				b.WriteString(partLink(fileLinkLabel(target), "file", target, target))
				last = n.End
			}
		}
	}
	b.WriteString(src[last:end])
}

type localLinkTarget struct {
	path    string
	line    int
	column  int
	endLine int
	isDir   bool
}

func pathExistsOnDisk(p string) (os.FileInfo, bool) {
	info, err := os.Stat(p)
	if err != nil {
		return nil, false
	}
	return info, true
}

func parseMarkdownLocalLink(dest, cwd string) (localLinkTarget, bool) {
	s := strings.TrimSpace(dest)
	if s == "" || strings.HasPrefix(s, "#") || isWebLink(s) || kit.HasNonFileScheme(s) {
		return localLinkTarget{}, false
	}
	slashed, ok := kit.UnescapeAndStripFileScheme(s)
	if !ok {
		return localLinkTarget{}, false
	}
	isDirHint := strings.HasSuffix(slashed, "/")
	hadFileScheme := len(s) >= 5 && strings.EqualFold(s[:5], "file:")
	hadTilde := slashed == "~" || strings.HasPrefix(slashed, "~/")
	hadRelativePrefix := strings.HasPrefix(slashed, "./") || strings.HasPrefix(slashed, "../")
	hadAbsPrefix := strings.HasPrefix(slashed, "/") || fileWindowsAbs.MatchString(slashed)

	fp := parseFilePosition(slashed)
	hasPosition := fp.line > 0
	norm, ok := kit.NormalizeLocalPath(fp.path)
	if !ok {
		return localLinkTarget{}, false
	}
	resolved, ok := kit.ResolveLocalPath(norm, cwd)
	if !ok {
		return localLinkTarget{}, false
	}
	info, exists := pathExistsOnDisk(resolved)
	explicit := hadFileScheme || hadTilde || hadRelativePrefix || hadAbsPrefix
	bareSlash := filepath.ToSlash(norm)
	base := fileBasename(bareSlash)
	first, _, _ := strings.Cut(bareSlash, "/")

	if !explicit && !exists {
		if strings.EqualFold(first, "localhost") || fileNumericDotted.MatchString(first) {
			return localLinkTarget{}, false
		}
		if looksLikeHostname(first, hasPosition) {
			return localLinkTarget{}, false
		}
		if !hasPosition && !isDirHint && !strings.Contains(bareSlash, "/") && !fileExtension.MatchString(base) && !extensionlessFiles[base] {
			return localLinkTarget{}, false
		}
	}
	isDir := isDirHint || (exists && info.IsDir())
	if !explicit && !exists && !isDir && !hasPosition && !strings.Contains(bareSlash, "/") && !fileExtension.MatchString(base) && !extensionlessFiles[base] {
		return localLinkTarget{}, false
	}
	return localLinkTarget{
		path:    resolved,
		line:    fp.line,
		column:  fp.column,
		endLine: fp.endLine,
		isDir:   isDir,
	}, true
}
