package app

import (
	"math"
	"slices"
	"strconv"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type piField struct {
	read  func(d gateway.PiSettingsPayload, project bool) string
	patch func(v string) (map[string]any, bool)
}

const (
	fieldProxy        = "proxy"
	fieldShellPath    = "shell-path"
	fieldShellPrefix  = "shell-prefix"
	fieldReserve      = "reserve"
	fieldIdleTimeout  = "idle-timeout"
	fieldMaxRetries   = "max-retries"
	fieldBudgetPrefix = "budget-"
	fieldInline       = "codemode-budget"
)

var piBudgetLevels = []string{"minimal", "low", "medium", "high"}

func nullableText(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func countPatch(v string, wrap func(any) map[string]any) (map[string]any, bool) {
	if v == "" {
		return wrap(nil), true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return nil, false
	}
	return wrap(n), true
}

func nested(group, key string) func(string) (map[string]any, bool) {
	return func(v string) (map[string]any, bool) {
		return countPatch(v, func(n any) map[string]any { return map[string]any{group: map[string]any{key: n}} })
	}
}

func textField(key string, value func(gateway.PiSettingsPayload) string) piField {
	return piField{
		read: func(d gateway.PiSettingsPayload, project bool) string {
			if project && !slices.Contains(d.Overridden, key) {
				return ""
			}
			return value(d)
		},
		patch: func(v string) (map[string]any, bool) { return map[string]any{key: nullableText(v)}, true },
	}
}

func idleSeconds(v any) string {
	ms, ok := v.(float64)
	if !ok {
		if v == "disabled" {
			return "0"
		}
		return ""
	}
	return strconv.FormatFloat(ms/1000, 'f', -1, 64)
}

func budgetValue(d gateway.PiSettingsPayload, level string) *int {
	switch level {
	case "minimal":
		return d.ThinkingBudgets.Minimal
	case "low":
		return d.ThinkingBudgets.Low
	case "medium":
		return d.ThinkingBudgets.Medium
	}
	return d.ThinkingBudgets.High
}

var piFields = func() map[string]piField {
	number := func(group, key string, value func(gateway.PiSettingsPayload) string) piField {
		return piField{
			read:  func(d gateway.PiSettingsPayload, _ bool) string { return value(d) },
			patch: nested(group, key),
		}
	}
	fields := map[string]piField{
		fieldProxy:       textField("httpProxy", func(d gateway.PiSettingsPayload) string { return d.HTTPProxy }),
		fieldShellPath:   textField("shellPath", func(d gateway.PiSettingsPayload) string { return d.ShellPath }),
		fieldShellPrefix: textField("shellCommandPrefix", func(d gateway.PiSettingsPayload) string { return d.ShellCommandPrefix }),
		fieldReserve: number("compaction", "reserveTokens", func(d gateway.PiSettingsPayload) string {
			return strconv.Itoa(d.Compaction.ReserveTokens)
		}),
		fieldMaxRetries: number("retry", "maxRetries", func(d gateway.PiSettingsPayload) string {
			return strconv.Itoa(d.Retry.MaxRetries)
		}),
		fieldInline: number("codemode", "inlineBudget", func(d gateway.PiSettingsPayload) string {
			return strconv.Itoa(d.Codemode.InlineBudget)
		}),
		fieldIdleTimeout: {
			read: func(d gateway.PiSettingsPayload, _ bool) string { return idleSeconds(d.HTTPIdleTimeoutMs) },
			patch: func(v string) (map[string]any, bool) {
				if v == "" {
					return map[string]any{"httpIdleTimeoutMs": nil}, true
				}
				secs, err := strconv.ParseFloat(v, 64)
				if err != nil || math.IsNaN(secs) || secs < 0 || secs > math.MaxInt32 {
					return nil, false
				}
				return map[string]any{"httpIdleTimeoutMs": int64(math.Round(secs * 1000))}, true
			},
		},
	}
	for _, level := range piBudgetLevels {
		fields[fieldBudgetPrefix+level] = number("thinkingBudgets", level, func(d gateway.PiSettingsPayload) string {
			if v := budgetValue(d, level); v != nil {
				return strconv.Itoa(*v)
			}
			return ""
		})
	}
	return fields
}()
