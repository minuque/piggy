package board

import (
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	subagentRowHeight     float32 = theme.ControlXL
	subagentListMaxHeight float32 = theme.ControlXL*5 + theme.ControlXL/2
	subagentNameMaxWidth  float32 = 220
)

type SubagentBar struct {
	Rows         *ui.Signal[[]session.SubagentRow]
	Waiting      *ui.Signal[[]session.WorkItem]
	Running      *ui.Signal[[]session.WorkItem]
	Open         *ui.Signal[bool]
	ArchivedOpen *ui.Signal[bool]
	owner        string
}

type subagentItem struct {
	Header bool
	Group  session.SubagentGroup
	IDs    []string
	Row    session.SubagentRow
}

func sameWorkItems(a, b []session.WorkItem) bool {
	return slices.EqualFunc(a, b, func(x, y session.WorkItem) bool {
		return x.Key == y.Key && x.Kind == y.Kind && x.Title == y.Title &&
			x.Status == y.Status && x.Detail == y.Detail && x.CanStop == y.CanStop &&
			x.SessionID == y.SessionID && x.TerminalID == y.TerminalID &&
			x.ModelName == y.ModelName && x.Command == y.Command
	})
}

func newSubagentBar() *SubagentBar {
	return &SubagentBar{
		Rows:         ui.NewSignalFunc([]session.SubagentRow(nil), slices.Equal),
		Waiting:      ui.NewSignalFunc([]session.WorkItem(nil), sameWorkItems),
		Running:      ui.NewSignalFunc([]session.WorkItem(nil), sameWorkItems),
		Open:         ui.NewSignal(false),
		ArchivedOpen: ui.NewSignal(false),
	}
}

func (b *SubagentBar) Sync(hub *session.Hub) {
	rows := hub.ActiveSubagentRows()
	waiting, running := hub.ActiveBackgroundWork()
	if b.owner != hub.ActiveSessionID || (len(rows) == 0 && len(waiting) == 0 && len(running) == 0) {
		b.owner = hub.ActiveSessionID
		b.Open.Set(false)
		b.ArchivedOpen.Set(false)
	}
	b.Rows.Set(rows)
	b.Waiting.Set(waiting)
	b.Running.Set(running)
}

func (b *SubagentBar) Shown() bool {
	return len(b.Rows.Get()) > 0 || len(b.Waiting.Get()) > 0 || len(b.Running.Get()) > 0
}

func subagentIDs(rows []session.SubagentRow, group session.SubagentGroup) []string {
	var ids []string
	for _, row := range rows {
		if row.Group == group {
			ids = append(ids, row.ID)
		}
	}
	return ids
}

func subagentSummary(rows []session.SubagentRow) string {
	counts := map[session.SubagentGroup]int{}
	for _, row := range rows {
		counts[row.Group]++
	}
	if live := len(rows) - counts[session.SubagentArchived]; live == 1 {
		return rows[0].Name
	}
	parts := []string{locales.Subagents()}
	if n := counts[session.SubagentRunning]; n > 0 {
		parts = append(parts, locales.SubagentRunningCount(n))
	}
	if n := counts[session.SubagentFailed]; n > 0 {
		parts = append(parts, locales.SubagentFailedCount(n))
	}
	if n := counts[session.SubagentDone]; n > 0 {
		parts = append(parts, locales.SubagentDoneCount(n))
	}
	if len(parts) == 1 {
		parts = append(parts, locales.SubagentArchivedCount(counts[session.SubagentArchived]))
	}
	return strings.Join(parts, " · ")
}

func rowsInGroup(rows []session.SubagentRow, group session.SubagentGroup) []session.SubagentRow {
	var out []session.SubagentRow
	for _, row := range rows {
		if row.Group == group {
			out = append(out, row)
		}
	}
	return out
}

func subagentItems(rows []session.SubagentRow) []subagentItem {
	var items []subagentItem
	for _, group := range []session.SubagentGroup{session.SubagentFailed, session.SubagentRunning, session.SubagentDone} {
		ids := subagentIDs(rows, group)
		if len(ids) == 0 {
			continue
		}
		items = append(items, subagentItem{Header: true, Group: group, IDs: ids})
		for _, row := range rowsInGroup(rows, group) {
			items = append(items, subagentItem{Group: group, Row: row})
		}
	}
	return items
}

func (it subagentItem) key() string {
	if it.Header {
		return "group:" + strconv.Itoa(int(it.Group))
	}
	return it.Row.ID
}

func subagentGroupLabel(group session.SubagentGroup) string {
	switch group {
	case session.SubagentFailed:
		return locales.SubagentGroupFailed()
	case session.SubagentRunning:
		return locales.SubagentGroupRunning()
	case session.SubagentArchived:
		return locales.SubagentGroupArchived()
	default:
		return locales.SubagentGroupDone()
	}
}

func subagentGroupIcon(group session.SubagentGroup) (string, s.Color) {
	switch group {
	case session.SubagentFailed:
		return kit.StateIcon("error")
	case session.SubagentRunning:
		return kit.StateIcon("running")
	default:
		return "bot", s.Palette.TextMuted
	}
}

func ViewSubagents(ts *theme.ThemeState, bar *SubagentBar, hub *session.Hub) {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return len(bar.Waiting.Get()) > 0 }, func() {
			ui.Dynamic(func() {
				waiting := bar.Waiting.Get()
				for i, it := range waiting {
					if i > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.BorderSubtle))
					}
					viewWaitingWorkRow(hub, it)
				}
			})
		})

		ui.Show(func() bool { return len(bar.Running.Get()) > 0 || len(bar.Rows.Get()) > 0 }, func() {
			ui.Column().Key("subagents-card").Style(
				s.Width(s.Fill),
			).Children(func() {
				ui.Show(func() bool { return len(bar.Waiting.Get()) > 0 }, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.BorderSubtle))
				})
				ui.Row().Key("subagents-bar").Style(
					s.Width(s.Fill),
					s.MinHeight(theme.ControlXL),
					s.Padding(0, theme.Space3, 0, theme.Space4),
					s.Gap(theme.Space2),
					s.Align(s.Center),
				).Children(func() {
					ui.Dynamic(func() {
						running := bar.Running.Get()
						rows := bar.Rows.Get()
						if len(running) > 0 {
							theme.StaticIcon("circle-dashed", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
							ui.Text(locales.WorkBarRunning(len(running))).Style(
								theme.Text(theme.TextMD),
								styleStrongWeight(),
								s.TextColor(s.Palette.Text),
								s.NoShrink(true),
							)
							detail := latestWorkDetail(running)
							ui.Show(func() bool { return !bar.Open.Get() && detail != "" }, func() {
								kit.CutTip(ui.Text(detail).Style(
									theme.Text(theme.TextMD),
									s.TextColor(s.Palette.TextMuted),
									s.SingleLine(true),
									s.Grow(1),
									s.MinWidth(0),
								))
							}, func() {
								ui.Spacer()
							})
						} else {
							group := session.SubagentDone
							if len(rows) > 0 {
								group = rows[0].Group
							}
							icon, color := subagentGroupIcon(group)
							theme.StaticIcon(icon, theme.IconMD, color).Style(theme.TextIcon(theme.TextMD))
							ui.Text(subagentSummary(rows)).Style(
								theme.Text(theme.TextMD),
								styleStrongWeight(),
								s.TextColor(s.Palette.Text),
								s.SingleLine(true),
								s.Grow(1),
								s.MinWidth(0),
							)
						}
					})
					ui.ButtonBase().
						Key("subagents-details-toggle").
						Label(func() string {
							if bar.Open.Get() {
								return locales.WorkBarCollapse()
							}
							return locales.WorkBarDetails()
						}).
						Style(
							s.Padding(theme.SpaceHalf, theme.Space2),
							s.Radius(theme.RadiusXS),
							s.TextColor(s.Palette.TextMuted),
							s.Cursor(s.CursorPointer),
							s.NoShrink(true),
							s.Hover(s.TextColor(s.Palette.Text)),
						).
						OnClick(func() { bar.Open.Set(!bar.Open.Peek()) }).
						Children(func() {
							ui.Text(func() string {
								if bar.Open.Get() {
									return locales.WorkBarCollapse()
								}
								return locales.WorkBarDetails()
							}).Style(theme.Text(theme.TextSM))
						})
					stopLabel := func() string {
						if len(stoppableWork(bar.Running.Get())) > 1 {
							return locales.WorkBarStopAll()
						}
						return locales.WorkBarStop()
					}
					ui.Show(func() bool { return len(stoppableWork(bar.Running.Get())) > 0 }, func() {
						ui.ButtonBase().
							Key("work-bar-stop").
							Label(stopLabel).
							Style(
								s.Padding(theme.SpaceHalf, theme.Space2),
								s.Radius(theme.RadiusXS),
								s.TextColor(s.Palette.TextMuted),
								s.Cursor(s.CursorPointer),
								s.NoShrink(true),
								s.Hover(s.TextColor(s.Palette.Text)),
							).
							OnClick(func() {
								hub.RequestStop(hub.ActiveSessionID, stoppableWork(bar.Running.Peek())...)
							}).
							Children(func() {
								ui.Text(stopLabel).Style(theme.Text(theme.TextSM))
							})
					})
				})

				ui.Show(bar.Open.Get, func() {
					viewWorkPanelInline(bar, hub)
				})
			})
		})
	})
}

func styleStrongWeight() s.Attr {
	return s.FontWeight(theme.WeightMedium)
}

func viewWorkPanelInline(bar *SubagentBar, hub *session.Hub) {
	ui.Column().Style(s.Width(s.Fill), kit.CollapseMotion()).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.BorderSubtle))
		ui.ScrollView().Key("subagents-panel").Style(
			s.Width(s.Fill),
			s.MaxHeight(subagentListMaxHeight),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space1, 0)).Children(func() {
				ui.Dynamic(func() {
					for _, it := range bar.Running.Get() {
						if it.Kind != session.WorkSubagent {
							viewNonSubagentWorkRow(hub, it)
						}
					}
					for _, it := range subagentItems(bar.Rows.Get()) {
						if it.Header {
							viewSubagentGroup(hub, it)
						} else {
							viewSubagentRow(bar, hub, it.Row)
						}
					}
				})
				viewArchivedSubagents(bar, hub)
			})
		})
	})
}

func viewArchivedSubagents(bar *SubagentBar, hub *session.Hub) {
	rows := ui.NewMemoFunc(func() []session.SubagentRow {
		return rowsInGroup(bar.Rows.Get(), session.SubagentArchived)
	}, slices.Equal)
	ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
		tr := ui.ButtonBase().Key("subagents-archived").Label(subagentGroupLabel(session.SubagentArchived)).
			Style(subagentGroupLook(), s.Justify(s.Start), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.HoverBg))).
			OnClick(func() { bar.ArchivedOpen.Set(!bar.ArchivedOpen.Peek()) })
		tr.Children(func() {
			subagentGroupText(session.SubagentArchived, func() int { return len(rows.Get()) })
			kit.DisclosureChevron(tr, bar.ArchivedOpen.Get, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
		})
		ui.Show(bar.ArchivedOpen.Get, func() {
			ui.Column().Style(s.Width(s.Fill), kit.CollapseMotion()).Children(func() {
				ui.Dynamic(func() {
					for _, row := range rows.Get() {
						viewSubagentRow(bar, hub, row)
					}
				})
			})
		})
	})
}

func subagentGroupLook() s.Attr {
	return s.Of(
		s.Width(s.Fill),
		s.MinHeight(theme.ControlMD),
		s.Padding(0, theme.Space3, 0, theme.Space4),
		s.Gap(theme.Space2),
		s.Align(s.Center),
	)
}

func subagentGroupText(group session.SubagentGroup, count func() int) {
	ui.Text(subagentGroupLabel(group)).Style(
		theme.Text(theme.TextSM),
		s.FontWeight(theme.WeightSemibold),
		s.TextColor(s.Palette.TextMuted),
	)
	ui.Text(func() string { return strconv.Itoa(count()) }).Style(
		theme.Text(theme.TextSM),
		s.TextColor(s.Palette.TextMuted),
		s.FontFeatures("tnum"),
	)
}

func viewSubagentGroup(hub *session.Hub, it subagentItem) {
	ui.Row().Style(subagentGroupLook()).Children(func() {
		subagentGroupText(it.Group, func() int { return len(it.IDs) })
		if it.Group == session.SubagentDone {
			ui.Spacer()
			kit.SmallGhostButton(locales.SubagentArchiveAll()).Key("subagents-archive-all").
				OnClick(func() { hub.ArchiveSubagents(it.IDs) })
		}
	})
}

func viewSubagentRow(bar *SubagentBar, hub *session.Hub, row session.SubagentRow) {
	ui.Row().Group().Style(
		s.Width(s.Fill),
		s.MinHeight(subagentRowHeight),
		s.Padding(0, theme.Space3, 0, theme.Space4),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	).Children(func() { viewSubagentRowContent(bar, hub, row) })
}

func viewSubagentRowContent(bar *SubagentBar, hub *session.Hub, row session.SubagentRow) {
	var open ui.Element
	open = ui.ButtonBase().Key("subagent-row:"+row.ID).Label(row.Name).Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(theme.ControlMD),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Radius(theme.RadiusSM),
		s.Cursor(s.CursorPointer),
	).OnClick(func() {
		previewWork(hub, session.WorkItem{Kind: session.WorkSubagent, SessionID: row.ID, Title: row.Name, UpdatedAt: row.UpdatedAt}, open)
	})
	open.Children(func() {
		theme.StaticIcon("bot", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		kit.CutTip(ui.Text(row.Name).Style(
			theme.Text(theme.TextMD),
			s.FontWeight(theme.WeightMedium),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
			s.MaxWidth(subagentNameMaxWidth),
			s.NoShrink(true),
		))
		if row.Model != "" {
			ui.Text(row.Model).Style(
				theme.Text(theme.TextXS),
				s.TextColor(s.Palette.TextMuted),
				s.Padding(0, theme.Space1),
				s.Radius(theme.RadiusXS),
				s.Background(theme.HoverBg),
				s.SingleLine(true),
				s.NoShrink(true),
			)
		}
		detail, tone := row.Error, s.Palette.Danger
		if detail == "" {
			tone = s.Palette.TextMuted
			if row.Group == session.SubagentRunning {
				for _, it := range bar.Running.Get() {
					if it.Kind == session.WorkSubagent && it.SessionID == row.ID && it.Detail != "" {
						detail = it.Detail
						break
					}
				}
			} else if row.Stopped {
				detail = locales.SubagentStopped()
			}
		}
		kit.CutTip(ui.Text(session.FirstLine(detail)).Style(
			theme.Text(theme.TextSM),
			s.TextColor(tone),
			s.SingleLine(true),
			s.Grow(1),
			s.MinWidth(0),
		))
		if row.Group != session.SubagentRunning {
			ui.Text(session.FormatRelativeTime(row.UpdatedAt, time.Now())).Style(
				theme.Text(theme.TextSM),
				s.TextColor(s.Palette.TextMuted),
				s.NoShrink(true),
			)
		}
	})
	icon, color := subagentGroupIcon(row.Group)
	switch row.Group {
	case session.SubagentRunning:
		kit.StatusAction(icon, color, "square", locales.ComposerStop(), s.Palette.Danger).
			Key("subagent-stop:" + row.ID).
			OnClick(func() {
				hub.RequestStop(hub.ActiveSessionID, session.WorkItem{Kind: session.WorkSubagent, SessionID: row.ID, Title: row.Name})
			})
	case session.SubagentArchived:
		kit.SmallGhostButton(locales.SubagentRestore()).Key("subagent-restore:" + row.ID).
			OnClick(func() { hub.RestoreSubagents([]string{row.ID}) })
	default:
		kit.StatusAction(icon, color, "archive", locales.SubagentArchive(), s.Palette.Text).Key("subagent-archive:" + row.ID).
			OnClick(func() { hub.ArchiveSubagents([]string{row.ID}) })
	}
}
