package usage

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

var (
	chartKindKeys    = []string{"line", "bar"}
	chartMetricKeys  = []string{"tokens", "cost"}
	heatmapModeKeys  = []string{"week", "month"}
	breakdownTabKeys = []string{"models", "projects", "providers", "sessions"}
)

func (st *State) viewPrefs() gateway.UserUsageView {
	quotaMode := "used"
	if st.QuotaShowLeft.Get() {
		quotaMode = "left"
	}
	return gateway.UserUsageView{
		Range:        st.Range.Get(),
		ChartKind:    chartKindKeys[st.ChartKind.Get()],
		ChartMetric:  chartMetricKeys[st.ChartMetric.Get()],
		HeatmapMode:  heatmapModeKeys[st.HeatmapMode.Get()],
		BreakdownTab: breakdownTabKeys[st.BreakdownTab.Get()],
		QuotaMode:    quotaMode,
	}
}

func (st *State) RestoreView(v gateway.UserUsageView) {
	if st.viewRestored {
		return
	}
	if slices.Contains(rangeKeys, v.Range) {
		st.Range.Set(v.Range)
	}
	restoreIndex(st.ChartKind, chartKindKeys, v.ChartKind)
	restoreIndex(st.ChartMetric, chartMetricKeys, v.ChartMetric)
	restoreIndex(st.HeatmapMode, heatmapModeKeys, v.HeatmapMode)
	restoreIndex(st.BreakdownTab, breakdownTabKeys, v.BreakdownTab)
	st.QuotaShowLeft.Set(v.QuotaMode == "left")
	st.savedView = st.viewPrefs()
	st.viewRestored = true
}

func restoreIndex(sig *ui.Signal[int], keys []string, key string) {
	if idx := slices.Index(keys, key); idx >= 0 {
		sig.Set(idx)
	}
}

func (st *State) unsavedView(next gateway.UserUsageView) bool {
	if !st.viewRestored || next == st.savedView {
		return false
	}
	st.savedView = next
	return true
}

func (st *State) watchView(hub *session.Hub) {
	ui.Watch(st.viewPrefs, func(next, _ gateway.UserUsageView) {
		if hub != nil && st.unsavedView(next) {
			hub.PatchPreferences(map[string]any{"usageView": next}, nil)
		}
	})
}
