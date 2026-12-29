package transcript

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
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
		case session.UserPartCommitRef:
			b.WriteString(partLink(part.Label, "commit", part.EntryID, part.Quote))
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

func (s *State) localHTMLBrowserURL(rawPath string) (string, bool) {
	if !kit.IsHTMLFilePath(rawPath) || kit.IsBlockedLocalPath(rawPath) {
		return "", false
	}
	resolved, ok := kit.ResolveLocalPath(rawPath, s.activeCwd())
	if !ok {
		return "", false
	}
	info, exists := pathExistsOnDisk(resolved)
	if !exists || info.IsDir() {
		return "", false
	}
	return kit.LocalFileURL(resolved)
}

func (s *State) openFilePreviewDialog(target localLinkTarget) bool {
	if s.OnOpenFileRange != nil {
		s.OnOpenFileRange(target.path, target.line, target.endLine)
		return true
	}
	if s.OnOpenFile != nil {
		s.OnOpenFile(target.path, target.line)
		return true
	}
	return false
}

func (s *State) openFileTarget(target localLinkTarget) bool {
	if target.line == 0 && s.OpenURL != nil {
		if fileURL, ok := s.localHTMLBrowserURL(target.path); ok {
			s.OpenURL(fileURL)
			return true
		}
	}
	return s.openFilePreviewDialog(target)
}

func (s *State) openDirTarget(target localLinkTarget) {
	if s.OnOpenDir != nil {
		s.OnOpenDir(target.path)
		return
	}
	if s.OpenPath != nil {
		s.OpenPath(target.path)
		return
	}
	if s.RevealPath != nil {
		s.RevealPath(target.path)
	}
}

func (s *State) openAttachmentTarget(rawPath string) bool {
	if kit.IsBlockedLocalPath(rawPath) {
		return true
	}
	if s.OnOpenAttachment != nil {
		s.OnOpenAttachment(rawPath)
		return true
	}
	return false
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
	case "attachment":
		if s.openAttachmentTarget(p.payload) {
			return true
		}
	case "dir":
		if kit.IsBlockedLocalPath(p.payload) {
			return true
		}
		if target, ok := parseMarkdownLocalLink(p.payload, s.activeCwd()); ok {
			target.isDir = true
			if s.OnOpenDir != nil || s.OpenPath != nil || s.RevealPath != nil {
				s.openDirTarget(target)
				return true
			}
		}
	case "file":
		if s.OnOpenFileRange != nil || s.OnOpenFile != nil {
			target, ok := parseMarkdownLocalLink(p.payload, s.activeCwd())
			if !ok {
				if kit.IsBlockedLocalPath(p.payload) {
					return true
				}
				fp := parseFilePosition(p.payload)
				norm, normOK := kit.NormalizeLocalPath(fp.path)
				if !normOK {
					return true
				}
				s.openFileTarget(localLinkTarget{path: norm, line: fp.line, endLine: fp.endLine})
				return true
			}
			if target.isDir {
				s.openDirTarget(target)
				return true
			}
			s.openFileTarget(target)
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

func linkInlineIcon(svg *ui.SVG, color style.Color, size float32) markdown.InlineObject {
	icon := theme.InlineIconSize(size)
	mid := size * kit.RefMiddleEms
	return markdown.InlineObject{
		Width:  icon + size*kit.RefGapEms,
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
			return linkInlineIcon(theme.StaticSVG("globe"), theme.AccentInk, size), true
		}
		return markdown.InlineObject{}, false
	}
	filePath := p.payload
	if p.kind == "file" {
		filePath = parseFilePosition(p.payload).path
	}
	svg := kit.RefIcon(p.kind, filePath)
	if svg == nil {
		return markdown.InlineObject{}, false
	}
	color, _ := partLinkColor(dest)
	return linkInlineIcon(svg, color, size), true
}

func (s *State) activeCwd() string {
	if s.hub == nil {
		return ""
	}
	return s.hub.ActiveCwd()
}

func localRelPath(cwd, fullPath string) (string, bool) {
	cwd = strings.TrimSpace(cwd)
	if cwd == "" || fullPath == "" || !kit.IsPathWithin(fullPath, cwd) {
		return "", false
	}
	absCwd, err := filepath.Abs(cwd)
	if err != nil {
		return "", false
	}
	absFull, err := filepath.Abs(fullPath)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(absCwd, absFull)
	if err != nil {
		return "", false
	}
	relSlash := filepath.ToSlash(rel)
	if relSlash == "" {
		return ".", true
	}
	return relSlash, true
}

func attachmentFileExists(rawPath string) (string, bool) {
	norm, ok := kit.NormalizeLocalPath(rawPath)
	if !ok {
		return "", false
	}
	info, err := os.Stat(norm)
	if err != nil || info.IsDir() {
		return norm, false
	}
	return norm, true
}

func (s *State) attachmentMenu(m *ui.Menu, rawPath string) {
	if kit.IsBlockedLocalPath(rawPath) {
		return
	}
	norm, exists := attachmentFileExists(rawPath)
	copyPath := rawPath
	if norm != "" {
		copyPath = norm
	}
	if s.OnOpenAttachment != nil {
		kit.MenuItem(m, locales.WorkspaceFilePreview(), "eye", func() { s.openAttachmentTarget(rawPath) })
	}
	if exists && s.OnAttachFile != nil && (s.CanAttach == nil || s.CanAttach()) {
		kit.MenuItem(m, locales.LightboxAddToChat(), "plus", func() { s.OnAttachFile(copyPath) })
	}
	kit.MenuItem(m, locales.CommonCopyPath(), "copy", func() { mygo.Clipboard.WriteText(copyPath) })
}

func (s *State) localLinkMenu(m *ui.Menu, target localLinkTarget) {
	relPath, inWorkspace := localRelPath(s.activeCwd(), target.path)
	if target.isDir {
		if s.OnOpenDir != nil {
			dirArg := target.path
			if inWorkspace && relPath != "" {
				dirArg = relPath
			}
			kit.MenuItem(m, locales.WorkspaceFileOpenInPanel(), "panel-right", func() { s.OnOpenDir(dirArg) })
		}
		if s.RevealPath != nil {
			kit.MenuItem(m, locales.RevealInFolder(), "folder-open", func() { s.RevealPath(target.path) })
		}
		if inWorkspace && relPath != "" {
			kit.MenuItem(m, locales.WorkspaceFileCopyRelativePath(), "copy", func() { mygo.Clipboard.WriteText(relPath) })
		}
		kit.MenuItem(m, locales.WorkspaceFileCopyFullPath(), "copy", func() { mygo.Clipboard.WriteText(target.path) })
		return
	}
	if s.OpenURL != nil {
		if fileURL, ok := s.localHTMLBrowserURL(target.path); ok {
			kit.MenuItem(m, locales.LinkOpenBuiltin(), "globe", func() { s.OpenURL(fileURL) })
		}
	}
	if s.OnOpenFileRange != nil || s.OnOpenFile != nil {
		kit.MenuItem(m, locales.WorkspaceFilePreview(), "eye", func() { s.openFilePreviewDialog(target) })
	}
	if inWorkspace && relPath != "" && s.OnOpenFilePanel != nil {
		kit.MenuItem(m, locales.WorkspaceFileOpenInPanel(), "panel-right", func() { s.OnOpenFilePanel(relPath, target.line) })
	}
	if kit.CanOpenExternally(target.path) && s.OpenPath != nil {
		kit.MenuItem(m, locales.WorkspaceFileOpenWithSystem(), "", func() { s.OpenPath(target.path) })
	}
	if s.RevealPath != nil {
		kit.MenuItem(m, locales.RevealInFolder(), "folder-open", func() { s.RevealPath(target.path) })
	}
	if inWorkspace && relPath != "" {
		kit.MenuItem(m, locales.WorkspaceFileCopyRelativePath(), "copy", func() { mygo.Clipboard.WriteText(relPath) })
	}
	kit.MenuItem(m, locales.WorkspaceFileCopyFullPath(), "copy", func() { mygo.Clipboard.WriteText(target.path) })
	if inWorkspace && relPath != "" && s.OnCiteFile != nil {
		kit.MenuItem(m, locales.WorkspaceFileCiteToInput(), "at-sign", func() { s.OnCiteFile(relPath, false) })
	}
}

func (s *State) linkMenu(m *ui.Menu, dest string) {
	if p, ok := parseUserPartDest(dest); ok {
		switch p.kind {
		case "attachment":
			s.attachmentMenu(m, p.payload)
		case "file", "dir":
			if kit.IsBlockedLocalPath(p.payload) {
				return
			}
			if target, valid := parseMarkdownLocalLink(p.payload, s.activeCwd()); valid {
				if p.kind == "dir" {
					target.isDir = true
				}
				s.localLinkMenu(m, target)
				return
			}
			fp := parseFilePosition(p.payload)
			if norm, ok := kit.NormalizeLocalPath(fp.path); ok {
				s.localLinkMenu(m, localLinkTarget{path: norm, line: fp.line, endLine: fp.endLine, isDir: p.kind == "dir"})
			}
		}
		return
	}
	if strings.HasPrefix(dest, "#") || kit.IsBlockedLocalPath(dest) {
		return
	}
	if target, ok := parseMarkdownLocalLink(dest, s.activeCwd()); ok {
		s.localLinkMenu(m, target)
		return
	}
	if isWebLink(dest) {
		kit.MenuItem(m, locales.LinkCopy(), "", func() { mygo.Clipboard.WriteText(dest) })
		if s.OpenURL != nil {
			kit.MenuItem(m, locales.LinkOpenBuiltin(), "globe", func() { s.OpenURL(dest) })
		}
		if s.openExternal != nil {
			kit.MenuItem(m, locales.LinkOpen(), "", func() { s.openExternal(dest) })
		}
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
	if strings.HasPrefix(dest, "#") {
		return false
	}
	if isWebLink(dest) {
		if s.openExternal == nil {
			return false
		}
		s.openExternal(dest)
		return true
	}
	if kit.IsBlockedLocalPath(dest) {
		return true
	}
	if target, ok := parseMarkdownLocalLink(dest, s.activeCwd()); ok {
		if target.isDir {
			s.openDirTarget(target)
			return true
		}
		if s.openFileTarget(target) {
			return true
		}
		if kit.CanOpenExternally(target.path) && s.OpenPath != nil {
			s.OpenPath(target.path)
			return true
		}
		if s.RevealPath != nil {
			s.RevealPath(target.path)
			return true
		}
		return true
	}
	if s.openExternal == nil {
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
