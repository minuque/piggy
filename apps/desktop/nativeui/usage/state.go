package usage

import (
	"context"
	"net/http"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type State struct {
	Open           *ui.Signal[bool]
	Range          *ui.Signal[string]
	Project        *ui.Signal[string]
	Provider       *ui.Signal[string]
	ChartKind      *ui.Signal[int]
	ChartMetric    *ui.Signal[int]
	HeatmapMode    *ui.Signal[int]
	HeatmapMonth   *ui.Signal[string]
	BreakdownTab   *ui.Signal[int]
	TableQuery     *ui.Signal[string]
	Loading        *ui.Signal[bool]
	Error          *ui.Signal[string]
	Data           *ui.Signal[*gateway.UsageSummaryResponse]
	SelectedBucket *ui.Signal[int]
	HoveredHeat    *ui.Signal[int]
	reqSeq         int
}

func NewState() *State {
	return &State{
		Open:           ui.NewSignal(false),
		Range:          ui.NewSignal("30d"),
		Project:        ui.NewSignal(""),
		Provider:       ui.NewSignal(""),
		ChartKind:      ui.NewSignal(0),
		ChartMetric:    ui.NewSignal(0),
		HeatmapMode:    ui.NewSignal(0),
		HeatmapMonth:   ui.NewSignal(""),
		BreakdownTab:   ui.NewSignal(0),
		TableQuery:     ui.NewSignal(""),
		Loading:        ui.NewSignal(false),
		Error:          ui.NewSignal(""),
		Data:           ui.NewSignal[*gateway.UsageSummaryResponse](nil),
		SelectedBucket: ui.NewSignal(-1),
		HoveredHeat:    ui.NewSignal(-1),
	}
}

func (st *State) OpenDialog() {
	st.Open.Set(true)
}

func (st *State) CloseDialog() {
	st.Open.Set(false)
}

func (st *State) Toggle() {
	st.Open.Set(!st.Open.Peek())
}

func (st *State) HasActiveFilter() bool {
	return st.Project.Peek() != "" || st.Provider.Peek() != ""
}

func (st *State) Load(hub *session.Hub) {
	if hub == nil || hub.Client == nil {
		st.Loading.Set(false)
		st.Error.Set("no gateway connection")
		return
	}
	st.reqSeq++
	seq := st.reqSeq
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
			st.Loading.Set(false)
			if err != nil {
				st.Error.Set(err.Error())
				return
			}
			st.Error.Set("")
			st.Data.Set(&resp)
		})
	}()
}
