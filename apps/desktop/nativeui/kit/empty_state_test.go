package kit

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestEmptyCardMatchesFlatRowWithoutBorderOrIconTile(t *testing.T) {
	render := func(size EmptySize) []byte {
		ts := theme.NewThemeState()
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			ui.Column().Style(s.Width(360), s.Padding(theme.Space2)).Children(func() {
				EmptyState(EmptyStateSpec{
					Key:     "empty-probe",
					Size:    size,
					Kind:    EmptyFailed,
					Icon:    "circle-alert",
					Title:   "Failed to load",
					Primary: &EmptyAction{Label: "Retry", Retry: true, OnClick: func() {}},
				})
			})
		}, 400, 120)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		img := tt.Image()
		return append([]byte(nil), img.Pix...)
	}

	cardPix := render(EmptyCard)
	rowPix := render(EmptyRow)
	if !bytes.Equal(cardPix, rowPix) {
		t.Fatal("EmptyCard must match flat EmptyRow without border, card fill, or duotone icon tile")
	}
}

func TestNoResultsCompactAndClearBehavior(t *testing.T) {
	t.Run("compact without OnClear hides clear button", func(t *testing.T) {
		ts := theme.NewThemeState()
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			NoResults(NoResultsSpec{
				Key:     "nr-compact",
				Title:   "Nothing matched",
				Compact: true,
			})
		}, 400, 120)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		if _, ok := tt.Find("Nothing matched"); !ok {
			t.Fatalf("missing title, got %v", tt.Texts())
		}
		if _, ok := tt.Find(locales.CommonClearSearch()); ok {
			t.Fatalf("unexpected clear button when OnClear is nil: %v", tt.Texts())
		}
	})

	t.Run("compact with OnClear renders working clear action", func(t *testing.T) {
		ts := theme.NewThemeState()
		cleared := false
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			NoResults(NoResultsSpec{
				Key:      "nr-compact-clear",
				Title:    "Nothing matched",
				ClearKey: "nr-clear",
				Compact:  true,
				OnClear:  func() { cleared = true },
			})
		}, 400, 120)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		if err := tt.Click(locales.CommonClearSearch()); err != nil {
			t.Fatalf("click clear search: %v", err)
		}
		if !cleared {
			t.Fatal("OnClear was not called")
		}
	})

	t.Run("full page without OnClear hides clear button", func(t *testing.T) {
		ts := theme.NewThemeState()
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			NoResults(NoResultsSpec{
				Key:   "nr-full",
				Title: "Nothing matched",
			})
		}, 600, 400)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		if _, ok := tt.Find(locales.CommonClearSearch()); ok {
			t.Fatalf("unexpected clear button when OnClear is nil: %v", tt.Texts())
		}
	})
}

func TestCommandPaletteNoResultsTopAlignedWithoutClear(t *testing.T) {
	ts := theme.NewThemeState()
	ps := NewPaletteState()
	ps.Open.Set(true)
	ps.Query.Set("zzz")
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		CommandPalette(ps, PaletteOptions{
			Label:       func() string { return "Palette" },
			Placeholder: func() string { return "Search..." },
			Empty:       func() string { return "No matching commands" },
			EmptyDesc:   func() string { return "Unused description" },
			TextSize:    func() float32 { return theme.TextMD },
		}, func() []PaletteItem { return nil }, func(string) {})
	}, 800, 600)
	defer tt.Close()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()

	input, ok := tt.Find("Palette")
	if !ok {
		t.Fatalf("missing palette input, got %v", tt.Texts())
	}
	empty, ok := tt.Find("No matching commands")
	if !ok {
		t.Fatalf("missing empty title, got %v", tt.Texts())
	}
	if _, ok := tt.Find("Unused description"); ok {
		t.Fatalf("command palette should not show EmptyDesc: %v", tt.Texts())
	}
	if _, ok := tt.Find(locales.CommonClearSearch()); ok {
		t.Fatalf("command palette should not duplicate clear search button: %v", tt.Texts())
	}
	if empty.Y-input.Y > 80 {
		t.Fatalf("empty row should sit directly below search input, input.Y=%v empty.Y=%v", input.Y, empty.Y)
	}
}
