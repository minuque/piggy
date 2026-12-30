package usage

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestDataRefreshMidClickKeepsTheControlPressed(t *testing.T) {
	summary := func(stamp string) *gateway.UsageSummaryResponse {
		d := &gateway.UsageSummaryResponse{Stamp: stamp, Range: "30d"}
		d.Totals.Requests = 1
		return d
	}
	for name, probe := range map[string]struct {
		label string
		sig   func(*State) *ui.Signal[int]
	}{
		"明细分组":  {locales.UsageTabProjects(), func(st *State) *ui.Signal[int] { return st.BreakdownTab }},
		"趋势图形":  {locales.UsageChartBar(), func(st *State) *ui.Signal[int] { return st.ChartKind }},
		"活跃度范围": {locales.UsageHeatmapMonth(), func(st *State) *ui.Signal[int] { return st.HeatmapMode }},
	} {
		t.Run(name, func(t *testing.T) {
			st := NewState()
			st.Data.Set(summary("a"))
			tt := ui.NewTester(func() {
				ui.Column().Children(func() {
					viewBody(theme.NewThemeState(), st, &session.Hub{}, func(string) {})
				})
			}, 1200, 1600)
			tt.Frame()
			at, ok := tt.Find(probe.label)
			if !ok {
				t.Fatalf("找不到 %q：%v", probe.label, tt.Texts())
			}
			tt.PressButton(at.Center(), 0, 1)
			st.Data.Set(summary("b"))
			tt.Frame()
			tt.ReleaseButton(at.Center(), 0)
			tt.Frame()
			if got := probe.sig(st).Peek(); got != 1 {
				t.Fatalf("按住 %q 时数据刷新，这次点击丢了：选中 %d", probe.label, got)
			}
		})
	}
}
