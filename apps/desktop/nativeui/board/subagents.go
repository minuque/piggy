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
	subagentRowHeight     float32 = 36
	subagentListMaxHeight float32 = 324
	subagentNameMaxWidth  float32 = 220
)

type SubagentBar struct {
	Rows         *ui.Signal[[]session.SubagentRow]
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

func newSubagentBar() *SubagentBar {
	return &SubagentBar{
		Rows:         ui.NewSignalFunc([]session.SubagentRow(nil), slices.Equal),
		Open:         ui.NewSignal(false),
		ArchivedOpen: ui.NewSignal(false),
	}
}

func (b *SubagentBar) Sync(hub *session.Hub) {
	rows := hub.ActiveSubagentRows()
	if b.owner != hub.ActiveSessionID || len(rows) == 0 {
		b.owner = hub.ActiveSessionID
		b.Open.Set(false)
		b.ArchivedOpen.Set(false)
	}
	b.Rows.Set(rows)
}

func (b *SubagentBar) Shown() bool {
	return len(b.Rows.Get()) > 0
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

func (it subagentItem) label() string {
	if it.Header {
		return subagentGroupLabel(it.Group)
	}
	parts := []string{it.Row.Name, subagentStateLabel(it.Row)}
	if it.Row.Error != "" {
		parts = append(parts, it.Row.Error)
	}
	return strings.Join(parts, " · ")
}

func sameSubagentItems(a, b []subagentItem) bool {
	return slices.EqualFunc(a, b, func(x, y subagentItem) bool {
		return x.Header == y.Header && x.Group == y.Group && x.Row == y.Row && slices.Equal(x.IDs, y.IDs)
	})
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

func subagentStateLabel(row session.SubagentRow) string {
	if row.Stopped {
		return locales.SubagentStopped()
	}
	return subagentGroupLabel(row.Group)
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
	ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space1, theme.Space2)).Children(func() {
		btn := ui.ButtonBase().Key("subagents-bar").
			Label(func() string { return subagentSummary(bar.Rows.Get()) }).
			Style(
				s.Width(s.Fill),
				s.Height(theme.ControlMD),
				s.Padding(0, theme.Space3),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Radius(theme.RadiusMD),
				s.Cursor(s.CursorPointer),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
			).
			OnClick(func() { bar.Open.Set(!bar.Open.Peek()) })
		btn.Children(func() {
			ui.DynamicOn(func() session.SubagentGroup {
				if rows := bar.Rows.Get(); len(rows) > 0 {
					return rows[0].Group
				}
				return session.SubagentDone
			}, func(group session.SubagentGroup) {
				icon, color := subagentGroupIcon(group)
				theme.StaticIcon(icon, 14, color)
			})
			ui.Text(func() string { return subagentSummary(bar.Rows.Get()) }).Style(
				theme.Text(theme.TextSM),
				s.FontWeight(500),
				s.SingleLine(true),
				s.Grow(1),
				s.MinWidth(0),
			)
			kit.DisclosureChevron(btn, bar.Open.Get, 14)
		})
		viewSubagentPanel(bar, hub, btn)
	})
}

func viewSubagentPanel(bar *SubagentBar, hub *session.Hub, anchor ui.Element) {
	ui.PopoverBase(anchor, bar.Open, func(panel ui.Element) {
		panel.Key("subagents-panel").Label(locales.Subagents()).Style(
			s.Width(s.Fill),
			s.Padding(theme.Space2),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideTop),
			s.Radius(theme.Radius2XL),
		)
		panel.Children(func() {
			items := ui.NewMemoFunc(func() []subagentItem {
				return subagentItems(bar.Rows.Get(), bar.ArchivedOpen.Get())
			}, sameSubagentItems)
			ui.List(items, subagentItem.key, func(it subagentItem, _ ui.ListRow) {
				if it.Header {
					viewSubagentGroup(bar, hub, it)
				} else {
					viewSubagentRow(bar, hub, it.Row)
				}
			}).
				RowHeight(subagentRowHeight).
				RowLabel(subagentItem.label).
				RowStyle(s.Of(
					s.Direction(s.Horizontal),
					s.Align(s.Center),
					s.Gap(theme.Space2),
					s.Padding(0, theme.Space2),
					s.Radius(theme.RadiusMD),
				)).
				Style(
					s.Width(s.Fill),
					s.Padding(0),
					s.Background(s.Transparent),
					s.BorderWidth(0),
					s.Height(func() float32 {
						return min(float32(len(items.Get()))*subagentRowHeight, subagentListMaxHeight)
					}),
				)
		})
	}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 8, MatchWidth: true})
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
		s.Padding(0, theme.Space1),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusSM),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(func() {
		bar.Open.Set(false)
		hub.SelectSession(row.ID)
	})
	open.Children(func() {
		icon, color := subagentGroupIcon(row.Group)
		theme.StaticIcon(icon, 14, color)
		kit.CutTip(ui.Text(row.Name).Style(
			theme.Text(theme.TextMD),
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
