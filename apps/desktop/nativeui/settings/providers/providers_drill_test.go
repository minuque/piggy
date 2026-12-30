package providers

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestParamsPageCrossfadesWithModelList(t *testing.T) {
	st := NewState()
	st.Host = shared.NewHost(gateway.UserPreferences{})
	prov := gateway.ProviderItem{ID: "p", Name: "Prov", Models: []gateway.ProviderModelItem{testModel()}}
	prov.Status.Configured = true
	st.applyProviders(gateway.ProviderListPayload{Providers: []gateway.ProviderItem{prov}})
	st.UI.SelectedID.Set("p")
	tt := ui.NewTester(func() {
		viewProviders(theme.NewThemeState(), st, &session.Hub{}, Actions{})
	}, 1000, 700)
	list, params := locales.ProviderConnection(), locales.ProviderMaxTokens()
	tt.Frame()
	if tt.Animating() {
		t.Fatal("首次打开模型页不该播放下钻动画")
	}
	check := func(step, leaving, entering string) {
		t.Helper()
		tt.Advance(theme.MotionBase / 2)
		if !tt.Animating() || !tt.HasText(entering) {
			t.Fatalf("%s：切换到一半时应在播放动画，且新页已出现", step)
		}
		tt.Advance(2 * theme.MotionBase)
		if tt.HasText(leaving) || !tt.HasText(entering) {
			t.Fatalf("%s：动画结束后只应留下新页", step)
		}
	}
	st.UI.ParamsModelID.Set("m1")
	check("进入参数页", list, params)
	st.UI.closeParams()
	check("返回模型列表", params, list)
}
