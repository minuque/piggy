package extensions

import (
	"regexp"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type readmeSegment struct {
	isDetails bool
	summary   string
	body      string
}

var (
	reDetailsOpen  = regexp.MustCompile(`(?i)^\s*<details(?:\s+[^>]*)?>\s*(.*)$`)
	reDetailsClose = regexp.MustCompile(`(?i)</details>`)
	reSummaryBlock = regexp.MustCompile(`(?is)<summary(?:\s+[^>]*)?>(.*?)</summary>`)
	reHTMLTag      = regexp.MustCompile(`<[^>]+>`)
	reMDImageLine  = regexp.MustCompile(`^\s*!\[[^\]]*\]\(([^)]+)\)\s*$`)
)

func fencePrefix(line string) (byte, int) {
	trimmed := strings.TrimLeft(line, " \t")
	if len(trimmed) < 3 {
		return 0, 0
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return 0, 0
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0
	}
	return ch, n
}

func splitReadmeDetails(md string) []readmeSegment {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	var segments []readmeSegment
	var plain []string
	flushPlain := func() {
		text := strings.TrimSpace(strings.Join(plain, "\n"))
		if text != "" {
			segments = append(segments, readmeSegment{body: text})
		}
		plain = plain[:0]
	}

	var fenceCh byte
	fenceLen := 0
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if ch, n := fencePrefix(line); ch != 0 {
			if fenceCh == 0 {
				fenceCh, fenceLen = ch, n
			} else if ch == fenceCh && n >= fenceLen && strings.TrimSpace(strings.TrimLeft(line, " \t")[n:]) == "" {
				fenceCh, fenceLen = 0, 0
			}
			plain = append(plain, line)
			continue
		}
		if fenceCh != 0 {
			plain = append(plain, line)
			continue
		}

		m := reDetailsOpen.FindStringSubmatch(line)
		if m == nil {
			plain = append(plain, line)
			continue
		}

		var inner []string
		depth := 1
		rest := m[1]
		closed := false
		if loc := reDetailsClose.FindStringIndex(rest); loc != nil {
			inner = append(inner, rest[:loc[0]])
			closed = true
			depth = 0
		} else if rest != "" {
			inner = append(inner, rest)
		}

		j := i + 1
		var innerFenceCh byte
		innerFenceLen := 0
		for !closed && j < len(lines) {
			cur := lines[j]
			if ch, n := fencePrefix(cur); ch != 0 {
				if innerFenceCh == 0 {
					innerFenceCh, innerFenceLen = ch, n
				} else if ch == innerFenceCh && n >= innerFenceLen && strings.TrimSpace(strings.TrimLeft(cur, " \t")[n:]) == "" {
					innerFenceCh, innerFenceLen = 0, 0
				}
				inner = append(inner, cur)
				j++
				continue
			}
			if innerFenceCh == 0 {
				if reDetailsOpen.MatchString(cur) {
					depth++
					inner = append(inner, cur)
					j++
					continue
				}
				if loc := reDetailsClose.FindStringIndex(cur); loc != nil {
					depth--
					if depth == 0 {
						if before := cur[:loc[0]]; strings.TrimSpace(before) != "" {
							inner = append(inner, before)
						}
						closed = true
						break
					}
				}
			}
			inner = append(inner, cur)
			j++
		}

		if !closed {
			plain = append(plain, line)
			continue
		}

		flushPlain()
		rawInner := strings.Join(inner, "\n")
		summary := ""
		body := rawInner
		if sm := reSummaryBlock.FindStringSubmatchIndex(rawInner); sm != nil {
			summary = strings.TrimSpace(reHTMLTag.ReplaceAllString(rawInner[sm[2]:sm[3]], ""))
			body = strings.TrimSpace(rawInner[:sm[0]] + rawInner[sm[1]:])
		} else {
			body = strings.TrimSpace(rawInner)
		}
		segments = append(segments, readmeSegment{
			isDetails: true,
			summary:   summary,
			body:      body,
		})
		i = j
	}
	flushPlain()
	return segments
}

func isStaticLocalDiagramLine(line string) bool {
	m := reMDImageLine.FindStringSubmatch(line)
	if m == nil {
		return false
	}
	src := strings.ToLower(strings.TrimSpace(m[1]))
	if strings.HasPrefix(src, "data:image/") {
		return true
	}
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return false
	}
	for _, ext := range []string{".svg", ".png", ".jpg", ".jpeg", ".webp"} {
		if strings.HasSuffix(src, ext) || strings.Contains(src, ext+"?") || strings.Contains(src, ext+"#") {
			return true
		}
	}
	return strings.HasPrefix(src, "./")
}

func isMarkdownBlockStart(trimmed string) bool {
	return strings.HasPrefix(trimmed, "#") ||
		strings.HasPrefix(trimmed, "```") ||
		strings.HasPrefix(trimmed, "~~~") ||
		strings.HasPrefix(trimmed, "<details") ||
		strings.HasPrefix(trimmed, "<DETAILS") ||
		strings.HasPrefix(trimmed, "- ") ||
		strings.HasPrefix(trimmed, "* ") ||
		strings.HasPrefix(trimmed, "> ") ||
		strings.HasPrefix(trimmed, "|") ||
		strings.HasPrefix(trimmed, "![")
}

func cleanReadmeForOverview(item gateway.ExtensionItem, readme string) string {
	text := strings.TrimLeft(readmeBody(item, readme), "\ufeff\r\n\t ")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.HasPrefix(text, "# ") {
		if _, rest, found := strings.Cut(text, "\n"); found {
			text = rest
		} else {
			return ""
		}
	}
	lines := strings.Split(text, "\n")
	idx := 0
	skipBlank := func() {
		for idx < len(lines) && strings.TrimSpace(lines[idx]) == "" {
			idx++
		}
	}
	skipBlank()
	if idx < len(lines) && isStaticLocalDiagramLine(lines[idx]) {
		idx++
		skipBlank()
	}
	if idx < len(lines) && !isMarkdownBlockStart(strings.TrimSpace(lines[idx])) {
		for idx < len(lines) && strings.TrimSpace(lines[idx]) != "" {
			trimmed := strings.TrimSpace(lines[idx])
			if isMarkdownBlockStart(trimmed) {
				break
			}
			idx++
		}
		skipBlank()
	}
	if idx < len(lines) && isStaticLocalDiagramLine(lines[idx]) {
		idx++
		skipBlank()
	}
	return strings.TrimSpace(strings.Join(lines[idx:], "\n"))
}

func viewExtMarkdownWithDetails(extPath, md string, eui *ExtensionsUIState, opts *markdown.Options) {
	segments := splitReadmeDetails(md)
	if len(segments) == 0 {
		return
	}
	if eui.OverviewUI == nil {
		eui.OverviewUI = newExtOverviewState()
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		detailsIdx := 0
		for _, seg := range segments {
			if !seg.isDetails {
				markdown.View(seg.body, opts)
				continue
			}
			key := extPath + ":details:" + strconv.Itoa(detailsIdx)
			detailsIdx++
			openSig := eui.OverviewUI.collapsibleSignal(key)
			label := seg.summary
			if label == "" {
				label = locales.ExtOverviewDetailsTitle()
			}
			body := seg.body
			ui.Column().Key(key+":card").Style(
				s.Width(s.Fill),
				s.Padding(theme.Space2, theme.Space3),
				s.Radius(theme.RadiusMD),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				cp := ui.CollapsibleBase(openSig)
				cp.Trigger.Key(key).Label(label).Style(
					s.Width(s.Fill),
					s.Gap(theme.Space2),
					s.Align(s.Center),
					s.Padding(theme.SpaceHalf, 0),
					s.Cursor(s.CursorPointer),
				).Children(func() {
					ui.Text(label).Style(
						theme.Text(theme.TextSM),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.TextStrong),
						s.Grow(1),
						s.MinWidth(0),
					)
					shared.ExpandChevron(cp.Trigger, openSig.Get, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				})
				cp.Panel(func(panel ui.Element) {
					panel.Style(
						s.Width(s.Fill),
						s.Padding(theme.Space2, 0, theme.Space1, 0),
						shared.ExpandPanelMotion(),
					).Children(func() {
						markdown.View(body, opts)
					})
				})
			})
		}
	})
}
