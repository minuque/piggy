package shared

import (
	"path/filepath"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type DocEditorCache struct {
	mu  sync.Mutex
	sig string
	ed  *editor.State
}

func (c *DocEditorCache) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ed = nil
	c.sig = ""
}

func (c *DocEditorCache) state(key, content string, font editor.Font, edTheme *editor.Theme, dark bool) *editor.State {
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
		LineHeight:      theme.CodeLineHeight,
		TabSize:         2,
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

func ViewDetailTitle(ts *theme.ThemeState, backLabel, backKey, title string, onBack func()) {
	ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
		back := ui.ButtonBase().Key(backKey).Label(backLabel).Style(
			s.Padding(theme.Space1, theme.Space2),
			s.Radius(theme.RadiusSM),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
			s.NoShrink(true),
		).OnClick(onBack)
		back.Children(func() {
			ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
				theme.StaticIconFor(back, "arrow-left", theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(theme.TextLG))
				ui.Text(backLabel).Style(theme.Text(theme.TextLG), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Text("/").Style(theme.Text(theme.TextXL), s.TextColor(s.Palette.TextMuted))
		kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextXL), s.FontWeight(600), s.MaxLines(1), s.MinWidth(0)))
	})
}

func DocStateChip(ts *theme.ThemeState, enabled bool) {
	label, fg, bg := locales.CommonDisabled(), s.Palette.TextMuted, s.Palette.SurfaceHover
	if enabled {
		label, fg, bg = locales.CommonEnabled(), s.Palette.Success, theme.SuccessSubtle
	}
	Chip(label, fg, bg, false, ts)
}

func DocInheritedChip(ts *theme.ThemeState) {
	Chip(locales.ExtInheritedBadge(), s.Palette.TextMuted, s.Palette.SurfaceHover, false, ts)
}

func ViewDocHeader(ts *theme.ThemeState, icon, title, description, path string, chips func()) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(0, theme.Space6, 0, 0), s.Gap(theme.Space3), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		HeroIconBox(icon)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
				kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextXL), s.FontWeight(600), s.SingleLine(true)))
				if chips != nil {
					chips()
				}
			})
			if strings.TrimSpace(description) != "" {
				ui.Text(description).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			}
			kit.CutTip(ui.Text(path).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
		})
	})
}

func ViewDocReader(ts *theme.ThemeState, act Actions, cache *DocEditorCache, key, fileLabel, content string, mdSource *ui.Signal[bool], loading bool, errText string, binary, tooLarge bool) {
	c := ui.Current()
	mdPreview := docIsMarkdown(fileLabel)
	ui.Box().Key(key+":box").Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Margin(0, theme.Space6, 0, 0),
		s.Radius(theme.RadiusLG),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(theme.ControlXL),
			s.Padding(0, theme.Space2, 0, theme.Space3),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(theme.BorderSubtle),
			s.NoShrink(true),
		).Children(func() {
			theme.FileIcon(fileLabel, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
			kit.CutTip(ui.Text(fileLabel).Style(
				s.Font(ts.MonoFont),
				theme.Text(theme.TextSM),
				s.TextColor(s.Palette.Text),
				s.MaxLines(1),
				s.MinWidth(0),
				s.Grow(1),
			))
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
				}).Style(s.Gap(theme.SpaceHalf), s.Padding(0), s.NoShrink(true))
			}
		})

		if loading {
			kit.Skeleton(kit.SkeletonCode)
			return
		}
		if errText != "" {
			if kit.ClassifyError(errText) == kit.ErrPermission {
				wf := theme.WireframeLocked
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyNoAccess,
					Wireframe:   &wf,
					Title:       locales.EmptyFileNoAccessTitle(fileLabel),
					Description: locales.EmptyFileNoAccessDesc(),
				})
				return
			}
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFailed,
				Icon:        "circle-alert",
				Title:       locales.EmptyFileReadFailedTitle(),
				Description: kit.FriendlyErrorDesc(errText, locales.EmptyFileReadFailedDesc()),
				Detail:      errText,
				DetailLabel: locales.EmptyDetails(),
			})
			return
		}
		if binary || tooLarge {
			title := locales.WorkspaceDiffBinary()
			if tooLarge {
				title = locales.WorkspaceDiffTooLarge()
			}
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Icon:        "file-code",
				Title:       title,
				Description: locales.EmptyFilePreviewUnsupportedDesc(),
			})
			return
		}
		if mdPreview && mdSource != nil && !mdSource.Peek() {
			opts := markdown.Options{
				CodeBlock: theme.MarkdownCodeBlock,
				Theme:     &markdown.Theme{Link: theme.Link},
			}
			ui.ScrollView().Key(key+":md-scroll").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4)).Children(func() {
					markdown.View(docBody(content), &opts)
				})
			})
			return
		}
		font := editor.Font{Family: ts.MonoFont(), Size: ts.CodeSize.Get()}
		edTheme := theme.CodeEditorTheme(c.Theme())
		ed := cache.state(key, content, font, edTheme, c.Theme().Dark)
		editor.View(ed).Key(key+":ed").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	})
}
