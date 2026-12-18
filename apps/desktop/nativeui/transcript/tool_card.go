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

func viewToolOutputWell(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	if entry.Output == "" && len(entry.Images) == 0 && !(entry.Truncated && entry.ItemID != "") {
		return
	}
	ui.Box().Style(
		style.Width(style.Fill),
		style.Radius(6),
		style.Background(theme.CodeSurfaceBg),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Overflow(style.Clip),
	).Children(func() {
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

func viewToolCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) {
	if tryViewCodeOrDiffCard(ts, st, hub, key, entry) {
		return
	}
	withInput := hasInput(entry.Input)
	if entry.Variant == "command" {
		cmdText := toolCommandText(entry.Input)
		if cmdText != "" || withInput {
			copyPayload := cmdText
			if copyPayload == "" {
				copyPayload = prettyText(string(entry.Input))
			}
			ui.Row().Style(
				style.Width(style.Fill),
				style.Radius(6),
				style.Background(theme.CodeSurfaceBg),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
				style.Padding(7, 8, 7, 10),
				style.Gap(8),
				style.Align(style.Start),
			).Children(func() {
				if cmdText != "" {
					viewShellCommand(ts, clip(cmdText, 4000))
				} else {
					ui.Text(clip(copyPayload, 4000)).Selectable().Style(
						style.Font(ts.MonoFont),
						style.FontSize(ts.CodeSize),
						style.LineHeight(theme.CodeLineHeight),
						style.TextColor(style.Palette.TextMuted),
						style.Grow(1),
						style.MinWidth(0),
					)
				}
				theme.SmallCopyIconButton(func() {
					mygo.Clipboard.WriteText(copyPayload)
				}).Key("copycmd:" + key)
			})
		}
		viewToolOutputWell(ts, st, hub, key, entry)
		return
	}

	if withInput || (entry.Variant == "read" && entry.Path != "") {
		inputText := entry.Path
		if inputText == "" {
			inputText = prettyText(string(entry.Input))
		}
		ui.Row().Style(
			style.Width(style.Fill),
			style.Radius(6),
			style.Background(theme.CodeSurfaceBg),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
			style.Padding(7, 8, 7, 10),
			style.Gap(8),
			style.Align(style.Start),
		).Children(func() {
			ui.Text(clip(inputText, 4000)).Selectable().Style(
				style.Font(ts.MonoFont),
				style.FontSize(ts.CodeSize),
				style.LineHeight(theme.CodeLineHeight),
				style.TextColor(style.Palette.TextMuted),
				style.Grow(1),
				style.MinWidth(0),
			)
			theme.SmallCopyIconButton(func() {
				mygo.Clipboard.WriteText(inputText)
			}).Key("copyin:" + key)
		})
	}
	viewToolOutputWell(ts, st, hub, key, entry)
}
