package usage

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestFormatMicroUSD(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "$0.00"},
		{4200, "$0.0042"},
		{9999, "$0.0100"},
		{10000, "$0.01"},
		{1_234_567, "$1.23"},
		{128_450_000, "$128.45"},
		{1_234_560_000, "$1,234.56"},
		{-2_500_000, "-$2.50"},
	}
	for _, tc := range cases {
		if got := formatMicroUSD(tc.in); got != tc.want {
			t.Errorf("formatMicroUSD(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatTokens(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{-5, "0"},
		{0, "0"},
		{842, "842"},
		{1500, "1.5k"},
		{12000, "12k"},
		{1_500_000, "1.50M"},
		{2_340_000_000, "2.34B"},
	}
	for _, tc := range cases {
		if got := formatTokens(tc.in); got != tc.want {
			t.Errorf("formatTokens(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatCacheHit(t *testing.T) {
	cases := []struct {
		read, prompt int64
		want         string
	}{
		{0, 0, "—"},
		{100, 0, "—"},
		{0, 1000, "0.0%"},
		{755, 1000, "75.5%"},
		{1200, 1000, "100.0%"},
	}
	for _, tc := range cases {
		if got := formatCacheHit(tc.read, tc.prompt); got != tc.want {
			t.Errorf("formatCacheHit(%d, %d) = %q, want %q", tc.read, tc.prompt, got, tc.want)
		}
	}
}

func TestDisplayCost(t *testing.T) {
	if p, s := displayCost("dual", 100, 200); p != 100 || s != 200 {
		t.Fatalf("dual got (%d, %d)", p, s)
	}
	if p, s := displayCost("actual", 100, 200); p != 100 || s != 0 {
		t.Fatalf("actual got (%d, %d)", p, s)
	}
	if p, s := displayCost("calculate", 100, 200); p != 300 || s != 0 {
		t.Fatalf("calculate got (%d, %d)", p, s)
	}
}

func TestPadHeatmap(t *testing.T) {
	days := []gateway.UsageHeatDay{{Date: "2026-12-22", Level: 2}, {Date: "2026-12-23", Level: 4}}
	padded := padHeatmap(days, 12)
	if len(padded) != 84 {
		t.Fatalf("len = %d, want 84", len(padded))
	}
	if padded[82].Date != "2026-12-22" || padded[83].Date != "2026-12-23" {
		t.Fatalf("unexpected tail: %+v", padded[82:])
	}
	if padded[0].Date != "" {
		t.Fatalf("expected empty head, got %+v", padded[0])
	}
}

func TestUsageQueryURL(t *testing.T) {
	got := usageQueryURL("7d", "/tmp/my app", "anthropic", "actual")
	want := "/api/v1/platform/usage?costMode=actual&project=%2Ftmp%2Fmy+app&provider=anthropic&range=7d"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFormatMoneyCNY(t *testing.T) {
	cases := []struct {
		micro int64
		cur   string
		rate  float64
		want  string
	}{
		{0, "CNY", 7.25, "¥0.00"},
		{1_000_000, "CNY", 7.25, "¥7.25"},
		{1_230_000, "CNY", 7.25, "¥8.92"},
		{1_000_000, "cny", 0, "¥7.25"},
		{1_000_000, "USD", 7.25, "$1.00"},
		{200_000_000, "CNY", 7.25, "¥1,450.00"},
		{-1_000_000, "CNY", 7.25, "-¥7.25"},
		{500, "CNY", 7.25, "¥0.0036"},
	}
	for _, tc := range cases {
		if got := formatMoney(tc.micro, tc.cur, tc.rate); got != tc.want {
			t.Errorf("formatMoney(%d, %q, %v) = %q, want %q", tc.micro, tc.cur, tc.rate, got, tc.want)
		}
	}
}

func TestBucketCostLabelIn(t *testing.T) {
	if got := bucketCostLabelIn("dual", 1_000_000, 2_000_000, "CNY", 7.25); got != "¥7.25 + ≈ ¥14.50" {
		t.Fatalf("dual CNY got %q", got)
	}
	if got := bucketCostLabelIn("dual", 0, 2_000_000, "CNY", 7.25); got != "≈ ¥14.50" {
		t.Fatalf("equiv only CNY got %q", got)
	}
	if got := bucketCostLabelIn("actual", 1_000_000, 2_000_000, "CNY", 7.25); got != "¥7.25" {
		t.Fatalf("actual CNY got %q", got)
	}
}

func TestFormatBalance(t *testing.T) {
	if got := formatBalance(nil); got != "—" {
		t.Fatalf("nil got %q", got)
	}
	if got := formatBalance(&gateway.UsageBalanceView{Amount: 48.6, Currency: "CNY", Display: "¥48.60"}); got != "¥48.60" {
		t.Fatalf("display override got %q", got)
	}
	if got := formatBalance(&gateway.UsageBalanceView{Amount: 1234.5, Currency: "USD"}); got != "$1,234.50" {
		t.Fatalf("formatted USD got %q", got)
	}
	if got := formatBalance(&gateway.UsageBalanceView{Amount: 48.6, Currency: "CNY"}); got != "¥48.60" {
		t.Fatalf("formatted CNY got %q", got)
	}
}

func TestFormatResetCountdown(t *testing.T) {
	now := int64(1_700_000_000_000)
	mk := func(deltaSec int64) *int64 {
		v := now + deltaSec*1000
		return &v
	}
	if dur, soon := formatResetCountdown(nil, now); dur != "" || soon {
		t.Fatalf("nil got (%q, %v)", dur, soon)
	}
	if dur, soon := formatResetCountdown(mk(0), now); dur != "" || !soon {
		t.Fatalf("now got (%q, %v)", dur, soon)
	}
	if dur, soon := formatResetCountdown(mk(-30), now); dur != "" || !soon {
		t.Fatalf("past got (%q, %v)", dur, soon)
	}
	cases := []struct {
		sec  int64
		want string
	}{
		{30, "<1m"},
		{15 * 60, "15m"},
		{2 * 3600, "2h"},
		{80 * 60, "1h 20m"},
		{2 * 86400, "2d"},
		{2*86400 + 5*3600, "2d 05h"},
	}
	for _, tc := range cases {
		dur, soon := formatResetCountdown(mk(tc.sec), now)
		if soon || dur != tc.want {
			t.Errorf("formatResetCountdown(+%ds) = (%q, %v), want (%q, false)", tc.sec, dur, soon, tc.want)
		}
	}
}

func TestLowQuotaWarning(t *testing.T) {
	now := int64(1_700_000_000_000)
	reset := now + 80*60*1000
	if msg, ok := lowQuotaWarning(nil, "anthropic", now); ok || msg != "" {
		t.Fatalf("nil quotas got (%q, %v)", msg, ok)
	}
	resp := &gateway.UsageQuotasResponse{
		Quotas: []gateway.UsageProviderQuota{
			{
				Provider: "anthropic",
				Windows: []gateway.UsageQuotaWindow{
					{ID: "7d", Label: "7d", UsedPercent: 84, RemainingPercent: 16},
				},
			},
			{
				Provider: "openai",
				Windows: []gateway.UsageQuotaWindow{
					{ID: "5h", Label: "5h", UsedPercent: 85, RemainingPercent: 15, ResetsAt: &reset},
					{ID: "7d", Label: "7d", UsedPercent: 95, RemainingPercent: 5},
				},
			},
			{
				Provider: "zhipu",
				Windows: []gateway.UsageQuotaWindow{
					{ID: "5h", Label: "5h", UsedPercent: 0, RemainingPercent: 12},
				},
			},
			{
				Provider: "google",
				Windows: []gateway.UsageQuotaWindow{
					{ID: "5h", Label: "5h", UsedPercent: 0, RemainingPercent: 0},
				},
			},
		},
	}
	if _, ok := lowQuotaWarning(resp, "anthropic", now); ok {
		t.Fatalf("expected 84%% used not to warn")
	}
	if _, ok := lowQuotaWarning(resp, "google", now); ok {
		t.Fatalf("expected uninitialized 0/0 window not to warn")
	}
	msg, ok := lowQuotaWarning(resp, "openai", now)
	if !ok || msg == "" {
		t.Fatalf("expected openai warning, got (%q, %v)", msg, ok)
	}
	if got := msg; !containsAll(got, "7d", "5%") {
		t.Fatalf("expected highest used window (7d, 5%%), got %q", got)
	}
	if msgZ, okZ := lowQuotaWarning(resp, "zai", now); !okZ || !containsAll(msgZ, "5h", "12%") {
		t.Fatalf("expected vendor family alias match zai->zhipu, got (%q, %v)", msgZ, okZ)
	}
}

func TestParseRateInput(t *testing.T) {
	if v, ok := parseRateInput(""); !ok || v != 0 {
		t.Fatalf("empty got (%v, %v)", v, ok)
	}
	if v, ok := parseRateInput("3.75"); !ok || v != 3.75 {
		t.Fatalf("3.75 got (%v, %v)", v, ok)
	}
	if _, ok := parseRateInput("-1"); ok {
		t.Fatalf("negative should fail")
	}
	if _, ok := parseRateInput("abc"); ok {
		t.Fatalf("non-numeric should fail")
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		found := false
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
