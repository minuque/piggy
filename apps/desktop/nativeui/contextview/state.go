package contextview

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type State struct {
	UsageSig       *ui.Signal[*gateway.ContextUsageEstimate]
	Open           *ui.Signal[bool]
	Focus          *ui.Signal[string]
	Preview        *ui.Signal[string]
	PreviewW       *ui.Signal[float32]
	HasModelPicker *ui.Signal[bool]
	StreamingSig   *ui.Signal[bool]
	CompactingSig  *ui.Signal[bool]
	OnOpenUsage    func()
}

func NewState() *State {
	return &State{
		UsageSig:       ui.NewSignal[*gateway.ContextUsageEstimate](nil),
		Open:           ui.NewSignal(false),
		Focus:          ui.NewSignal(""),
		Preview:        ui.NewSignal(""),
		PreviewW:       ui.NewSignal(float32(ctxPreviewListW)),
		HasModelPicker: ui.NewSignal(false),
		StreamingSig:   ui.NewSignal(false),
		CompactingSig:  ui.NewSignal(false),
	}
}

func (s *State) Sync(hub *session.Hub) {
	if hub == nil {
		return
	}
	s.UsageSig.Set(hub.ContextUsage)
	s.HasModelPicker.Set(hub.ActiveSessionID != "")
	s.StreamingSig.Set(hub.CurrentPhase() != "idle")
	s.CompactingSig.Set(hub.CurrentPhase() == "compaction")
}

func (s *State) Close() {
	s.Open.Set(false)
	s.Focus.Set("")
	s.Preview.Set("")
}

func (s *State) HasOpenPopover() bool {
	return s.Open.Peek() || s.Preview.Peek() != ""
}
