package usage

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const defaultCnyRate = 7.25

var rangeKeys = []string{"today", "7d", "30d", "90d", "all"}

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

func normalizeCurrency(cur string) string {
	if strings.EqualFold(strings.TrimSpace(cur), "CNY") {
		return "CNY"
	}
	return "USD"
}

func normalizeCnyRate(rate float64) float64 {
	if rate <= 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
		return defaultCnyRate
	}
	return rate
}

func currencySymbol(cur string) string {
	switch strings.ToUpper(strings.TrimSpace(cur)) {
	case "CNY", "RMB":
		return "¥"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	default:
		return "$"
	}
}

func formatMicroUSD(micro int64) string {
	return formatMoney(micro, "USD", 1)
}

func formatMoney(micro int64, currency string, cnyRate float64) string {
	cur := normalizeCurrency(currency)
	sym := currencySymbol(cur)
	scaled := float64(micro)
	if cur == "CNY" {
		scaled *= normalizeCnyRate(cnyRate)
	}
	roundedMicro := int64(math.Round(scaled))
	if roundedMicro == 0 {
		return sym + "0.00"
	}
	neg := roundedMicro < 0
	if neg {
		roundedMicro = -roundedMicro
	}
	amount := float64(roundedMicro) / 1_000_000.0
	var body string
	switch {
	case amount < 0.01:
		body = fmt.Sprintf("%s%.4f", sym, amount)
	case amount < 1000:
		body = fmt.Sprintf("%s%.2f", sym, amount)
	default:
		cents := (roundedMicro + 5_000) / 10_000
		whole := cents / 100
		frac := cents % 100
		body = fmt.Sprintf("%s%s.%02d", sym, formatInt64Comma(whole), frac)
	}
	if neg {
		return "-" + body
	}
	return body
}

func formatBalance(b *gateway.UsageBalanceView) string {
	if b == nil {
		return "—"
	}
	if d := strings.TrimSpace(b.Display); d != "" {
		return d
	}
	cur := strings.ToUpper(strings.TrimSpace(b.Currency))
	if cur == "" {
		cur = "USD"
	}
	sym := currencySymbol(cur)
	amount := b.Amount
	neg := amount < 0
	if neg {
		amount = -amount
	}
	whole := int64(math.Floor(amount))
	frac := int64(math.Round((amount - float64(whole)) * 100))
	if frac >= 100 {
		whole++
		frac -= 100
	}
	var body string
	if whole >= 1000 {
		body = fmt.Sprintf("%s%s.%02d", sym, formatInt64Comma(whole), frac)
	} else {
		body = fmt.Sprintf("%s%d.%02d", sym, whole, frac)
	}
	if neg {
		return "-" + body
	}
	return body
}

func formatPriceRate(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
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
	return fmt.Sprintf("%dh %02dm", hrs, rem)
}

func formatResetCountdown(resetsAt *int64, nowMs int64) (string, bool) {
	if resetsAt == nil || *resetsAt <= 0 {
		return "", false
	}
	diffSec := (*resetsAt - nowMs) / 1000
	if diffSec <= 0 {
		return "", true
	}
	if diffSec < 60 {
		return "<1m", false
	}
	mins := diffSec / 60
	if mins < 60 {
		return fmt.Sprintf("%dm", mins), false
	}
	hrs := mins / 60
	remMins := mins % 60
	if hrs < 24 {
		if remMins == 0 {
			return fmt.Sprintf("%dh", hrs), false
		}
		return fmt.Sprintf("%dh %02dm", hrs, remMins), false
	}
	days := hrs / 24
	remHrs := hrs % 24
	if remHrs == 0 {
		return fmt.Sprintf("%dd", days), false
	}
	return fmt.Sprintf("%dd %02dh", days, remHrs), false
}

func formatResetLabel(resetsAt *int64, nowMs int64) string {
	dur, soon := formatResetCountdown(resetsAt, nowMs)
	if soon {
		return locales.UsageQuotaResetSoon()
	}
	if dur != "" {
		return locales.UsageQuotaResetIn(dur)
	}
	return ""
}

func formatUpdatedTime(tsMs *int64) string {
	if tsMs == nil || *tsMs <= 0 {
		return ""
	}
	return time.UnixMilli(*tsMs).Local().Format("01/02 15:04")
}

func quotaPercents(w gateway.UsageQuotaWindow) (used, rem float64) {
	if w.UsedPercent == 0 && w.RemainingPercent == 0 {
		return 0, 100
	}
	used = w.UsedPercent
	rem = w.RemainingPercent
	if used == 0 && rem > 0 {
		used = 100 - rem
	} else if rem == 0 && used > 0 {
		rem = 100 - used
	}
	used = min(max(used, 0), 100)
	rem = min(max(rem, 0), 100)
	return used, rem
}

func lowQuotaWarning(quotas *gateway.UsageQuotasResponse, provider string, nowMs int64) (string, bool) {
	if quotas == nil || strings.TrimSpace(provider) == "" {
		return "", false
	}
	wantFam := theme.VendorFamily(provider)
	wantRaw := strings.ToLower(strings.TrimSpace(provider))
	var bestWin *gateway.UsageQuotaWindow
	bestUsed := -1.0
	for i := range quotas.Quotas {
		q := &quotas.Quotas[i]
		fam := theme.VendorFamily(q.Provider)
		raw := strings.ToLower(strings.TrimSpace(q.Provider))
		if fam != wantFam && raw != wantRaw {
			continue
		}
		for j := range q.Windows {
			w := &q.Windows[j]
			used, rem := quotaPercents(*w)
			if used < 85 && rem > 15 {
				continue
			}
			if used > bestUsed {
				bestUsed = used
				bestWin = w
			}
		}
	}
	if bestWin == nil {
		return "", false
	}
	_, rem := quotaPercents(*bestWin)
	label := strings.TrimSpace(bestWin.Label)
	if label == "" {
		label = bestWin.ID
	}
	pctStr := fmt.Sprintf("%.0f%%", rem)
	dur, soon := formatResetCountdown(bestWin.ResetsAt, nowMs)
	if soon {
		return locales.UsageQuotaLowWarning(label, pctStr) + " · " + locales.UsageQuotaResetSoon(), true
	}
	if dur != "" {
		return locales.UsageQuotaLowWarningReset(label, pctStr, dur), true
	}
	return locales.UsageQuotaLowWarning(label, pctStr), true
}

func splitModelKey(modelKey string) (provider, model string) {
	p, m, ok := strings.Cut(strings.TrimSpace(modelKey), "/")
	if !ok {
		return "", modelKey
	}
	return p, m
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
	return bucketCostLabelIn(costMode, billed, equiv, "USD", 1)
}

func bucketCostLabelIn(costMode string, billed, equiv int64, currency string, cnyRate float64) string {
	primary, secondary := displayCost(costMode, billed, equiv)
	if secondary > 0 {
		if primary == 0 {
			return "≈ " + formatMoney(secondary, currency, cnyRate)
		}
		return formatMoney(primary, currency, cnyRate) + " + ≈ " + formatMoney(secondary, currency, cnyRate)
	}
	return formatMoney(primary, currency, cnyRate)
}

func sourceChip(source string) (label string, fg, bg s.Color, ok bool) {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "actual", "api", "billed":
		return locales.UsageSourceActual(), s.Palette.Success, theme.SuccessSubtle, true
	case "subscription_equiv", "equiv", "equivalent", "subscription", "sub":
		return locales.UsageSourceEquiv(), theme.Cyan, theme.CyanSubtle, true
	case "local_free", "free", "local":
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
