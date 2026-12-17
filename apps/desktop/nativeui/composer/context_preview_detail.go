package composer

import (
	"encoding/json"
	"regexp"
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
	reSkillName        = regexp.MustCompile(`<name>([^<]*)</name>`)
	reSkillDesc        = regexp.MustCompile(`<description>([\s\S]*?)</description>`)
	reSkillLocation    = regexp.MustCompile(`<location>([^<]*)</location>`)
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

func previewMarkdown(it gateway.ContextPreviewItem) string {
	switch it.Kind {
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
	}
	trimmed := strings.TrimSpace(it.Content)
	if !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") || !json.Valid([]byte(trimmed)) {
		return it.Content
	}
	fence := "```"
	for strings.Contains(trimmed, fence) {
		fence += "`"
	}
	return fence + "json\n" + trimmed + "\n" + fence + "\n"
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
		b.WriteString("\n`" + loc + "`\n")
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

func viewPreviewDetail(ts *theme.ThemeState, u *gateway.ContextUsageEstimate, it gateway.ContextPreviewItem, mode *ui.Signal[int]) {
	size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
	isChanged := it.Change == "changed"
	segIdx := ui.NewSignal(0)
	syncSeg := func(m int) {
		if isChanged {
			switch m {
			case detailModeDiff:
				segIdx.Set(0)
			case detailModePreview:
				segIdx.Set(1)
			case detailModeSource:
				segIdx.Set(2)
			}
			return
		}
		if m == detailModeSource {
			segIdx.Set(1)
		} else {
			segIdx.Set(0)
		}
	}
	syncSeg(mode.Peek())
	ui.Watch(mode.Get, func(m, _ int) { syncSeg(m) })

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(10, 16), s.Gap(4), s.Background(theme.SurfaceCard)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				if chip, ok := previewSourceChip(it); ok {
					viewPreviewChip(ts, chip)
				}
				ui.Text(previewTitle(it)).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size(13.5)), s.FontWeight(600), s.SingleLine(true))
				if isChanged {
					ui.Segmented(segIdx, locales.ContextPreviewDiff(), locales.WorkspaceFilePreview(), locales.WorkspaceFileSource()).
						Key("context-preview-mode-changed").
						OnChange(func() {
							switch segIdx.Peek() {
							case 0:
								mode.Set(detailModeDiff)
							case 1:
								mode.Set(detailModePreview)
							default:
								mode.Set(detailModeSource)
							}
						})
				} else {
					ui.Segmented(segIdx, locales.WorkspaceFilePreview(), locales.WorkspaceFileSource()).
						Key("context-preview-mode").
						OnChange(func() {
							if segIdx.Peek() == 1 {
								mode.Set(detailModeSource)
							} else {
								mode.Set(detailModePreview)
							}
						})
				}
				theme.SmallCopyIconButton(func() {
					ui.Current().Clipboard().SetText(it.Content)
				}).Key("context-preview-copy")
			})
			ui.Text(detailMetaLine(u, it)).Style(s.FontSize(size(12)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true))
		})
		ui.Divider()
		ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(18, 28, 28, 28), s.Gap(12)).Children(func() {
				ui.DynamicOn(mode.Get, func(m int) {
					switch {
					case m == detailModeDiff && isChanged:
						editor.DiffView(&editor.DiffState{
							Layout:     editor.DiffUnified,
							Indicators: editor.DiffClassic,
							FitContent: true,
							Font:       editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()},
							LineHeight: 1.45,
							Theme:      editor.DefaultTheme(ui.Current().Theme()),
							Old:        editor.NewBuffer(it.Before),
							New:        editor.NewBuffer(it.Content),
						}).Style(s.Width(s.Fill))
					case m == detailModeSource:
						ui.Text(it.Content).Selectable().Style(s.Width(s.Fill), s.Font(ts.MonoFont), s.FontSize(func() float32 { return ts.CodeSize.Get() }), s.LineHeight(1.5))
					default:
						markdown.View(previewMarkdown(it), &markdown.Options{WrapCode: true, Theme: ts.MarkdownTheme(ui.Current().Theme())}).Style(s.Width(s.Fill))
					}
				})
				if it.Omitted > 0 {
					ui.Text(locales.ContextPreviewOmitted(it.Omitted)).Style(s.FontSize(size(12.5)), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
	})
}
