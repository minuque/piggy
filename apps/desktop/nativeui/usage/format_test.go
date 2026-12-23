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
