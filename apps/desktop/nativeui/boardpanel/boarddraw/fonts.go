package boarddraw

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/tdewolff/font"
)

const (
	emojiFamily = "Segoe UI Emoji"
	cjkFamily   = "Xiaolai"
)

type family struct {
	name       string
	unitsPerEm float64
	ascender   float64
	descender  float64
	lineHeight float64
	cjk        bool
}

var families = map[int]family{
	1: {name: "Virgil", unitsPerEm: 1000, ascender: 886, descender: -374, lineHeight: 1.25},
	2: {name: "Liberation", unitsPerEm: 2048, ascender: 1577, descender: -471, lineHeight: 1.15},
	3: {name: "Cascadia", unitsPerEm: 2048, ascender: 1900, descender: -480, lineHeight: 1.2},
	5: {name: "Excalifont", unitsPerEm: 1000, ascender: 886, descender: -374, lineHeight: 1.25, cjk: true},
	6: {name: "Nunito", unitsPerEm: 1000, ascender: 1011, descender: -353, lineHeight: 1.35},
	7: {name: "Lilita", unitsPerEm: 1000, ascender: 923, descender: -220, lineHeight: 1.15},
	8: {name: "ComicShanns", unitsPerEm: 1000, ascender: 750, descender: -250, lineHeight: 1.25},
	9: {name: "Liberation", unitsPerEm: 2048, ascender: 1854, descender: -434, lineHeight: 1.15},
}

func familyOf(id int) family {
	if f, ok := families[id]; ok {
		return f
	}
	return families[defaultFontFamilyExcalifont]
}

type runeRange struct{ lo, hi rune }

type face struct {
	file   string
	ranges []runeRange
	load   func() string
}

func (f *face) covers(r rune) bool {
	if len(f.ranges) == 0 {
		return true
	}
	for _, span := range f.ranges {
		if r >= span.lo && r <= span.hi {
			return true
		}
	}
	return false
}

type Fonts struct {
	files fs.FS
	faces func() map[string][]*face
}

func NewFonts(files fs.FS) *Fonts {
	f := &Fonts{files: files}
	f.faces = sync.OnceValue(f.index)
	return f
}

func (f *Fonts) index() map[string][]*face {
	var listed map[string][]struct {
		File  string `json:"file"`
		Range string `json:"range"`
	}
	raw, err := fs.ReadFile(f.files, "index.json")
	if err != nil || json.Unmarshal(raw, &listed) != nil {
		return nil
	}
	out := make(map[string][]*face, len(listed))
	for name, entries := range listed {
		for _, entry := range entries {
			it := &face{file: entry.File, ranges: parseRanges(entry.Range)}
			it.load = sync.OnceValue(func() string {
				registered, err := f.register(it.file)
				if err != nil {
					return ""
				}
				return registered
			})
			out[name] = append(out[name], it)
		}
	}
	return out
}

func (f *Fonts) register(file string) (string, error) {
	packed, err := fs.ReadFile(f.files, file)
	if err != nil {
		return "", err
	}
	data, err := font.ParseWOFF2(packed)
	if err != nil {
		return "", fmt.Errorf("%s: %w", file, err)
	}
	name := "board-" + strings.TrimSuffix(path.Base(file), path.Ext(file))
	return name, ui.RegisterFont(data, name)
}

func parseRanges(text string) []runeRange {
	var out []runeRange
	for part := range strings.SplitSeq(text, ",") {
		lo, hi, wide := strings.Cut(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(part)), "U+"), "-")
		from, err := strconv.ParseInt(lo, 16, 32)
		if err != nil {
			continue
		}
		to := from
		if wide {
			if to, err = strconv.ParseInt(hi, 16, 32); err != nil {
				continue
			}
		}
		out = append(out, runeRange{rune(from), rune(to)})
	}
	return out
}

func (f *Fonts) stack(id int, text string) string {
	fam := familyOf(id)
	sources := []string{fam.name}
	if fam.cjk {
		sources = append(sources, cjkFamily)
	}
	used := make([][]string, len(sources))
	seen := map[*face]bool{}
	for _, r := range text {
		for i, name := range sources {
			it := f.find(name, r)
			if it == nil {
				continue
			}
			if !seen[it] {
				seen[it] = true
				if registered := it.load(); registered != "" {
					used[i] = append(used[i], registered)
				}
			}
			break
		}
	}
	var names []string
	for _, group := range used {
		names = append(names, group...)
	}
	return strings.Join(append(names, emojiFamily), ", ")
}

func (f *Fonts) find(name string, r rune) *face {
	if f == nil {
		return nil
	}
	for _, it := range f.faces()[name] {
		if it.covers(r) {
			return it
		}
	}
	return nil
}
