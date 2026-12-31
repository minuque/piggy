package transcript

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/syntax"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	shellLang   = syntax.LanguageNamed("shell")
	jsonLang    = syntax.LanguageNamed("json")
	jsLang      = syntax.LanguageNamed("javascript")
	diffLang    = syntax.LanguageNamed("diff")
	shellColors = markdown.DefaultCodeColors()
)

func textLanguage(text, path string) *syntax.Language {
	trimmed := strings.TrimSpace(text)
	switch {
	case (strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[")) && json.Valid([]byte(trimmed)):
		return jsonLang
	case strings.HasPrefix(trimmed, "diff --git ") || strings.HasPrefix(trimmed, "--- ") && strings.Contains(trimmed, "\n+++ "):
		return diffLang
	case path != "":
		return syntax.LanguageFor(path)
	}
	return nil
}

func highlightSpans(lang *syntax.Language, text string, plain style.Color) []ui.Span {
	if lang == nil || lang.Tokenizer == nil {
		return []ui.Span{{Text: text, Style: style.TextColor(plain)}}
	}
	var spans []ui.Span
	var state uint64
	for i, line := range strings.Split(text, "\n") {
		if i > 0 {
			spans = append(spans, ui.Span{Text: "\n"})
		}
		var toks []syntax.Token
		toks, state = lang.Tokenizer.Tokenize(line, state, nil)
		start := 0
		for _, tok := range toks {
			end := min(tok.End, len(line))
			if end > start {
				col := shellColors.Text
				if c := shellColors.Tokens[tok.Kind].Color; c.IsSet() {
					col = c
				}
				sp := ui.Span{Text: line[start:end], Style: style.TextColor(col)}
				if st := shellColors.Tokens[tok.Kind]; st.Bold {
					sp.Style = style.Of(sp.Style, style.FontWeight(theme.WeightSemibold))
				} else if st.Italic {
					sp.Style = style.Of(sp.Style, style.Italic(true))
				}
				spans = append(spans, sp)
			}
			start = max(start, end)
		}
		if start < len(line) {
			spans = append(spans, ui.Span{Text: line[start:], Style: style.TextColor(shellColors.Text)})
		}
	}
	return spans
}

func shellCommandSpans(cmd string) []ui.Span {
	spans := []ui.Span{{Text: "$ ", Style: style.TextColor(style.Palette.TextMuted)}}
	return append(spans, highlightSpans(shellLang, cmd, style.Palette.Text)...)
}

func viewCodeText(ts *theme.ThemeState, spans []ui.Span) {
	ui.RichText(func() {
		ui.Spans(spans)
	}).Selectable().Style(
		style.Font(ts.MonoFont),
		style.FontSize(ts.CodeSize),
		style.LineHeight(toolCodeLineHeight),
		style.Grow(1),
		style.MinWidth(0),
	)
}

func hoverCopyButton(key, text string, attrs ...style.Attr) {
	theme.SmallCopyIconButton(func() {
		mygo.Clipboard.WriteText(text)
	}).Key(key).Style(append([]style.Attr{
		style.Opacity(0),
		style.GroupHover(style.Opacity(1)),
		style.FocusWithin(style.Opacity(1)),
		ui.Animate(kit.FadeTx),
	}, attrs...)...)
}

func hasToolOutput(entry *session.ToolCallEntry) bool {
	return entry.Output != "" || entry.ImageTotal() > 0 || (entry.Truncated && entry.ItemID != "")
}

func viewToolOutputBody(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry, live func() *session.ToolCallEntry) {
	ui.Box().Group().Style(style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			if entry.Output != "" {
				viewToolOutputText(ts, st, key, entry, live)
			}
			if entry.ImageTotal() > 0 {
				ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space3)).Children(func() {
					viewThumbnails(st, key+":toolimg", collectToolStepThumbs(key, entry), 0, 120, ui.Contain, false)
				})
			}
			if entry.Truncated && entry.ItemID != "" && hub != nil {
				if entry.Output != "" || entry.ImageTotal() > 0 {
					viewAccordionRule()
				}
				ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space3)).Children(func() {
					kit.SmallButton(kit.ButtonSecondary, locales.LoadFullOutput()).Key("full:" + entry.ItemID).Style(style.AlignSelf(style.Start)).OnClick(func() {
						hub.LoadFullToolOutput(entry.ItemID)
					})
				})
			}
		})
		if entry.Output != "" {
			hoverCopyButton("copyout:"+key, entry.Output, style.Position(style.Absolute), style.Top(5), style.Right(5))
		}
	})
}

func commandInput(args map[string]any) (string, []ui.Span) {
	for _, k := range []string{"command", "cmd", "script"} {
		command, _ := args[k].(string)
		if command = strings.TrimSpace(command); command == "" {
			continue
		}
		spans := shellCommandSpans(clip(command, 4000))
		for _, name := range slices.Sorted(maps.Keys(args)) {
			if name == k {
				continue
			}
			value, ok := args[name].(string)
			if !ok {
				raw, _ := json.Marshal(args[name])
				value = string(raw)
			}
			spans = append(spans, ui.Span{Text: "\n" + name + ": " + clip(value, 4000), Style: style.TextColor(style.Palette.TextMuted)})
		}
		return command, spans
	}
	return "", nil
}

func viewToolInput(ts *theme.ThemeState, key, text string, spans []ui.Span) {
	ui.Box().Group().Style(
		style.Width(style.Fill),
		style.Background(theme.CodeSurfaceBg),
	).Children(func() {
		kit.ScrollFadeY(200, theme.CodeSurfaceBg, func() {
			ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space9, theme.Space2, theme.Space3)).Children(func() {
				viewCodeText(ts, spans)
			})
		})
		hoverCopyButton("copyin:"+key, text, style.Position(style.Absolute), style.Top(5), style.Right(5))
	})
}

func viewPendingOutput(ts *theme.ThemeState) {
	ui.Row().Style(style.Width(style.Fill), style.Padding(theme.Space3)).Children(func() {
		loading.Leap(loading.Options{Color: style.Palette.TextMuted, FrameRate: kit.LoaderFrameRate}).Style(theme.InlineIcon(ts.ProcessSize), style.NoShrink(true))
	})
}

func viewToolCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry, live func() *session.ToolCallEntry) {
	if entry.Writing {
		ui.Box().Style(
			style.Width(style.Fill),
			style.Radius(theme.RadiusSM),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
		).Children(func() {
			viewPendingOutput(ts)
		})
		return
	}
	if tryViewCodeOrDiffCard(ts, st, hub, key, entry, live) {
		return
	}
	inputText := ""
	var spans []ui.Span
	code, calls, scripted := session.CodemodeOf(entry)
	switch command, commandSpans := commandInput(entry.Args()); {
	case scripted && code != "":
		inputText, spans = code, highlightSpans(jsLang, clip(code, 4000), style.Palette.Text)
	case entry.Variant == "command" && command != "":
		inputText, spans = command, commandSpans
	case hasInput(entry.Input):
		inputText = prettyText(string(entry.Input))
		spans = highlightSpans(jsonLang, clip(inputText, 4000), style.Palette.Text)
	}
	output := hasToolOutput(entry)
	pending := entry.Running && !output
	if inputText == "" && len(calls) == 0 && !output && !pending {
		return
	}
	ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(theme.RadiusSM),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Overflow(style.Clip),
	).Children(func() {
		if inputText != "" {
			viewToolInput(ts, key, inputText, spans)
		}
		if len(calls) > 0 {
			if inputText != "" {
				viewAccordionRule()
			}
			viewCodemodeCalls(ts, calls)
		}
		if (output || pending) && (inputText != "" || len(calls) > 0) {
			viewAccordionRule()
		}
		if output {
			viewToolOutputBody(ts, st, hub, key, entry, live)
		}
		if pending {
			viewPendingOutput(ts)
		}
		viewOpenTerminal(st, key, entry)
		viewSubagentFooter(st, key, entry)
		viewBoardFooter(st, key, entry)
	})
}
