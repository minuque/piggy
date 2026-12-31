package boarddraw

import (
	"math"
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	boundTextPadding      = 5
	arrowLabelMinWidth    = 11
	arrowLabelWidthFactor = 0.7
)

type typesetter struct {
	fonts *Fonts
	shape func(text string, st style.Attr, width float32) *ui.TextLayout
}

func (t typesetter) line(text string, id int, size float64) *ui.TextLayout {
	return t.shape(text, style.Of(style.Font(t.fonts.stack(id, text)), style.FontSize(float32(size)), style.SingleLine(true)), 0)
}

func (t typesetter) width(text string, id int, size float64) float64 {
	if text == "" {
		return 0
	}
	return float64(t.line(text, id, size).Width)
}

func (t typesetter) measure(text string, id int, size, lineHeight float64) (width, height float64) {
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		width = max(width, t.width(line, id, size))
	}
	return width, float64(len(lines)) * size * lineHeight
}

const (
	closers    = ">)]}.,:;!?…/）］｝〉》｠｣」』】〗〕〙〛＞。．，、〟‥？！：；・〜〞"
	openers    = "<([{（［｛〈《｟｢「『【〖〔〘〚＜〝"
	currencies = "￥￦￡￠＄"
	cjkMarks   = "｀＇＾〃〰〆＃＆＊＋－ー／＼＝｜￤〒￢￣"
)

func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) || strings.ContainsRune(cjkMarks, r)
}

func breaksBetween(a, b rune) bool {
	switch {
	case unicode.IsSpace(a) || unicode.IsSpace(b):
		return true
	case strings.ContainsRune(openers, a), strings.ContainsRune(closers, b):
		return false
	case a == '-':
		return true
	case b == '-':
		return false
	}
	return isCJK(a) || isCJK(b) || strings.ContainsRune(currencies, b) || a > 0xff && strings.ContainsRune(closers, a) || b > 0xff && strings.ContainsRune(openers, b)
}

func tokens(line string) []string {
	var out []string
	start := 0
	var prev rune
	for i, r := range line {
		if i > 0 && breaksBetween(prev, r) {
			out = append(out, line[start:i])
			start = i
		}
		prev = r
	}
	return append(out, line[start:])
}

func (t typesetter) wrap(text string, id int, size, limit float64) string {
	if math.IsNaN(limit) || limit < 0 {
		return text
	}
	var lines []string
	for paragraph := range strings.SplitSeq(text, "\n") {
		if t.width(paragraph, id, size) <= limit {
			lines = append(lines, paragraph)
			continue
		}
		current := ""
		for _, token := range tokens(paragraph) {
			if strings.TrimSpace(token) == "" || t.width(current+token, id, size) <= limit {
				current += token
				continue
			}
			if current != "" {
				lines = append(lines, strings.TrimRightFunc(current, unicode.IsSpace))
				current = ""
			}
			for _, r := range token {
				if next := current + string(r); current == "" || t.width(next, id, size) <= limit {
					current = next
					continue
				}
				lines = append(lines, current)
				current = string(r)
			}
		}
		if current != "" {
			lines = append(lines, strings.TrimRightFunc(current, unicode.IsSpace))
		}
	}
	return strings.Join(lines, "\n")
}

func labelWidth(container, text *element) float64 {
	const inset = boundTextPadding * 2
	switch container.kind {
	case elementTypeArrow:
		return max(arrowLabelWidthFactor*container.width, text.fontSize*arrowLabelMinWidth)
	case elementTypeEllipse:
		return roundUp(container.width/2*math.Sqrt2) - inset
	case elementTypeDiamond:
		return roundUp(container.width/2) - inset
	}
	return container.width - inset
}

func (t typesetter) refresh(text, container *element) {
	next := text.text
	if container != nil {
		next = t.wrap(next, text.fontFamily, text.fontSize, labelWidth(container, text))
	} else if !text.autoResize {
		next = t.wrap(next, text.fontFamily, text.fontSize, text.width)
	}
	width, height := t.measure(next, text.fontFamily, text.fontSize, text.lineHeight)
	if !text.autoResize {
		width = text.width
	}
	if text.textAlign == textAlignCenter && text.verticalAlign == "middle" && container == nil && text.autoResize {
		text.text = next
		text.width, text.height = width, height
		return
	}
	dx, dy := (text.width-width)/2, (text.height-height)/2
	sin, cos := math.Sincos(text.angle)
	switch text.textAlign {
	case textAlignCenter:
		text.x += dx
	case textAlignRight:
		text.x += dx * (1 + cos)
		text.y += dx * sin
	default:
		text.x += dx * (1 - cos)
		text.y -= dx * sin
	}
	text.x += dy * sin
	text.y += dy * (1 - cos)
	text.text, text.width, text.height = next, width, height
}

func (t typesetter) truncate(text string, id int, size, limit float64) string {
	runes := []rune(text)
	for i := len(runes); i > 0; i-- {
		if short := string(runes[:i]) + "..."; t.width(short, id, size) <= limit {
			return short
		}
	}
	return text
}

func (t typesetter) draw(p *ui.Painter, el *element, color style.Color) {
	fam := familyOf(el.fontFamily)
	em := el.fontSize / fam.unitsPerEm
	lineHeight := el.fontSize * el.lineHeight
	baseline := em*fam.ascender + (lineHeight-em*fam.ascender+em*fam.descender)/2
	for i, line := range strings.Split(el.text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		layout := t.line(line, el.fontFamily, el.fontSize)
		if len(layout.Lines) == 0 {
			continue
		}
		x := 0.0
		switch el.textAlign {
		case textAlignCenter:
			x = (el.width - float64(layout.Width)) / 2
		case textAlignRight:
			x = el.width - float64(layout.Width)
		}
		p.Text(layout, float32(x), float32(baseline+float64(i)*lineHeight)-layout.Lines[0].Baseline, color)
	}
}

func (f *Fonts) Fit(text string, id int, size, lineHeight, room float64) (wrapped string, width, height float64) {
	ui.RenderDraw(1, 1, 1, func(p *ui.Painter, _ ui.Rect) {
		t := typesetter{fonts: f, shape: p.ShapeText}
		wrapped = text
		if room > 0 {
			wrapped = t.wrap(text, id, size, room)
		}
		width, height = t.measure(wrapped, id, size, lineHeight)
	})
	return wrapped, width, height
}

func (f *Fonts) Stack(id int, text string) string { return f.stack(id, text) }
