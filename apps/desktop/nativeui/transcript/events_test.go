package transcript

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestNoticeTextLongTokenStaysInPanel(t *testing.T) {
	ts := theme.NewThemeState()
	body := `429: {"message":"Provider returned error","code":429,"metadata":{"raw":"meta/muse-ember-1.1:free is temporarily rate-limited upstream. Please retry shortly, or add your own provider key to use your own limits: https://openrouter.ai/workspaces/default/byok","provider_name":"Google","is_byok":false,"limit_source":"upstream_provider_shared_pool","remedy_hint":"Retry shortly, add your own provider key to use your own limits (https://openrouter.ai/workspaces/default/byok), or route to another provider with provider routing: https://openrouter.ai/docs/features/provider-routing."}}`

	var panel ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			panel = ui.Column().Style(
				style.Width(style.Fill),
				style.Padding(10, 12),
				style.Radius(8),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				viewNoticeText(ts, "copyerr:test", body)
			})
		})
	}, 700, 600)
	defer tt.Close()
	tt.Frame()

	pb := panel.LayoutBounds()
	textRect, ok := tt.Find(body)
	if !ok {
		t.Fatalf("notice text not found")
	}
	if pb.W != 640 {
		t.Fatalf("panel width = %v, want 640", pb.W)
	}
	if textRect.X+textRect.W > pb.X+pb.W-12 {
		t.Errorf("notice text overflows panel: text right=%v panel right=%v", textRect.X+textRect.W, pb.X+pb.W)
	}
}
