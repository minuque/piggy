package composer

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	ctxPreviewRowH   = float32(34)
	ctxPreviewRowGap = 3
	ctxPreviewListW  = 320
)

const (
	previewInOrder = iota
	previewBySize
	previewChanges
)

const previewHeaderKey = -1 << 30

type previewRow struct {
	key      int
	item     gateway.ContextPreviewItem
	mark     string
	header   bool
	count    int
	total    int
	share    float32
	showKind bool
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

func previewTitle(it gateway.ContextPreviewItem) string {
	if it.Label != "" {
		return it.Label
	}
	for line := range strings.Lines(it.Content) {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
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

func previewMarkdown(it gateway.ContextPreviewItem) string {
	if it.Kind == "tool" {
		if doc, ok := toolDocMarkdown(it.Content); ok {
			return doc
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

func previewRows(p *gateway.ContextUsagePreview, group contextGroup, order int) []previewRow {
	if p == nil {
		return nil
	}
	inGroup := func(it gateway.ContextPreviewItem) bool {
		return slices.ContainsFunc(group.parts, func(part contextPart) bool { return part.key == it.Bucket })
	}
	var rows []previewRow
	if order == previewChanges {
		for i, it := range p.Removed {
			if inGroup(it) {
				rows = append(rows, previewRow{key: -i - 1, item: it, mark: "−"})
			}
		}
	}
	for i, it := range p.Items {
		if !inGroup(it) {
			continue
		}
		switch {
		case order != previewChanges:
			rows = append(rows, previewRow{key: i, item: it})
		case it.Change == "added":
			rows = append(rows, previewRow{key: i, item: it, mark: "+"})
		case it.Change == "changed":
			rows = append(rows, previewRow{key: i, item: it, mark: "~"})
		}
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
		for i := range rows {
			rows[i].showKind = len(kinds) > 1
		}
		return rows
	}
	slices.SortStableFunc(rows, func(a, b previewRow) int { return b.item.Tokens - a.item.Tokens })
	for i := range rows {
		if top > 0 {
			rows[i].share = float32(rows[i].item.Tokens) / float32(top)
		}
	}
	if len(kinds) < 2 {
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

func viewContextPreview(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.DialogFor(st.ContextPreview, func(key string, panel ui.Element) {
		group, _ := contextGroupByKey(st.ContextUsageSig.Peek(), key)
		preview := ui.NewSignal[*gateway.ContextUsagePreview](nil)
		failed := ui.NewSignal("")
		order := ui.NewSignal(0)
		chosen := ui.NewSignal(-1)
		listOpen := ui.NewSignal(true)
		source := ui.NewSignal(false)
		rows := func() []previewRow { return previewRows(preview.Get(), group, order.Get()) }
		hasChanges := func() bool { return len(previewRows(preview.Get(), group, previewChanges)) > 0 }
		current := func() (gateway.ContextPreviewItem, bool) { return previewItem(preview.Get(), chosen.Get()) }
		ui.Watch(chosen.Get, func(k, _ int) {
			it, _ := previewItem(preview.Peek(), k)
			source.Set(it.Kind == "toolResult")
		})
		hub.LoadContextPreview(func(p *gateway.ContextUsagePreview, err error) {
			if err != nil {
				failed.Set(locales.ContextPreviewFailed(err.Error()))
				return
			}
			preview.Set(p)
			if r := previewRows(p, group, previewInOrder); len(r) > 0 {
				chosen.Set(r[0].key)
			}
		})
		size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
		panel.Style(
			s.Width(1200),
			s.Height(800),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Padding(0),
			s.Gap(0),
			s.Radius(14),
			s.Background(theme.SidebarBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 48, Color: s.RGBA(0, 0, 0, 0.32)}),
			s.Overflow(s.Clip),
		).Label(group.label)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
				theme.IconButtonLabel("sidebar", func() string {
					if listOpen.Get() {
						return locales.SidebarCollapse()
					}
					return locales.SidebarExpand()
				}).Key("context-preview-list-toggle").OnClick(func() {
					listOpen.Set(!listOpen.Peek())
				})
				ui.Text(group.label).Style(s.FontSize(size(16)), s.FontWeight(600), s.MaxLines(1))
				ui.Show(func() bool { return order.Get() == previewChanges }, func() {
					ui.Text(func() string { return previewReasons(st.ContextUsageSig.Get()) }).
						Style(s.FontSize(size(13)), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				})
				ui.Spacer()
				ui.Show(func() bool {
					it, ok := current()
					return ok && it.Change != "changed"
				}, func() {
					theme.IconButtonFunc(func() string {
						if source.Get() {
							return "eye"
						}
						return "code"
					}, func() string {
						if source.Get() {
							return locales.WorkspaceFilePreview()
						}
						return locales.WorkspaceFileSource()
					}, nil).Key("context-preview-source").OnClick(func() {
						source.Set(!source.Peek())
					})
				})
				ui.Show(hasChanges, func() {
					ui.Segmented(order, locales.ContextPreviewInOrder(), locales.ContextPreviewBySize(), locales.ContextPreviewChanges()).
						Key("context-preview-order-changes").Label(locales.ContextPreviewView())
				})
				ui.Show(func() bool { return !hasChanges() }, func() {
					ui.Segmented(order, locales.ContextPreviewInOrder(), locales.ContextPreviewBySize()).
						Key("context-preview-order").Label(locales.ContextPreviewView())
				})
				theme.CloseButton(locales.CommonClose()).Key("context-preview-close").OnClick(func() {
					st.ContextPreview.Set("")
				})
			})
			ui.Divider()
			detail := func() {
				ui.Dynamic(func() {
					if it, ok := current(); ok {
						viewPreviewDetail(ts, it, source.Get())
					}
				})
			}
			ui.DynamicOn(listOpen.Get, func(open bool) {
				if !open {
					ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(detail)
					return
				}
				ui.Split(st.ContextPreviewW, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 8, 0, 0)).Children(func() {
						viewPreviewList(ts, rows, chosen, preview, failed)
					})
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(detail)
				}).Limits(ui.SplitLimits{FirstMin: 200, FirstMax: 640, SecondMin: 360}).
					Reset(ctxPreviewListW).
					Key("context-preview-split").
					Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			})
		})
	})
}

func viewPreviewList(ts *theme.ThemeState, rows func() []previewRow, chosen *ui.Signal[int], preview *ui.Signal[*gateway.ContextUsagePreview], failed *ui.Signal[string]) {
	size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
	ui.Show(func() bool { return len(rows()) == 0 }, func() {
		ui.Text(func() string {
			switch {
			case failed.Get() != "":
				return failed.Get()
			case preview.Get() == nil:
				return locales.ContextPreviewLoading()
			}
			return locales.ContextPreviewEmpty()
		}).Style(s.Padding(10, 20), s.FontSize(size(13)), s.TextColor(s.Palette.TextMuted))
	})
	ui.List(rows, func(r previewRow) int { return r.key }, func(r previewRow, lr ui.ListRow) {
		if r.header {
			lr.Element().Style(s.Background(theme.SidebarBg), s.Hover(s.Background(theme.SidebarBg)))
			ui.Text(previewKindLabel(r.item.Kind)+" · "+fmt.Sprint(r.count)).
				Style(s.FontSize(size(12.5)), s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true))
			ui.Text(formatTokens(r.total)).Style(s.FontSize(size(12.5)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.SingleLine(true))
			return
		}
		switch r.mark {
		case "+":
			theme.DiffChip(ts, r.mark, s.Palette.Success, theme.SuccessSubtle)
		case "−":
			theme.DiffChip(ts, r.mark, theme.DangerSolid, theme.DangerSubtle)
		case "~":
			theme.DiffChip(ts, r.mark, s.Palette.TextMuted, theme.HoverBg)
		}
		if r.showKind {
			ui.Text(previewKindLabel(r.item.Kind)).Style(s.FontSize(size(13)), s.FontWeight(500), s.NoShrink(true), s.SingleLine(true))
			ui.Text(previewTitle(r.item)).Style(s.FontSize(size(13)), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		} else {
			ui.Text(previewTitle(r.item)).Style(s.FontSize(size(13.5)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		}
		if r.share > 0 {
			ui.Box().Style(s.Width(40), s.Height(4), s.Radius(2), s.NoShrink(true), s.Background(theme.BorderSubtle)).Children(func() {
				ui.Box().Style(s.Width(s.Percent(max(r.share*100, 4))), s.Height(s.Fill), s.Radius(2), s.Background(s.Palette.TextMuted))
			})
		}
		ui.Text(previewTokens(r.item)).Style(s.FontSize(size(12.5)), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
	}).
		Header(func(r previewRow) bool { return r.header }).
		Select(chosen).
		RowHeight(ctxPreviewRowH).
		RowLabel(func(r previewRow) string {
			if r.header {
				return previewKindLabel(r.item.Kind) + " " + formatTokens(r.total)
			}
			return previewKindLabel(r.item.Kind) + " " + previewTitle(r.item) + " " + previewTokens(r.item)
		}).
		SelectionColor(theme.SelectedBg).
		SelectionTextColor(s.Palette.Text).
		RowStyle(s.Of(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(10),
			s.Padding(0, 12),
			s.Radius(8),
			s.Hover(s.Background(theme.HoverBg)),
		)).
		Key("context-preview-list").
		Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(8, 0, 8, 8), s.Gap(ctxPreviewRowGap))
}

func viewPreviewDetail(ts *theme.ThemeState, it gateway.ContextPreviewItem, source bool) {
	size := func(px float32) func() float32 { return func() float32 { return ts.FontPx(px) } }
	ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(20, 32, 32, 32), s.Gap(12)).Children(func() {
			switch {
			case it.Change == "changed":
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
			case source:
				ui.Text(it.Content).Selectable().Style(s.Width(s.Fill), s.Font(ts.MonoFont), s.FontSize(func() float32 { return ts.CodeSize.Get() }), s.LineHeight(1.5))
			default:
				markdown.View(previewMarkdown(it), &markdown.Options{WrapCode: true, Theme: ts.MarkdownTheme(ui.Current().Theme())}).Style(s.Width(s.Fill))
			}
			if it.Omitted > 0 {
				ui.Text(locales.ContextPreviewOmitted(it.Omitted)).Style(s.FontSize(size(12.5)), s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}
