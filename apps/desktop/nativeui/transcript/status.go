package transcript

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (s *State) SyncStatus(hub *session.Hub) {
	s.LoadingSig.Set(hub.LoadingSession)
	s.ActiveID.Set(hub.ActiveSessionID)
	s.genuiAnswering.Set(hub.AnsweringGenui())
	failed := false
	errMsg := ""
	b := hub.PeekBucket(hub.ActiveSessionID)
	if b != nil && b.HistoryFailed && len(s.activePane.slots) == 0 {
		failed = true
		errMsg = b.HistoryError
	}
	s.OlderLoading.Set(b != nil && b.LoadingOlder)
	if b == nil || !b.LoadingOlder {
		s.activePane.keepRowID = ""
	}
	s.HistoryFailed.Set(failed)
	s.HistoryError.Set(errMsg)
	var act *gateway.SessionActivity
	if hub.Transcript != nil && hub.Transcript.Snapshot.Activity != nil {
		cp := *hub.Transcript.Snapshot.Activity
		act = &cp
	}
	s.Activity.Set(act)
	override := formatActivityText(act, 0, false)
	s.ActivityOverride.Set(override)
	extWorking := strings.TrimSpace(hub.ExtWorkingMessage)
	s.ExtWorking.Set(extWorking)
	awaiting := hub.AwaitingTurn()
	s.AwaitingTurn.Set(awaiting)
	switch {
	case override != "":
		s.ActivityLabel.Set(override)
	case extWorking != "":
		s.ActivityLabel.Set(extWorking)
	case awaiting:
		s.ActivityLabel.Set(locales.ActivityAwaiting())
	default:
		s.ActivityLabel.Set(locales.ActivityWorking())
	}
	s.ClockRunning.Set(hub.CurrentPhase() == "turn" || awaiting || act != nil || extWorking != "" || s.liveElapsed())
}

func (s *State) liveElapsed() bool {
	return slices.ContainsFunc(s.activePane.slots, func(sl *RowSlot) bool { return sl.live })
}

func activityEqual(a, b *gateway.SessionActivity) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func formatActivityText(act *gateway.SessionActivity, nowMs int64, withCountdown bool) string {
	if act == nil {
		return ""
	}
	switch act.Kind {
	case "compaction":
		if reason := strings.TrimSpace(act.Reason); reason != "" {
			return locales.ActivityCompactingReason(session.FirstLine(reason))
		}
		return locales.ActivityCompacting()
	case "retry":
		parts := []string{locales.ActivityRetrying()}
		if act.Attempt > 0 && act.MaxAttempts > 0 {
			parts = append(parts, locales.ActivityAttemptOf(act.Attempt, act.MaxAttempts))
		} else if act.Attempt > 0 {
			parts = append(parts, locales.ActivityAttempt(act.Attempt))
		}
		if summary := session.SummarizeModelError(act.ErrorMessage); summary != "" {
			parts = append(parts, summary)
		}
		if withCountdown && act.RetryAt > 0 && nowMs > 0 {
			if remMs := act.RetryAt - nowMs; remMs > 0 {
				sec := (remMs + 999) / 1000
				parts = append(parts, locales.ActivityRetryIn(int(sec)))
			}
		}
		return strings.Join(parts, " · ")
	}
	return ""
}

func (s *State) FormatActivityOverride(nowMs int64) string {
	return formatActivityText(s.Activity.Get(), nowMs, true)
}

func (s *State) IsRetrying() bool {
	act := s.Activity.Get()
	return act != nil && act.Kind == "retry"
}

func (s *State) ShowActivitySpinner() bool {
	return s.Activity.Get() != nil || s.ExtWorking.Get() != ""
}

func (s *State) FormatActivityLabel(nowMs int64) string {
	if ov := s.FormatActivityOverride(nowMs); ov != "" {
		return ov
	}
	if msg := s.ExtWorking.Get(); msg != "" {
		return msg
	}
	if s.AwaitingTurn.Get() {
		return locales.ActivityAwaiting()
	}
	return locales.ActivityWorking()
}

func formatElapsedSec(ms int64) string {
	if ms < 1000 {
		return "0s"
	}
	return session.FormatDurationShort(ms)
}

func activityElapsedStart(st *State, turnStart int64) int64 {
	if act := st.Activity.Get(); act != nil && act.Kind == "compaction" && act.StartedAt > 0 {
		return act.StartedAt
	}
	return turnStart
}

func turnClockText(st *State, slot *RowSlot) string {
	now := st.ClockSig.Get()
	label := st.FormatActivityLabel(now)
	if st.IsRetrying() {
		return label
	}
	if start := activityElapsedStart(st, slot.TurnStartAt.Get()); start > 0 {
		return label + " " + formatElapsedSec(max(int64(0), now-start))
	}
	return label
}

func viewTurnActivitySpinner(ts *theme.ThemeState, st *State) {
	ui.DynamicOn(st.IsRetrying, func(retrying bool) {
		color := theme.Cyan
		if retrying {
			color = style.Palette.Warning
		}
		kit.Spinner(theme.IconMD, color).Style(theme.InlineIcon(ts.ProcessSize))
	})
}

func viewTurnActivityContent(ts *theme.ThemeState, st *State, slot *RowSlot) {
	ui.Show(st.ShowActivitySpinner, func() {
		viewTurnActivitySpinner(ts, st)
	})
	kit.ShimmerRow(true, func() {
		ui.Text(func() string { return turnClockText(st, slot) }).Style(
			style.FontSize(ts.ProcessSize),
			style.SingleLine(true),
			style.MinWidth(0),
			style.FontFeatures("tnum"),
		)
	}, style.MinWidth(0))
}

func viewTurnStatusSlot(ts *theme.ThemeState, st *State, slot *RowSlot) {
	chatLane().Children(func() {
		ui.Row().Style(
			style.MaxWidth(ts.ChatWidthLength),
			style.Width(style.Fill),
			style.Gap(theme.Space2),
			style.Align(style.Center),
			style.TextColor(style.Palette.TextMuted),
		).Children(func() {
			viewTurnActivityContent(ts, st, slot)
		})
	})
}
