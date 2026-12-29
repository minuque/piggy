package transcript

import (
	"bytes"
	"reflect"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	liveTextProbe               = 200
	toolOutputMaxHeight float32 = 320
)

func sameToolEntry(a, b *session.ToolCallEntry) bool {
	return a == b || a != nil && b != nil && a.Output == b.Output && bytes.Equal(a.Input, b.Input) && sameToolMeta(a, b)
}

func sameToolCard(a, b *session.ToolCallEntry) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil || (a.Output == "") != (b.Output == "") || !sameToolMeta(a, b) {
		return false
	}
	if a.Output != b.Output && isEditorTool(a.ToolName) {
		return false
	}
	if bytes.Equal(a.Input, b.Input) {
		return true
	}
	switch {
	case isWriteTool(a.ToolName):
		_, okA := writeToolContent(a)
		_, okB := writeToolContent(b)
		return okA && okB
	case isEditTool(a.ToolName) && editToolPatch(a.Details) == "":
		_, _, okA := editToolFallbackTexts(a)
		_, _, okB := editToolFallbackTexts(b)
		return okA && okB
	default:
		return false
	}
}

func isEditorTool(name string) bool {
	return isReadTool(name) || isWriteTool(name) || isEditTool(name)
}

func sameToolMeta(a, b *session.ToolCallEntry) bool {
	return a.CallID == b.CallID &&
		a.ToolName == b.ToolName &&
		a.Variant == b.Variant &&
		a.Target == b.Target &&
		a.Path == b.Path &&
		a.IsError == b.IsError &&
		a.Running == b.Running &&
		a.Truncated == b.Truncated &&
		a.ItemID == b.ItemID &&
		a.ImageTotal() == b.ImageTotal() &&
		a.GeneratedImages == b.GeneratedImages &&
		a.ScreenshotImage == b.ScreenshotImage &&
		slices.EqualFunc(a.Images, b.Images, func(x, y gateway.ContentPart) bool { return reflect.DeepEqual(x, y) }) &&
		slices.Equal(a.ImageFiles, b.ImageFiles) &&
		bytes.Equal(a.Details, b.Details)
}

func syncBuffer(buf *editor.Buffer, text string) {
	replaceBuffer(buf, buf.String(), unixLines(text))
}

func unixLines(text string) string {
	if !strings.Contains(text, "\r") {
		return text
	}
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

func replaceBuffer(buf *editor.Buffer, old, text string) {
	if old == text {
		return
	}
	if strings.HasPrefix(text, old) {
		buf.EditRemote(editor.Edit{Start: len(old), End: len(old), Text: text[len(old):]})
		return
	}
	if len(text) >= liveTextProbe {
		if cut := strings.Index(old, text[:liveTextProbe]); cut > 0 && strings.HasPrefix(text, old[cut:]) {
			buf.EditRemote(
				editor.Edit{Start: 0, End: cut},
				editor.Edit{Start: len(old), End: len(old), Text: text[len(old)-cut:]},
			)
			return
		}
	}
	buf.Reset(text)
}

func followBuffer(buf *editor.Buffer, text func() string) {
	shown, version := "", uint64(0)
	ui.Watch(text, func(next, _ string) {
		if shown == "" || version != buf.Version() {
			shown = buf.String()
		}
		next = unixLines(next)
		replaceBuffer(buf, shown, next)
		shown, version = next, buf.Version()
	})
}

func editorKey(key string, entry *session.ToolCallEntry) string {
	return entry.CallID + ":" + key
}

func (s *State) outputEditor(key string, entry *session.ToolCallEntry, look codeLook) *editor.State {
	key = editorKey(key, entry) + ":out"
	text := toolOutputText(entry)
	ce, ok := s.codeCache[key]
	if !ok {
		if len(s.codeCache) > 64 {
			clear(s.codeCache)
		}
		ce = &codeCacheEntry{state: &editor.State{
			Buffer:          editor.NewBuffer(""),
			LineHeight:      toolCodeLineHeight,
			TabSize:         8,
			SoftWrap:        true,
			WrapIndent:      editor.WrapIndentNone,
			LineNumbers:     editor.LineNumbersOff,
			GutterPadding:   -1,
			ReadOnly:        true,
			NoFolding:       true,
			NoActiveLine:    true,
			NoIndentGuides:  true,
			NoStickyScroll:  true,
			NoScrollPastEnd: true,
			NoScrollbars:    true,
			CursorShape:     editor.CursorNone,
			FitContent:      true,
		}}
		s.codeCache[key] = ce
	}
	ce.state.Font, ce.state.Theme = look.font, look.theme
	path := ""
	if entry.Variant == "read" {
		path = entry.Path
	}
	if lang := textLanguage(text, path); lang != ce.state.Buffer.Language() {
		ce.state.Buffer.SetLanguage(lang)
	}
	syncBuffer(ce.state.Buffer, text)
	return ce.state
}

func toolOutputText(entry *session.ToolCallEntry) string {
	if entry.Running {
		return entry.Output
	}
	return prettyText(entry.Output)
}

func thoughtEditorLook(c *ui.Context, ts *theme.ThemeState) codeLook {
	return ui.Untrack(func() codeLook {
		t := c.Theme()
		et := theme.CodeEditorTheme(t)
		et.Background = t.Background
		et.Transparent = true
		et.Text = t.Resolve(style.Palette.TextMuted)
		return codeLook{
			font:  editor.Font{Family: ts.BodyFont(), Size: ts.ProcessSize()},
			theme: et,
			dark:  t.Dark,
		}
	})
}

func (s *State) thoughtEditor(key, text string, look codeLook, lineHeight float32) *editor.State {
	cacheKey := "thought:" + key
	ce, ok := s.codeCache[cacheKey]
	if !ok {
		if len(s.codeCache) > 64 {
			clear(s.codeCache)
		}
		ce = &codeCacheEntry{state: &editor.State{
			Buffer:          editor.NewBuffer(""),
			LineHeight:      lineHeight,
			TabSize:         4,
			SoftWrap:        true,
			WrapIndent:      editor.WrapIndentNone,
			LineNumbers:     editor.LineNumbersOff,
			GutterPadding:   -1,
			ReadOnly:        true,
			NoFolding:       true,
			NoActiveLine:    true,
			NoIndentGuides:  true,
			NoStickyScroll:  true,
			NoScrollPastEnd: true,
			NoScrollbars:    true,
			CursorShape:     editor.CursorNone,
			FitContent:      true,
		}}
		s.codeCache[cacheKey] = ce
	}
	ce.state.Font, ce.state.Theme, ce.state.LineHeight = look.font, look.theme, lineHeight
	syncBuffer(ce.state.Buffer, text)
	return ce.state
}

func viewToolOutputText(ts *theme.ThemeState, st *State, key string, entry *session.ToolCallEntry, live func() *session.ToolCallEntry) {
	c := ui.Current()
	kit.ScrollFadeYWith(toolOutputMaxHeight, style.Palette.Background, func(scroll ui.Element) {
		scroll.Key("out:" + key)
		if entry.Running {
			scroll.FollowEnd()
		}
	}, func() {
		ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space9, theme.Space2, theme.Space3)).Children(func() {
			ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
				ed := st.outputEditor(key, ui.Untrack(live), codeEditorLook(c, ts))
				editor.View(ed).Style(style.Width(style.Fill))
				followBuffer(ed.Buffer, func() string { return toolOutputText(live()) })
			})
		})
	})
}
