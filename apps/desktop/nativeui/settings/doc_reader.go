package settings

import (
	"path/filepath"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type docEditorCache struct {
	mu  sync.Mutex
	sig string
	ed  *editor.State
}

func (c *docEditorCache) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ed = nil
	c.sig = ""
}

func (c *docEditorCache) state(key, content string, font editor.Font, edTheme *editor.Theme, dark bool) *editor.State {
	darkKey := "0"
	if dark {
		darkKey = "1"
	}
	sig := key + "\x00" + darkKey + "\x00" + font.Family + "\x00" + content
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ed != nil && c.sig == sig {
		c.ed.Font = font
		c.ed.Theme = edTheme
		return c.ed
	}
	buf := editor.NewBuffer(content)
	if lang := editor.LanguageForText(key, content); lang != nil {
		buf.SetLanguage(lang)
	}
	ed := &editor.State{
		Buffer:          buf,
		Font:            font,
		LineHeight:      1.48,
		LineNumbers:     editor.LineNumbersOn,
		GutterDigits:    3,
		ReadOnly:        true,
		NoScrollPastEnd: true,
		Theme:           edTheme,
	}
	c.ed = ed
	c.sig = sig
	return ed
}

func docIsMarkdown(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".md" || ext == ".markdown"
}

func docBody(raw string) string {
	text := strings.TrimPrefix(strings.ReplaceAll(raw, "\r\n", "\n"), "\ufeff")
	if !strings.HasPrefix(text, "---\n") {
		return text
	}
	rest := text[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return text
	}
	return strings.TrimPrefix(rest[end+4:], "\n")
}

func viewDetailTitle(ts *theme.ThemeState, backLabel, backKey, title string, onBack func()) {
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MinWidth(0)).Children(func() {
		back := ui.ButtonBase().Key(backKey).Label(backLabel).Style(
			s.Padding(4, 8),
			s.Radius(7),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
			s.NoShrink(true),
		).OnClick(onBack)
		back.Children(func() {
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				theme.StaticIconFor(back, "arrow-left", 14, s.Palette.TextMuted, s.Palette.Text)
				ui.Text(backLabel).Style(s.FontSize(func() float32 { return ts.FontPx(14) }), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Text("/").Style(s.FontSize(func() float32 { return ts.FontPx(15) }), s.TextColor(s.Palette.TextMuted))
		ui.Text(title).Style(s.FontSize(func() float32 { return ts.FontPx(15.5) }), s.FontWeight(600), s.MaxLines(1), s.MinWidth(0))
	})
}

func docStateChip(ts *theme.ThemeState, enabled bool) {
	label, fg, bg := locales.CommonDisabled(), s.Palette.TextMuted, s.Palette.SurfaceHover
	if enabled {
		label, fg, bg = locales.CommonEnabled(), s.Palette.Success, theme.SuccessSubtle
	}
	extChip(label, fg, bg, false, ts)
}

func docInheritedChip(ts *theme.ThemeState) {
	extChip(locales.ExtInheritedBadge(), s.Palette.TextMuted, s.Palette.SurfaceHover, false, ts)
}

func viewDocHeader(ts *theme.ThemeState, icon, title, description, path string, chips func()) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(0, 24, 0, 0), s.Gap(12), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		extIconBox(icon, 38, 17, 9)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text(title).Style(s.FontSize(15), s.FontWeight(600), s.SingleLine(true))
				if chips != nil {
					chips()
				}
			})
			if strings.TrimSpace(description) != "" {
				ui.Text(description).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			}
			ui.Text(path).Style(s.Font(ts.MonoFont), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	})
}

func viewDocReader(ts *theme.ThemeState, act Actions, cache *docEditorCache, key, fileLabel, content string, mdSource *ui.Signal[bool], loading bool, errText string, binary, tooLarge bool) {
	c := ui.Current()
	mdPreview := docIsMarkdown(fileLabel)
	ui.Box().Key(key + ":box").Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Margin(0, 24, 0, 0),
		s.Radius(10),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(36),
			s.Padding(0, 8, 0, 12),
			s.Gap(6),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(theme.BorderSubtle),
			s.NoShrink(true),
		).Children(func() {
			theme.FileIcon(fileLabel, false, ts.FontPx(14))
			ui.Text(fileLabel).Style(
				s.Font(ts.MonoFont),
				s.FontSize(func() float32 { return ts.FontPx(12) }),
				s.TextColor(s.Palette.Text),
				s.MaxLines(1),
				s.MinWidth(0),
				s.Grow(1),
			)
			if mdPreview && mdSource != nil {
				ui.Toolbar(func() {
					ui.Dynamic(func() {
						mdSource.Get()
						theme.IconButtonFunc(func() string {
							if mdSource.Peek() {
								return "eye"
							}
							return "code"
						}, func() string {
							if mdSource.Peek() {
								return locales.WorkspaceFilePreview()
							}
							return locales.WorkspaceFileSource()
						}, nil).Key(key + ":md-toggle").OnClick(func() {
							mdSource.Set(!mdSource.Peek())
						})
					})
				}).Style(s.Gap(2), s.Padding(0), s.NoShrink(true))
			}
		})

		if loading {
			ui.Box().Style(s.Grow(1), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text(locales.SettingsLoading()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		if errText != "" {
			ui.Box().Style(s.Padding(16)).Children(func() {
				ui.Text(errText).Style(s.FontSize(12.5), s.TextColor(theme.DangerSolid))
			})
			return
		}
		if binary {
			ui.Box().Style(s.Padding(16)).Children(func() {
				ui.Text(locales.WorkspaceDiffBinary()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		if tooLarge {
			ui.Box().Style(s.Padding(16)).Children(func() {
				ui.Text(locales.WorkspaceDiffTooLarge()).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		if mdPreview && mdSource != nil && !mdSource.Peek() {
			opts := markdown.Options{
				OnLink: func(dest string) {
					if act.OpenExternal != nil {
						act.OpenExternal(dest)
					}
				},
			}
			ui.ScrollView().Key(key + ":md-scroll").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(14, 18)).Children(func() {
					markdown.View(docBody(content), &opts)
				})
			})
			return
		}
		font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
		edTheme := extCodeEditorTheme(c.Theme())
		ed := cache.state(key, content, font, edTheme, c.Theme().Dark)
		editor.View(ed).Key(key + ":ed").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	})
}
