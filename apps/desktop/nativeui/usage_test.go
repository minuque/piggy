package nativeui

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type usageClient struct {
	promptCaptureClient
	mu      sync.Mutex
	summary gateway.UsageSummaryResponse
	quotas  gateway.UsageQuotasResponse
	views   []gateway.UserUsageView
	paths   []string
}

func (c *usageClient) DoJSON(_ context.Context, _, path string, body, out any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.paths = append(c.paths, path)
	var resp any
	switch {
	case strings.HasPrefix(path, "/api/v1/platform/usage/quotas"):
		if strings.Contains(path, "provider=deepseek") {
			c.quotas.UpdatedAt++
			c.quotas.Quotas[0].Status = "ok"
			c.quotas.Quotas[0].UpdatedAt++
		}
		resp = c.quotas
	case strings.HasPrefix(path, "/api/v1/platform/usage?"):
		resp = c.summary
	case path == "/api/v1/platform/preferences":
		if view, ok := body.(map[string]any)["usageView"].(gateway.UserUsageView); ok {
			c.views = append(c.views, view)
		}
		return context.Canceled
	default:
		return nil
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

func (c *usageClient) seen(match string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, path := range c.paths {
		if strings.Contains(path, match) {
			n++
		}
	}
	return n
}

func newUsageWorkbench(t *testing.T, client *usageClient) (*Workbench, *ui.Tester) {
	t.Helper()
	wb, tt := newIdleWorkbench(t, nil)
	wb.hub.Client = client
	return wb, tt
}

func waitUsage(t *testing.T, tt *ui.Tester, what string, ok func() bool) {
	t.Helper()
	for range 100 {
		tt.Advance(20 * time.Millisecond)
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("等不到%s", what)
}

func TestUsageOpensWithoutAnyRecords(t *testing.T) {
	wb, tt := newUsageWorkbench(t, &usageClient{})
	wb.usage.OpenDialog()
	waitUsage(t, tt, "用量空状态", func() bool { return tt.HasText(locales.UsageEmptyTitle()) })
	if err := tt.Click(locales.UsagePricingTitle()); err != nil {
		t.Fatal(err)
	}
	waitUsage(t, tt, "定价空状态", func() bool { return tt.HasText(locales.UsagePricingEmpty()) })
}

func TestUsageViewPersistsAcrossRestarts(t *testing.T) {
	client := &usageClient{}
	wb, tt := newUsageWorkbench(t, client)
	saved := gateway.UserUsageView{
		Range: "7d", ChartKind: "bar", ChartMetric: "cost",
		HeatmapMode: "month", BreakdownTab: "sessions", QuotaMode: "left",
	}
	wb.usage.RestoreView(saved)
	tt.Advance(time.Second)
	if len(client.views) != 0 {
		t.Fatalf("恢复上次的选择不该再写回去：%+v", client.views)
	}
	if wb.usage.Range.Peek() != "7d" || wb.usage.ChartKind.Peek() != 1 || wb.usage.BreakdownTab.Peek() != 3 || !wb.usage.QuotaShowLeft.Peek() {
		t.Fatal("没有恢复上次的选择")
	}
	wb.usage.Range.Set("90d")
	want := saved
	want.Range = "90d"
	waitUsage(t, tt, "保存请求", func() bool { return client.seen("/preferences") == 1 })
	client.mu.Lock()
	defer client.mu.Unlock()
	if client.views[0] != want {
		t.Fatalf("saved = %+v，want %+v", client.views[0], want)
	}
	wb.usage.RestoreView(saved)
	if wb.usage.Range.Peek() != "90d" {
		t.Fatal("偏好的迟到回包不能盖掉刚改的选择")
	}
}

func TestUsageQuotaBadgeRefreshesOneProvider(t *testing.T) {
	at := time.Now().UnixMilli()
	client := &usageClient{
		summary: gateway.UsageSummaryResponse{Stamp: "1", Range: "30d", Totals: gateway.UsageTotals{Requests: 1}},
		quotas: gateway.UsageQuotasResponse{UpdatedAt: at, Quotas: []gateway.UsageProviderQuota{{
			Provider: "deepseek", Label: "DeepSeek", Status: "stale", UpdatedAt: at, Refreshable: true,
			Balance: &gateway.UsageBalanceView{Amount: 1.92, Currency: "CNY", Display: "¥1.92"},
		}}},
	}
	wb, tt := newUsageWorkbench(t, client)
	wb.usage.OpenDialog()
	waitUsage(t, tt, "待更新徽标", func() bool { return tt.HasText(locales.UsageQuotaStatusStale()) })
	if err := tt.Click(locales.CommonRefresh() + " DeepSeek"); err != nil {
		t.Fatal(err)
	}
	waitUsage(t, tt, "徽标消失", func() bool { return !tt.HasText(locales.UsageQuotaStatusStale()) })
	if got := client.seen("refresh=1&provider=deepseek"); got != 1 {
		t.Fatalf("单家刷新请求 = %d 次", got)
	}
}
