package sidebar

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const projectItemPrefix = "proj:"

func (s *State) OpenSearch() {
	s.PalettePicking.Set(false)
	s.Palette.Chosen.Set("")
	s.Palette.Open.Set(true)
}

func (s *State) OpenProjectPicker(hub *session.Hub) {
	s.PalettePicking.Set(true)
	cwd := strings.TrimSpace(hub.ActiveCwd())
	if hub.ActiveNoProject() {
		cwd = ""
	}
	s.Palette.Chosen.Set(projectItemPrefix + cwd)
	s.Palette.Open.Set(true)
}

func ViewCommandPalette(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	textSize := func() float32 { return bodyFontSize(ts) }
	detailSize := func() float32 { return max(11.5, bodyFontSize(ts)-2) }
	picking := st.PalettePicking.Get
	sessions := ui.NewMemoFunc(func() []sessionEntry {
		if !st.Palette.Open.Get() || picking() {
			return nil
		}
		st.SessionsRev.Get()
		return sessionEntries(st, hub, detailSize)
	}, nil)

	kit.CommandPalette(st.Palette, kit.PaletteOptions{
		Label: func() string {
			if picking() {
				return locales.SidebarSearchProjects()
			}
			return locales.SearchDialogLabel()
		},
		Placeholder: func() string {
			if picking() {
				return locales.SidebarSearchProjects()
			}
			return locales.SearchPlaceholder()
		},
		Empty: func() string {
			q := strings.TrimSpace(st.Palette.Query.Get())
			if picking() {
				if q != "" {
					return locales.EmptyProjectNoMatchQuery(q)
				}
				return locales.ProjectsEmpty()
			}
			if q != "" {
				return locales.SearchNoMatchQuery(q)
			}
			return locales.SidebarEmpty()
		},
		EmptyDesc: func() string {
			if strings.TrimSpace(st.Palette.Query.Get()) != "" {
				return locales.EmptyPaletteHint()
			}
			return ""
		},
		TextSize: textSize,
		OnBack: func() {
			if st.PalettePicking.Peek() {
				st.PalettePicking.Set(false)
			}
		},
	}, func() []kit.PaletteItem {
		st.IconsRev.Get()
		q := st.Palette.Query.Get()
		if picking() {
			st.SessionsRev.Get()
			return projectPaletteItems(st, hub, act, q, textSize, detailSize)
		}
		return matchSessions(sessions.Get(), q)
	}, func(id string) {
		if cwd, ok := strings.CutPrefix(id, projectItemPrefix); ok {
			hub.OpenProjectDraft(cwd)
			return
		}
		st.OpenFromSearch(id, hub)
	})
}

type sessionEntry struct {
	item kit.PaletteItem
	text string
}

func matchSessions(entries []sessionEntry, query string) []kit.PaletteItem {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]kit.PaletteItem, 0, len(entries))
	for i := range entries {
		if strings.Contains(entries[i].text, q) {
			out = append(out, entries[i].item)
		}
	}
	return out
}

func sessionEntries(st *State, hub *session.Hub, detailSize func() float32) []sessionEntry {
	sessions := hub.AllSessions()
	out := make([]sessionEntry, 0, len(sessions))
	for _, sess := range sessions {
		_, archived := hub.Archives[sess.ID]
		project := session.ProjectName(sess.ProjectDir())
		item := kit.PaletteItem{
			ID:    sess.ID,
			Title: hub.SessionTitle(sess),
			Icon: func() {
				theme.StaticIcon("message-square", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextLG))
			},
			Detail: func() {
				projectIconView(st, hub, sess.ProjectDir(), nil, detailSize)
				kit.CutTip(ui.Text(project).Style(
					style.FontSize(detailSize),
					style.TextColor(style.Palette.TextMuted),
					style.SingleLine(true),
					style.MinWidth(0),
				))
				if archived {
					ui.Text(locales.SidebarSettled()).Style(
						theme.Text(theme.TextXS),
						style.TextColor(style.Palette.TextMuted),
						style.Padding(0, theme.Space1),
						style.Radius(theme.RadiusXS),
						style.Background(style.Palette.Border),
					)
				}
			},
			Trailing: func(ui.ListRow) {
				if !archived {
					if ic, col := kit.StateIcon(hub.SessionState(sess.ID)); ic != "" {
						theme.StaticIcon(ic, theme.IconMD, col).Style(theme.InlineIcon(detailSize))
					}
				}
				ui.Text(session.FormatAge(max(sess.UpdatedAt, sess.CreatedAt), time.Now())).Style(
					style.FontSize(detailSize),
					style.TextColor(style.Palette.TextMuted),
					style.FontFeatures("tnum"),
					style.MinWidth(28),
					style.TextAlign(style.End),
				)
			},
		}
		if sess.ParentSessionID != "" {
			item.Mark = func() {
				theme.Glyph("split", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextLG))
			}
		}
		out = append(out, sessionEntry{item: item, text: strings.ToLower(item.Title + "\x00" + project + "\x00" + sess.Cwd)})
	}
	return out
}

func projectPaletteItems(st *State, hub *session.Hub, act Actions, query string, textSize, detailSize func() float32) []kit.PaletteItem {
	q := strings.ToLower(strings.TrimSpace(query))
	projects := session.KnownProjects(hub, st.Workspaces)
	out := make([]kit.PaletteItem, 0, len(projects)+1)
	if name := session.ProjectName(""); strings.Contains(strings.ToLower(name), q) {
		out = append(out, kit.PaletteItem{
			ID:    projectItemPrefix,
			Title: name,
			Icon:  func() { projectIconView(st, hub, "", nil, textSize) },
		})
	}
	for _, proj := range projects {
		p := proj
		if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.Cwd), q) {
			continue
		}
		pinned := session.IsPinnedProject(hub.Prefs, p.Cwd)
		item := kit.PaletteItem{
			ID:    projectItemPrefix + p.Cwd,
			Title: p.Name,
			Icon: func() {
				projectIconView(st, hub, p.Cwd, nil, textSize)
			},
			Detail: func() {
				kit.MiddleText(p.Cwd, kit.PathTail(p.Cwd), func() style.Attr { return style.FontSize(detailSize()) }, style.TextColor(style.Palette.TextMuted))
			},
		}
		if act.TogglePinnedProject != nil {
			item.Trailing = func(row ui.ListRow) {
				hovered := ui.NewSignal(false)
				row.Element().OnHover(hovered.Set)
				ui.Show(func() bool { return pinned || hovered.Get() || row.Selected() }, func() {
					label := locales.SidebarPinProject(p.Name)
					col := style.Palette.TextMuted
					if pinned {
						label = locales.SidebarUnpinProject(p.Name)
						col = theme.AccentInk
					}
					btn := kit.SquareButton(label, theme.ControlMD).Key("palette-pin:" + p.Cwd).Style(style.Hover(style.Background(style.Palette.Border))).OnClick(func() {
						act.TogglePinnedProject(p.Cwd)
					})
					btn.Children(func() {
						theme.StaticIconFor(btn, "pin", theme.IconMD, col, style.Palette.Text)
					})
				})
			}
		}
		out = append(out, item)
	}
	return out
}
