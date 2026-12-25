package composer

import (
	"slices"
	"unsafe"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type modelSource struct {
	models    []gateway.ModelMetadata
	favorites []string
	model     gateway.ModelRef
	thinking  string
}

func (m modelSource) same(next modelSource) bool {
	return len(m.models) == len(next.models) && unsafe.SliceData(m.models) == unsafe.SliceData(next.models) &&
		m.model == next.model && m.thinking == next.thinking && slices.Equal(m.favorites, next.favorites)
}

func (s *State) syncModelSource(hub *session.Hub) {
	next := modelSource{hub.Models, hub.Prefs.FavoriteModels, hub.DefaultModel, hub.DefaultThinking}
	if s.modelSource.same(next) {
		return
	}
	s.modelSource = next
	s.ModelRev.Update(func(v uint64) uint64 { return v + 1 })
}
