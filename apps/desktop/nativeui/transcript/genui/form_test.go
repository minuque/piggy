package genui

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestStoreKeepsHeldCards(t *testing.T) {
	store := NewStore(1)
	store.Hold("waiting", true)
	store.card("waiting").values["draft"] = "写了一半"
	store.card("a")
	store.card("b")
	if _, kept := store.cards["a"]; kept || len(store.cards) != 2 || store.card("waiting").values["draft"] != "写了一半" {
		t.Fatalf("cards = %v, want the held one and the latest", store.order)
	}
	store.Hold("waiting", false)
	store.card("c")
	if len(store.cards) != 1 || store.cards["c"] == nil {
		t.Fatalf("cards = %v, want a released card dropped past the limit", store.order)
	}
}

type form struct {
	*ui.Tester
	host *Host
	card *ui.Signal[*session.GenuiCard]
	sent []gateway.GenuiOutcome

	holds int
}

func showForm(t *testing.T, raw string) *form {
	t.Helper()
	f := &form{host: testHost(), card: ui.NewSignal(&session.GenuiCard{
		CallID: "c", State: session.GenuiWaiting,
		Surface: &gateway.GenuiSurface{Version: 1, Question: "怎么办？", SubmitLabel: "就这样", Elements: elements(t, raw)},
	})}
	f.host.HoldPlace = func() { f.holds++ }
	f.host.Respond = func(callID string, outcome gateway.GenuiOutcome) {
		f.host.Answering.Set(callID)
		f.sent = append(f.sent, outcome)
	}
	f.Tester = ui.NewTester(func() {
		ui.Column().Children(func() { View(f.host, f.card.Get) })
	}, 600, 900)
	return f
}

func (f *form) press(t *testing.T, label string) {
	t.Helper()
	if err := f.Click(label); err != nil {
		t.Fatal(err)
	}
	f.Frame()
}

func TestFormFindsRequiredFieldInClosedTab(t *testing.T) {
	f := showForm(t, `[
		{"id":"t","type":"tabs","tabs":[{"label":"图","children":["x"]},{"label":"选项","children":["g"]}]},
		{"id":"x","type":"text","text":"看图"},
		{"id":"g","type":"group","children":["plan"]},
		{"id":"plan","type":"choice","label":"方案","options":[{"label":"甲"},{"label":"乙"}]},
		{"id":"note","type":"input","label":"备注"}
	]`)
	if f.holds != 0 {
		t.Fatal("a card that just came stops the list from following it")
	}
	_ = f.Click("就这样")
	if len(f.sent) != 0 || !f.HasText("还差 1 项必填") {
		t.Fatalf("sent = %+v texts = %v", f.sent, f.Texts())
	}
	f.press(t, "去填写「方案」")
	if !f.HasText("乙") || !f.Focused("甲") {
		t.Fatalf("the field was not opened: %v", f.Texts())
	}
	f.press(t, "乙")
	f.press(t, "图")
	f.press(t, "就这样")
	want := gateway.GenuiOutcome{Status: gateway.GenuiSubmitted, Values: map[string]gateway.GenuiValue{"plan": {Kind: gateway.GenuiValueChoice, Selected: []string{"乙"}}}}
	if len(f.sent) != 1 || !reflect.DeepEqual(f.sent[0], want) {
		t.Fatalf("sent = %+v, want %+v", f.sent, want)
	}
	_ = f.Click("就这样")
	_ = f.Click("跳过")
	if len(f.sent) != 1 {
		t.Fatalf("answered twice: %+v", f.sent)
	}
	f.host.Answering.Set("")
	f.Frame()
	f.press(t, "就这样")
	if len(f.sent) != 2 || !reflect.DeepEqual(f.sent[1], want) {
		t.Fatalf("the draft was lost after a failure: %+v", f.sent)
	}
}

func TestFormKeyboard(t *testing.T) {
	f := showForm(t, `[
		{"id":"many","type":"choice","label":"范围","multiple":true,"required":false,"options":[{"label":"列表"},{"label":"详情"}]},
		{"id":"name","type":"input","label":"名称","required":true},
		{"id":"more","type":"input","label":"说明","multiline":true}
	]`)
	if err := f.Focus("列表"); err != nil {
		t.Fatal(err)
	}
	f.Key(0, ui.KeySpace)
	for _, next := range []string{"详情", "名称"} {
		f.Key(0, ui.KeyTab)
		if !f.Focused(next) {
			t.Fatalf("Tab did not reach %q", next)
		}
	}
	f.Compose("ming", 4)
	f.Key(0, ui.KeyEnter)
	f.Compose("", 0)
	f.Type("名")
	f.Key(0, ui.KeyEnter)
	if len(f.sent) != 0 {
		t.Fatalf("Enter submitted the form: %+v", f.sent)
	}
	f.Key(0, ui.KeyTab)
	f.Type("一")
	f.Key(0, ui.KeyEnter)
	f.Type("二")
	for _, next := range []string{"跳过", "就这样"} {
		f.Key(0, ui.KeyTab)
		if !f.Focused(next) {
			t.Fatalf("Tab did not reach %q", next)
		}
	}
	f.Key(0, ui.KeyEnter)
	want := map[string]gateway.GenuiValue{
		"many": {Kind: gateway.GenuiValueChoice, Selected: []string{"列表"}},
		"name": {Kind: gateway.GenuiValueText, Text: "名"},
		"more": {Kind: gateway.GenuiValueText, Text: "一\n二"},
	}
	if len(f.sent) != 1 || !reflect.DeepEqual(f.sent[0].Values, want) {
		t.Fatalf("sent = %+v", f.sent)
	}
}
