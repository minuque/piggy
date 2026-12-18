package theme

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

const (
	DefaultUIFont   = "Geist"
	DefaultCodeFont = "Geist Mono"
)

//go:embed fonts/Geist.ttf
var geistTTF []byte

//go:embed fonts/GeistMono.ttf
var geistMonoTTF []byte

func init() {
	if err := ui.RegisterFont(geistTTF, DefaultUIFont); err != nil {
		panic(err)
	}
	if err := ui.RegisterFont(geistMonoTTF, DefaultCodeFont); err != nil {
		panic(err)
	}
}

type fontCache struct {
	mu      sync.Mutex
	started bool
	ready   bool
	all     []string
}

var sysFonts fontCache

func EnsureSystemFontsLoaded(onReady func()) {
	sysFonts.mu.Lock()
	if sysFonts.started {
		sysFonts.mu.Unlock()
		return
	}
	sysFonts.started = true
	sysFonts.mu.Unlock()

	go func() {
		families := ui.FontFamilies()
		all := make([]string, len(families))
		for i, f := range families {
			all[i] = f.Name
		}
		sysFonts.mu.Lock()
		sysFonts.all = all
		sysFonts.ready = true
		sysFonts.mu.Unlock()
		if onReady != nil {
			onReady()
		}
	}()
}

func SystemFonts() ([]string, bool) {
	sysFonts.mu.Lock()
	defer sysFonts.mu.Unlock()
	return sysFonts.all, sysFonts.ready
}
