package theme

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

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
