package theme

import (
	_ "embed"
	"encoding/json"
	"slices"

	s "github.com/egoist/mygo/style"
)

const (
	DefaultLightScheme = "piggy-light"
	DefaultDarkScheme  = "piggy-dark"
)

type Scheme struct {
	ID   string
	Dark bool

	Frame          s.Color
	Background     s.Color
	Popup          s.Color
	Surface        s.Color
	SurfaceHover   s.Color
	SurfacePressed s.Color
	Border         s.Color
	Subtle         s.Color

	Text      s.Color
	TextMuted s.Color

	Accent    s.Color
	AccentInk s.Color
	Danger    s.Color
	Warning   s.Color
	Success   s.Color
	Selection s.Color

	TerminalBg     s.Color
	TerminalCursor s.Color
	ANSI           *[16]s.Color
}

var piggyLight = Scheme{
	ID:             DefaultLightScheme,
	Frame:          s.Hex("#F5F5F5"),
	Background:     s.Hex("#FFFFFF"),
	Popup:          s.Hex("#FFFFFF"),
	Surface:        s.Hex("#F5F5F5"),
	SurfaceHover:   s.Hex("#EBEBEB"),
	SurfacePressed: s.Hex("#E5E5E5"),
	Border:         s.Hex("#E5E5E5"),
	Subtle:         s.Hex("#FAFAFA"),
	Text:           s.Hex("#0A0A0A"),
	TextMuted:      s.Hex("#666666"),
	Accent:         s.Hex("#3C53CD"),
	AccentInk:      s.Hex("#3C53CD"),
	Danger:         s.Hex("#C10007"),
	Warning:        s.Hex("#BB4D00"),
	Success:        s.Hex("#007A55"),
	TerminalBg:     s.Hex("#FAFAFA"),
	TerminalCursor: s.Hex("#3C53CD"),
}

var piggyDark = Scheme{
	ID:             DefaultDarkScheme,
	Dark:           true,
	Frame:          s.Hex("#080808"),
	Background:     s.Hex("#0F0F0F"),
	Popup:          s.Hex("#181818"),
	Surface:        s.Hex("#1F1F1F"),
	SurfaceHover:   s.Hex("#292929"),
	SurfacePressed: s.Hex("#333333"),
	Border:         s.Hex("#2A2A2A"),
	Subtle:         s.Hex("#181818"),
	Text:           s.Hex("#FAFAFA"),
	TextMuted:      s.Hex("#A1A1A1"),
	Accent:         s.Hex("#4B66E2"),
	AccentInk:      s.Hex("#7A98FB"),
	Danger:         s.Hex("#FF6467"),
	Warning:        s.Hex("#FFB900"),
	Success:        s.Hex("#00D492"),
	TerminalBg:     s.Hex("#181818"),
	TerminalCursor: s.Hex("#4B66E2"),
}

//go:embed winc/palettes.json
var wincPalettes []byte

type wincPalette struct {
	ID         string     `json:"id"`
	Dark       bool       `json:"dark"`
	Frame      string     `json:"frame"`
	Card       string     `json:"card"`
	Popup      string     `json:"popup"`
	Text       string     `json:"text"`
	TextMuted  string     `json:"textMuted"`
	Accent     string     `json:"accent"`
	AccentFill string     `json:"accentFill"`
	Error      string     `json:"error"`
	Warning    string     `json:"warning"`
	Success    string     `json:"success"`
	Selection  string     `json:"selection"`
	ANSI       [16]string `json:"ansi"`
}

func (p wincPalette) scheme() Scheme {
	card := s.Hex(p.Card)
	ink, subtle, surface, hover, pressed, border := Black, float32(0.02), float32(0.04), float32(0.08), float32(0.1), float32(0.1)
	if p.Dark {
		ink, subtle, surface, hover, pressed, border = White, 0.0375, 0.067, 0.108, 0.15, 0.112
	}
	var ansi [16]s.Color
	for i, c := range p.ANSI {
		ansi[i] = s.Hex(c)
	}
	return Scheme{
		ID:             p.ID,
		Dark:           p.Dark,
		Frame:          s.Hex(p.Frame),
		Background:     card,
		Popup:          s.Hex(p.Popup),
		Surface:        card.Mix(ink, surface),
		SurfaceHover:   card.Mix(ink, hover),
		SurfacePressed: card.Mix(ink, pressed),
		Border:         card.Mix(ink, border),
		Subtle:         card.Mix(ink, subtle),
		Text:           s.Hex(p.Text),
		TextMuted:      s.Hex(p.TextMuted),
		Accent:         s.Hex(p.AccentFill),
		AccentInk:      s.Hex(p.Accent),
		Danger:         s.Hex(p.Error),
		Warning:        s.Hex(p.Warning),
		Success:        s.Hex(p.Success),
		Selection:      s.Hex(p.Selection),
		TerminalBg:     card,
		TerminalCursor: s.Hex(p.Accent),
		ANSI:           &ansi,
	}
}

var schemes = loadSchemes()

func loadSchemes() []Scheme {
	var palettes []wincPalette
	if err := json.Unmarshal(wincPalettes, &palettes); err != nil {
		panic(err)
	}
	all := []Scheme{piggyLight, piggyDark}
	for _, p := range palettes {
		all = append(all, p.scheme())
	}
	return all
}

func Schemes(dark bool) []Scheme {
	return slices.DeleteFunc(slices.Clone(schemes), func(sc Scheme) bool { return sc.Dark != dark })
}

func SchemeFor(dark bool, id string) Scheme {
	for _, sc := range schemes {
		if sc.Dark == dark && sc.ID == id {
			return sc
		}
	}
	if dark {
		return piggyDark
	}
	return piggyLight
}
