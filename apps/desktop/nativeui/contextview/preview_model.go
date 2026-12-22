package contextview

import (
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	ctxPreviewRowH   = float32(52)
	ctxPreviewRowGap = theme.Space1
	ctxPreviewListW  = 272
	previewTabAll    = "all"
)

const (
	previewInOrder = iota
	previewBySize
	previewChanges
)

const previewHeaderKey = -1 << 30

type previewRow struct {
	key     int
	item    gateway.ContextPreviewItem
	mark    string
	header  bool
	count   int
	total   int
	share   float32
	showDot bool
}

type previewChip struct {
	text string
	fg   s.Color
	bg   s.Color
}

func previewItem(p *gateway.ContextUsagePreview, key int) (gateway.ContextPreviewItem, bool) {
	switch {
	case p == nil:
	case key >= 0 && key < len(p.Items):
		return p.Items[key], true
	case key < 0 && -key-1 < len(p.Removed):
		return p.Removed[-key-1], true
	}
	return gateway.ContextPreviewItem{}, false
}

func previewReasons(u *gateway.ContextUsageEstimate) string {
	if u == nil || u.Previous == nil {
		return ""
	}
	var names []string
	for _, r := range u.Previous.Reasons {
		switch r {
		case "compaction":
			names = append(names, locales.ContextReasonCompaction())
		case "edit":
			names = append(names, locales.ContextReasonEdit())
		case "system":
			names = append(names, locales.ContextReasonSystem())
		}
	}
	return locales.ContextPreviewSince(strings.Join(names, " · "))
}

func previewKindLabel(kind string) string {
	switch kind {
	case "section":
		return locales.ContextKindSection()
	case "file":
		return locales.ContextKindFile()
	case "skill":
		return locales.ContextKindSkill()
	case "tool":
		return locales.ContextKindTool()
	case "onDemand":
		return locales.ContextKindOnDemand()
	case "user":
		return locales.ContextKindUser()
	case "assistant":
		return locales.ContextKindAssistant()
	case "thinking":
		return locales.ContextKindThinking()
	case "toolCall":
		return locales.ContextKindToolCall()
	case "toolResult":
		return locales.ContextKindToolResult()
	case "command":
		return locales.ContextKindCommand()
	case "summary":
		return locales.ContextKindSummary()
	case "unattributed":
		return locales.ContextKindUnattributed()
	}
	return locales.ContextKindCustom()
}

func previewBucketColor(bucket string) s.Color {
	switch bucket {
	case "systemPrompt":
		return theme.ContextPrompt
	case "memory":
		return theme.ContextMemory
	case "skills":
		return theme.ContextSkills
	case "tools":
		return theme.ContextTools
	case "mcpTools":
		return theme.ContextMcp
	}
	return theme.ContextMessages
}

func previewSourceChip(it gateway.ContextPreviewItem) (previewChip, bool) {
	if it.Bucket == "mcpTools" {
		if it.Kind == "onDemand" {
			return previewChip{locales.ContextSourceOnDemand(), s.Palette.TextMuted, theme.HoverBg}, true
		}
		return previewChip{locales.ContextSourceLoaded(), s.Palette.Success, theme.SuccessSubtle}, true
	}
	switch it.Source {
	case "builtin":
		return previewChip{locales.ContextSourceBuiltin(), s.Palette.TextMuted, theme.HoverBg}, true
	case "piggy":
		return previewChip{locales.ContextSourcePiggy(), s.Palette.Accent, theme.SelectedBg}, true
	case "project":
		return previewChip{locales.ContextSourceProject(), theme.WarningSolid, theme.WarningSolid.Alpha(0.14)}, true
	case "user":
		return previewChip{locales.ContextSourceUser(), s.Palette.TextMuted, theme.HoverBg}, true
	case "package":
		return previewChip{locales.ContextSourcePackage(), s.Palette.TextMuted, theme.HoverBg}, true
	case "extension":
		return previewChip{locales.ContextSourceExtension(), s.Palette.Accent, theme.SelectedBg}, true
	}
	switch it.Bucket {
	case "conversation", "toolResults", "summary":
		return previewChip{previewKindLabel(it.Kind), s.Palette.TextMuted, theme.HoverBg}, true
	}
	return previewChip{}, false
}

func previewFirstLine(text string) string {
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

func previewTitle(it gateway.ContextPreviewItem) string {
	if it.Kind == "section" {
		if it.Bucket == "skills" {
			return locales.ContextSectionSkillsPreamble()
		}
		if it.Bucket == "memory" {
			return locales.ContextSectionMemoryPreamble()
		}
	}
	if it.Kind == "file" && it.Label != "" {
		return filepath.Base(strings.ReplaceAll(it.Label, `\`, "/"))
	}
	if it.Kind == "summary" {
		if line := previewFirstLine(it.Content); line != "" {
			return strings.TrimLeft(line, "# ")
		}
	}
	if it.Label != "" {
		return it.Label
	}
	if line := previewFirstLine(it.Content); line != "" {
		return line
	}
	return previewKindLabel(it.Kind)
}

func previewSubtitle(it gateway.ContextPreviewItem) string {
	if it.Kind == "onDemand" {
		n := 0
		for line := range strings.Lines(it.Content) {
			if strings.HasPrefix(strings.TrimSpace(line), "- ") {
				n++
			}
		}
		if n > 0 {
			return locales.ContextCountTools(n)
		}
		return ""
	}
	return strings.TrimSpace(it.Subtitle)
}

func previewTokens(it gateway.ContextPreviewItem) string {
	switch {
	case it.Kind == "onDemand":
		return "—"
	case it.Exact:
		return formatTokens(it.Tokens)
	}
	return "≈" + formatTokens(it.Tokens)
}

func previewMatchesTab(it gateway.ContextPreviewItem, tab string) bool {
	if tab == previewTabAll || tab == "" {
		return true
	}
	g, ok := contextGroupByKey(nil, tab)
	if !ok {
		return true
	}
	return slices.ContainsFunc(g.parts, func(part contextPart) bool { return part.key == it.Bucket })
}

func previewMatchesQuery(it gateway.ContextPreviewItem, q string) bool {
	if q == "" {
		return true
	}
	for _, field := range []string{it.Label, it.Subtitle, it.SourceDetail, previewTitle(it), previewKindLabel(it.Kind), it.Content} {
		if strings.Contains(strings.ToLower(field), q) {
			return true
		}
	}
	if chip, ok := previewSourceChip(it); ok && strings.Contains(strings.ToLower(chip.text), q) {
		return true
	}
	return false
}

func previewTabTokens(p *gateway.ContextUsagePreview, tab string) int {
	if p == nil {
		return 0
	}
	total := 0
	for _, it := range p.Items {
		if previewMatchesTab(it, tab) {
			total += it.Tokens
		}
	}
	return total
}

func previewTabHasChanges(p *gateway.ContextUsagePreview, tab string) bool {
	if p == nil {
		return false
	}
	for _, it := range p.Removed {
		if previewMatchesTab(it, tab) {
			return true
		}
	}
	for _, it := range p.Items {
		if previewMatchesTab(it, tab) && (it.Change == "added" || it.Change == "changed") {
			return true
		}
	}
	return false
}

func previewRows(p *gateway.ContextUsagePreview, tab string, order int, query string) []previewRow {
	if p == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var rows []previewRow
	if order == previewChanges {
		for i, it := range p.Removed {
			if previewMatchesTab(it, tab) && previewMatchesQuery(it, q) {
				rows = append(rows, previewRow{key: -i - 1, item: it, mark: "−", showDot: tab == previewTabAll})
			}
		}
	}
	for i, it := range p.Items {
		if !previewMatchesTab(it, tab) || !previewMatchesQuery(it, q) {
			continue
		}
		mark := ""
		switch it.Change {
		case "added":
			mark = "+"
		case "changed":
			mark = "~"
		}
		if order == previewChanges && mark == "" {
			continue
		}
		rows = append(rows, previewRow{key: i, item: it, mark: mark, showDot: tab == previewTabAll})
	}
	var kinds []string
	totals := map[string]int{}
	top := 0
	for _, r := range rows {
		if _, seen := totals[r.item.Kind]; !seen {
			kinds = append(kinds, r.item.Kind)
		}
		totals[r.item.Kind] += r.item.Tokens
		top = max(top, r.item.Tokens)
	}
	if order != previewBySize {
		if order == previewInOrder && (tab == "skills" || tab == "memory") {
			slices.SortStableFunc(rows, func(a, b previewRow) int {
				aSec := a.item.Kind == "section"
				bSec := b.item.Kind == "section"
				if aSec == bSec {
					return 0
				}
				if aSec {
					return 1
				}
				return -1
			})
		}
		return rows
	}
	slices.SortStableFunc(rows, func(a, b previewRow) int { return b.item.Tokens - a.item.Tokens })
	for i := range rows {
		if top > 0 {
			rows[i].share = float32(rows[i].item.Tokens) / float32(top)
		}
	}
	if len(kinds) < 2 || tab == previewTabAll {
		return rows
	}
	slices.SortStableFunc(kinds, func(a, b string) int { return totals[b] - totals[a] })
	grouped := make([]previewRow, 0, len(rows)+len(kinds))
	for gi, kind := range kinds {
		head := len(grouped)
		grouped = append(grouped, previewRow{key: previewHeaderKey - gi, item: gateway.ContextPreviewItem{Kind: kind}, header: true, total: totals[kind]})
		for _, r := range rows {
			if r.item.Kind == kind {
				grouped = append(grouped, r)
				grouped[head].count++
			}
		}
	}
	return grouped
}

func firstSelectableKey(rows []previewRow) int {
	for _, r := range rows {
		if !r.header {
			return r.key
		}
	}
	return -1
}
