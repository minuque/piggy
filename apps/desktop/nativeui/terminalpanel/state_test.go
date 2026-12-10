package terminalpanel

import (
	"slices"
	"testing"
)

func TestExtractCandidatePorts(t *testing.T) {
	sample := `
  VITE v6.0.0 ready in 180 ms
  ➜  Local:   http://localhost:5173/
  ➜  Network: http://127.0.0.1:8080/api
  also listening on http://[::1]:3000 and 0.0.0.0:5173
`
	got := extractCandidatePorts(sample)
	want := []int{3000, 5173, 8080}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestTailLines(t *testing.T) {
	raw := "line1  \r\nline2\r\nline3\r\n\r\n  \n"
	got := tailLines(raw, 2)
	want := "line2\nline3"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMatchesPattern(t *testing.T) {
	if !matchesPattern("Server ready on :5173", `ready on :\d+`) {
		t.Fatal("expected regex match")
	}
	if !matchesPattern("bad [regex", "[regex") {
		t.Fatal("expected literal fallback match")
	}
}
