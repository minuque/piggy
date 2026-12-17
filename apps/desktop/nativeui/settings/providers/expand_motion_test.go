package providers

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestCustomProviderPanelsExpandWithAnimation(t *testing.T) {
	st := newTestState()
	draft := newCustomDraft(nil)
	draft.ID.Set("custom")
	draft.Name.Set("Custom")
	draft.Models = append(draft.Models, &CustomModelDraft{
		ID:            ui.NewSignal(""),
		Name:          ui.NewSignal(""),
		ContextWindow: ui.NewSignal(""),
		MaxTokens:     ui.NewSignal(""),
		Reasoning:     ui.NewSignal(false),
		Image:         ui.NewSignal(false),
		CostInput:     ui.NewSignal(""),
		CostOutput:    ui.NewSignal(""),
		Open:          ui.NewSignal(false),
	})

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(640), s.Gap(12)).Children(func() {
			viewCustomProviderAdvanced(st, draft)
			viewCustomModelCard(st, draft, 0)
		})
	}, 760, 700)

	if err := tt.Click("高级设置"); err != nil {
		t.Fatalf("expand custom provider advanced settings: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("expected custom provider advanced settings to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("思考格式"); !ok {
		t.Fatal("expected custom provider advanced settings content")
	}

	if err := tt.Click("展开模型参数"); err != nil {
		t.Fatalf("expand custom model card: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("expected custom model card to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("模型 ID"); !ok {
		t.Fatal("expected custom model fields")
	}
}

func TestProviderModelPanelsExpandWithAnimation(t *testing.T) {
	ts := theme.NewThemeState()
	st := newTestState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	prov := gateway.ProviderItem{ID: "faux", Name: "Faux"}
	prov.Status.Configured = true
	model := gateway.ProviderModelItem{ID: "faux-1", Name: "Faux 1", Enabled: true}

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(640)).Children(func() {
			viewProviderModelRow(ts, st, hub, prov, model)
		})
	}, 760, 700)

	if err := tt.Click("展开模型参数"); err != nil {
		t.Fatalf("expand provider model row: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("expected provider model row to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("最大输出"); !ok {
		t.Fatal("expected provider model parameters")
	}

	if err := tt.Click("高级参数"); err != nil {
		t.Fatalf("expand provider model advanced parameters: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("expected provider model advanced parameters to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("采样参数"); !ok {
		t.Fatal("expected provider model advanced parameters content")
	}
}
