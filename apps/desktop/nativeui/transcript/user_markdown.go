package transcript

import (
	"net/url"
	"strings"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const userPartScheme = "piggy-part:"

type userPartLink struct {
	kind    string
	payload string
}

func userPartDest(kind, payload string) string {
	return userPartScheme + kind + ":" + url.QueryEscape(payload)
}

func parseUserPartDest(dest string) (userPartLink, bool) {
	rest, ok := strings.CutPrefix(dest, userPartScheme)
	if !ok {
		return userPartLink{}, false
	}
	kind, raw, ok := strings.Cut(rest, ":")
	if !ok {
		return userPartLink{}, false
	}
	payload, err := url.QueryUnescape(raw)
	if err != nil {
		return userPartLink{}, false
	}
	return userPartLink{kind: kind, payload: payload}, true
}

func escapeMarkdownText(s string) string {
	runes := []rune(s)
	wordy := func(i int) bool {
		return i >= 0 && i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]))
	}
	var b strings.Builder
	for i, r := range runes {
		if strings.ContainsRune("\\`*[]<>&~$|", r) || r == '_' && !(wordy(i-1) && wordy(i+1)) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

var titleEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "&", "&amp;", "\r\n", "&#10;", "\n", "&#10;", "\r", "&#10;")

func partLink(label, kind, payload, title string) string {
	quoted := titleEscaper.Replace(strings.TrimSpace(title))
	return "[" + escapeMarkdownText(label) + "](" + userPartDest(kind, payload) + ` "` + quoted + `")`
}

func inlineCode(s string) string {
	fence := "`"
	for strings.Contains(s, fence) {
		fence += "`"
	}
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		return fence + " " + s + " " + fence
	}
	return fence + s + fence
}

func userPartsMarkdown(parts []session.UserPart) string {
	var b strings.Builder
	for _, part := range parts {
		switch part.Kind {
		case session.UserPartText:
			b.WriteString(part.Text)
		case session.UserPartMention:
			kind := "file"
			if part.IsDir {
				kind = "dir"
			}
			b.WriteString(partLink(part.Label, kind, part.Path, part.Path))
		case session.UserPartAttachment:
			b.WriteString(partLink(part.Label, "attachment", part.Path, part.Path))
		case session.UserPartSessionRef:
			b.WriteString(partLink(part.Label, "session", part.SessionID, part.Label))
		case session.UserPartTerminalRef:
			b.WriteString(partLink(part.Label, "terminal", part.Quote, part.Quote))
		case session.UserPartBrowserRef:
			b.WriteString(partLink(part.Label, "browser", part.Quote, part.Quote))
		case session.UserPartCodeRef:
			b.WriteString(partLink(part.Label, "code", part.URL, part.Quote))
		case session.UserPartBoardRef:
			b.WriteString(partLink(part.Label, "board", part.Quote, part.Quote))
		case session.UserPartCommand:
			b.WriteString(inlineCode("/" + part.Label))
		case session.UserPartLink:
			b.WriteString("[" + escapeMarkdownText(part.Label) + "](<" + strings.ReplaceAll(part.URL, ">", "%3E") + ">)")
		}
	}
	return hardLineBreaks(b.String())
}

func hardLineBreaks(src string) string {
	lines := strings.Split(src, "\n")
	fence := ""
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if len(line)-len(strings.TrimLeft(line, " ")) <= 3 && len(trimmed) >= 3 {
			if mark := trimmed[:3]; fence == "" && (mark == "```" || mark == "~~~") {
				fence = mark
				continue
			} else if fence != "" && strings.Trim(trimmed, fence[:1]) == "" {
				fence = ""
				continue
			}
		}
		if fence != "" || i+1 >= len(lines) || trimmed == "" || strings.TrimSpace(lines[i+1]) == "" {
			continue
		}
		if !strings.HasSuffix(line, "  ") && !strings.HasSuffix(line, "\\") {
			lines[i] = line + "  "
		}
	}
	return strings.Join(lines, "\n")
}

func (s *State) openPartLink(dest string) bool {
	p, ok := parseUserPartDest(dest)
	if !ok {
		return false
	}
	if p.payload == "" {
		return true
	}
	switch p.kind {
	case "session":
		if s.hub != nil {
			s.hub.SelectSession(p.payload)
		}
		return true
	case "code":
		if chip, ok := session.ParseDraftChip(p.payload, ""); ok && s.OnOpenCode != nil {
			if code, ok := chip.(session.CodeQuote); ok {
				s.OnOpenCode(code)
			}
		}
		return true
	case "file":
		if s.OnOpenFile != nil {
			fp := parseFilePosition(p.payload)
			s.OnOpenFile(fp.path, fp.line)
			return true
		}
	}
	mygo.Clipboard.WriteText(p.payload)
	if s.uiCtx != nil {
		s.uiCtx.AddToast(ui.Toast{Title: locales.PathCopied(), Type: "success"})
	}
	return true
}

func partLinkColor(dest string) (style.Color, bool) {
	if _, ok := parseUserPartDest(dest); ok {
		return theme.Cyan, true
	}
	if isWebLink(dest) {
		return theme.AccentInk, true
	}
	return style.Color{}, false
}

func isWebLink(dest string) bool {
	if len(dest) >= 7 && strings.EqualFold(dest[:7], "http://") {
		return true
	}
	return len(dest) >= 8 && strings.EqualFold(dest[:8], "https://")
}

const (
	linkIconEms       = 1.15
	linkIconGapEms    = 0.25
	linkIconMiddleEms = 0.36
)

func linkInlineIcon(svg *ui.SVG, color style.Color, size float32) markdown.InlineObject {
	icon := size * linkIconEms
	mid := size * linkIconMiddleEms
	return markdown.InlineObject{
		Width:  icon + size*linkIconGapEms,
		Height: mid + icon/2,
		Depth:  icon/2 - mid,
		Draw: func(pt *ui.Painter, r ui.Rect) {
			pt.Icon(svg, ui.Rect{X: r.X, Y: r.Y + (r.H-icon)/2, W: icon, H: icon}, color)
		},
	}
}

func partLinkIcon(dest string, size float32) (markdown.InlineObject, bool) {
	p, ok := parseUserPartDest(dest)
	if !ok {
		if isWebLink(dest) {
			return linkInlineIcon(theme.GlyphSVG("globe"), theme.AccentInk, size), true
		}
		return markdown.InlineObject{}, false
	}
	name := map[string]string{"file": "file-code", "dir": "folder", "attachment": "paperclip", "session": "message-square", "terminal": "code", "browser": "eye", "board": "palette", "code": "file-code"}[p.kind]
	if name == "" {
		return markdown.InlineObject{}, false
	}
	color, _ := partLinkColor(dest)
	svg := theme.GlyphSVG(name)
	filePath := ""
	switch p.kind {
	case "file":
		filePath = parseFilePosition(p.payload).path
	case "attachment":
		filePath = p.payload
	}
	if filePath != "" {
		if fileSVG := theme.FileIconSVG(filePath); fileSVG != nil {
			svg = fileSVG
		}
	}
	return linkInlineIcon(svg, color, size), true
}

func (s *State) linkMenu(m *ui.Menu, dest string) {
	if _, ok := parseUserPartDest(dest); ok {
		return
	}
	kit.MenuItem(m, locales.LinkCopy(), "", func() { mygo.Clipboard.WriteText(dest) })
	if s.openExternal != nil {
		kit.MenuItem(m, locales.LinkOpen(), "", func() { s.openExternal(dest) })
	}
}

func (s *State) onLink(dest string) bool {
	if s.openPartLink(dest) {
		return true
	}
	if strings.HasPrefix(dest, "#") || s.openExternal == nil {
		return false
	}
	s.openExternal(dest)
	return true
}

func (s *State) userMarkdownOptions() markdown.Options {
	return markdown.Options{
		ShareSelection: true,
		CodeBlock:      s.viewCodeBlock,
		LoadImage: func(rawURL string) (ui.ImageSource, error) {
			return loadMarkdownImage(s.hub, rawURL)
		},
		OnLink:    s.onLink,
		LinkMenu:  s.linkMenu,
		LinkColor: partLinkColor,
		LinkIcon:  partLinkIcon,
	}
}
