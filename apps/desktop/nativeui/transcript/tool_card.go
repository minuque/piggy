package transcript

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo"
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
	diffLang    = syntax.LanguageNamed("diff")
	shellColors = markdown.DefaultCodeColors()
)

func toolCommandText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return ""
	}
	for _, k := range []string{"command", "cmd", "script"} {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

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
					sp.Style = style.Of(sp.Style, style.FontWeight(style.Semibold))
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
		style.LineHeight(theme.CodeLineHeight),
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

func viewToolOutputBody(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	ui.Box().Group().Style(style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			if entry.Output != "" {
				ui.ScrollView().Key("out:"+key).Style(style.Width(style.Fill), style.MaxHeight(320)).Children(func() {
					ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space9, theme.Space2, theme.Space3)).Children(func() {
						path := ""
						if entry.Variant == "read" {
							path = entry.Path
						}
						text := clip(prettyText(entry.Output), 6000)
						viewCodeText(ts, highlightSpans(textLanguage(text, path), text, style.Palette.Text))
					})
				})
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
					kit.SecondaryButton(locales.LoadFullOutput()).Key("full:"+entry.ItemID).Style(style.AlignSelf(style.Start), style.Padding(theme.SpaceHalf, theme.Space2), theme.Text(theme.TextSM)).OnClick(func() {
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

func viewToolInput(ts *theme.ThemeState, key string, text string, command bool) {
	ui.Row().Group().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2, theme.Space2, theme.Space2, theme.Space3),
		style.Gap(theme.Space2),
		style.Align(style.Start),
	).Children(func() {
		shown := clip(text, 4000)
		if command {
			viewCodeText(ts, shellCommandSpans(shown))
		} else {
			viewCodeText(ts, highlightSpans(textLanguage(shown, ""), shown, style.Palette.TextMuted))
		}
		hoverCopyButton("copyin:"+key, text)
	})
}

func viewToolCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	if tryViewCodeOrDiffCard(ts, st, hub, key, entry) {
		return
	}
	withInput := hasInput(entry.Input)
	inputText, command := "", false
	if _, terminal := session.TerminalOf(entry); terminal {
		inputText, command = session.TerminalInputText(entry)
	} else if _, subagent := session.SubagentOf(entry); subagent {
		inputText = session.SubagentInputText(entry)
	} else if _, peer := session.PeerOf(entry); peer {
		inputText = session.PeerInputText(entry)
	} else if _, dispatch := session.DispatchOf(entry); dispatch {
		inputText = session.DispatchInputText(entry)
	} else if _, daily := session.DailyOf(entry); daily {
		inputText = session.DailyInputText(entry)
	} else if _, drawn := session.BoardToolOf(entry); drawn {
		inputText = prettyText(session.BoardInputText(entry))
	} else if _, model := session.ModelToolOf(entry); model {
		inputText = prettyText(session.ModelToolInputText(entry))
	} else if entry.Variant == "command" {
		if cmdText := toolCommandText(entry.Input); cmdText != "" {
			inputText, command = cmdText, true
		} else if withInput {
			inputText = prettyText(string(entry.Input))
		}
	} else if withInput || (entry.Variant == "read" && entry.Path != "") {
		inputText = entry.Path
		if inputText == "" {
			inputText = prettyText(string(entry.Input))
		}
	}
	output := hasToolOutput(entry) && !session.DispatchStarted(entry)
	if inputText == "" && !output {
		return
	}
	ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(theme.RadiusSM),
		style.Background(theme.CodeSurfaceBg),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Overflow(style.Clip),
	).Children(func() {
		if inputText != "" {
			viewToolInput(ts, key, inputText, command)
		}
		if inputText != "" && output {
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
		}
		if output {
			viewToolOutputBody(ts, st, hub, key, entry)
		}
		viewOpenTerminal(st, key, entry)
		viewSubagentFooter(st, key, entry)
		viewPeerFooter(st, key, entry)
		viewDispatchFooter(st, key, entry)
		viewDailyFooter(st, key, entry)
		viewBoardFooter(st, key, entry)
	})
}
