package theme

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSchemesAreListedByAppearanceAndFallBackToPiggy(t *testing.T) {
	ids := func(dark bool) (out []string) {
		for _, sc := range Schemes(dark) {
			out = append(out, sc.ID)
		}
		return out
	}
	light := []string{"piggy-light", "winc-day", "winc-paper", "sky", "paper", "vermilion", "mist", "veil-snow", "veil-linen"}
	dark := []string{"piggy-dark", "winc-night", "winc-slate", "ink", "ember", "midnight", "dusk", "veil-night", "veil-umber"}
	if !slices.Equal(ids(false), light) || !slices.Equal(ids(true), dark) {
		t.Fatalf("settings grids show schemes in this order: %v / %v", ids(false), ids(true))
	}
	if got := SchemeFor(false, "ember").ID; got != DefaultLightScheme {
		t.Fatalf("a dark id must not be used as the light scheme, got %s", got)
	}
	if got := SchemeFor(true, "removed").ID; got != DefaultDarkScheme {
		t.Fatalf("unknown id must fall back to the piggy default, got %s", got)
	}
}

var upstreamLowContrast = map[string]float64{
	"ember: TextMuted on Background":  4.2,
	"ember: TextMuted on SurfaceCard": 3.1,
	"dusk: TextMuted on Background":   3.7,
	"dusk: TextMuted on SurfaceCard":  3.3,
}

func TestEverySchemeStaysReadable(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, sc := range Schemes(dark) {
			th := BuildTheme(sc)
			check := func(what string, fg, bg s.Color, minimum float64) {
				if floor, ok := upstreamLowContrast[sc.ID+": "+what]; ok {
					minimum = floor
				}
				if got := contrastRatio(fg, bg); got < minimum {
					t.Errorf("%s: %s has contrast %.2f, needs %.1f", sc.ID, what, got, minimum)
				}
			}
			for name, bg := range map[string]s.Color{"Background": sc.Background, "SurfaceCard": sc.Popup} {
				check("Text on "+name, sc.Text, bg, 4.5)
				check("TextMuted on "+name, sc.TextMuted, bg, 4.5)
				ink := 3.0
				if sc.ID == DefaultLightScheme || sc.ID == DefaultDarkScheme {
					ink = 4.5
				}
				check("AccentInk on "+name, sc.AccentInk, bg, ink)
				check("Danger on "+name, sc.Danger, bg, 3)
				check("Warning on "+name, sc.Warning, bg, 3)
				check("Success on "+name, sc.Success, bg, 3)
			}
			check("AccentText on Accent", th.AccentText, th.Accent, 3)
		}
	}
}

func lightDarkSlot(probe uint8) uint64 {
	c := s.LightDark(s.RGB(1, 2, probe), s.RGB(3, 4, probe))
	return reflect.ValueOf(c).FieldByName("token").Uint()
}

func TestSwitchingSchemesNeverAllocatesLightDarkPairs(t *testing.T) {
	ts := NewThemeState()
	t.Setenv("PIGGY_HOME", t.TempDir())
	cycle := func() {
		for i, light := range Schemes(false) {
			ts.SetSchemes(SchemeIDs{Light: light.ID, Dark: Schemes(true)[i].ID})
			tt := ui.NewTester(func() {
				c := ui.Current()
				ui.Effect(func() { ts.Apply(c) })
				ui.Column().Style(ts.sample()...).Children(func() {
					th := c.Theme()
					CodeEditorTheme(th)
					ts.MarkdownTheme(th)
				})
			}, 100, 100)
			tt.Frame()
		}
	}
	before := lightDarkSlot(5)
	cycle()
	cycle()
	if after := lightDarkSlot(6); after != before+1 {
		t.Fatalf("switching schemes allocated %d LightDark pairs; mygo only has 224 and past them dark windows show light colors", after-before-1)
	}
}

func (ts *ThemeState) sample() []s.Attr {
	return []s.Attr{Field(), PopoverSurface(), s.Background(FrameBg), s.BorderColor(BorderSubtle)}
}

func TestSwitchingSchemeRefreshesColorsButNotCode(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	ts := NewThemeState()
	ts.ThemeOverride.Set(2)
	var code, keyword color.RGBA
	rgba := func(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, c.A} }
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		ui.Effect(func() {
			th := c.Theme()
			ct := CodeEditorTheme(th)
			code, keyword = rgba(th.Resolve(CodeSurfaceBg)), rgba(ct.Text)
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(20), s.Background(FrameBg))
			ui.Box().Style(s.Width(40), s.Height(20), s.Background(SurfaceCard))
			StaticIcon("square", 20, AccentInk)
		})
	}, 80, 80)
	expect := func(id string) {
		t.Helper()
		ts.SetSchemes(SchemeIDs{Light: DefaultLightScheme, Dark: id})
		tt.Frame()
		tt.Frame()
		sc, img := SchemeFor(true, id), tt.Image()
		for name, probe := range map[string]struct {
			x, y int
			want s.Color
		}{
			"Palette.Background": {70, 70, sc.Background},
			"FrameBg":            {10, 10, sc.Frame},
			"SurfaceCard":        {10, 30, sc.Popup},
			"icon in AccentInk":  {10, 50, sc.AccentInk},
		} {
			got := img.RGBAAt(probe.x*img.Bounds().Dx()/80, probe.y*img.Bounds().Dy()/80)
			if !colorNear(got, rgba(probe.want), 1) {
				t.Errorf("%s: %s = %v, want %v after switching", id, name, got, probe.want)
			}
		}
	}
	expect(DefaultDarkScheme)
	wantCode, wantText := code, keyword
	expect("ember")
	expect("veil-umber")
	if code != wantCode || keyword != wantText {
		t.Fatalf("code colors must stay GitHub's in every scheme: %v %v, want %v %v", code, keyword, wantCode, wantText)
	}
}

func TestOverrideCacheWithoutSchemesStillReads(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PIGGY_HOME", home)
	path := filepath.Join(home, overrideCacheFile)
	if err := os.WriteFile(path, []byte(`{"override":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := NewThemeState()
	if got := fmt.Sprint(ts.RestoreOverride(), ts.SchemeIDs()); got != "2 {piggy-light piggy-dark}" {
		t.Fatalf("cache written before schemes existed restored as %s", got)
	}
	ts.SetSchemes(SchemeIDs{Light: "winc-paper", Dark: "ember"})
	next := NewThemeState()
	if got := fmt.Sprint(next.RestoreOverride(), next.SchemeIDs()); got != "2 {winc-paper ember}" {
		t.Fatalf("schemes must be cached so the first frame does not flash the default, got %s", got)
	}
}
