package contextview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	detailModePreview = iota
	detailModeSource
	detailModeDiff
)

var (
	reProjectInstOpen  = regexp.MustCompile(`^<project_instructions[^>]*>\r?\n?`)
	reProjectInstClose = regexp.MustCompile(`\r?\n?</project_instructions>$`)
	reEmptyAvailSkills = regexp.MustCompile(`(?s)\s*<available_skills>\s*</available_skills>\s*`)
	reOuterSectionTag  = regexp.MustCompile(`(?s)^<([a-z][a-z0-9_-]*)>\r?\n?(.*?)\r?\n?</([a-z][a-z0-9_-]*)>$`)
	reSkillName        = regexp.MustCompile(`<name>([^<]*)</name>`)
	reSkillDesc        = regexp.MustCompile(`<description>([\s\S]*?)</description>`)
	reSkillLocation    = regexp.MustCompile(`<location>([^<]*)</location>`)
	reAttachedFiles    = regexp.MustCompile(`(?s)<attached_files>\s*(.*?)\s*</attached_files>`)
)

func defaultDetailMode(it gateway.ContextPreviewItem) int {
	if it.Change == "changed" {
		return detailModeDiff
	}
	if it.Kind == "toolResult" {
		return detailModeSource
	}
	return detailModePreview
}

func fencedBlock(lang, body string) string {
	fence := "```"
	for strings.Contains(body, fence) {
		fence += "`"
	}
	return fence + lang + "\n" + body + "\n" + fence
}

func stripOuterTag(text string) string {
	trimmed := strings.TrimSpace(text)
	if m := reOuterSectionTag.FindStringSubmatch(trimmed); len(m) == 4 && m[1] == m[3] {
		return strings.TrimSpace(m[2])
	}
	return trimmed
}

func sectionMarkdown(it gateway.ContextPreviewItem) string {
	body := stripOuterTag(it.Content)
	body = strings.TrimSpace(reEmptyAvailSkills.ReplaceAllString(body, "\n"))
	if it.Label == "cwd" && body != "" && !strings.Contains(body, "\n") {
		return mdCode(body)
	}
	return body
}

func onDemandMarkdown(content string) string {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(trimmed, "- "); ok && !strings.HasPrefix(rest, "`") {
			lines[i] = "- " + mdCode(rest)
		}
	}
	return strings.Join(lines, "\n")
}

func commandMarkdown(content string) string {
	trimmed := strings.TrimSpace(content)
	if rest, ok := strings.CutPrefix(trimmed, "$ "); ok {
		cmd, out, hasOut := strings.Cut(rest, "\n\n")
		var b strings.Builder
		b.WriteString(fencedBlock("sh", strings.TrimSpace(cmd)))
		if hasOut && strings.TrimSpace(out) != "" {
			b.WriteString("\n\n" + fencedBlock("", strings.TrimRight(out, "\n")))
		}
		return b.String()
	}
	return fencedBlock("", trimmed)
}

func toolCallMarkdown(it gateway.ContextPreviewItem) (string, bool) {
	var args map[string]any
	if err := json.Unmarshal([]byte(it.Content), &args); err != nil || len(args) == 0 {
		return "", false
	}
	type codeField struct {
		key  string
		lang string
	}
	codeFields := []codeField{
		{"code", "js"},
		{"command", "sh"},
		{"cmd", "sh"},
		{"oldText", ""},
		{"newText", ""},
		{"content", ""},
	}
	var blocks []string
	used := map[string]bool{}
	for _, cf := range codeFields {
		v, ok := args[cf.key].(string)
		if !ok || strings.TrimSpace(v) == "" {
			continue
		}
		used[cf.key] = true
		lang := cf.lang
		if cf.key == "code" && strings.Contains(strings.ToLower(it.Label), "powershell") {
			lang = "powershell"
		}
		blocks = append(blocks, "**"+cf.key+"**\n\n"+fencedBlock(lang, v))
	}
	if len(blocks) == 0 {
		return "", false
	}
	var meta []string
	var keys []string
	for k := range args {
		if !used[k] {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		raw, err := json.Marshal(args[k])
		if err != nil {
			continue
		}
		meta = append(meta, fmt.Sprintf("- **%s**: %s", k, mdCode(string(raw))))
	}
	var parts []string
	if len(meta) > 0 {
		parts = append(parts, strings.Join(meta, "\n"))
	}
	parts = append(parts, blocks...)
	return strings.Join(parts, "\n\n"), true
}

func userMessageMarkdown(content string) string {
	return reAttachedFiles.ReplaceAllStringFunc(content, func(match string) string {
		m := reAttachedFiles.FindStringSubmatch(match)
		if len(m) < 2 {
			return match
		}
		return "\n---\n\n" + strings.TrimSpace(m[1]) + "\n"
	})
}

func prettyJSONMarkdown(text string) (string, bool) {
	trimmed := strings.TrimSpace(text)
	if (!strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[")) || !json.Valid([]byte(trimmed)) {
		return "", false
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(trimmed), "", "  "); err == nil {
		trimmed = buf.String()
	}
	return fencedBlock("json", trimmed), true
}

func previewMarkdown(it gateway.ContextPreviewItem) string {
	switch it.Kind {
	case "section":
		return sectionMarkdown(it)
	case "tool":
		if doc, ok := toolDocMarkdown(it.Content); ok {
			return doc
		}
	case "file":
		cleaned := strings.TrimSpace(it.Content)
		if reProjectInstOpen.MatchString(cleaned) {
			cleaned = reProjectInstOpen.ReplaceAllString(cleaned, "")
			cleaned = reProjectInstClose.ReplaceAllString(cleaned, "")
			return strings.TrimSpace(cleaned)
		}
	case "skill":
		if md, ok := skillDocMarkdown(it.Content); ok {
			return md
		}
	case "onDemand":
		return onDemandMarkdown(it.Content)
	case "toolCall":
		if md, ok := toolCallMarkdown(it); ok {
			return md
		}
	case "command":
		return commandMarkdown(it.Content)
	case "user":
		return userMessageMarkdown(it.Content)
	}
	if md, ok := prettyJSONMarkdown(it.Content); ok {
		return md
	}
	return it.Content
}

func skillDocMarkdown(content string) (string, bool) {
	name := ""
	if m := reSkillName.FindStringSubmatch(content); len(m) > 1 {
		name = strings.TrimSpace(m[1])
	}
	desc := ""
	if m := reSkillDesc.FindStringSubmatch(content); len(m) > 1 {
		desc = strings.TrimSpace(m[1])
	}
	loc := ""
	if m := reSkillLocation.FindStringSubmatch(content); len(m) > 1 {
		loc = strings.TrimSpace(m[1])
	}
	if name == "" && desc == "" {
		return "", false
	}
	var b strings.Builder
	if name != "" {
		b.WriteString("### " + name + "\n\n")
	}
	if desc != "" {
		b.WriteString(desc + "\n")
	}
	if loc != "" {
		b.WriteString("\n" + mdCode(loc) + "\n")
	}
	return strings.TrimSpace(b.String()), true
}

func detailMetaLine(u *gateway.ContextUsageEstimate, it gateway.ContextPreviewItem) string {
	var parts []string
	if it.SourceDetail != "" {
		parts = append(parts, it.SourceDetail)
	}
	tok := previewTokens(it)
	if it.Kind != "onDemand" && u != nil && u.Window > 0 {
		tok += " (" + formatShare(it.Tokens, u.Window) + ")"
	}
	parts = append(parts, tok)
	if it.Request > 0 {
		parts = append(parts, locales.ContextPreviewRequestTurn(it.Request))
	}
	if n := utf8.RuneCountInString(it.Content); n > 0 {
		parts = append(parts, locales.ContextPreviewChars(n))
	}
	return strings.Join(parts, " · ")
}

func viewSmallToggleIconButton(key string, iconFn, labelFn func() string, activeFn func() bool, onClick func()) {
	btn := ui.ButtonBase().Key(key).Label(labelFn).Tooltip(labelFn).Style(
		s.Width(theme.ControlMD),
		s.Height(theme.ControlMD),
		s.Radius(theme.RadiusSM),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if activeFn != nil && activeFn() {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
	).OnClick(onClick)
	btn.Children(func() {
		ui.Dynamic(func() {
			fg := s.Palette.TextMuted
			if activeFn != nil && activeFn() {
				fg = s.Palette.Accent
			}
			theme.StillGlyphFor(btn, iconFn(), theme.IconMD, fg, s.Palette.Text)
		})
	})
}

func viewPreviewDetail(ts *theme.ThemeState, u *gateway.ContextUsageEstimate, it gateway.ContextPreviewItem, mode *ui.Signal[int]) {
	size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
	isChanged := it.Change == "changed"
	lastNonDiff := detailModePreview
	if it.Kind == "toolResult" {
		lastNonDiff = detailModeSource
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space1), s.Background(theme.SurfaceCard)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				if chip, ok := previewSourceChip(it); ok {
					viewPreviewChip(ts, chip)
				}
				ui.Text(previewTitle(it)).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size(theme.TextLG)), s.FontWeight(600), s.SingleLine(true))
				if isChanged {
					viewSmallToggleIconButton(
						"context-preview-diff",
						func() string { return "git-compare" },
						func() string { return locales.ContextPreviewDiff() },
						func() bool { return mode.Get() == detailModeDiff },
						func() {
							if mode.Peek() == detailModeDiff {
								mode.Set(lastNonDiff)
								return
							}
							mode.Set(detailModeDiff)
						},
					)
				}
				viewSmallToggleIconButton(
					"context-preview-source",
					func() string {
						if mode.Get() == detailModeSource {
							return "eye"
						}
						return "code"
					},
					func() string {
						if mode.Get() == detailModeSource {
							return locales.WorkspaceFilePreview()
						}
						return locales.WorkspaceFileSource()
					},
					func() bool { return mode.Get() == detailModeSource },
					func() {
						if mode.Peek() == detailModeSource {
							lastNonDiff = detailModePreview
							mode.Set(detailModePreview)
							return
						}
						lastNonDiff = detailModeSource
						mode.Set(detailModeSource)
					},
				)
				theme.SmallCopyIconButton(func() {
					ui.Current().Clipboard().SetText(it.Content)
				}).Key("context-preview-copy")
			})
			ui.Text(detailMetaLine(u, it)).Style(s.FontSize(size(theme.TextSM)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true))
		})
		ui.Divider()
		ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space5, theme.Space6, theme.Space7, theme.Space6), s.Gap(theme.Space3)).Children(func() {
				ui.DynamicOn(mode.Get, func(m int) {
					switch {
					case m == detailModeDiff && isChanged:
						t := ui.Current().Theme()
						edTheme := theme.CodeEditorTheme(t)
						edTheme.Background = t.Background
						editor.DiffView(&editor.DiffState{
							Layout:     editor.DiffUnified,
							Indicators: editor.DiffClassic,
							FitContent: true,
							Font:       editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()},
							LineHeight: theme.CodeLineHeight,
							TabSize:    2,
							Theme:      edTheme,
							Old:        editor.NewBuffer(it.Before),
							New:        editor.NewBuffer(it.Content),
						}).Style(s.Width(s.Fill))
					case m == detailModeSource:
						ui.Text(it.Content).Selectable().Style(s.Width(s.Fill), s.Font(ts.MonoFont), s.FontSize(func() float32 { return ts.CodeSize.Get() }), s.LineHeight(theme.CodeLineHeight))
					default:
						markdown.View(previewMarkdown(it), &markdown.Options{WrapCode: true, CodeBlock: ts.MarkdownCodeBlock, Theme: ts.MarkdownTheme(ui.Current().Theme())}).Style(s.Width(s.Fill))
					}
				})
				if it.Omitted > 0 {
					ui.Text(locales.ContextPreviewOmitted(it.Omitted)).Style(s.FontSize(size(theme.TextMD)), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
	})
}
