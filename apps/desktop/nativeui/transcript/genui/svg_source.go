package genui

import (
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	errSVGRoot   = errors.New("the root element must be <svg>")
	errSVGView   = errors.New("the root <svg> needs a viewBox with a positive width and height")
	svgThemedRe  = regexp.MustCompile(`var\(\s*--|currentColor|prefers-color-scheme`)
	svgPlainText = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
)

type svgBox struct{ x, y, w, h float64 }

func (b svgBox) right() float64  { return b.x + b.w }
func (b svgBox) bottom() float64 { return b.y + b.h }

func (b svgBox) grown(by float64) svgBox {
	return svgBox{b.x - by, b.y - by, b.w + 2*by, b.h + 2*by}
}

type svgNode struct {
	name   string
	text   string
	attrs  []xml.Attr
	kids   []*svgNode
	parent *svgNode
}

func rawName(name xml.Name) string {
	if name.Space == "" {
		return name.Local
	}
	return name.Space + ":" + name.Local
}

func parseSVGTree(source string) (*svgNode, error) {
	dec := xml.NewDecoder(strings.NewReader(source))
	var root, open *svgNode
	for {
		token, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch token := token.(type) {
		case xml.StartElement:
			node := &svgNode{name: rawName(token.Name), attrs: token.Copy().Attr, parent: open}
			if open != nil {
				open.kids = append(open.kids, node)
			} else if root == nil {
				root = node
			}
			open = node
		case xml.EndElement:
			if open == nil {
				return nil, errSVGRoot
			}
			open = open.parent
		case xml.CharData:
			if open != nil {
				open.kids = append(open.kids, &svgNode{text: string(token), parent: open})
			}
		}
	}
	if root == nil || root.name != "svg" {
		return nil, errSVGRoot
	}
	return root, nil
}

func (n *svgNode) attr(name string) string {
	for _, a := range n.attrs {
		if rawName(a.Name) == name {
			return a.Value
		}
	}
	return ""
}

func (n *svgNode) setAttr(name, value string) {
	for i := range n.attrs {
		if rawName(n.attrs[i].Name) == name {
			n.attrs[i].Value = value
			return
		}
	}
	n.attrs = append(n.attrs, xml.Attr{Name: xml.Name{Local: name}, Value: value})
}

func (n *svgNode) defaultAttr(name, value string) {
	if n.attr(name) == "" {
		n.setAttr(name, value)
	}
}

func (n *svgNode) write(out *strings.Builder, keep func(*svgNode) bool) {
	if keep != nil && !keep(n) {
		return
	}
	if n.name == "" {
		out.WriteString(svgPlainText.Replace(n.text))
		return
	}
	out.WriteString("<" + n.name)
	for _, a := range n.attrs {
		out.WriteString(" " + rawName(a.Name) + `="` + svgPlainText.Replace(a.Value) + `"`)
	}
	out.WriteString(">")
	for _, kid := range n.kids {
		kid.write(out, keep)
	}
	out.WriteString("</" + n.name + ">")
}

func (n *svgNode) viewBox() (svgBox, error) {
	fields := strings.FieldsFunc(n.attr("viewBox"), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == '\r' })
	if len(fields) != 4 {
		return svgBox{}, errSVGView
	}
	var v [4]float64
	for i, field := range fields {
		n, err := strconv.ParseFloat(field, 64)
		if err != nil {
			return svgBox{}, errSVGView
		}
		v[i] = n
	}
	if !(v[2] > 0 && v[3] > 0 && v[2] < 1e5 && v[3] < 1e5) {
		return svgBox{}, errSVGView
	}
	return svgBox{v[0], v[1], v[2], v[3]}, nil
}

func svgNumber(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func svgVars(sc theme.Scheme) string {
	var out strings.Builder
	for _, v := range []struct {
		name  string
		color style.Color
	}{
		{"background", sc.Background},
		{"foreground", sc.Text},
		{"muted", sc.TextMuted},
		{"surface", sc.Surface},
		{"border", sc.Border},
		{"accent", sc.AccentInk},
		{"accent-surface", sc.Background.Mix(sc.AccentInk, 0.1)},
		{"success", sc.Success},
		{"warning", sc.Warning},
		{"danger", sc.Danger},
	} {
		out.WriteString("--" + v.name + ":" + theme.ColorHex(v.color) + ";")
	}
	return out.String()
}

func prepareSVG(source, font string, light, dark theme.Scheme) (*svgNode, svgBox, error) {
	root, err := parseSVGTree(source)
	if err != nil {
		return nil, svgBox{}, err
	}
	view, err := root.viewBox()
	if err != nil {
		return nil, svgBox{}, err
	}
	if font == "" {
		font = theme.DefaultUIFont
	}
	root.defaultAttr("xmlns", "http://www.w3.org/2000/svg")
	root.defaultAttr("font-family", font)
	var head *svgNode
	if svgThemedRe.MatchString(source) {
		root.defaultAttr("fill", "var(--foreground)")
		css := ":root{" + svgVars(light) + "}@media (prefers-color-scheme:dark){:root{" + svgVars(dark) + "}}"
		head = &svgNode{name: "style", parent: root, kids: []*svgNode{{text: css}}}
	} else {
		head = &svgNode{name: "rect", parent: root}
		head.setAttr("x", svgNumber(view.x))
		head.setAttr("y", svgNumber(view.y))
		head.setAttr("width", svgNumber(view.w))
		head.setAttr("height", svgNumber(view.h))
		head.setAttr("rx", "8")
		head.setAttr("fill", "#FFFFFF")
	}
	root.kids = append([]*svgNode{head}, root.kids...)
	return root, view, nil
}

func drawSVG(root *svgNode, keep func(*svgNode) bool) (*ui.SVG, error) {
	var out strings.Builder
	root.write(&out, keep)
	return ui.ParseSVG([]byte(out.String()))
}

func themedSVG(source, font string) (*ui.SVG, error) {
	root, _, err := prepareSVG(source, font, theme.ActiveScheme(false), theme.ActiveScheme(true))
	if err != nil {
		return nil, err
	}
	return drawSVG(root, nil)
}
