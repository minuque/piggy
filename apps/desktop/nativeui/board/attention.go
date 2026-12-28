package board

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	attentionRowHeight     float32 = 48
	attentionListMaxHeight float32 = 384
	AttentionBarHeight     float32 = theme.Space2 + theme.ControlMD + theme.Space2
)

type AttentionBar struct {
	Rows        *ui.Signal[[]session.AttentionRow]
	Open        *ui.Signal[bool]
	Cleanup     *ui.Signal[session.AttentionRow]
	ConfirmOpen *ui.Signal[bool]
	confirmed   bool
}

func newAttentionBar() *AttentionBar {
	return &AttentionBar{
		Rows:        ui.NewSignalFunc([]session.AttentionRow(nil), slices.Equal),
		Open:        ui.NewSignal(false),
		Cleanup:     ui.NewSignal(session.AttentionRow{}),
		ConfirmOpen: ui.NewSignal(false),
	}
}

func (b *AttentionBar) Sync(hub *session.Hub) {
	rows := hub.AttentionRows()
	if !needsAttention(rows) {
		b.Open.Set(false)
	}
	b.Rows.Set(rows)
}

func needsAttention(rows []session.AttentionRow) bool {
	return len(rows) > 0 && rows[0].Group != session.AttentionRunning
}

func (b *AttentionBar) Shown() bool {
	return needsAttention(b.Rows.Get())
}

func attentionSummary(rows []session.AttentionRow) string {
	if len(rows) == 1 {
		return rows[0].Title + " · " + attentionStateLabel(rows[0])
	}
	counts := map[session.AttentionGroup]int{}
	for _, row := range rows {
		counts[row.Group]++
	}
	var parts []string
	for _, part := range []struct {
		group session.AttentionGroup
		text  func(int) string
	}{
		{session.AttentionWaiting, locales.DispatchWaitingCount},
		{session.AttentionFailed, locales.DispatchFailedCount},
		{session.AttentionDone, locales.DispatchDoneCount},
		{session.AttentionRunning, locales.DispatchRunningCount},
	} {
		if n := counts[part.group]; n > 0 {
			parts = append(parts, part.text(n))
		}
	}
	return strings.Join(parts, " · ")
}

func attentionStateLabel(row session.AttentionRow) string {
	switch {
	case row.Stopped:
		return locales.DispatchStopped()
	case row.Group == session.AttentionWaiting:
		return locales.DispatchWaiting()
	case row.Group == session.AttentionFailed:
		return locales.DispatchFailed()
	case row.Group == session.AttentionRunning:
		return locales.DispatchRunning()
	default:
		return locales.DispatchDone()
	}
}

func attentionRowLabel(row session.AttentionRow) string {
	label := row.Title + " · " + attentionStateLabel(row)
	if row.Workspace != "" {
		label += " · " + row.Workspace
	}
	if row.Added > 0 || row.Deleted > 0 {
		label += fmt.Sprintf(" · +%d -%d", row.Added, row.Deleted)
	}
	if row.Files > 0 {
		label += " · " + attentionFiles(row)
	}
	if needsCommit(row) {
		label += " · " + locales.DispatchUncommitted()
	}
	return label
}

func attentionFiles(row session.AttentionRow) string {
	if row.Untracked == row.Files {
		return locales.DispatchNewFiles(row.Files)
	}
	return locales.DispatchFiles(row.Files)
}

func needsCommit(row session.AttentionRow) bool {
	return row.Dirty && row.Group == session.AttentionDone
}

func attentionDetail(row session.AttentionRow) string {
	switch {
	case needsCommit(row):
		return locales.DispatchUncommitted()
	case row.Group == session.AttentionWaiting || row.Group == session.AttentionRunning || row.Detail == "":
		return attentionStateLabel(row)
	}
	return row.Detail
}

func dismissibleTasks(rows []session.AttentionRow) []string {
	var ids []string
	for _, row := range rows {
		if row.Dismissible() && !row.Unmerged && !row.Busy {
			ids = append(ids, row.TaskID)
		}
	}
	return ids
}

func attentionIcon(row session.AttentionRow) (string, s.Color) {
	switch row.Group {
	case session.AttentionWaiting:
		return kit.StateIcon("waiting")
	case session.AttentionFailed:
		return kit.StateIcon("error")
	case session.AttentionRunning:
		return kit.StateIcon("running")
	}
	if row.Stopped {
		return "square", s.Palette.TextMuted
	}
	return kit.StateIcon("unread")
}

func ViewAttention(ts *theme.ThemeState, bar *AttentionBar, hub *session.Hub, open func(sessionID string)) {
	ui.Column().Key("attention").Style(s.Width(s.Fill), s.Padding(theme.Space2, 0, 0, 0), s.NoShrink(true)).Children(func() {
		kit.DockNoticeSlot(ts, func() {
			btn := ui.ButtonBase().Key("attention-bar").
				Label(func() string { return attentionSummary(bar.Rows.Get()) }).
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
				OnClick(func() {
					if !bar.Open.Peek() {
						hub.RefreshDispatches()
					}
					bar.Open.Set(!bar.Open.Peek())
				})
			btn.Children(func() {
				ui.DynamicOn(func() session.AttentionRow {
					if rows := bar.Rows.Get(); len(rows) > 0 {
						return session.AttentionRow{Group: rows[0].Group, Stopped: rows[0].Stopped}
					}
					return session.AttentionRow{}
				}, func(row session.AttentionRow) {
					icon, color := attentionIcon(row)
					theme.StaticIcon(icon, theme.IconMD, color).Style(theme.TextIcon(theme.TextSM))
				})
				ui.Text(func() string { return attentionSummary(bar.Rows.Get()) }).Style(
					theme.Text(theme.TextSM),
					s.FontWeight(theme.WeightMedium),
					s.SingleLine(true),
					s.Grow(1),
					s.MinWidth(0),
					s.FontFeatures("tnum"),
				)
				kit.DisclosureChevron(btn, bar.Open.Get, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
			})
			viewAttentionPanel(ts, bar, hub, btn, open)
		})
	})
	kit.DangerConfirm(bar.ConfirmOpen,
		func() string { return locales.DispatchCleanupTitle(bar.Cleanup.Get().Title) },
		locales.DispatchCleanupMessage(),
		locales.CommonCancel(), nil,
		locales.DispatchCleanup(), func() {
			bar.confirmed = true
			hub.CleanupDispatch(bar.Cleanup.Peek(), true)
		},
	)
	c := ui.Current()
	ui.Watch(bar.ConfirmOpen.Get, func(open, was bool) {
		if was && !open {
			c.Post(bar.settleConfirm)
		}
	})
}

func (b *AttentionBar) settleConfirm() {
	if !b.confirmed && needsAttention(b.Rows.Peek()) {
		b.Open.Set(true)
	}
	b.confirmed = false
}

func viewAttentionPanel(ts *theme.ThemeState, bar *AttentionBar, hub *session.Hub, anchor ui.Element, open func(string)) {
	ui.PopoverBase(anchor, bar.Open, func(panel ui.Element) {
		panel.Key("attention-panel").Label(locales.DispatchInbox()).Style(
			s.Width(s.Fill),
			s.Padding(theme.PopoverInset),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
		)
		panel.Children(func() {
			ui.Show(func() bool { return len(dismissibleTasks(bar.Rows.Get())) > 1 }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Padding(0, theme.Space1, theme.Space1, theme.Space1)).Children(func() {
					kit.SmallGhostButton(locales.DispatchAckAll()).Key("attention-ack-all").
						OnClick(func() { hub.AckDispatches(dismissibleTasks(bar.Rows.Peek())...) })
				})
			})
			ui.List(bar.Rows, func(row session.AttentionRow) string { return row.TaskID }, func(row session.AttentionRow, _ ui.ListRow) {
				viewAttentionRow(ts, bar, hub, row, open)
			}).
				RowHeight(attentionRowHeight).
				RowLabel(attentionRowLabel).
				RowStyle(s.Of(
					kit.PopoverRow(),
					s.Direction(s.Horizontal),
					s.Gap(theme.Space1),
					s.Padding(0, theme.Space1),
				)).
				Style(
					s.Width(s.Fill),
					s.Padding(0),
					s.Background(s.Transparent),
					s.BorderWidth(0),
					s.Height(func() float32 {
						return min(float32(len(bar.Rows.Get()))*attentionRowHeight, attentionListMaxHeight)
					}),
				)
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4, MatchWidth: true})
}

func viewAttentionRow(ts *theme.ThemeState, bar *AttentionBar, hub *session.Hub, row session.AttentionRow, open func(string)) {
	show := func() {
		if row.SessionID == "" {
			return
		}
		bar.Open.Set(false)
		open(row.SessionID)
	}
	body := ui.ButtonBase().Key("attention-row:"+row.TaskID).Label(row.Title).Disabled(row.SessionID == "").Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(attentionRowHeight-theme.Space1),
		s.Padding(0, theme.Space2),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusSM),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(show)
	body.Children(func() {
		icon, color := attentionIcon(row)
		theme.StaticIcon(icon, theme.IconMD, color).Style(theme.TextIcon(theme.TextMD))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Start)).Children(func() {
			kit.CutTip(ui.Text(row.Title).Style(theme.Text(theme.TextMD), s.SingleLine(true), s.MaxWidth(s.Fill)))
			tone := s.Palette.TextMuted
			switch {
			case row.Group == session.AttentionFailed:
				tone = s.Palette.Danger
			case needsCommit(row):
				tone = s.Palette.Warning
			}
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
				if row.Workspace != "" {
					kit.CutTip(ui.Text(row.Workspace+" ·").Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MaxWidth(s.Percent(50)), s.NoShrink(true)))
				}
				kit.CutTip(ui.Text(attentionDetail(row)).Style(theme.Text(theme.TextSM), s.TextColor(tone), s.SingleLine(true), s.MinWidth(0)))
			})
		})
		if row.Files > 0 {
			viewAttentionDiff(ts, row)
		}
	})
	if row.Group == session.AttentionRunning {
		return
	}
	viewAttentionActions(bar, hub, row, show)
}

func viewAttentionDiff(ts *theme.ThemeState, row session.AttentionRow) {
	ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		kit.DiffPair(ts, func() int { return row.Added }, func() int { return row.Deleted })
		ui.Text(attentionFiles(row)).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.FontFeatures("tnum"))
	})
}

func viewAttentionActions(bar *AttentionBar, hub *session.Hub, row session.AttentionRow, show func()) {
	action := func(key, label string, run func()) {
		kit.SmallGhostButton(label).Key("attention-" + key + ":" + row.TaskID).Disabled(row.Busy).OnClick(run)
	}
	if row.SessionID != "" {
		label := locales.DispatchOpen()
		if row.Group == session.AttentionWaiting {
			label = locales.DispatchAnswer()
		}
		action("open", label, show)
	}
	if row.Group == session.AttentionWaiting {
		return
	}
	if needsCommit(row) && row.SessionID != "" {
		action("commit", locales.DispatchCommit(), func() { hub.CommitDispatch(row) })
	}
	if row.Mergeable && row.Group == session.AttentionDone {
		action("merge", locales.DispatchMerge(), func() { hub.MergeDispatch(row.TaskID, row.Title) })
	}
	if row.Worktree {
		action("cleanup", locales.DispatchCleanup(), func() {
			hub.PrepareCleanup(row.TaskID, func(row session.AttentionRow) {
				bar.Cleanup.Set(row)
				bar.Open.Set(false)
				bar.confirmed = false
				bar.ConfirmOpen.Set(true)
			})
		})
	}
	if row.Dismissible() {
		action("ack", locales.DispatchAck(), func() { hub.AckDispatches(row.TaskID) })
	}
}
