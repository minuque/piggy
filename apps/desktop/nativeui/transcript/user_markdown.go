package transcript

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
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
	var b strings.Builder
	for _, r := range s {
		if r < 0x80 && strings.ContainsRune("\\`*_{}[]()<>#+-.!|~&", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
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
	link := func(label, dest string) {
		b.WriteString("[" + escapeMarkdownText(label) + "](" + dest + ")")
	}
	for _, part := range parts {
		switch part.Kind {
		case session.UserPartText:
			b.WriteString(part.Text)
		case session.UserPartMention:
			kind := "file"
			if part.IsDir {
				kind = "dir"
			}
			link(part.Label, userPartDest(kind, part.Path))
		case session.UserPartAttachment:
			link(part.Label, userPartDest("attachment", part.Path))
		case session.UserPartSessionRef:
			link(part.Label, userPartDest("session", part.SessionID))
		case session.UserPartTerminalRef:
			link(part.Label, userPartDest("terminal", part.Quote))
		case session.UserPartBrowserRef:
			link(part.Label, userPartDest("browser", part.Quote))
		case session.UserPartCommand:
			b.WriteString(inlineCode("/" + part.Label))
		case session.UserPartLink:
			link(part.Label, "<"+strings.ReplaceAll(part.URL, ">", "%3E")+">")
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

func (s *State) userMarkdownOptions() markdown.Options {
	open := func(dest string) {
		if s.openExternal != nil {
			s.openExternal(dest)
		}
	}
	return markdown.Options{
		ShareSelection: true,
		CodeBlock:      s.viewCodeBlock,
		LoadImage: func(rawURL string) (ui.ImageSource, error) {
			return loadMarkdownImage(s.hub, rawURL)
		},
		OnLink: func(dest string) {
			p, ok := parseUserPartDest(dest)
			if !ok {
				open(dest)
				return
			}
			switch p.kind {
			case "session":
				if s.hub != nil && p.payload != "" {
					s.hub.SelectSession(p.payload)
				}
			case "file":
				if p.payload == "" {
					return
				}
				if s.OnOpenFile != nil {
					s.OnOpenFile(p.payload)
					return
				}
				mygo.Clipboard.WriteText(p.payload)
				if s.uiCtx != nil {
					s.uiCtx.Toast(locales.PathCopied())
				}
			default:
				if p.payload == "" {
					return
				}
				mygo.Clipboard.WriteText(p.payload)
				if s.uiCtx != nil {
					s.uiCtx.Toast(locales.PathCopied())
				}
			}
		},
		LinkMenu: func(m *ui.Menu, dest string) {
			if _, ok := parseUserPartDest(dest); ok {
				return
			}
			m.Item(locales.LinkCopy()).OnClick(func() { mygo.Clipboard.WriteText(dest) })
			if s.openExternal != nil {
				m.Item(locales.LinkOpen()).OnClick(func() { open(dest) })
			}
		},
		Preview: func(dest string) func(tip ui.Element) {
			p, ok := parseUserPartDest(dest)
			if !ok || p.kind == "session" || p.payload == "" {
				return nil
			}
			return func(tip ui.Element) {
				ui.Text(p.payload).Style(style.FontSize(12))
			}
		},
		LinkColor: func(dest string) (style.Color, bool) {
			p, ok := parseUserPartDest(dest)
			if !ok {
				return style.Color{}, false
			}
			if p.kind == "session" {
				return style.Palette.Accent, true
			}
			return theme.Cyan, true
		},
		LinkIcon: func(dest string, size float32) (markdown.InlineObject, bool) {
			p, ok := parseUserPartDest(dest)
			if !ok {
				return markdown.InlineObject{}, false
			}
			name := map[string]string{"file": "file-code", "dir": "folder", "attachment": "paperclip", "session": "sidebar", "terminal": "code", "browser": "eye"}[p.kind]
			if name == "" {
				return markdown.InlineObject{}, false
			}
			svg := theme.GlyphSVG(name)
			icon := size * 0.9
			return markdown.InlineObject{
				Width:  icon + 3,
				Height: icon * 0.85,
				Depth:  icon * 0.15,
				Draw: func(pt *ui.Painter, r ui.Rect) {
					pt.Icon(svg, ui.Rect{X: r.X, Y: r.Y + (r.H-icon)/2, W: icon, H: icon}, style.Palette.TextMuted)
				},
			}, true
		},
	}
}
