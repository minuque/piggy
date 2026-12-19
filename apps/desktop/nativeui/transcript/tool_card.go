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

func shellCommandSpans(cmd string) []ui.Span {
	spans := []ui.Span{{Text: "$ ", Style: style.TextColor(style.Palette.TextMuted)}}
	if shellLang == nil || shellLang.Tokenizer == nil {
		return append(spans, ui.Span{Text: cmd, Style: style.TextColor(style.Palette.Text)})
	}
	lines := strings.Split(cmd, "\n")
	var state uint64
	for i, line := range lines {
		if i > 0 {
			spans = append(spans, ui.Span{Text: "\n"})
		}
		var toks []syntax.Token
		toks, state = shellLang.Tokenizer.Tokenize(line, state, nil)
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

func viewShellCommand(ts *theme.ThemeState, cmd string) {
	spans := shellCommandSpans(cmd)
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

func hasToolOutput(entry *session.ToolCallEntry) bool {
	return entry.Output != "" || len(entry.Images) > 0 || (entry.Truncated && entry.ItemID != "")
}

func viewToolOutputBody(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	ui.Box().Style(style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			if entry.Output != "" {
				ui.ScrollView().Key("out:"+key).Style(style.Width(style.Fill), style.MaxHeight(320)).Children(func() {
					ui.Box().Style(style.Width(style.Fill), style.Padding(8, 36, 8, 10)).Children(func() {
						ui.Text(clip(prettyText(entry.Output), 6000)).Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.LineHeight(theme.CodeLineHeight),
							style.TextColor(style.Palette.Text),
						).Selectable()
					})
				})
			}
			if len(entry.Images) > 0 {
				imgTitle := entry.Target
				if imgTitle == "" {
					imgTitle = entry.ToolName
				}
				ui.Box().Style(style.Width(style.Fill), style.Padding(8, 10)).Children(func() {
					viewImageThumbnails(st, key+":toolimg", entry.Images, imgTitle, 0, 120, ui.Contain, false)
				})
			}
			if entry.Truncated && entry.ItemID != "" && hub != nil {
				if entry.Output != "" || len(entry.Images) > 0 {
					viewAccordionRule()
				}
				ui.Box().Style(style.Width(style.Fill), style.Padding(6, 10)).Children(func() {
					kit.SecondaryButton(locales.LoadFullOutput()).Key("full:"+entry.ItemID).Style(style.AlignSelf(style.Start), style.Padding(2, 8), style.FontSize(11.5)).OnClick(func() {
						hub.LoadFullToolOutput(entry.ItemID)
					})
				})
			}
		})
		if entry.Output != "" {
			theme.SmallCopyIconButton(func() {
				mygo.Clipboard.WriteText(entry.Output)
			}).Key("copyout:"+key).Style(
				style.Position(style.Absolute),
				style.Top(5),
				style.Right(5),
			)
		}
	})
}

func viewToolInput(ts *theme.ThemeState, key string, text string, command bool) {
	ui.Row().Style(
		style.Width(style.Fill),
		style.Padding(7, 8, 7, 10),
		style.Gap(8),
		style.Align(style.Start),
	).Children(func() {
		if command {
			viewShellCommand(ts, clip(text, 4000))
		} else {
			ui.Text(clip(text, 4000)).Selectable().Style(
				style.Font(ts.MonoFont),
				style.FontSize(ts.CodeSize),
				style.LineHeight(theme.CodeLineHeight),
				style.TextColor(style.Palette.TextMuted),
				style.Grow(1),
				style.MinWidth(0),
			)
		}
		theme.SmallCopyIconButton(func() {
			mygo.Clipboard.WriteText(text)
		}).Key("copyin:" + key)
	})
}

func viewToolCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	if tryViewCodeOrDiffCard(ts, st, hub, key, entry) {
		return
	}
	withInput := hasInput(entry.Input)
	inputText, command := "", false
	if entry.Variant == "command" {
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
	output := hasToolOutput(entry)
	if inputText == "" && !output {
		return
	}
	ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(6),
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
	})
}
