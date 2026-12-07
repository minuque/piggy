package theme

import "testing"

func TestVendorSVGsParse(t *testing.T) {
	for id := range vendorSpecs {
		entry, ok := lookupVendorSVG(id)
		if !ok || entry.svg == nil {
			t.Fatalf("vendor %q svg failed to parse", id)
		}
	}
}
