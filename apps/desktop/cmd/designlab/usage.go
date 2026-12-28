package main

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (c *labClient) ensureUsageSettingsLocked() *gateway.UsageSettingsView {
	if c.usageSettings == nil {
		updated := time.Now().Add(-3 * time.Hour).UnixMilli()
		c.usageSettings = &gateway.UsageSettingsView{
			Currency: "USD",
			CnyRate:  7.25,
			Models: map[string]gateway.UsageModelPriceOverride{
				"openai/gpt-5.2":     {Input: 3.5, Output: 14, CacheRead: 0.35},
				"local/ollama-embed": {Free: true},
			},
			BalanceConfigs:     map[string]gateway.UsageBalanceConfig{},
			ModelsDevUpdatedAt: &updated,
		}
	}
	if c.usageSettings.Models == nil {
		c.usageSettings.Models = map[string]gateway.UsageModelPriceOverride{}
	}
	if c.usageSettings.BalanceConfigs == nil {
		c.usageSettings.BalanceConfigs = map[string]gateway.UsageBalanceConfig{}
	}
	return c.usageSettings
}

func (c *labClient) ensureUsageQuotasLocked(refresh bool) gateway.UsageQuotasResponse {
	if c.world.blank {
		return gateway.UsageQuotasResponse{UpdatedAt: time.Now().UnixMilli(), Quotas: []gateway.UsageProviderQuota{}}
	}
	if c.usageQuotas == nil || refresh {
		now := time.Now()
		nowMs := now.UnixMilli()
		reset5h := now.Add(80 * time.Minute).UnixMilli()
		reset7d := now.Add(102 * time.Hour).UnixMilli()
		resetOpenAI := now.Add(24 * time.Minute).UnixMilli()
		c.usageQuotas = &gateway.UsageQuotasResponse{
			UpdatedAt: nowMs,
			Quotas: []gateway.UsageProviderQuota{
				{
					Provider:    "anthropic",
					Label:       "Anthropic",
					Kind:        "subscription",
					Refreshable: true,
					Status:      "ok",
					UpdatedAt:   nowMs,
					Windows: []gateway.UsageQuotaWindow{
						{
							ID:               "5h",
							Label:            "5h 窗口",
							UsedPercent:      88,
							RemainingPercent: 12,
							ResetsAt:         &reset5h,
							Source:           "api",
						},
						{
							ID:               "7d",
							Label:            "7d 窗口",
							UsedPercent:      42,
							RemainingPercent: 58,
							ResetsAt:         &reset7d,
							Source:           "api",
						},
					},
				},
				{
					Provider:    "openai",
					Label:       "OpenAI",
					Kind:        "subscription",
					Refreshable: true,
					Status:      "stale",
					UpdatedAt:   nowMs - 12*60*1000,
					Windows: []gateway.UsageQuotaWindow{
						{
							ID:               "5h",
							Label:            "5h 窗口",
							UsedPercent:      96,
							RemainingPercent: 4,
							ResetsAt:         &resetOpenAI,
							Source:           "api",
						},
					},
				},
				{
					Provider:    "deepseek",
					Label:       "DeepSeek",
					Kind:        "balance",
					Refreshable: true,
					Status:      "ok",
					UpdatedAt:   nowMs,
					Balance: &gateway.UsageBalanceView{
						Amount:    48.60,
						Currency:  "CNY",
						Display:   "¥48.60",
						UpdatedAt: nowMs,
					},
				},
				{
					Provider:    "google",
					Label:       "Google",
					Kind:        "subscription",
					Refreshable: true,
					Status:      "error",
					UpdatedAt:   nowMs,
					Error:       "未检测到可用配额凭据",
				},
			},
		}
	}
	return *c.usageQuotas
}

func (c *labClient) usageRoute(method, route, rawPath string, body any, out any) (bool, error) {
	switch route {
	case "/api/v1/platform/usage":
		if method != http.MethodGet {
			return true, nil
		}
		if c.world.failReads {
			return true, errLabSettings
		}
		return true, roundTrip(c.usageSummary(rawPath), out)
	case "/api/v1/platform/usage/quotas":
		if method != http.MethodGet {
			return true, nil
		}
		if c.world.failReads {
			return true, errLabSettings
		}
		u, _ := url.Parse(rawPath)
		refresh := u.Query().Get("refresh") == "1"
		provider := u.Query().Get("provider")
		quotas := c.ensureUsageQuotasLocked(refresh && provider == "")
		for i := range quotas.Quotas {
			if q := &quotas.Quotas[i]; refresh && q.Provider == provider && q.Status == "stale" {
				q.Status = "ok"
				q.UpdatedAt = time.Now().UnixMilli()
			}
		}
		return true, roundTrip(quotas, out)
	case "/api/v1/platform/usage/settings":
		settings := c.ensureUsageSettingsLocked()
		if method == http.MethodPatch {
			if patch, ok := body.(map[string]any); ok {
				if cur, ok := patch["currency"].(string); ok && (cur == "USD" || cur == "CNY") {
					settings.Currency = cur
				}
				if rate, ok := patch["cnyRate"].(float64); ok && rate > 0 {
					settings.CnyRate = rate
				}
				c.usageRev++
			}
		} else if c.world.failReads {
			return true, errLabSettings
		}
		if out == nil {
			return true, nil
		}
		return true, roundTrip(settings, out)
	case "/api/v1/platform/usage/pricing":
		if method != http.MethodPut {
			return true, nil
		}
		settings := c.ensureUsageSettingsLocked()
		var payload struct {
			ModelKey string                           `json:"modelKey"`
			Price    *gateway.UsageModelPriceOverride `json:"price"`
		}
		if err := roundTrip(body, &payload); err != nil {
			return true, err
		}
		if payload.ModelKey != "" {
			if payload.Price == nil {
				delete(settings.Models, payload.ModelKey)
			} else {
				settings.Models[payload.ModelKey] = *payload.Price
			}
			c.usageRev++
		}
		return true, nil
	case "/api/v1/platform/usage/pricing/refresh":
		if method != http.MethodPost {
			return true, nil
		}
		settings := c.ensureUsageSettingsLocked()
		now := time.Now().UnixMilli()
		settings.ModelsDevUpdatedAt = &now
		c.usageRev++
		return true, nil
	default:
		return false, nil
	}
}

func (c *labClient) usageSummary(rawPath string) gateway.UsageSummaryResponse {
	settings := c.ensureUsageSettingsLocked()
	u, _ := url.Parse(rawPath)
	q := u.Query()
	rangeKey := q.Get("range")
	if rangeKey == "" {
		rangeKey = "30d"
	}
	project := q.Get("project")
	provider := q.Get("provider")
	costMode := q.Get("costMode")
	if costMode == "" {
		costMode = "dual"
	}
	overrides := maps.Clone(settings.Models)
	resp := gateway.UsageSummaryResponse{
		Stamp:              fmt.Sprintf("designlab-v%d", c.usageRev+1),
		Range:              rangeKey,
		BucketUnit:         "day",
		CostMode:           costMode,
		Currency:           settings.Currency,
		CnyRate:            settings.CnyRate,
		PriceOverrides:     overrides,
		ModelsDevUpdatedAt: settings.ModelsDevUpdatedAt,
		Projects: []gateway.UsageFilterOption{
			{Value: labCwdMain, Label: "piggy"},
			{Value: labCwdOther, Label: "piggy-mygo"},
		},
		Providers: []gateway.UsageFilterOption{
			{Value: "anthropic", Label: "Anthropic"},
			{Value: "openai", Label: "OpenAI"},
			{Value: "local", Label: "Ollama"},
		},
	}
	if rangeKey == "today" {
		resp.BucketUnit = "hour"
	}
	if c.world.blank {
		return resp
	}

	scale := 1.0
	bucketCount := 14
	switch rangeKey {
	case "today":
		scale = 0.08
		bucketCount = 12
	case "7d":
		scale = 0.35
		bucketCount = 7
	case "90d":
		scale = 2.6
		bucketCount = 18
	case "all":
		scale = 4.2
		bucketCount = 20
	}
	if project == labCwdMain {
		scale *= 0.68
	} else if project == labCwdOther {
		scale *= 0.32
	}
	if provider == "anthropic" {
		scale *= 0.62
	} else if provider == "openai" {
		scale *= 0.31
	} else if provider == "local" {
		scale *= 0.07
	}

	scaledInt := func(v int) int {
		if v <= 0 {
			return 0
		}
		n := int(float64(v)*scale + 0.5)
		if n == 0 {
			return 1
		}
		return n
	}
	scaledI64 := func(v int64) int64 {
		if v <= 0 {
			return 0
		}
		return int64(float64(v)*scale + 0.5)
	}

	allModels := []gateway.UsageGroupRow{
		{
			Key: "anthropic:claude-opus-5-5", Label: "claude-opus-5-5", Sublabel: "Anthropic", Provider: "anthropic", CostSource: "actual",
			Requests: 148, Sessions: 19, ActiveSeconds: 8420,
			InputTokens: 420_000, OutputTokens: 185_000, CacheReadTokens: 2_840_000, CacheWriteTokens: 310_000, ReasoningTokens: 64_000,
			TotalTokens: 3_755_000, CacheKnownPromptTokens: 3_570_000, CacheKnownReadTokens: 2_840_000,
			BilledMicroUsd: 18_420_000, EquivMicroUsd: 0, MedianTps: intPtr(54),
		},
		{
			Key: "openai:gpt-5.2", Label: "gpt-5.2", Sublabel: "OpenAI", Provider: "openai", CostSource: "equiv",
			Requests: 112, Sessions: 14, ActiveSeconds: 5120,
			InputTokens: 310_000, OutputTokens: 140_000, CacheReadTokens: 1_260_000, CacheWriteTokens: 90_000, ReasoningTokens: 42_000,
			TotalTokens: 1_800_000, CacheKnownPromptTokens: 1_660_000, CacheKnownReadTokens: 1_260_000,
			BilledMicroUsd: 0, EquivMicroUsd: 9_650_000, MedianTps: intPtr(72),
		},
		{
			Key: "anthropic:claude-sonnet-5-5", Label: "claude-sonnet-5-5", Sublabel: "Anthropic", Provider: "anthropic", CostSource: "actual",
			Requests: 84, Sessions: 11, ActiveSeconds: 3200,
			InputTokens: 240_000, OutputTokens: 92_000, CacheReadTokens: 890_000, CacheWriteTokens: 80_000, ReasoningTokens: 12_000,
			TotalTokens: 1_302_000, CacheKnownPromptTokens: 1_210_000, CacheKnownReadTokens: 890_000,
			BilledMicroUsd: 4_180_000, EquivMicroUsd: 0, MedianTps: intPtr(88),
		},
		{
			Key: "local:qwen3-coder", Label: "qwen3-coder", Sublabel: "Ollama", Provider: "local", CostSource: "free",
			Requests: 36, Sessions: 6, ActiveSeconds: 1850,
			InputTokens: 180_000, OutputTokens: 46_000, CacheReadTokens: 240_000, CacheWriteTokens: 0,
			TotalTokens: 466_000, CacheKnownPromptTokens: 420_000, CacheKnownReadTokens: 240_000,
			BilledMicroUsd: 0, EquivMicroUsd: 0, MedianTps: intPtr(38),
		},
	}

	var models []gateway.UsageGroupRow
	for _, m := range allModels {
		if provider != "" && m.Provider != provider {
			continue
		}
		m.Requests = scaledInt(m.Requests)
		m.Sessions = scaledInt(m.Sessions)
		m.ActiveSeconds = scaledInt(m.ActiveSeconds)
		m.InputTokens = scaledI64(m.InputTokens)
		m.OutputTokens = scaledI64(m.OutputTokens)
		m.CacheReadTokens = scaledI64(m.CacheReadTokens)
		m.CacheWriteTokens = scaledI64(m.CacheWriteTokens)
		m.ReasoningTokens = scaledI64(m.ReasoningTokens)
		m.TotalTokens = scaledI64(m.TotalTokens)
		m.CacheKnownPromptTokens = scaledI64(m.CacheKnownPromptTokens)
		m.CacheKnownReadTokens = scaledI64(m.CacheKnownReadTokens)
		m.BilledMicroUsd = scaledI64(m.BilledMicroUsd)
		m.EquivMicroUsd = scaledI64(m.EquivMicroUsd)
		models = append(models, m)
	}
	resp.ByModel = models

	byProv := map[string]*gateway.UsageGroupRow{}
	for _, m := range models {
		g := byProv[m.Provider]
		if g == nil {
			g = &gateway.UsageGroupRow{Key: m.Provider, Label: m.Sublabel, Provider: m.Provider, CostSource: m.CostSource}
			byProv[m.Provider] = g
		}
		g.Requests += m.Requests
		g.Sessions += m.Sessions
		g.ActiveSeconds += m.ActiveSeconds
		g.InputTokens += m.InputTokens
		g.OutputTokens += m.OutputTokens
		g.CacheReadTokens += m.CacheReadTokens
		g.CacheWriteTokens += m.CacheWriteTokens
		g.ReasoningTokens += m.ReasoningTokens
		g.TotalTokens += m.TotalTokens
		g.CacheKnownPromptTokens += m.CacheKnownPromptTokens
		g.CacheKnownReadTokens += m.CacheKnownReadTokens
		g.BilledMicroUsd += m.BilledMicroUsd
		g.EquivMicroUsd += m.EquivMicroUsd
		g.MedianTps = m.MedianTps
	}
	for _, g := range byProv {
		resp.ByProvider = append(resp.ByProvider, *g)
	}
	slices.SortFunc(resp.ByProvider, func(a, b gateway.UsageGroupRow) int {
		if a.TotalTokens > b.TotalTokens {
			return -1
		}
		if a.TotalTokens < b.TotalTokens {
			return 1
		}
		return 0
	})

	totals := gateway.UsageTotals{
		ActiveDays: 18,
		StreakDays: 6,
		MedianTps:  intPtr(61),
		Failed:     2,
		Canceled:   3,
	}
	for _, m := range models {
		totals.Requests += m.Requests
		totals.Sessions += m.Sessions
		totals.ActiveSeconds += m.ActiveSeconds
		totals.InputTokens += m.InputTokens
		totals.OutputTokens += m.OutputTokens
		totals.CacheReadTokens += m.CacheReadTokens
		totals.CacheWriteTokens += m.CacheWriteTokens
		totals.ReasoningTokens += m.ReasoningTokens
		totals.TotalTokens += m.TotalTokens
		totals.CacheKnownPromptTokens += m.CacheKnownPromptTokens
		totals.CacheKnownReadTokens += m.CacheKnownReadTokens
		totals.BilledMicroUsd += m.BilledMicroUsd
		totals.EquivMicroUsd += m.EquivMicroUsd
	}
	totals.Answered = max(0, totals.Requests-totals.Failed-totals.Canceled)
	totals.Turns = max(1, totals.Requests/3)
	resp.Totals = totals

	if project == "" || project == labCwdMain {
		resp.ByProject = append(resp.ByProject, gateway.UsageGroupRow{
			Key: labCwdMain, Label: "piggy", Sublabel: labCwdMain, CostSource: "mixed",
			Requests: scaledInt(260), Sessions: scaledInt(32), ActiveSeconds: scaledInt(12400),
			InputTokens: scaledI64(780_000), OutputTokens: scaledI64(320_000),
			CacheReadTokens: scaledI64(3_580_000), CacheWriteTokens: scaledI64(320_000),
			TotalTokens:            scaledI64(5_000_000),
			CacheKnownPromptTokens: scaledI64(4_680_000), CacheKnownReadTokens: scaledI64(3_580_000),
			BilledMicroUsd: scaledI64(15_400_000), EquivMicroUsd: scaledI64(6_600_000),
		})
	}
	if project == "" || project == labCwdOther {
		resp.ByProject = append(resp.ByProject, gateway.UsageGroupRow{
			Key: labCwdOther, Label: "piggy-mygo", Sublabel: labCwdOther, CostSource: "mixed",
			Requests: scaledInt(120), Sessions: scaledInt(18), ActiveSeconds: scaledInt(6190),
			InputTokens: scaledI64(370_000), OutputTokens: scaledI64(143_000),
			CacheReadTokens: scaledI64(1_650_000), CacheWriteTokens: scaledI64(160_000),
			TotalTokens:            scaledI64(2_323_000),
			CacheKnownPromptTokens: scaledI64(2_180_000), CacheKnownReadTokens: scaledI64(1_650_000),
			BilledMicroUsd: scaledI64(7_200_000), EquivMicroUsd: scaledI64(3_050_000),
		})
	}

	now := time.Now()
	resp.Series = make([]gateway.UsageBucket, bucketCount)
	for i := 0; i < bucketCount; i++ {
		wave := 0.55 + 0.45*float64((i*7+3)%11)/10.0
		var key, label string
		if rangeKey == "today" {
			t := now.Add(-time.Duration(bucketCount-1-i) * time.Hour)
			key = t.Format("2006-01-02T15")
			label = t.Format("15:00")
		} else {
			t := now.AddDate(0, 0, -(bucketCount - 1 - i))
			key = t.Format("2006-01-02")
			label = t.Format("01/02")
		}
		baseIn := int64(float64(totals.InputTokens) / float64(bucketCount) * wave)
		baseOut := int64(float64(totals.OutputTokens) / float64(bucketCount) * wave)
		baseCR := int64(float64(totals.CacheReadTokens) / float64(bucketCount) * wave)
		baseCW := int64(float64(totals.CacheWriteTokens) / float64(bucketCount) * wave)
		baseBilled := int64(float64(totals.BilledMicroUsd) / float64(bucketCount) * wave)
		baseEquiv := int64(float64(totals.EquivMicroUsd) / float64(bucketCount) * wave)
		resp.Series[i] = gateway.UsageBucket{
			Key:              key,
			Label:            label,
			Requests:         max(1, int(float64(totals.Requests)/float64(bucketCount)*wave)),
			InputTokens:      baseIn,
			OutputTokens:     baseOut,
			CacheReadTokens:  baseCR,
			CacheWriteTokens: baseCW,
			BilledMicroUsd:   baseBilled,
			EquivMicroUsd:    baseEquiv,
		}
	}

	resp.Heatmap = make([]gateway.UsageHeatDay, 84)
	for i := 0; i < 84; i++ {
		t := now.AddDate(0, 0, -(83 - i))
		lv := (i*5 + i/7) % 5
		if i%13 == 0 {
			lv = 0
		}
		tok := int64(lv) * scaledI64(145_000)
		resp.Heatmap[i] = gateway.UsageHeatDay{
			Date:           t.Format("2006-01-02"),
			Tokens:         tok,
			Requests:       lv * scaledInt(4),
			BilledMicroUsd: int64(lv) * scaledI64(420_000),
			EquivMicroUsd:  int64(lv) * scaledI64(190_000),
			Level:          lv,
		}
	}

	resp.TopSessions = []gateway.UsageSessionRow{
		{
			SessionID: "s-rich", Title: "Markdown 与工具调用全集", ProjectCwd: labCwdMain, ProjectName: "piggy",
			PrimaryModel: "claude-opus-5-5", PrimaryProvider: "anthropic", CostSource: "actual",
			Turns: 18, Requests: 54, SubagentRequests: 6,
			InputTokens: 162_000, OutputTokens: 72_000, CacheReadTokens: 1_120_000, CacheWriteTokens: 120_000,
			TotalTokens: 1_474_000, BilledMicroUsd: 7_850_000, LastActivityAt: now.Add(-12 * time.Minute).UnixMilli(),
		},
		{
			SessionID: "s-long", Title: "长会话（160 条消息）", ProjectCwd: labCwdOther, ProjectName: "piggy-mygo",
			PrimaryModel: "gpt-5.2", PrimaryProvider: "openai", CostSource: "equiv",
			Turns: 34, Requests: 96, SubagentRequests: 11,
			InputTokens: 210_000, OutputTokens: 84_000, CacheReadTokens: 980_000, CacheWriteTokens: 64_000,
			TotalTokens: 1_338_000, EquivMicroUsd: 6_210_000, LastActivityAt: now.Add(-2 * time.Hour).UnixMilli(),
		},
		{
			SessionID: "s-ask", Title: "提问：已回答记录与等待回答浮板", ProjectCwd: labCwdMain, ProjectName: "piggy",
			PrimaryModel: "claude-sonnet-5-5", PrimaryProvider: "anthropic", CostSource: "actual",
			Turns: 9, Requests: 26,
			InputTokens: 78_000, OutputTokens: 29_000, CacheReadTokens: 320_000, CacheWriteTokens: 28_000,
			TotalTokens: 455_000, BilledMicroUsd: 1_640_000, LastActivityAt: now.Add(-5 * time.Hour).UnixMilli(),
		},
	}
	if project != "" {
		resp.TopSessions = slices.DeleteFunc(resp.TopSessions, func(r gateway.UsageSessionRow) bool {
			return r.ProjectCwd != project
		})
	}
	if provider != "" {
		resp.TopSessions = slices.DeleteFunc(resp.TopSessions, func(r gateway.UsageSessionRow) bool {
			return r.PrimaryProvider != provider
		})
	}
	if provider == "" || provider == "local" {
		if _, priced := settings.Models["local/qwen3-coder"]; !priced {
			resp.UnpricedModels = []string{"local/qwen3-coder"}
		}
	}
	return resp
}

func intPtr(v int) *int { return &v }
