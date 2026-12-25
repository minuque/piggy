package composer

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func benchComposer(b *testing.B, models int) (*theme.ThemeState, *State, *session.Hub) {
	b.Helper()
	b.Setenv("PIGGY_HOME", b.TempDir())
	hub := session.NewHub(nil, "/w/piggy", session.HubHooks{})
	hub.Connected = true
	for i := range models {
		hub.Models = append(hub.Models, gateway.ModelMetadata{
			Provider: fmt.Sprintf("vendor-%d", i/40), ID: fmt.Sprintf("model-%d", i), Name: fmt.Sprintf("Model %d", i),
			Authenticated: true, Reasoning: true, SupportedThinkingLevels: []string{"low", "high"},
		})
	}
	for i := range 200 {
		hub.WorkspaceSkills = append(hub.WorkspaceSkills, gateway.ComposerCommand{Name: fmt.Sprintf("skill-%d", i), Description: strings.Repeat("Reviews the change. ", 5)})
	}
	hub.ActiveSessionID = "s1"
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Cwd: "/w/piggy", Phase: "idle", Attached: true, ThinkingLevel: "high",
		Model: gateway.ModelRef{Provider: "vendor-0", ID: "model-7"},
	})
	st := NewState()
	ts := theme.NewThemeState()
	st.SyncHub(ts, hub)
	return ts, st, hub
}

func BenchmarkSyncHubFrame(b *testing.B) {
	ts, st, hub := benchComposer(b, 400)
	tt := ui.NewTester(func() { View(ts, st, hub, Actions{}) }, 900, 400)
	tt.Advance(time.Second)
	b.ReportAllocs()
	for b.Loop() {
		st.SyncHub(ts, hub)
		tt.Frame()
	}
}

func BenchmarkSyncHubPickerOpen(b *testing.B) {
	ts, st, hub := benchComposer(b, 400)
	tt := ui.NewTester(func() { View(ts, st, hub, Actions{}) }, 900, 700)
	st.ModelMenuOpen.Set(true)
	tt.Advance(time.Second)
	b.ReportAllocs()
	for b.Loop() {
		st.SyncHub(ts, hub)
		tt.Frame()
	}
}

func BenchmarkModelFilterKeystroke(b *testing.B) {
	ts, st, hub := benchComposer(b, 400)
	tt := ui.NewTester(func() { View(ts, st, hub, Actions{}) }, 900, 700)
	st.ModelMenuOpen.Set(true)
	tt.Advance(time.Second)
	queries := []string{"m", "mo", "model 3", "zz"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		st.ModelFilter.Set(queries[i%len(queries)])
		tt.Frame()
		i++
	}
}

func BenchmarkTyping(b *testing.B) {
	for _, size := range []int{40, 4000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			ts, st, hub := benchComposer(b, 40)
			hub.Draft = strings.TrimSpace(strings.Repeat("please check the resolver output again\n", max(1, size/39)))
			st.Reset(hub.Draft)
			tt := ui.NewTester(func() { View(ts, st, hub, Actions{}) }, 900, 700)
			tt.Advance(time.Second)
			if err := tt.Focus(locales.ComposerInputLabel()); err != nil {
				b.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyEnd)
			b.ReportAllocs()
			for b.Loop() {
				tt.Type("a")
				tt.Frame()
				tt.Key(0, ui.KeyBackspace)
				tt.Frame()
			}
		})
	}
}

func BenchmarkSlashKeystroke(b *testing.B) {
	ts, st, hub := benchComposer(b, 40)
	tt := ui.NewTester(func() { View(ts, st, hub, Actions{}) }, 900, 700)
	tt.Advance(time.Second)
	queries := []string{"/s", "/sk", "/skill-1", "/zz"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		q := queries[i%len(queries)]
		st.UpdateTrigger(hub, q, len(q))
		tt.Frame()
		i++
	}
}
