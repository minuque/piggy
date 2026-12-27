package theme

import "testing"

func TestDuotoneIconsParse(t *testing.T) {
	for name := range duotoneSources() {
		if len(lookupDuotone(name)) == 0 {
			t.Errorf("duotone icon %q has no layers", name)
		}
	}
}
