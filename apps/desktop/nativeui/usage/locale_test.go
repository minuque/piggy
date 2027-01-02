package usage

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestEnglishMonthAndTaskCountReadNaturally(t *testing.T) {
	en := locales.In("en")
	for _, tc := range []struct {
		got  string
		want string
	}{
		{en.UsageMonthShort("1"), "Jan"},
		{en.UsageMonthShort("10"), "Oct"},
		{en.UsageMonthShort("12"), "Dec"},
		{en.WorkBarRunning(1), "1 background task running"},
		{en.WorkBarRunning(3), "3 background tasks running"},
		{en.WorkBarStopConfirm(1), "Stop 1 background task?"},
		{en.WorkBarStopConfirm(3), "Stop 3 background tasks?"},
		{en.ComposerGitAhead(1), "Ahead 1 commit"},
		{en.ComposerGitAhead(2), "Ahead 2 commits"},
		{en.ComposerGitBehind(1), "Behind 1 commit"},
		{en.ComposerGitBehind(2), "Behind 2 commits"},
		{en.OnboardingScan(1, 1), "Found Pi · 1 provider · 1 session"},
		{en.OnboardingScan(2, 3), "Found Pi · 2 providers · 3 sessions"},
		{en.OnboardingScanWithVersion("1.2.3", 1, 2), "Found Pi 1.2.3 · 1 provider · 2 sessions"},
		{en.OnboardingSessionCount(1), "1 session"},
		{en.OnboardingSessionCount(4), "4 sessions"},
		{en.RetryRecovered(1), "Recovered after 1 retry"},
		{en.RetryRecovered(3), "Recovered after 3 retries"},
		{en.RetryFailed(1), "Still failing after 1 retry"},
		{en.RetryFailed(2), "Still failing after 2 retries"},
		{en.ProjectDeletePartialError(1), "Failed to delete 1 session. Please retry"},
		{en.ProjectDeletePartialError(2), "Failed to delete 2 sessions. Please retry"},
		{en.TurnSummaryItemCount(1), "1 item"},
		{en.TurnSummaryItemCount(5), "5 items"},
		{en.ProviderModelsTotal(1), "1 model"},
		{en.ProviderModelsTotal(4), "4 models"},
		{en.ProviderSaveModels(1), "Save 1 model"},
		{en.ProviderSaveModels(4), "Save 4 models"},
		{en.McpStatusConnected(1), "Connected · 1 tool"},
		{en.McpStatusConnected(8), "Connected · 8 tools"},
		{en.McpImportedCount(1), "Saved 1 MCP server"},
		{en.McpImportedCount(3), "Saved 3 MCP servers"},
		{en.ContextPreviewChars(1), "1 char"},
		{en.ContextPreviewChars(12), "12 chars"},
		{en.ContextCountFiles(1), "1 file"},
		{en.ContextCountFiles(3), "3 files"},
		{en.ContextCountItems(1), "1 item"},
		{en.ContextCountItems(3), "3 items"},
		{en.ContextCountTools(1), "1 tool"},
		{en.ContextCountTools(3), "3 tools"},
		{en.ContextCountMessages(1), "1 msg"},
		{en.ContextCountMessages(3), "3 msgs"},
		{en.ContextTurnsSteps(1, 1), "1 turn 1 step"},
		{en.ContextTurnsSteps(2, 5), "2 turns 5 steps"},
		{en.ContextTokensExact(1), "1 token"},
		{en.ContextTokensExact(1234), "1,234 tokens"},
		{en.UsageKpiSessions(1), "1 session"},
		{en.UsageKpiSessions(1234), "1,234 sessions"},
		{en.UsageHeatmapActiveDays(1), "1 active day"},
		{en.UsageHeatmapActiveDays(14), "14 active days"},
		{en.UsageRowTurns(1), "1 turn"},
		{en.UsageRowTurns(6), "6 turns"},
		{en.GenuiShowAllRows(1), "Show 1 row"},
		{en.GenuiShowAllRows(10), "Show all 10 rows"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
}
