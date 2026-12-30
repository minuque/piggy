package app

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestBackToProjectListDropsPendingLoad(t *testing.T) {
	h := newHeld(t)
	module := ProjectsModule(h.st.Host, h.st)
	module.Load(h.hub, "alpha", false)
	first := h.next()
	module.Load(h.hub, globalScope, false)
	h.finish(first, gateway.PiSettingsPayload{}, errHeld)
	if h.st.LoadError.Peek() != "" || h.st.Loading.Peek() {
		t.Fatalf("返回列表后晚到的失败顶掉了列表: %q", h.st.LoadError.Peek())
	}
}
