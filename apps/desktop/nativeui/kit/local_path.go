package kit

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	maxUnescapePasses = 8
	maxSymlinkHops    = 16
)

var safeOpenExtensions = map[string]bool{
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".ppt": true, ".pptx": true, ".odt": true, ".ods": true, ".odp": true,
	".rtf": true, ".epub": true, ".csv": true, ".tsv": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".bmp": true, ".ico": true, ".tif": true, ".tiff": true, ".avif": true,
	".heic": true, ".heif": true, ".psd": true,
	".mp3": true, ".wav": true, ".flac": true, ".aac": true, ".m4a": true,
	".ogg": true, ".opus": true, ".mp4": true, ".mov": true, ".m4v": true,
	".webm": true, ".mkv": true, ".avi": true,
	".txt": true, ".md": true, ".markdown": true, ".mdx": true, ".rst": true,
	".log": true, ".json": true, ".jsonc": true, ".yaml": true, ".yml": true,
	".toml": true, ".xml": true, ".ini": true, ".cfg": true, ".conf": true,
	".sql": true, ".graphql": true, ".gql": true, ".proto": true, ".prisma": true,
	".go": true, ".ts": true, ".tsx": true, ".mts": true, ".cts": true,
	".rs": true, ".java": true, ".kt": true, ".kts": true,
	".c": true, ".cc": true, ".cpp": true, ".cxx": true, ".h": true,
	".hh": true, ".hpp": true, ".cs": true, ".swift": true,
	".zig": true, ".nim": true, ".ex": true, ".exs": true, ".erl": true,
	".clj": true, ".scala": true, ".r": true, ".dart": true, ".vue": true,
	".svelte": true, ".astro": true, ".css": true, ".scss": true, ".sass": true,
	".less": true, ".diff": true, ".patch": true, ".env": true,
	".editorconfig": true, ".gitignore": true, ".gitattributes": true, ".gitmodules": true,
}

func HasNonFileScheme(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	lower := strings.ToLower(s)
	for _, prefix := range []string{"mailto:", "javascript:", "data:", "tel:", "about:", "blob:", "vbscript:"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	if i := strings.Index(s, "://"); i > 0 {
		scheme := s[:i]
		if !strings.EqualFold(scheme, "file") && isSchemeName(scheme) {
			return true
		}
	}
	return false
}

func isSchemeName(s string) bool {
	if len(s) < 2 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isLetter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLetter {
			return false
		}
		if !isLetter && !isDigit && c != '+' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}

func isWindowsDrivePrefix(s string) bool {
	return len(s) >= 2 &&
		(s[0] >= 'a' && s[0] <= 'z' || s[0] >= 'A' && s[0] <= 'Z') &&
		s[1] == ':' &&
		(len(s) == 2 || s[2] == '/')
}

func unescapeRepeated(raw string, strict bool) (string, bool) {
	cur := raw
	for range maxUnescapePasses {
		next, err := url.PathUnescape(cur)
		if err != nil {
			lower := strings.ToLower(cur)
			if strict || strings.Contains(lower, "%2f") || strings.Contains(lower, "%5c") || strings.Contains(lower, "%00") {
				return "", false
			}
			return cur, true
		}
		if next == cur {
			return cur, true
		}
		cur = next
	}
	return "", false
}

func hasUnsafeEncodedSeparator(s string) bool {
	if strings.ContainsRune(s, 0) {
		return true
	}
	return strings.HasPrefix(s, "//") || strings.HasPrefix(s, `\\`)
}

func stripFileScheme(s string) (string, bool) {
	if len(s) < 5 || !strings.EqualFold(s[:5], "file:") {
		return s, true
	}
	if len(s) >= 7 && strings.EqualFold(s[:7], "file://") {
		rest := s[7:]
		if rest == "" {
			return "", false
		}
		rest = strings.ReplaceAll(rest, `\`, "/")
		if strings.HasPrefix(rest, "/") {
			if strings.HasPrefix(rest, "//") {
				return "", false
			}
			if len(rest) > 1 && isWindowsDrivePrefix(rest[1:]) {
				return rest[1:], true
			}
			return rest, true
		}
		host, tail, hasSlash := strings.Cut(rest, "/")
		if !strings.EqualFold(host, "localhost") {
			return "", false
		}
		if !hasSlash {
			return "", false
		}
		pathPart := "/" + tail
		if strings.HasPrefix(pathPart, "//") {
			return "", false
		}
		if len(pathPart) > 1 && isWindowsDrivePrefix(pathPart[1:]) {
			return pathPart[1:], true
		}
		return pathPart, true
	}
	rest := strings.ReplaceAll(s[5:], `\`, "/")
	if strings.HasPrefix(rest, "//") {
		return "", false
	}
	if len(rest) > 1 && isWindowsDrivePrefix(rest[1:]) {
		return rest[1:], true
	}
	return rest, true
}

func expandHomeSlash(p string) (string, bool) {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p, true
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false
	}
	homeSlash := strings.ReplaceAll(home, `\`, "/")
	if strings.HasPrefix(homeSlash, "//") || strings.ContainsRune(homeSlash, 0) {
		return "", false
	}
	if p == "~" {
		return homeSlash, true
	}
	return strings.TrimRight(homeSlash, "/") + p[1:], true
}

func UnescapeAndStripFileScheme(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || hasUnsafeEncodedSeparator(s) {
		return "", false
	}
	strict := len(s) >= 5 && strings.EqualFold(s[:5], "file:")
	unescaped, ok := unescapeRepeated(s, strict)
	if !ok {
		return "", false
	}
	if hasUnsafeEncodedSeparator(unescaped) {
		return "", false
	}
	if HasNonFileScheme(unescaped) {
		return "", false
	}
	stripped, ok := stripFileScheme(unescaped)
	if !ok {
		return "", false
	}
	slashed := strings.ReplaceAll(stripped, `\`, "/")
	if slashed == "" || hasUnsafeEncodedSeparator(slashed) {
		return "", false
	}
	return slashed, true
}

func IsBlockedLocalPath(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	if strings.ContainsRune(s, 0) || strings.HasPrefix(s, "//") || strings.HasPrefix(s, `\\`) {
		return true
	}
	isFile := len(s) >= 5 && strings.EqualFold(s[:5], "file:")
	if isFile {
		_, ok := NormalizeLocalPath(s)
		return !ok
	}
	if HasNonFileScheme(s) {
		return false
	}
	unescaped, ok := unescapeRepeated(s, false)
	if !ok {
		return true
	}
	slashed := strings.ReplaceAll(unescaped, `\`, "/")
	return hasUnsafeEncodedSeparator(unescaped) || strings.HasPrefix(slashed, "//") || len(filepath.VolumeName(filepath.FromSlash(slashed))) > len("C:")
}

func NormalizeLocalPath(raw string) (string, bool) {
	slashed, ok := UnescapeAndStripFileScheme(raw)
	if !ok {
		return "", false
	}
	expanded, ok := expandHomeSlash(slashed)
	if !ok {
		return "", false
	}
	if expanded == "" || strings.ContainsRune(expanded, 0) || strings.HasPrefix(expanded, "//") {
		return "", false
	}
	native := filepath.FromSlash(expanded)
	if len(filepath.VolumeName(native)) > len("C:") {
		return "", false
	}
	cleaned := filepath.Clean(native)
	if cleaned == "" || strings.ContainsRune(cleaned, 0) || strings.HasPrefix(filepath.ToSlash(cleaned), "//") {
		return "", false
	}
	if len(filepath.VolumeName(cleaned)) > len("C:") {
		return "", false
	}
	return cleaned, true
}

func ResolveLocalPath(raw, cwd string) (string, bool) {
	norm, ok := NormalizeLocalPath(raw)
	if !ok {
		return "", false
	}
	if filepath.IsAbs(norm) || strings.HasPrefix(filepath.ToSlash(norm), "/") {
		return norm, true
	}
	if strings.TrimSpace(cwd) == "" {
		return norm, true
	}
	base, ok := NormalizeLocalPath(cwd)
	if !ok {
		return "", false
	}
	joined := filepath.Clean(filepath.Join(base, norm))
	if strings.ContainsRune(joined, 0) || strings.HasPrefix(filepath.ToSlash(joined), "//") || len(filepath.VolumeName(joined)) > len("C:") {
		return "", false
	}
	return joined, true
}

func evalSymlinksBestEffort(abs string, depth int) string {
	if depth <= 0 {
		return abs
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	cur := abs
	var tail []string
	for {
		fi, err := os.Lstat(cur)
		if err == nil {
			if fi.Mode()&os.ModeSymlink != 0 {
				if linkTarget, rerr := os.Readlink(cur); rerr == nil {
					if !filepath.IsAbs(linkTarget) {
						linkTarget = filepath.Join(filepath.Dir(cur), linkTarget)
					}
					next := filepath.Clean(linkTarget)
					for i := len(tail) - 1; i >= 0; i-- {
						next = filepath.Join(next, tail[i])
					}
					return evalSymlinksBestEffort(filepath.Clean(next), depth-1)
				}
			}
			return abs
		}
		if !errors.Is(err, os.ErrNotExist) {
			return abs
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			for i := len(tail) - 1; i >= 0; i-- {
				real = filepath.Join(real, tail[i])
			}
			return real
		}
	}
}

func canonicalPath(p string) (string, bool) {
	norm, ok := NormalizeLocalPath(p)
	if !ok {
		return "", false
	}
	abs, err := filepath.Abs(norm)
	if err != nil {
		return "", false
	}
	abs = evalSymlinksBestEffort(abs, maxSymlinkHops)
	if strings.ContainsRune(abs, 0) || strings.HasPrefix(filepath.ToSlash(abs), "//") || len(filepath.VolumeName(abs)) > len("C:") {
		return "", false
	}
	return filepath.Clean(abs), true
}

func pathCompareKey(p string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(p)
	}
	return p
}

func trailingRelComponents(absPath string, count int) string {
	parts := make([]string, count)
	cur := absPath
	for i := count - 1; i >= 0; i-- {
		parts[i] = filepath.Base(cur)
		cur = filepath.Dir(cur)
	}
	return strings.Join(parts, "/")
}

func RelPathWithin(target, base string) (string, bool) {
	if strings.TrimSpace(target) == "" || strings.TrimSpace(base) == "" {
		return "", false
	}
	targetReal, ok := canonicalPath(target)
	if !ok {
		return "", false
	}
	baseReal, ok := canonicalPath(base)
	if !ok {
		return "", false
	}
	rel, err := filepath.Rel(pathCompareKey(baseReal), pathCompareKey(targetReal))
	if err != nil {
		return "", false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	if rel == "." || rel == "" {
		return ".", true
	}
	if runtime.GOOS != "windows" {
		return filepath.ToSlash(rel), true
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	return trailingRelComponents(targetReal, len(parts)), true
}

func IsPathWithin(target, base string) bool {
	_, ok := RelPathWithin(target, base)
	return ok
}

func IsPathWithinAny(target string, bases []string) bool {
	for _, base := range bases {
		if IsPathWithin(target, base) {
			return true
		}
	}
	return false
}

func PiggyAttachmentDirs() []string {
	dirs := []string{filepath.Join(os.TempDir(), "piggy-attachments")}
	if p := theme.StateFilePath("native-composer.json"); p != "" {
		dirs = append(dirs, filepath.Join(filepath.Dir(p), "native-composer-blobs"))
	}
	return dirs
}

func CanOpenExternally(raw string) bool {
	norm, ok := NormalizeLocalPath(raw)
	if !ok {
		return false
	}
	trimmed := strings.TrimRight(norm, " .")
	if trimmed == "" {
		return false
	}
	ext := strings.ToLower(filepath.Ext(trimmed))
	if ext == "" {
		return false
	}
	return safeOpenExtensions[ext]
}

func IsHTMLFilePath(raw string) bool {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), " .")
	switch strings.ToLower(filepath.Ext(trimmed)) {
	case ".html", ".htm":
		return true
	default:
		return false
	}
}

func LocalFileURL(raw string) (string, bool) {
	norm, ok := NormalizeLocalPath(raw)
	if !ok {
		return "", false
	}
	slashed := strings.ReplaceAll(norm, `\`, "/")
	if isWindowsDrivePrefix(slashed) {
		slashed = "/" + slashed
	} else if !strings.HasPrefix(slashed, "/") {
		return "", false
	}
	if strings.HasPrefix(slashed, "//") {
		return "", false
	}
	return (&url.URL{Scheme: "file", Path: slashed}).String(), true
}
