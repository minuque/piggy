package onboarding

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestTypingClearsKeyErrorAndKeepsFocus(t *testing.T) {
	st := NewState()
	st.providers.Set([]gateway.ProviderItem{{ID: "google", Name: "Google", Capabilities: gateway.ProviderCapabilitiesView{APIKey: true}}})
	st.activeProvider.Set("google")
	tt := ui.NewTester(func() { stage(st, Actions{}, stepModels) }, 480, 900)
	tt.Advance(time.Second)
	eye, ok := tt.Find(locales.OnboardingToggleKey())
	if !ok {
		t.Fatal("no key field")
	}
	tt.ClickAt(ui.Point{X: eye.X - 100, Y: eye.Y + eye.H/2})
	st.ping.Set(pingState{phase: "error", text: "bad key"})
	tt.Advance(time.Second)
	tt.Type("sk")
	tt.Advance(time.Second)
	tt.Type("-1")
	tt.Advance(time.Second)
	if tt.HasText("bad key") {
		t.Fatal("the key error stayed after the key was edited")
	}
	if got := st.keyDraft.Peek(); got != "sk-1" {
		t.Fatalf("key draft %q, want sk-1: typing must go on while the error clears", got)
	}
}
