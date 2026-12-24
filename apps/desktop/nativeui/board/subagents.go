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
			x.SessionID == y.SessionID && x.TerminalID == y.TerminalID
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

func subagentItems(rows []session.SubagentRow, archivedOpen bool) []subagentItem {
	var items []subagentItem
	for _, group := range []session.SubagentGroup{session.SubagentFailed, session.SubagentRunning, session.SubagentDone, session.SubagentArchived} {
		ids := subagentIDs(rows, group)
		if len(ids) == 0 {
			continue
		}
		items = append(items, subagentItem{Header: true, Group: group, IDs: ids})
		if group == session.SubagentArchived && !archivedOpen {
			continue
		}
		for _, row := range rows {
			if row.Group == group {
				items = append(items, subagentItem{Group: group, Row: row})
			}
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

func latestWorkDetail(running []session.WorkItem) string {
	for _, it := range running {
		if it.Detail != "" {
			return it.Detail
		}
	}
	if len(running) > 0 {
		return running[0].Title
	}
	return ""
}

func hasStoppableWork(running []session.WorkItem) bool {
	for _, it := range running {
		if it.CanStop {
			return true
		}
	}
	return false
}

func stopAllWork(hub *session.Hub, running []session.WorkItem) {
	for _, it := range running {
		if !it.CanStop {
			continue
		}
		switch it.Kind {
		case session.WorkSubagent:
			hub.StopSubagent(it.SessionID)
		case session.WorkTerminal:
			if hub.Hooks.StopTerminal != nil && it.TerminalID != "" {
				hub.Hooks.StopTerminal(hub.ActiveSessionID, it.TerminalID)
			}
		case session.WorkBashTask:
			if it.TaskID != "" {
				hub.StopTask(hub.ActiveSessionID, it.TaskID)
			}
		}
	}
}

func workBarIcon(it session.WorkItem) {
	switch {
	case it.Kind == session.WorkTerminal || it.Kind == session.WorkBashTask:
		theme.StaticIcon("square-terminal", 14, s.Palette.TextMuted)
	case it.Model != nil && (it.Model.Provider != "" || it.Model.ID != ""):
		theme.ModelLogo(it.Model.Provider, it.Model.ID, 14)
	case it.Kind == session.WorkDispatch:
		theme.StaticIcon("clipboard-check", 14, s.Palette.TextMuted)
	default:
		theme.StaticIcon("bot", 14, s.Palette.TextMuted)
	}
}

func ViewSubagents(ts *theme.ThemeState, bar *SubagentBar, hub *session.Hub) {
	kit.DockNoticeSlot(ts, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			ui.Show(func() bool { return len(bar.Waiting.Get()) > 0 }, func() {
				ui.Dynamic(func() {
					waiting := bar.Waiting.Get()
					if len(waiting) == 0 {
						return
					}
					first := waiting[0]
					ui.Row().Key("work-waiting-bar").Style(
						s.Width(s.Fill),
						s.MinHeight(theme.ControlXL),
						s.Padding(0, theme.Space3),
						s.Gap(theme.Space2),
						s.Align(s.Center),
						s.Radius(theme.RadiusXL),
						s.Background(theme.SurfaceCard),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
					).Children(func() {
						theme.StaticIcon("message-circle-question", 14, s.Palette.Warning)
						ui.Text(locales.TaskWaiting()).Style(
							theme.Text(theme.TextMD),
							styleStrongWeight(),
							s.TextColor(theme.TextStrong),
							s.NoShrink(true),
						)
						kit.CutTip(ui.Text(first.Title).Style(
							theme.Text(theme.TextMD),
							s.TextColor(s.Palette.TextMuted),
							s.SingleLine(true),
							s.Grow(1),
							s.MinWidth(0),
						))
						if first.SessionID != "" {
							ui.ButtonBase().
								Key("work-waiting-confirm").
								Label(locales.TaskGoConfirm()).
								Style(
									s.Padding(theme.SpaceHalf, theme.Space2),
									s.Radius(theme.RadiusSM),
									s.TextColor(s.Palette.TextMuted),
									s.Cursor(s.CursorPointer),
									s.NoShrink(true),
									s.Hover(s.TextColor(s.Palette.Text)),
								).
								OnClick(func() { hub.SelectSession(first.SessionID) }).
								Children(func() {
									ui.Text(locales.TaskGoConfirm()).Style(theme.Text(theme.TextSM))
								})
						}
					})
				})
			})

			ui.Show(func() bool { return len(bar.Running.Get()) > 0 || len(bar.Rows.Get()) > 0 }, func() {
				ui.Column().Key("subagents-card").Style(
					s.Width(s.Fill),
					s.Radius(theme.RadiusXL),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Overflow(s.Clip),
				).Children(func() {
					ui.Row().Key("subagents-bar").Style(
						s.Width(s.Fill),
						s.MinHeight(theme.ControlXL),
						s.Padding(0, theme.Space3),
						s.Gap(theme.Space2),
						s.Align(s.Center),
					).Children(func() {
						ui.Dynamic(func() {
							running := bar.Running.Get()
							rows := bar.Rows.Get()
							if len(running) > 0 {
								theme.StaticIcon("circle-dashed", 14, theme.Cyan)
								ui.Text(locales.WorkBarRunning(len(running))).Style(
									theme.Text(theme.TextMD),
									styleStrongWeight(),
									s.TextColor(theme.TextStrong),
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
								theme.StaticIcon(icon, 14, color)
								ui.Text(subagentSummary(rows)).Style(
									theme.Text(theme.TextMD),
									styleStrongWeight(),
									s.TextColor(theme.TextStrong),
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
								s.Padding(theme.SpaceHalf, theme.Space1),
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
						ui.Show(func() bool { return hasStoppableWork(bar.Running.Get()) }, func() {
							ui.ButtonBase().
								Key("work-bar-stop").
								Label(locales.WorkBarStopAll()).
								Style(
									s.Padding(theme.SpaceHalf, theme.Space1),
									s.Radius(theme.RadiusXS),
									s.TextColor(s.Palette.TextMuted),
									s.Cursor(s.CursorPointer),
									s.NoShrink(true),
									s.Hover(s.TextColor(s.Palette.Text)),
								).
								OnClick(func() { stopAllWork(hub, bar.Running.Peek()) }).
								Children(func() {
									ui.Text(locales.WorkBarStop()).Style(theme.Text(theme.TextSM))
								})
						})
					})

					ui.Show(bar.Open.Get, func() {
						viewWorkPanelInline(bar, hub)
					})
				})
			})
		})
	})
}

func styleStrongWeight() s.Attr {
	return s.FontWeight(500)
}

func viewWorkPanelInline(bar *SubagentBar, hub *session.Hub) {
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.BorderSubtle))
	ui.ScrollView().Key("subagents-panel").Style(
		s.Width(s.Fill),
		s.MaxHeight(subagentListMaxHeight),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space1, 0)).Children(func() {
			ui.Dynamic(func() {
				for _, it := range bar.Running.Get() {
					if it.Kind == session.WorkSubagent {
						continue
					}
					viewNonSubagentWorkRow(bar, hub, it)
				}
				items := subagentItems(bar.Rows.Get(), bar.ArchivedOpen.Get())
				for _, it := range items {
					if it.Header {
						ui.Row().Style(s.Width(s.Fill), s.MinHeight(theme.ControlMD), s.Padding(0, theme.Space3), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
							viewSubagentGroup(bar, hub, it)
						})
					} else {
						ui.Row().Group().Style(s.Width(s.Fill), s.MinHeight(subagentRowHeight), s.Padding(0, theme.Space3), s.Gap(theme.Space2), s.Align(s.Center), s.Hover(s.Background(theme.HoverBg))).Children(func() {
							viewSubagentRow(bar, hub, it.Row)
						})
					}
				}
			})
		})
	})
}

func viewNonSubagentWorkRow(bar *SubagentBar, hub *session.Hub, it session.WorkItem) {
	item := it
	ui.Row().Group().Style(
		s.Width(s.Fill),
		s.MinHeight(subagentRowHeight),
		s.Padding(0, theme.Space3),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	).Children(func() {
		btn := ui.ButtonBase().
			Key("work-row:"+item.Key).
			Label(item.Title).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(subagentRowHeight),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Cursor(s.CursorPointer),
			).
			OnClick(func() {
				if item.SessionID != "" {
					bar.Open.Set(false)
					hub.SelectSession(item.SessionID)
				}
			})
		btn.Children(func() {
			workBarIcon(item)
			ui.Text(item.Title).Style(
				theme.Text(theme.TextMD),
				s.FontWeight(500),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
				s.NoShrink(true),
			)
			if item.Kind == session.WorkDispatch {
				ui.Text(locales.TaskKindDispatch()).Style(
					theme.Text(theme.TextSM),
					s.TextColor(s.Palette.TextMuted),
					s.NoShrink(true),
				)
			}
			if item.Detail != "" {
				kit.CutTip(ui.Text(item.Detail).Style(
					theme.Text(theme.TextMD),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
					s.MinWidth(0),
				))
			}
		})
		if item.CanStop && item.Kind == session.WorkTerminal && hub.Hooks.StopTerminal != nil {
			theme.SmallIconButton("square", locales.ComposerStop()).
				Key("work-stop:"+item.Key).
				OnClick(func() {
					hub.Hooks.StopTerminal(hub.ActiveSessionID, item.TerminalID)
				})
		}
	})
}

func subagentGroupText(it subagentItem) {
	ui.Text(subagentGroupLabel(it.Group)).Style(
		theme.Text(theme.TextSM),
		s.FontWeight(600),
		s.TextColor(s.Palette.TextMuted),
	)
	ui.Text(strconv.Itoa(len(it.IDs))).Style(
		theme.Text(theme.TextSM),
		s.TextColor(s.Palette.TextMuted),
		s.FontFeatures("tnum"),
	)
}

func viewSubagentGroup(bar *SubagentBar, hub *session.Hub, it subagentItem) {
	if it.Group == session.SubagentArchived {
		tr := ui.ButtonBase().Key("subagents-archived").Label(subagentGroupLabel(it.Group)).Style(
			s.Grow(1),
			s.Height(theme.ControlMD),
			s.Padding(0, theme.Space1),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Radius(theme.RadiusSM),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() { bar.ArchivedOpen.Set(!bar.ArchivedOpen.Peek()) })
		tr.Children(func() {
			subagentGroupText(it)
			kit.DisclosureChevron(tr, bar.ArchivedOpen.Get, 14)
		})
		return
	}
	ui.Row().Style(s.Grow(1), s.Padding(0, theme.Space1), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		subagentGroupText(it)
	})
	if it.Group == session.SubagentDone {
		kit.SmallGhostButton(locales.SubagentArchiveAll()).Key("subagents-archive-all").
			OnClick(func() { hub.ArchiveSubagents(it.IDs) })
	}
}

func viewSubagentRow(bar *SubagentBar, hub *session.Hub, row session.SubagentRow) {
	open := ui.ButtonBase().Key("subagent-row:"+row.ID).Label(row.Name).Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(theme.ControlMD),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Radius(theme.RadiusSM),
		s.Cursor(s.CursorPointer),
	).OnClick(func() {
		bar.Open.Set(false)
		hub.SelectSession(row.ID)
	})
	open.Children(func() {
		icon, color := subagentGroupIcon(row.Group)
		theme.StaticIcon(icon, 14, color)
		kit.CutTip(ui.Text(row.Name).Style(
			theme.Text(theme.TextMD),
			s.FontWeight(500),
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
			if row.Stopped {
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
	switch row.Group {
	case session.SubagentRunning:
		theme.SmallIconButton("square", locales.ComposerStop()).
			Key("subagent-stop:" + row.ID).
			OnClick(func() { hub.StopSubagent(row.ID) })
	case session.SubagentArchived:
		kit.SmallGhostButton(locales.SubagentRestore()).Key("subagent-restore:" + row.ID).
			OnClick(func() { hub.RestoreSubagents([]string{row.ID}) })
	default:
		theme.SmallIconButton("archive", locales.SubagentArchive()).Key("subagent-archive:" + row.ID).
			OnClick(func() { hub.ArchiveSubagents([]string{row.ID}) })
	}
}
