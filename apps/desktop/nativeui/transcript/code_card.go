package transcript

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type diffCacheEntry struct {
	sig   string
	state *editor.DiffState
}

type codeCacheEntry struct {
	sig   string
	state *editor.State
}

func isReadTool(toolName string) bool {
	name := strings.ToLower(strings.TrimSpace(toolName))
	return name == "read" || name == "read_file"
}

func isWriteTool(toolName string) bool {
	name := strings.ToLower(strings.TrimSpace(toolName))
	return name == "write" || name == "write_file"
}

func isEditTool(toolName string) bool {
	name := strings.ToLower(strings.TrimSpace(toolName))
	return name == "edit" || name == "edit_file"
}

func writeToolContent(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return "", false
	}
	content, ok := m["content"].(string)
	return content, ok
}

func editToolPatch(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var payload struct {
		Patch string `json:"patch"`
	}
	if json.Unmarshal(raw, &payload) != nil {
		return ""
	}
	return strings.Trim(payload.Patch, "\r\n")
}

func editToolFallbackTexts(raw json.RawMessage) (string, string, bool) {
	if len(raw) == 0 {
		return "", "", false
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return "", "", false
	}
	var olds, news []string
	if oldStr, ok := m["oldText"].(string); ok {
		if newStr, ok2 := m["newText"].(string); ok2 {
			olds = append(olds, oldStr)
			news = append(news, newStr)
		}
	}
	if rawEdits, ok := m["edits"].([]any); ok {
		for _, item := range rawEdits {
			em, ok := item.(map[string]any)
			if !ok {
				continue
			}
			oldStr, hasOld := em["oldText"].(string)
			newStr, hasNew := em["newText"].(string)
			if hasOld || hasNew {
				olds = append(olds, oldStr)
				news = append(news, newStr)
			}
		}
	}
	if len(olds) == 0 {
		return "", "", false
	}
	return strings.Join(olds, "\n\n"), strings.Join(news, "\n\n"), true
}

func codeEditorTheme(t *ui.Theme) *editor.Theme {
	ct := editor.DefaultTheme(t)
	ct.Background = t.Resolve(theme.CodeSurfaceBg)
	return ct
}

func (s *State) cachedEditDiff(key string, entry *session.ToolCallEntry, font editor.Font, edTheme *editor.Theme, dark bool) (*editor.DiffState, string, bool) {
	patchStr := editToolPatch(entry.Details)
	var fp *editor.FilePatch
	if patchStr != "" {
		if files, err := editor.ParsePatch(patchStr); err == nil && len(files) > 0 && len(files[0].Hunks) > 0 {
			fp = &files[0]
		}
	}
	oldText, newText, hasFallback := "", "", false
	if fp == nil {
		oldText, newText, hasFallback = editToolFallbackTexts(entry.Input)
		if !hasFallback {
			return nil, "", false
		}
	}
	var sigBuf strings.Builder
	sigBuf.WriteString(entry.Path)
	sigBuf.WriteByte(0)
	sigBuf.WriteString(font.Family)
	sigBuf.WriteByte(0)
	if dark {
		sigBuf.WriteByte('1')
	} else {
		sigBuf.WriteByte('0')
	}
	sigBuf.WriteByte(0)
	if fp != nil {
		sigBuf.WriteString("P:")
		sigBuf.WriteString(patchStr)
	} else {
		sigBuf.WriteString("F:")
		sigBuf.WriteString(oldText)
		sigBuf.WriteByte(0)
		sigBuf.WriteString(newText)
	}
	sig := sigBuf.String()

	copyText := patchStr
	if copyText == "" {
		copyText = newText
	}
	if ce, ok := s.diffCache[key]; ok && ce.sig == sig {
		ce.state.Font = font
		ce.state.Theme = edTheme
		return ce.state, copyText, true
	}

	d := &editor.DiffState{
		Layout:     editor.DiffUnified,
		Indicators: editor.DiffClassic,
		FitContent: true,
		Font:       font,
		LineHeight: theme.CodeLineHeight,
		TabSize:    2,
		Theme:      edTheme,
	}
	lang := editor.LanguageFor(entry.Path)
	if fp != nil {
		d.SetPatch(*fp)
		if lang != nil {
			if d.Old != nil {
				d.Old.SetLanguage(lang)
			}
			if d.New != nil {
				d.New.SetLanguage(lang)
			}
		}
	} else {
		d.Old = editor.NewBuffer(oldText)
		d.New = editor.NewBuffer(newText)
		if lang != nil {
			d.Old.SetLanguage(lang)
			d.New.SetLanguage(lang)
		}
	}
	if len(s.diffCache) > 64 {
		clear(s.diffCache)
	}
	s.diffCache[key] = &diffCacheEntry{sig: sig, state: d}
	return d, copyText, true
}

func (s *State) cachedCodeEditor(key string, entry *session.ToolCallEntry, content string, font editor.Font, edTheme *editor.Theme, dark bool) *editor.State {
	var sigBuf strings.Builder
	sigBuf.WriteString(entry.Path)
	sigBuf.WriteByte(0)
	sigBuf.WriteString(font.Family)
	sigBuf.WriteByte(0)
	if dark {
		sigBuf.WriteByte('1')
	} else {
		sigBuf.WriteByte('0')
	}
	sigBuf.WriteByte(0)
	sigBuf.WriteString(content)
	sig := sigBuf.String()

	if ce, ok := s.codeCache[key]; ok && ce.sig == sig {
		ce.state.Font = font
		ce.state.Theme = edTheme
		return ce.state
	}
	buf := editor.NewBuffer(content)
	if lang := editor.LanguageForText(entry.Path, content); lang != nil {
		buf.SetLanguage(lang)
	}
	ed := &editor.State{
		Buffer:          buf,
		Font:            font,
		LineHeight:      theme.CodeLineHeight,
		TabSize:         2,
		LineNumbers:     editor.LineNumbersOn,
		GutterDigits:    2,
		ReadOnly:        true,
		NoFolding:       true,
		NoActiveLine:    true,
		NoScrollPastEnd: true,
		CursorShape:     editor.CursorNone,
		FitContent:      true,
		Theme:           edTheme,
	}
	if len(s.codeCache) > 64 {
		clear(s.codeCache)
	}
	s.codeCache[key] = &codeCacheEntry{sig: sig, state: ed}
	return ed
}

func viewCodeCardHeader(ts *theme.ThemeState, key, title string, onCopy func()) {
	ui.Row().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space3),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.Background(theme.SurfaceCard),
	).Children(func() {
		kit.CutTip(ui.Text(title).Style(
			style.Font(ts.MonoFont),
			style.FontSize(ts.CodeSize),
			style.TextColor(style.Palette.TextMuted),
			style.SingleLine(true),
			style.Grow(1),
			style.MinWidth(0),
		))
		theme.SmallCopyIconButton(onCopy).Key("copyout:" + key)
	})
}

func viewCodeCardError(ts *theme.ThemeState, entry *session.ToolCallEntry) {
	if !entry.IsError || entry.Output == "" {
		return
	}
	ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
	ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space3), style.Background(theme.DangerSubtle)).Children(func() {
		ui.Text(clip(entry.Output, 2000)).Style(
			style.Font(ts.MonoFont),
			style.FontSize(ts.CodeSize),
			style.TextColor(style.Palette.Danger),
		).Selectable()
	})
}

func tryViewCodeOrDiffCard(ts *theme.ThemeState, st *State, hub *session.Hub, key string, entry *session.ToolCallEntry) bool {
	if tasks := toolTasksFromDetails(entry.Details); len(tasks) > 0 {
		viewToolTaskCard(ts, hub, key, entry, tasks)
		return true
	}
	c := ui.Current()
	title := entry.Path
	if title == "" {
		title = entry.Target
	}
	if title == "" {
		title = entry.ToolName
	}

	if isEditTool(entry.ToolName) {
		font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
		edTheme := codeEditorTheme(c.Theme())
		diffState, copyText, ok := st.cachedEditDiff(key, entry, font, edTheme, c.Theme().Dark)
		if !ok {
			return false
		}
		ui.Column().Style(
			style.Width(style.Fill),
			style.Radius(theme.RadiusSM),
			style.Background(theme.CodeSurfaceBg),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
			style.Overflow(style.Clip),
		).Children(func() {
			viewCodeCardHeader(ts, key, title, func() {
				mygo.Clipboard.WriteText(copyText)
			})
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			ui.ScrollView().Key("diff:"+key).Style(style.Width(style.Fill), style.MaxHeight(360)).Children(func() {
				ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
					look := codeEditorLook(c, ts)
					if d, _, ok2 := st.cachedEditDiff(key, entry, look.font, look.theme, look.dark); ok2 {
						editor.DiffView(d).Style(style.Width(style.Fill))
					} else {
						editor.DiffView(diffState).Style(style.Width(style.Fill))
					}
				})
			})
			viewCodeCardError(ts, entry)
		})
		return true
	}

	if isWriteTool(entry.ToolName) {
		content, ok := writeToolContent(entry.Input)
		if !ok {
			return false
		}
		ui.Column().Style(
			style.Width(style.Fill),
			style.Radius(theme.RadiusSM),
			style.Background(theme.CodeSurfaceBg),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
			style.Overflow(style.Clip),
		).Children(func() {
			viewCodeCardHeader(ts, key, title, func() {
				mygo.Clipboard.WriteText(content)
			})
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			ui.ScrollView().Key("write:"+key).Style(style.Width(style.Fill), style.MaxHeight(360)).Children(func() {
				ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
					look := codeEditorLook(c, ts)
					ed := st.cachedCodeEditor(key, entry, content, look.font, look.theme, look.dark)
					editor.View(ed).Style(style.Width(style.Fill))
				})
			})
			viewCodeCardError(ts, entry)
		})
		return true
	}

	if isReadTool(entry.ToolName) && !entry.IsError && entry.Output != "" && len(entry.Images) == 0 {
		content := entry.Output
		ui.Column().Style(
			style.Width(style.Fill),
			style.Radius(theme.RadiusSM),
			style.Background(theme.CodeSurfaceBg),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSubtle),
			style.Overflow(style.Clip),
		).Children(func() {
			viewCodeCardHeader(ts, key, title, func() {
				mygo.Clipboard.WriteText(content)
			})
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
			ui.ScrollView().Key("out:"+key).Style(style.Width(style.Fill), style.MaxHeight(360)).Children(func() {
				ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
					look := codeEditorLook(c, ts)
					ed := st.cachedCodeEditor(key, entry, content, look.font, look.theme, look.dark)
					editor.View(ed).Style(style.Width(style.Fill))
				})
			})
			if entry.Truncated && entry.ItemID != "" && hub != nil {
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
				ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space3)).Children(func() {
					kit.SecondaryButton(locales.LoadFullOutput()).Key("full:"+entry.ItemID).Style(style.AlignSelf(style.Start), style.Padding(theme.SpaceHalf, theme.Space2), theme.Text(theme.TextSM)).OnClick(func() {
						hub.LoadFullToolOutput(entry.ItemID)
					})
				})
			}
		})
		return true
	}

	return false
}

type codeLook struct {
	font  editor.Font
	theme *editor.Theme
	dark  bool
}

func codeEditorLook(c *ui.Context, ts *theme.ThemeState) codeLook {
	return ui.Untrack(func() codeLook {
		t := c.Theme()
		return codeLook{
			font:  editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()},
			theme: codeEditorTheme(t),
			dark:  t.Dark,
		}
	})
}
