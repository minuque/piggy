package theme

import (
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type fontCache struct {
	mu      sync.Mutex
	started bool
	ready   bool
	all     []string
	mono    []string
}

var sysFonts fontCache

func EnsureSystemFontsLoaded(onReady func()) {
	sysFonts.mu.Lock()
	if sysFonts.started {
		sysFonts.mu.Unlock()
		return
	}
	sysFonts.started = true
	sysFonts.mu.Unlock()

	go func() {
		raw := listInstalledFontNames()
		all := normalizeFontFamilies(raw)
		mono := make([]string, 0, len(all)/4)
		for _, family := range all {
			if isMonospaceFamily(family) {
				mono = append(mono, family)
			}
		}
		sysFonts.mu.Lock()
		sysFonts.all = all
		sysFonts.mono = mono
		sysFonts.ready = true
		sysFonts.mu.Unlock()
		if onReady != nil {
			onReady()
		}
	}()
}

func SystemFonts() ([]string, []string, bool) {
	sysFonts.mu.Lock()
	defer sysFonts.mu.Unlock()
	return sysFonts.all, sysFonts.mono, sysFonts.ready
}

func isMonospaceFamily(family string) bool {
	st := style.Of(style.Font(family), style.FontSize(16))
	w1 := ui.ShapeText("iiiiii", st, 0).Width
	w2 := ui.ShapeText("WWWWWW", st, 0).Width
	return w1 > 0 && math.Abs(float64(w1-w2)) < 0.5
}

var fontStyleSuffixes = []string{
	" ExtraLight", " UltraLight", " SemiLight", " DemiLight",
	" ExtraBold", " UltraBold", " SemiBold", " DemiBold",
	" SemiCondensed", " ExtraCondensed", " Condensed",
	" Regular", " Normal", " Book", " Roman",
	" Thin", " Hairline", " Light", " Medium", " Bold", " Heavy", " Black",
	" Italic", " Oblique", " Slanted", " Narrow",
}

func normalizeFontFamilies(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, entry := range raw {
		cleaned := stripFontFormatTag(entry)
		for _, part := range strings.Split(cleaned, "&") {
			name := stripFontStyleSuffix(strings.TrimSpace(part))
			if name == "" || strings.HasPrefix(name, "@") {
				continue
			}
			key := strings.ToLower(name)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, name)
		}
	}
	slices.SortFunc(out, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return out
}

func stripFontFormatTag(s string) string {
	s = strings.TrimSpace(s)
	for {
		i := strings.LastIndexByte(s, '(')
		if i < 0 || !strings.HasSuffix(s, ")") {
			break
		}
		tag := strings.ToLower(strings.TrimSpace(s[i+1 : len(s)-1]))
		if strings.Contains(tag, "truetype") || strings.Contains(tag, "opentype") ||
			strings.Contains(tag, "all res") || strings.Contains(tag, "type 1") ||
			strings.Contains(tag, "vga") || strings.Contains(tag, "8514") {
			s = strings.TrimSpace(s[:i])
			continue
		}
		break
	}
	return s
}

func stripFontStyleSuffix(s string) string {
	for {
		trimmed := false
		lower := strings.ToLower(s)
		for _, suffix := range fontStyleSuffixes {
			if len(s) > len(suffix) && strings.HasSuffix(lower, strings.ToLower(suffix)) {
				s = strings.TrimSpace(s[:len(s)-len(suffix)])
				trimmed = true
				break
			}
		}
		if !trimmed {
			return s
		}
	}
}
