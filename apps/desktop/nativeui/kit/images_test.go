package kit

import (
	"encoding/base64"
	"testing"
)

func TestDecodeDataURLSVG(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 40" width="120" height="40"><rect x="4" y="4" width="112" height="32" rx="6" fill="#6e79d6"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(raw))
	src, err := DecodeDataURL(uri)
	if err != nil {
		t.Fatalf("DecodeDataURL failed: %v", err)
	}
	if src == nil {
		t.Fatal("DecodeDataURL returned nil image source")
	}
}
