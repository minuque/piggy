package genui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func drawing(body string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 680 240">` + body + `</svg>`
}

const svgCard = `<rect x="40" y="40" width="120" height="48" rx="8" fill="var(--surface)"/>`

func label(x, y float64, extra, text string) string {
	return fmt.Sprintf(`<text x="%g" y="%g" font-size="14" %s>%s</text>`, x, y, extra, text)
}

func TestCheckSVGFindsWhatReadersWouldNotice(t *testing.T) {
	cases := []struct {
		name, source, want string
		invalid            bool
	}{
		{"clean", drawing(svgCard + label(100, 69, `text-anchor="middle"`, "Gateway")), "", false},
		{"text the computer may have no font for", drawing(svgCard + label(100, 69, `text-anchor="middle"`, "网关")), "", false},
		{"wider than its box", drawing(svgCard + label(100, 69, `text-anchor="middle"`, "Session hosting and protocol bridge")), `wide but its box at (40,40) is 120 wide`, false},
		{"starts inside and runs far out", drawing(svgCard + label(52, 69, "", "Session hosting, protocol bridge and local tools")), `its box at (40,40)`, false},
		{"straddles the bottom border", drawing(svgCard + label(60, 90, "", "Gateway")), `crosses the border`, false},
		{"off the canvas", drawing(label(640, 69, "", "Desktop renderer")), `past the right edge`, false},
		{"shape off the canvas", drawing(`<rect x="600" y="40" width="120" height="48"/>`), `The rect at (600,40) runs 40 past the right edge`, false},
		{"overlap", drawing(label(40, 60, "", "First label") + label(60, 64, "", "Second label")), `overlap at`, false},
		{"nowhere to be seen", drawing(label(4000, 60, "", "走丢了")), `is not visible`, false},
		{"too small once scaled down", `<svg viewBox="0 0 1600 400"><text x="40" y="60" font-size="14">Unreadable once scaled</text></svg>`, `reads as 6px`, false},
		{"style sheets and transforms count", drawing(`<style>.t{font-size:14px}</style><g transform="translate(300 100)"><rect width="60" height="40"/><text class="t" x="30" y="25" text-anchor="middle" fill="#fff">Gateway service</text></g>`), `its box at (300,100)`, false},
		{"label on a frame border with its own plate", drawing(`<rect x="20" y="40" width="400" height="160" fill="none" stroke="#888"/><rect x="40" y="28" width="90" height="24" fill="var(--background)"/>` + label(50, 45, "", "Sandbox")), "", false},
		{"value over a thin bar", drawing(`<rect x="60" y="60" width="16" height="140"/>` + label(68, 120, `text-anchor="middle"`, "1,280")), "", false},
		{"rotated axis labels", drawing(label(100, 160, `transform="rotate(-45 100 160)" text-anchor="end"`, "January data") + label(118, 160, `transform="rotate(-45 118 160)" text-anchor="end"`, "February data")), "", false},
		{"text in defs is not drawn", drawing(`<defs><text id="x" x="9000" y="1">x</text></defs>` + svgCard), "", false},
		{"broken xml", drawing(`<rect`), "", true},
		{"no viewBox", `<svg width="10" height="10"></svg>`, "viewBox", true},
		{"filter", drawing(`<filter id="f"><feGaussianBlur stdDeviation="2"/></filter><rect width="60" height="40" filter="url(#f)"/>`), "filter", true},
		{"html inside", drawing(`<foreignObject width="100" height="50"><div>hi</div></foreignObject>`), "foreignObject", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := CheckSVG(tc.source, "")
			got, other := report.Layout, report.Invalid
			if tc.invalid {
				got, other = other, got
			}
			if len(other) > 0 {
				t.Fatalf("landed in the wrong list: %+v", report)
			}
			if tc.want == "" && !tc.invalid {
				if len(got) > 0 {
					t.Fatalf("a fine drawing was refused: %q", got)
				}
				return
			}
			if len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSVGFollowsTheThemeOnlyWhenItAsksTo(t *testing.T) {
	light, dark := theme.SchemeFor(false, ""), theme.SchemeFor(true, "")
	corner := func(source string, asDark bool) (r, g, b, a uint32) {
		root, _, err := prepareSVG(source, "", light, dark)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := drawSVG(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		return doc.WithDark(asDark).Image(68, 24, nil).At(2, 2).RGBA()
	}
	themed := drawing(`<rect width="680" height="240" fill="var(--foreground)"/>`)
	if r, _, _, _ := corner(themed, false); r>>8 != uint32(light.Text.R) {
		t.Fatalf("light foreground = %d", r>>8)
	}
	if r, _, _, _ := corner(themed, true); r>>8 != uint32(dark.Text.R) {
		t.Fatalf("dark foreground = %d", r>>8)
	}
	inherited := drawing(`<rect width="680" height="240"/><g stroke="var(--border)"/>`)
	if r, _, _, _ := corner(inherited, true); r>>8 != uint32(dark.Text.R) {
		t.Fatal("a shape without a fill must not stay black on a dark page")
	}
	fixed := drawing(`<text x="300" y="100" fill="#111">固定颜色</text>`)
	if r, _, _, a := corner(fixed, true); r>>8 != 255 || a>>8 != 255 {
		t.Fatal("a drawing with fixed colors needs its own light ground to stay readable in the dark")
	}
}

func BenchmarkCheckSVG(b *testing.B) {
	var body strings.Builder
	for i := range 40 {
		x, y := float64(10+i%5*134), float64(10+i/5*60)
		fmt.Fprintf(&body, `<rect x="%g" y="%g" width="120" height="44"/>%s`, x, y, label(x+60, y+26, `text-anchor="middle"`, "步骤"))
	}
	source := `<svg viewBox="0 0 680 500">` + body.String() + `</svg>`
	for b.Loop() {
		CheckSVG(source, "")
	}
}
