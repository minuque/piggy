package session

import (
	"encoding/json"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type UserPartKind uint8

const (
	UserPartText UserPartKind = iota
	UserPartMention
	UserPartCommand
	UserPartAttachment
	UserPartLink
	UserPartSessionRef
	UserPartReplyRef
	UserPartTerminalRef
	UserPartBrowserRef
	UserPartBoardRef
	UserPartCodeRef
	UserPartCommitRef
)

type UserPart struct {
	Kind      UserPartKind
	Text      string
	Label     string
	Path      string
	URL       string
	Site      string
	IsDir     bool
	Skill     bool
	SessionID string
	EntryID   string
	Quote     string
	Comment   string
}

type AttachedFile struct {
	Name     string
	MimeType string
	Path     string
	Size     int64
}

type ParsedUserMessage struct {
	CopyText       string
	Parts          []UserPart
	ExtraFiles     []AttachedFile
	LikelyOverflow bool
}

const userCollapsedLines = 12

var (
	reAttachmentNote     = regexp.MustCompile(`\s*\[Attached (?:image|file|document) "([^"\n]+)" is saved at: ([^\]\n]+?)(?: \(text extracted to: [^)\n]+\))?\]`)
	reAttachmentToken    = regexp.MustCompile(`^\[([^\[\]\n]{1,200})\]\(piggy-attachment:([\w-]{1,64})\)`)
	reAttachmentTokenAll = regexp.MustCompile(`\[([^\[\]\n]{1,200})\]\(piggy-attachment:([\w-]{1,64})\)`)
	reBlockPrefix        = regexp.MustCompile(`^[ \t]*(?:(?:[-*+]|\d{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?|>[ \t]?|#{1,6}[ \t]+)*$`)
	rePathToken          = regexp.MustCompile(`^[\p{L}\p{N}_./\\~:+-]+$`)
	reFileExt            = regexp.MustCompile(`\.[A-Za-z0-9]+$`)
	reCommandToken       = regexp.MustCompile(`^/([^\s/]+)(?:\s|$)`)
	reCommandName        = regexp.MustCompile(`^[A-Za-z0-9][\w.-]*$`)
	reQuotedMention      = regexp.MustCompile(`^"((?:[^"\\\n]|\\.)*)"`)
	reBareMention        = regexp.MustCompile(`^[^\s@]+`)
	reHTTPURL            = regexp.MustCompile(`(?i)https?://[^\s<>()\[\]]+`)
	reTrailingPunct      = regexp.MustCompile(`[.,;:!?'"]+$`)
	reDigitsOnly         = regexp.MustCompile(`^\d+$`)
)

var extensionlessFiles = map[string]struct{}{
	"makefile":    {},
	"gnumakefile": {},
	"make":        {},
	"justfile":    {},
	"dockerfile":  {},
	"license":     {},
	"readme":      {},
	"procfile":    {},
	"gemfile":     {},
	"rakefile":    {},
	"brewfile":    {},
	"caddyfile":   {},
	"vagrantfile": {},
	"jenkinsfile": {},
	"cmakelists":  {},
	"changelog":   {},
	"authors":     {},
	"notice":      {},
	"owners":      {},
	"codeowners":  {},
}

func ParseUserMessage(raw string, imageCount int) ParsedUserMessage {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	body, refs, hadEnvelope := splitContextEnvelope(normalized)
	clean, attached := stripContextFreeBlocks(body)
	copyText := formatContextDisplayText(clean, refs, hadEnvelope)
	copyText = reAttachmentTokenAll.ReplaceAllString(copyText, "$1")

	ctxSegments := splitContextSegments(clean, refs)
	matchedAttached := make([]bool, len(attached))
	var rawParts []UserPart
	for _, seg := range ctxSegments {
		if seg.Kind != UserPartText {
			rawParts = append(rawParts, seg)
			continue
		}
		rawParts = append(rawParts, parsePromptText(seg.Text, attached, matchedAttached)...)
	}

	parts := make([]UserPart, 0, len(rawParts))
	for i, part := range rawParts {
		if part.Kind != UserPartText {
			parts = append(parts, part)
			continue
		}
		text := part.Text
		if i > 0 && rawParts[i-1].Kind == UserPartReplyRef {
			text = strings.TrimPrefix(text, " ")
		}
		if i+1 < len(rawParts) && rawParts[i+1].Kind == UserPartReplyRef {
			text = strings.TrimSuffix(text, " ")
		}
		if text != "" {
			parts = append(parts, UserPart{Kind: UserPartText, Text: text})
		}
	}

	var extraFiles []AttachedFile
	for i, file := range attached {
		if matchedAttached[i] {
			continue
		}
		if file.Path != "" || (imageCount == 0 && !strings.HasPrefix(strings.ToLower(file.MimeType), "image/")) {
			extraFiles = append(extraFiles, file)
		}
	}

	return ParsedUserMessage{
		CopyText:       copyText,
		Parts:          parts,
		ExtraFiles:     extraFiles,
		LikelyOverflow: likelyUserOverflow(copyText, parts),
	}
}

func likelyUserOverflow(text string, parts []UserPart) bool {
	if strings.Count(text, "\n") >= userCollapsedLines {
		return true
	}
	if utf8.RuneCountInString(text) > 520 {
		return true
	}
	replyCount := 0
	for _, p := range parts {
		if p.Kind == UserPartReplyRef {
			replyCount++
		}
	}
	return replyCount >= 4
}

func parsePromptText(text string, attached []AttachedFile, matched []bool) []UserPart {
	var out []UserPart
	cursor := 0
	for _, loc := range reAttachmentNote.FindAllStringSubmatchIndex(text, -1) {
		before := text[cursor:loc[0]]
		if before != "" {
			out = append(out, parseWithAttachmentNames(before+" ", attached, matched)...)
		}
		out = append(out, UserPart{
			Kind:  UserPartAttachment,
			Label: text[loc[2]:loc[3]],
			Path:  text[loc[4]:loc[5]],
		})
		cursor = loc[1]
	}
	if cursor < len(text) {
		out = append(out, parseWithAttachmentNames(text[cursor:], attached, matched)...)
	}
	return out
}

type attachedHit struct {
	start int
	end   int
	file  AttachedFile
}

func parseWithAttachmentNames(text string, attached []AttachedFile, matched []bool) []UserPart {
	if len(attached) == 0 {
		return parsePromptSegments(text)
	}
	var hits []attachedHit
	overlaps := func(start, length int) bool {
		end := start + length
		for _, h := range hits {
			if start < h.end && h.start < end {
				return true
			}
		}
		return false
	}
	for i, file := range attached {
		if file.Name == "" {
			continue
		}
		offset := 0
		for {
			idx := strings.Index(text[offset:], file.Name)
			if idx < 0 {
				break
			}
			pos := offset + idx
			if !overlaps(pos, len(file.Name)) {
				hits = append(hits, attachedHit{start: pos, end: pos + len(file.Name), file: file})
				matched[i] = true
				break
			}
			offset = pos + 1
		}
	}
	if len(hits) == 0 {
		return parsePromptSegments(text)
	}
	slices.SortFunc(hits, func(a, b attachedHit) int {
		return a.start - b.start
	})
	var out []UserPart
	cursor := 0
	for _, hit := range hits {
		if hit.start > cursor {
			out = append(out, parsePromptSegments(text[cursor:hit.start])...)
		}
		out = append(out, UserPart{
			Kind:  UserPartAttachment,
			Label: hit.file.Name,
			Path:  hit.file.Path,
		})
		cursor = hit.end
	}
	if cursor < len(text) {
		out = append(out, parsePromptSegments(text[cursor:])...)
	}
	return out
}

func parsePromptSegments(text string) []UserPart {
	var out []UserPart
	var plain strings.Builder
	flush := func() {
		if plain.Len() == 0 {
			return
		}
		out = append(out, splitLinkParts(plain.String())...)
		plain.Reset()
	}

	lineStart := 0
	index := 0
	for index < len(text) {
		ch := text[index]
		if ch == '\\' {
			end := index + 1
			if end < len(text) {
				_, w := utf8.DecodeRuneInString(text[end:])
				end += w
			}
			plain.WriteString(text[index:end])
			index = end
			continue
		}
		if ch == '`' {
			end := codeSpanEnd(text, index)
			plain.WriteString(text[index:end])
			index = end
			continue
		}
		if ch == '\n' {
			lineStart = index + 1
		}

		var token UserPart
		var consumed int
		if ch == '@' && precededByStartOrSpace(text, index) {
			token, consumed = mentionAt(text, index)
		} else if ch == '/' {
			token, consumed = commandAt(text, index, lineStart)
		} else if ch == '[' {
			token, consumed = attachmentTokenAt(text, index)
		}

		if consumed > 0 {
			flush()
			out = append(out, token)
			index += consumed
			continue
		}
		_, w := utf8.DecodeRuneInString(text[index:])
		plain.WriteString(text[index : index+w])
		index += w
	}
	flush()
	return out
}

func precededByStartOrSpace(text string, index int) bool {
	if index == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(text[:index])
	return unicode.IsSpace(r)
}

func backtickRun(text string, index int) int {
	end := index
	for end < len(text) && text[end] == '`' {
		end++
	}
	return end - index
}

func codeSpanEnd(text string, index int) int {
	run := backtickRun(text, index)
	cursor := index + run
	for cursor < len(text) {
		closeIdx := strings.IndexByte(text[cursor:], '`')
		lineEnd := strings.IndexByte(text[cursor:], '\n')
		if closeIdx < 0 || (lineEnd >= 0 && lineEnd < closeIdx) {
			return index + run
		}
		absClose := cursor + closeIdx
		length := backtickRun(text, absClose)
		if length == run {
			return absClose + run
		}
		cursor = absClose + length
	}
	return index + run
}

func looksLikeMentionPath(token string) bool {
	if !rePathToken.MatchString(token) || strings.HasSuffix(token, "/") {
		return false
	}
	return strings.Contains(token, "/") || reFileExt.MatchString(token)
}

func isDirectoryMentionPath(p string) bool {
	if p == "" {
		return false
	}
	if strings.HasSuffix(p, "/") {
		return true
	}
	base := mentionBaseName(p)
	if strings.Contains(base, ".") {
		return false
	}
	_, knownFile := extensionlessFiles[strings.ToLower(base)]
	return !knownFile
}

func mentionBaseName(p string) string {
	cleaned := strings.TrimRight(strings.ReplaceAll(p, "\\", "/"), "/")
	if cleaned == "" {
		return p
	}
	base := path.Base(cleaned)
	if base == "." || base == "/" {
		return p
	}
	return base
}

func mentionAt(text string, start int) (UserPart, int) {
	if start+1 >= len(text) {
		return UserPart{}, 0
	}
	if text[start+1] == '"' {
		m := reQuotedMention.FindStringSubmatch(text[start+1:])
		if m == nil {
			return UserPart{}, 0
		}
		var unquoted string
		if json.Unmarshal([]byte(m[0]), &unquoted) != nil {
			unquoted = m[1]
		}
		if strings.TrimSpace(unquoted) == "" {
			return UserPart{}, 0
		}
		return UserPart{
			Kind:  UserPartMention,
			Path:  unquoted,
			Label: mentionBaseName(unquoted),
			IsDir: isDirectoryMentionPath(unquoted),
		}, 1 + len(m[0])
	}
	bare := reBareMention.FindString(text[start+1:])
	if bare == "" || !looksLikeMentionPath(bare) {
		return UserPart{}, 0
	}
	return UserPart{
		Kind:  UserPartMention,
		Path:  bare,
		Label: mentionBaseName(bare),
		IsDir: isDirectoryMentionPath(bare),
	}, 1 + len(bare)
}

func commandAt(text string, start, lineStart int) (UserPart, int) {
	if !reBlockPrefix.MatchString(text[lineStart:start]) {
		return UserPart{}, 0
	}
	m := reCommandToken.FindStringSubmatch(text[start:])
	if m == nil {
		return UserPart{}, 0
	}
	raw := m[1]
	skill := strings.HasPrefix(raw, "skill:")
	name := strings.TrimPrefix(raw, "skill:")
	if !reCommandName.MatchString(name) {
		return UserPart{}, 0
	}
	label := name
	if skill {
		label = "skill:" + name
	}
	return UserPart{
		Kind:  UserPartCommand,
		Label: label,
		Skill: skill,
	}, 1 + len(raw)
}

func attachmentTokenAt(text string, start int) (UserPart, int) {
	m := reAttachmentToken.FindStringSubmatch(text[start:])
	if m == nil {
		return UserPart{}, 0
	}
	return UserPart{
		Kind:  UserPartAttachment,
		Label: m[1],
	}, len(m[0])
}

func splitLinkParts(text string) []UserPart {
	locs := reHTTPURL.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return []UserPart{{Kind: UserPartText, Text: text}}
	}
	var out []UserPart
	cursor := 0
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		raw := text[start:end]
		trailing := reTrailingPunct.FindString(raw)
		rawURL := raw[:len(raw)-len(trailing)]
		if start > cursor {
			out = append(out, UserPart{Kind: UserPartText, Text: text[cursor:start]})
		}
		if parsed, err := url.Parse(rawURL); err == nil && parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https") {
			out = append(out, UserPart{
				Kind:  UserPartLink,
				URL:   rawURL,
				Label: shortURLLabel(rawURL, parsed),
				Site:  linkSite(parsed.Hostname()),
			})
		} else {
			out = append(out, UserPart{Kind: UserPartText, Text: rawURL})
		}
		if trailing != "" {
			out = append(out, UserPart{Kind: UserPartText, Text: trailing})
		}
		cursor = end
	}
	if cursor < len(text) {
		out = append(out, UserPart{Kind: UserPartText, Text: text[cursor:]})
	}
	return out
}

func prettifyURL(raw string) string {
	s := raw
	if strings.HasPrefix(strings.ToLower(s), "https://") {
		s = s[8:]
	} else if strings.HasPrefix(strings.ToLower(s), "http://") {
		s = s[7:]
	}
	if strings.HasPrefix(strings.ToLower(s), "www.") {
		s = s[4:]
	}
	return strings.TrimSuffix(s, "/")
}

func linkSite(host string) string {
	h := strings.ToLower(host)
	switch {
	case h == "github.com" || strings.HasSuffix(h, ".github.com") || h == "raw.githubusercontent.com":
		return "github"
	case h == "huggingface.co" || strings.HasSuffix(h, ".huggingface.co"):
		return "huggingface"
	case h == "openai.com" || strings.HasSuffix(h, ".openai.com"):
		return "openai"
	case h == "anthropic.com" || strings.HasSuffix(h, ".anthropic.com") || h == "claude.ai" || strings.HasSuffix(h, ".claude.ai") || h == "claude.com" || strings.HasSuffix(h, ".claude.com"):
		return "anthropic"
	case h == "vercel.com" || strings.HasSuffix(h, ".vercel.com"):
		return "vercel"
	case h == "cloudflare.com" || strings.HasSuffix(h, ".cloudflare.com"):
		return "cloudflare"
	case h == "ai.google.dev":
		return "gemini"
	default:
		return ""
	}
}

func shortURLLabel(raw string, parsed *url.URL) string {
	host := strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
	rawParts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	var parts []string
	for _, p := range rawParts {
		if p == "" {
			continue
		}
		if decoded, err := url.PathUnescape(p); err == nil {
			parts = append(parts, decoded)
		} else {
			parts = append(parts, p)
		}
	}
	if host == "github.com" && len(parts) >= 2 {
		name := parts[0] + "/" + parts[1]
		if len(parts) == 2 {
			return name
		}
		kind := parts[2]
		if (kind == "pull" || kind == "issues") && len(parts) >= 4 && reDigitsOnly.MatchString(parts[3]) {
			return name + "#" + parts[3]
		}
		if kind == "commit" && len(parts) >= 4 {
			sha := parts[3]
			if len(sha) > 7 {
				sha = sha[:7]
			}
			return name + "@" + sha
		}
		if (kind == "blob" || kind == "tree") && len(parts) >= 4 {
			return name + " · " + strings.Join(parts[3:], "/")
		}
		return name + " · " + strings.Join(parts[2:], "/")
	}
	if host == "npmjs.com" && len(parts) >= 2 && parts[0] == "package" {
		if strings.HasPrefix(parts[1], "@") && len(parts) >= 3 {
			return parts[1] + "/" + parts[2]
		}
		return parts[1]
	}
	if host == "huggingface.co" && len(parts) == 2 && parsed.RawQuery == "" {
		return parts[0] + "/" + parts[1]
	}
	return prettifyURL(raw)
}
