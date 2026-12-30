package archive

import (
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	rowMetaWidth    = 64
	rowProjectWidth = 180
	checkWidth      = 20
)

func viewArchive(st *State, hub *session.Hub, act shared.Actions) {
	ui.Show(func() bool { return len(st.entries.Get()) > 0 }, func() {
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Stretch)).Children(func() {
			viewRail(st)
			viewSessions(st, hub, act)
		})
	}, func() {
		kit.EmptyState(kit.EmptyStateSpec{
			Key:    "archive-empty",
			Size:   kit.EmptyPage,
			Kind:   kit.EmptyFirstUse,
			Figure: hairline.Drawer,
			Title:  locales.SidebarNoSettled(),
		})
	})
}

func viewRail(st *State) {
	shared.RailColumn("archive-rail", locales.SettingsTabProjects()).Children(func() {
		ui.ScrollView().Key("archive-rail-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceHalf)).Children(func() {
				ui.Dynamic(func() {
					list := st.entries.Get()
					viewRailRow(st, projectGroup{key: allProjects, name: locales.SettingsScopeAllProjects(), count: len(list)})
					for _, group := range groupProjects(list) {
						viewRailRow(st, group)
					}
				})
			})
		})
	})
}

func viewRailRow(st *State, group projectGroup) {
	active := func() bool { return st.project.Get() == group.key }
	row := ui.ButtonBase().Key("archive-project:"+group.key).Label(group.name).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2),
		s.Radius(theme.RadiusSM),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if active() {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
	).OnClick(func() { st.pickProject(group.key) })
	row.Children(func() {
		if group.key == allProjects {
			theme.Glyph("folders", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		} else {
			theme.ProjectIcon(shared.ProjectIconSpec(st.Host, group.dir), false, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
		}
		kit.CutTip(ui.Text(group.name).Style(theme.Text(theme.TextMD), s.Grow(1), s.MinWidth(0), s.MaxLines(1)))
		ui.Text(strconv.Itoa(group.count)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true))
	})
}

func viewSessions(st *State, hub *session.Hub, act shared.Actions) {
	rows := ui.NewMemoFunc(st.visible, slices.Equal[[]entry])
	ui.Effect(func() {
		list := rows.Get()
		ui.Untrack(func() bool {
			st.keepSelected(list)
			return true
		})
	})
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), shared.SplitPanePadding(), s.Gap(theme.Space3)).Children(func() {
		ui.Show(func() bool { return st.selected.Len() > 0 }, func() {
			viewSelectionBar(st, hub)
		}, func() {
			viewTools(st, rows.Get)
		})
		ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
			viewSelectAll(st, rows.Get)
			viewList(st, hub, act, rows)
		}, func() {
			kit.NoResults(kit.NoResultsSpec{
				Key:      "archive-no-match",
				Title:    locales.ArchiveNoMatch(),
				ClearKey: "archive-search-clear",
				OnClear:  func() { st.query.Set("") },
			})
		})
	})
}

func toolbarRow(children func()) {
	ui.Row().Style(s.Width(s.Fill), s.Height(theme.ControlLG), s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(children)
}

func viewTools(st *State, rows func() []entry) {
	toolbarRow(func() {
		kit.SearchField(st.query, locales.ArchiveSearch(), "archive-search").Style(s.Grow(1), s.MinWidth(0))
		labels := sortLabels()
		picked := ui.NewSignal(labels[st.sort.Peek()])
		ui.Watch(picked.Get, func(label, _ string) { st.sort.Set(sortOrder(slices.Index(labels, label))) })
		kit.Select(picked, labels).
			Key("archive-sort").Label(locales.ArchiveSort())
		ui.Show(func() bool { return len(olderThan(rows(), time.Now())) > 0 }, func() {
			kit.SecondaryButton(locales.ArchiveSelectOld()).Key("archive-select-old").OnClick(func() {
				st.selected.Replace(olderThan(rows(), time.Now())...)
			})
		})
	})
}

func viewSelectionBar(st *State, hub *session.Hub) {
	toolbarRow(func() {
		ui.Text(func() string {
			list := st.picked()
			return locales.ArchiveSelected(len(list), kit.FormatSize(bytesOf(list)))
		}).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.FontFeatures("tnum"))
		kit.GhostButton(locales.ArchiveClearSelection()).Key("archive-clear").OnClick(func() { st.selected.Clear() })
		ui.Spacer()
		kit.SecondaryButton(locales.SidebarRestoreShort()).Key("archive-restore").Disabled(st.deleting.Get).OnClick(func() {
			hub.RestoreSessions(idsOf(st.picked()))
		})
		kit.DangerButton(locales.CommonDelete()).Key("archive-delete").Disabled(func() bool { return st.deleting.Get() || len(deletable(st.picked())) == 0 }).OnClick(func() {
			st.requestDelete(hub, st.picked())
		})
	})
}

func viewSelectAll(st *State, rows func() []entry) {
	current := func() ui.CheckState {
		switch st.selected.Len() {
		case 0:
			return ui.CheckOff
		case len(rows()):
			return ui.CheckOn
		}
		return ui.CheckMixed
	}
	state := ui.NewSignal(ui.Untrack(current))
	ui.Watch(current, func(next, _ ui.CheckState) { state.Set(next) })
	ui.Watch(state.Get, func(next, _ ui.CheckState) {
		switch {
		case next == ui.Untrack(current):
		case next == ui.CheckOn:
			st.selected.Replace(idsOf(ui.Untrack(rows))...)
		case next == ui.CheckOff:
			st.selected.Clear()
		}
	})
	ui.Row().Style(s.Width(s.Fill), s.Padding(0, theme.Space2), s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(checkWidth), s.NoShrink(true)).Children(func() {
			ui.CheckboxState(state, "").Key("archive-select-all").Label(locales.ArchiveSelectAll())
		})
		ui.Row().Style(s.Width(0), s.Grow(2), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			columnTitle(locales.ArchiveColumnSession())
			ui.Text(func() string {
				list := rows()
				if len(list) == len(st.entries.Get()) {
					return ""
				}
				return locales.ArchiveSummary(len(list), kit.FormatSize(bytesOf(list)))
			}).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MinWidth(0), s.MaxLines(1))
		})
		ui.Show(func() bool { return st.project.Get() == allProjects }, func() {
			columnTitle(locales.ArchiveColumnProject()).Style(s.Width(0), s.Grow(1), s.MaxWidth(rowProjectWidth))
		})
		columnTitle(locales.ArchiveColumnArchived()).Style(s.Width(rowMetaWidth), s.NoShrink(true))
		columnTitle(locales.ArchiveColumnSize()).Style(s.Width(rowMetaWidth), s.NoShrink(true))
	})
}

func columnTitle(text string) ui.Element {
	return ui.Text(text).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
}

func viewList(st *State, hub *session.Hub, act shared.Actions, rows *ui.Memo[[]entry]) {
	open := func(e entry) {
		if act.OpenSession != nil {
			act.OpenSession(e.id)
		}
	}
	list := ui.List(rows, func(e entry) string { return e.id }, func(e entry, row ui.ListRow) {
		viewSessionRow(st, hub, act, e, row, open)
	}).
		SelectMany(st.selected).
		Toggles().
		OnActivate(open).
		RowHeight(theme.ControlXL).
		RowLabel(func(e entry) string { return e.title }).
		RowStyle(s.Of(s.Radius(theme.RadiusSM), s.Hover(s.Background(theme.HoverBg)))).
		SelectionColor(theme.SelectedBg).
		Label(locales.SettingsTabArchive())
	list.Key("archive-list")
	list.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(theme.SpaceHalf))
	ui.Watch(func() string {
		return strings.Join([]string{st.project.Get(), st.query.Get(), strconv.Itoa(int(st.sort.Get()))}, "\x00")
	}, func(_, _ string) {
		if len(rows.Peek()) > 0 {
			list.ScrollTo(0, s.Start)
		}
	})
}

func viewSessionRow(st *State, hub *session.Hub, act shared.Actions, e entry, row ui.ListRow, open func(entry)) {
	hovered := ui.NewSignal(false)
	checked := ui.NewSignal(ui.Untrack(row.Selected))
	ui.Watch(row.Selected, func(next, _ bool) { checked.Set(next) })
	line := ui.Row().Key("archive-row:"+e.id).Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(0, theme.Space2),
		s.Gap(theme.Space2),
		s.Align(s.Center),
	).OnHover(hovered.Set)
	preview := func() {
		if act.PreviewSession != nil {
			act.PreviewSession(e.id)
		}
	}
	line.ContextMenu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		kit.MenuItem(m, locales.ArchivePreview(), "eye", preview)
		kit.MenuItem(m, locales.PeerOpen(), "message-square", func() { open(e) })
		kit.MenuItem(m, locales.SidebarRestore(), "rotate-ccw", func() { hub.RestoreSessions([]string{e.id}) })
		m.Separator()
		kit.DangerItem(m, locales.SidebarDeleteSession(), "trash", func() { st.requestDelete(hub, []entry{e}) }).
			Disabled(e.running)
	})
	line.Children(func() {
		ui.Box().Style(s.Width(checkWidth), s.NoShrink(true)).IgnoreInput(true).Children(func() {
			ui.Checkbox(checked, "")
		})
		ui.Row().Style(s.Width(0), s.Grow(2), s.MinWidth(0), s.Align(s.Center)).Children(func() {
			title := ui.ButtonBase().Key("archive-preview:"+e.id).Label(e.title).Style(
				s.MinWidth(0),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
			).OnClick(preview)
			title.Children(func() {
				kit.CutTip(ui.Text(e.title).Style(theme.Text(theme.TextMD), s.MinWidth(0), s.MaxLines(1)))
				ui.Show(hovered.Get, func() {
					ui.Text(locales.ArchivePreview()).Style(theme.Text(theme.TextSM), s.TextColor(theme.AccentInk), s.NoShrink(true))
				})
			})
		})
		ui.Show(func() bool { return st.project.Get() == allProjects }, func() {
			kit.CutTip(ui.Text(e.projectName).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Width(0), s.Grow(1), s.MaxWidth(rowProjectWidth), s.MaxLines(1)))
		})
		ui.Show(func() bool { return hovered.Get() && st.selected.Len() == 0 }, func() {
			ui.Row().Style(s.Width(2*rowMetaWidth+theme.Space2), s.NoShrink(true), s.Gap(theme.Space1), s.Justify(s.End)).Children(func() {
				rowAction("archive-restore:"+e.id, "rotate-ccw", locales.SidebarRestoreShort(), s.Palette.Text, func() {
					hub.RestoreSessions([]string{e.id})
				})
				rowAction("archive-delete:"+e.id, "trash", locales.CommonDelete(), s.Palette.Danger, func() {
					st.requestDelete(hub, []entry{e})
				}).Disabled(e.running)
			})
		}, func() {
			rowMeta(archivedAge(e.archivedAt, time.Now()))
			size := ""
			if e.bytes > 0 {
				size = kit.FormatSize(e.bytes)
			}
			rowMeta(size)
		})
	})
}

func rowMeta(text string) {
	ui.Text(text).Style(
		s.Width(rowMetaWidth),
		s.NoShrink(true),
		theme.Text(theme.TextSM),
		s.TextColor(s.Palette.TextMuted),
		s.FontFeatures("tnum"),
		s.MaxLines(1),
	)
}

func rowAction(key, icon, label string, hover s.Color, onClick func()) ui.Element {
	btn := kit.SquareButton(label, theme.ControlMD).Key(key).Tooltip(label).OnClick(onClick)
	return btn.Children(func() { theme.ToneGlyphFor(btn, icon, theme.IconLG, hover) })
}

func ViewDeleteConfirm(st *State, hub *session.Hub, act shared.Actions) {
	kit.DangerConfirmWith(st.confirmOpen, func() string {
		return locales.ArchiveDeleteTitle(max(len(st.pending.Get()), 1))
	}, func() {
		ui.Dynamic(func() {
			list := st.pending.Get()
			if len(list) == 0 {
				return
			}
			if len(list) == 1 {
				ui.Text(list[0].title).Style(s.TextColor(s.Palette.TextMuted))
			}
			ui.Text(locales.ArchiveDeleteBody(kit.FormatSize(bytesOf(list)))).Style(s.TextColor(s.Palette.TextMuted))
			if running := st.running.Get(); running > 0 {
				ui.Text(locales.ArchiveDeleteSkipped(running)).Style(s.TextColor(s.Palette.TextMuted))
			}
			removal := st.removal.Get()
			if removal.Subagents > 0 {
				ui.Text(locales.DeleteSubagents(removal.Subagents)).Style(s.TextColor(s.Palette.TextMuted))
			}
			if removal.SideChats > 0 {
				ui.Text(locales.DeleteSideChats(removal.SideChats)).Style(s.TextColor(s.Palette.TextMuted))
			}
			if removal.Files > 0 {
				ui.Text(locales.ArchiveDeleteFiles(removal.Files)).Style(s.FontWeight(theme.WeightMedium))
				if act.OpenPath != nil && removal.Folder != "" {
					kit.SmallButton(kit.ButtonSecondary, locales.DeleteOpenFolder()).Key("archive-open-folder").
						Style(s.AlignSelf(s.Start)).
						OnClick(func() { act.OpenPath(removal.Folder) })
				}
			}
		})
	}, locales.CommonCancel(), nil, locales.CommonDelete(), func() { st.confirmDelete(hub, act) })
}
