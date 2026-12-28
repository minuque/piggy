package usage

import (
	"context"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const quotasCooldownMs = 60_000

type State struct {
	Open             *ui.Signal[bool]
	PricingOpen      *ui.Signal[bool]
	Range            *ui.Signal[string]
	Project          *ui.Signal[string]
	Provider         *ui.Signal[string]
	Currency         *ui.Signal[string]
	CnyRate          *ui.Signal[float64]
	ChartKind        *ui.Signal[int]
	ChartMetric      *ui.Signal[int]
	HeatmapMode      *ui.Signal[int]
	HeatmapMonth     *ui.Signal[string]
	BreakdownTab     *ui.Signal[int]
	TableQuery       *ui.Signal[string]
	Loading          *ui.Signal[bool]
	Error            *ui.Signal[string]
	Data             *ui.Signal[*gateway.UsageSummaryResponse]
	Quotas           *ui.Signal[*gateway.UsageQuotasResponse]
	QuotasLoading    *ui.Signal[bool]
	QuotaRefreshing  *ui.Signal[map[string]bool]
	QuotaShowLeft    *ui.Signal[bool]
	QuotaErrExpanded *ui.Signal[bool]
	PricingBusy      *ui.Signal[bool]
	PricingError     *ui.Signal[string]
	SelectedPriceKey *ui.Signal[string]
	SelectedBucket   *ui.Signal[int]
	HoveredHeat      *ui.Signal[int]
	reqSeq           int
	settingsSeq      int
	quotasSeq        int
	quotasInFlight   bool
	quotasForceRun   bool
	quotasFetchedAt  int64
	preloadTimer     *time.Timer
	viewRestored     bool
	savedView        gateway.UserUsageView
}

func NewState() *State {
	return &State{
		Open:             ui.NewSignal(false),
		PricingOpen:      ui.NewSignal(false),
		Range:            ui.NewSignal("30d"),
		Project:          ui.NewSignal(""),
		Provider:         ui.NewSignal(""),
		Currency:         ui.NewSignal("USD"),
		CnyRate:          ui.NewSignal(defaultCnyRate),
		ChartKind:        ui.NewSignal(0),
		ChartMetric:      ui.NewSignal(0),
		HeatmapMode:      ui.NewSignal(0),
		HeatmapMonth:     ui.NewSignal(""),
		BreakdownTab:     ui.NewSignal(0),
		TableQuery:       ui.NewSignal(""),
		Loading:          ui.NewSignal(false),
		Error:            ui.NewSignal(""),
		Data:             ui.NewSignal[*gateway.UsageSummaryResponse](nil),
		Quotas:           ui.NewSignal[*gateway.UsageQuotasResponse](nil),
		QuotasLoading:    ui.NewSignal(false),
		QuotaRefreshing:  ui.NewSignalFunc(map[string]bool{}, maps.Equal[map[string]bool]),
		QuotaShowLeft:    ui.NewSignal(false),
		QuotaErrExpanded: ui.NewSignal(false),
		PricingBusy:      ui.NewSignal(false),
		PricingError:     ui.NewSignal(""),
		SelectedPriceKey: ui.NewSignal(""),
		SelectedBucket:   ui.NewSignal(-1),
		HoveredHeat:      ui.NewSignal(-1),
	}
}

func (st *State) OpenDialog() {
	st.Open.Set(true)
}

func (st *State) CloseDialog() {
	st.PricingOpen.Set(false)
	st.Open.Set(false)
}

func (st *State) Toggle() {
	if st.Open.Peek() {
		st.CloseDialog()
		return
	}
	st.OpenDialog()
}

func (st *State) OpenPricingDialog(modelKey string) {
	if modelKey != "" {
		st.SelectedPriceKey.Set(modelKey)
	}
	st.PricingError.Set("")
	st.PricingOpen.Set(true)
}

func (st *State) HasActiveFilter() bool {
	return st.Project.Peek() != "" || st.Provider.Peek() != ""
}

func (st *State) LowQuotaWarning(provider string) (string, bool) {
	return lowQuotaWarning(st.Quotas.Get(), provider, time.Now().UnixMilli())
}

func (st *State) Load(hub *session.Hub) {
	if hub == nil || hub.Client == nil {
		st.Loading.Set(false)
		st.Error.Set("no gateway connection")
		return
	}
	st.reqSeq++
	seq := st.reqSeq
	settingsAtStart := st.settingsSeq
	rangeKey := st.Range.Peek()
	project := st.Project.Peek()
	provider := st.Provider.Peek()
	client := hub.Client
	path := usageQueryURL(rangeKey, project, provider, "dual")
	st.Loading.Set(true)
	st.Error.Set("")
	st.SelectedBucket.Set(-1)
	st.HoveredHeat.Set(-1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var resp gateway.UsageSummaryResponse
		err := client.DoJSON(ctx, http.MethodGet, path, nil, &resp)
		hub.RunUI(func() {
			if seq != st.reqSeq {
				return
			}
			if err != nil {
				st.Error.Set(err.Error())
				st.Loading.Set(false)
				return
			}
			st.Error.Set("")
			if st.settingsSeq == settingsAtStart {
				if resp.Currency != "" {
					st.Currency.Set(normalizeCurrency(resp.Currency))
				}
				if resp.CnyRate > 0 {
					st.CnyRate.Set(resp.CnyRate)
				}
			}
			st.Data.Set(&resp)
			st.Loading.Set(false)
		})
	}()
}

func (st *State) SchedulePreloadQuotas(hub *session.Hub, delay time.Duration) {
	if hub == nil || hub.Client == nil || st.quotasInFlight || st.preloadTimer != nil {
		return
	}
	if st.quotasFetchedAt > 0 && time.Now().UnixMilli()-st.quotasFetchedAt < quotasCooldownMs {
		return
	}
	st.preloadTimer = time.AfterFunc(delay, func() {
		hub.RunUI(func() {
			st.preloadTimer = nil
			st.LoadQuotas(hub, false)
		})
	})
}

func (st *State) LoadQuotas(hub *session.Hub, force bool) {
	if hub == nil || hub.Client == nil {
		return
	}
	if st.preloadTimer != nil {
		st.preloadTimer.Stop()
		st.preloadTimer = nil
	}
	now := time.Now().UnixMilli()
	if !force {
		if st.quotasInFlight {
			return
		}
		if st.quotasFetchedAt > 0 && now-st.quotasFetchedAt < quotasCooldownMs {
			return
		}
	}
	st.quotasSeq++
	seq := st.quotasSeq
	st.quotasInFlight = true
	st.quotasForceRun = force
	if force || st.Open.Peek() {
		st.QuotasLoading.Set(true)
	}
	path := "/api/v1/platform/usage/quotas"
	if force {
		path += "?refresh=1"
	}
	client := hub.Client
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var resp gateway.UsageQuotasResponse
		err := client.DoJSON(ctx, http.MethodGet, path, nil, &resp)
		hub.RunUI(func() {
			if seq != st.quotasSeq {
				return
			}
			st.quotasInFlight = false
			st.quotasForceRun = false
			if st.QuotasLoading.Peek() {
				st.QuotasLoading.Set(false)
			}
			if err != nil {
				return
			}
			st.quotasFetchedAt = time.Now().UnixMilli()
			st.Quotas.Set(&resp)
		})
	}()
}

func (st *State) RefreshQuota(hub *session.Hub, provider, title string) {
	if hub == nil || hub.Client == nil || st.QuotaRefreshing.Peek()[provider] {
		return
	}
	st.setQuotaRefreshing(provider, true)
	before := st.Quotas.Peek()
	client := hub.Client
	path := "/api/v1/platform/usage/quotas?refresh=1&provider=" + url.QueryEscape(provider)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var resp gateway.UsageQuotasResponse
		err := client.DoJSON(ctx, http.MethodGet, path, nil, &resp)
		hub.RunUI(func() {
			st.setQuotaRefreshing(provider, false)
			if err != nil {
				hub.Notify("error", title+" · "+err.Error())
				return
			}
			if cur := st.Quotas.Peek(); cur == nil || resp.UpdatedAt >= cur.UpdatedAt {
				st.Quotas.Set(&resp)
			}
			if reason, failed := quotaRefreshFailure(before, &resp, provider); failed {
				hub.Notify("error", strings.TrimSuffix(title+" · "+locales.UsageQuotaStatusError()+" · "+reason, " · "))
			}
		})
	}()
}

func (st *State) setQuotaRefreshing(provider string, busy bool) {
	next := maps.Clone(st.QuotaRefreshing.Peek())
	if busy {
		next[provider] = true
	} else {
		delete(next, provider)
	}
	st.QuotaRefreshing.Set(next)
}

func quotaRefreshFailure(before, after *gateway.UsageQuotasResponse, provider string) (string, bool) {
	latest := func(resp *gateway.UsageQuotasResponse) (at int64, reason string) {
		if resp == nil {
			return 0, ""
		}
		for _, pq := range resp.Quotas {
			if pq.Provider == provider && pq.UpdatedAt >= at {
				at, reason = pq.UpdatedAt, strings.TrimSpace(pq.Error)
			}
		}
		return at, reason
	}
	prev, _ := latest(before)
	next, reason := latest(after)
	return reason, next > 0 && next <= prev
}

func (st *State) SetCurrency(hub *session.Hub, cur string) {
	norm := normalizeCurrency(cur)
	if st.Currency.Peek() == norm {
		return
	}
	st.settingsSeq++
	seq := st.settingsSeq
	st.Currency.Set(norm)
	if hub == nil || hub.Client == nil {
		return
	}
	rate := normalizeCnyRate(st.CnyRate.Peek())
	client := hub.Client
	body := map[string]any{
		"currency": norm,
		"cnyRate":  rate,
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.UsageSettingsView
		err := client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/usage/settings", body, &resp)
		if err != nil {
			return
		}
		hub.RunUI(func() {
			if seq != st.settingsSeq {
				return
			}
			if resp.Currency != "" {
				st.Currency.Set(normalizeCurrency(resp.Currency))
			}
			if resp.CnyRate > 0 {
				st.CnyRate.Set(resp.CnyRate)
			}
		})
	}()
}

func (st *State) SaveModelPrice(hub *session.Hub, modelKey string, price *gateway.UsageModelPriceOverride, onDone func(bool)) {
	if hub == nil || hub.Client == nil || modelKey == "" {
		if onDone != nil {
			onDone(false)
		}
		return
	}
	st.PricingBusy.Set(true)
	st.PricingError.Set("")
	client := hub.Client
	body := map[string]any{
		"modelKey": modelKey,
		"price":    price,
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/usage/pricing", body, nil)
		hub.RunUI(func() {
			st.PricingBusy.Set(false)
			if err != nil {
				st.PricingError.Set(err.Error())
				if onDone != nil {
					onDone(false)
				}
				return
			}
			st.PricingError.Set("")
			st.Load(hub)
			if onDone != nil {
				onDone(true)
			}
		})
	}()
}

func (st *State) RefreshPricingCatalog(hub *session.Hub, onDone func(bool)) {
	if hub == nil || hub.Client == nil {
		if onDone != nil {
			onDone(false)
		}
		return
	}
	st.PricingBusy.Set(true)
	st.PricingError.Set("")
	client := hub.Client
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/usage/pricing/refresh", nil, nil)
		hub.RunUI(func() {
			st.PricingBusy.Set(false)
			if err != nil {
				st.PricingError.Set(err.Error())
				if onDone != nil {
					onDone(false)
				}
				return
			}
			st.PricingError.Set("")
			st.Load(hub)
			if onDone != nil {
				onDone(true)
			}
		})
	}()
}
