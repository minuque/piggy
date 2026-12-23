package usage

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var rangeKeys = []string{"today", "7d", "30d", "90d", "all"}

var costModeKeys = []string{"dual", "actual", "calculate"}

func rangeIndex(key string) int {
	for i, k := range rangeKeys {
		if k == key {
			return i
		}
	}
	return 2
}

func rangeLabel(key string) string {
	switch key {
	case "today":
		return locales.UsageRangeToday()
	case "7d":
		return locales.UsageRange7d()
	case "30d":
		return locales.UsageRange30d()
	case "90d":
		return locales.UsageRange90d()
	case "all":
		return locales.UsageRangeAll()
	default:
		return key
	}
}

func costModeLabel(mode string) string {
	switch mode {
	case "actual":
		return locales.UsageCostModeActual()
	case "calculate":
		return locales.UsageCostModeCalculate()
	default:
		return locales.UsageCostModeDual()
	}
}

func costModeOptions() []string {
	out := make([]string, len(costModeKeys))
	for i, k := range costModeKeys {
		out[i] = costModeLabel(k)
	}
	return out
}

func costModeByLabel(label string) string {
	for _, k := range costModeKeys {
		if costModeLabel(k) == label {
			return k
		}
	}
	return "dual"
}

func usageQueryURL(rangeKey, project, provider, costMode string) string {
	q := url.Values{}
	if rangeKey == "" {
		rangeKey = "30d"
	}
	if costMode == "" {
		costMode = "dual"
	}
	q.Set("range", rangeKey)
	if project != "" {
		q.Set("project", project)
	}
	if provider != "" {
		q.Set("provider", provider)
	}
	q.Set("costMode", costMode)
	return "/api/v1/platform/usage?" + q.Encode()
}

func formatMicroUSD(micro int64) string {
	if micro == 0 {
		return "$0.00"
	}
	neg := micro < 0
	if neg {
		micro = -micro
	}
	dollars := float64(micro) / 1_000_000.0
	var body string
	switch {
	case dollars < 0.01:
		body = fmt.Sprintf("$%.4f", dollars)
	case dollars < 1000:
		body = fmt.Sprintf("$%.2f", dollars)
	default:
		cents := (micro + 5_000) / 10_000
		whole := cents / 100
		frac := cents % 100
		body = fmt.Sprintf("$%s.%02d", formatInt64Comma(whole), frac)
	}
	if neg {
		return "-" + body
	}
	return body
}

func formatInt64Comma(n int64) string {
	if n < 0 {
		return "-" + formatInt64Comma(-n)
	}
	raw := strconv.FormatInt(n, 10)
	if len(raw) <= 3 {
		return raw
	}
	var b strings.Builder
	lead := len(raw) % 3
	if lead == 0 {
		lead = 3
	}
	b.WriteString(raw[:lead])
	for i := lead; i < len(raw); i += 3 {
		b.WriteByte(',')
		b.WriteString(raw[i : i+3])
	}
	return b.String()
}

func formatCount(n int) string {
	return formatInt64Comma(int64(n))
}

func formatTokens(n int64) string {
	if n <= 0 {
		return "0"
	}
	trim := func(v string) string { return strings.TrimSuffix(v, ".0") }
	switch {
	case n < 1000:
		return strconv.FormatInt(n, 10)
	case n < 1_000_000:
		return trim(fmt.Sprintf("%.1f", float64(n)/1000)) + "k"
	case n < 1_000_000_000:
		return trim(fmt.Sprintf("%.2f", float64(n)/1_000_000)) + "M"
	default:
		return trim(fmt.Sprintf("%.2f", float64(n)/1_000_000_000)) + "B"
	}
}

func formatCacheHit(read, prompt int64) string {
	if prompt <= 0 {
		return "—"
	}
	if read <= 0 {
		return "0.0%"
	}
	pct := float64(read) / float64(prompt) * 100
	if pct > 100 {
		pct = 100
	}
	return fmt.Sprintf("%.1f%%", pct)
}

func formatDuration(seconds int) string {
	if seconds <= 0 {
		return "—"
	}
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	mins := seconds / 60
	if mins < 60 {
		return fmt.Sprintf("%dm", mins)
	}
	hrs := mins / 60
	rem := mins % 60
	if rem == 0 {
		return fmt.Sprintf("%dh", hrs)
	}
	return fmt.Sprintf("%dh %dm", hrs, rem)
}

func displayCost(costMode string, billed, equiv int64) (primary, secondary int64) {
	switch costMode {
	case "actual":
		return billed, 0
	case "calculate":
		return billed + equiv, 0
	default:
		return billed, equiv
	}
}

func bucketTotalTokens(b gateway.UsageBucket) int64 {
	return b.InputTokens + b.OutputTokens + b.CacheReadTokens + b.CacheWriteTokens
}

func bucketCostLabel(costMode string, billed, equiv int64) string {
	primary, secondary := displayCost(costMode, billed, equiv)
	if secondary > 0 {
		if primary == 0 {
			return "≈ " + formatMicroUSD(secondary)
		}
		return formatMicroUSD(primary) + " + ≈ " + formatMicroUSD(secondary)
	}
	return formatMicroUSD(primary)
}

func sourceChip(source string) (label string, fg, bg s.Color, ok bool) {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "actual", "api", "billed":
		return locales.UsageSourceActual(), s.Palette.Success, theme.SuccessSubtle, true
	case "equiv", "equivalent", "subscription", "sub":
		return locales.UsageSourceEquiv(), theme.Cyan, theme.CyanSubtle, true
	case "free", "local":
		return locales.UsageSourceFree(), s.Palette.TextMuted, theme.RaisedTrack, true
	case "unpriced":
		return locales.UsageSourceUnpriced(), s.Palette.Warning, theme.WarningSubtle, true
	case "mixed":
		return locales.UsageSourceMixed(), s.Palette.TextMuted, theme.RaisedTrack, true
	default:
		return "", s.Transparent, s.Transparent, false
	}
}

func padHeatmap(days []gateway.UsageHeatDay, weeks int) []gateway.UsageHeatDay {
	total := weeks * 7
	if total <= 0 {
		return nil
	}
	out := make([]gateway.UsageHeatDay, total)
	if len(days) >= total {
		copy(out, days[len(days)-total:])
		return out
	}
	offset := total - len(days)
	copy(out[offset:], days)
	return out
}

func heatLevelColor(level int) s.Color {
	switch {
	case level <= 0:
		return theme.ContextFree
	case level == 1:
		return s.Palette.Accent.Alpha(0.28)
	case level == 2:
		return s.Palette.Accent.Alpha(0.50)
	case level == 3:
		return s.Palette.Accent.Alpha(0.74)
	default:
		return s.Palette.Accent
	}
}
