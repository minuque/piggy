package terminalpanel

import (
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var portPattern = regexp.MustCompile(`(?i)(?:https?://)?(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1\]):(\d{2,5})\b`)

func patternPorts(text string) []int {
	var out []int
	for _, m := range portPattern.FindAllStringSubmatch(text, -1) {
		port, _ := strconv.Atoi(m[1])
		if port >= 80 && port <= 65535 {
			out = append(out, port)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func TestCandidatePortsMatchThePattern(t *testing.T) {
	parts := []string{
		"localhost", "LocalHost", "127.0.0.1", "0.0.0.0", "[::1]", "http://", "https://", "localhos",
		":", ":", ":5173", ":80", ":79", ":65536", ":123456", ":3000", "3", "0", "a", "_", "-", "/", " ", "\n", "é", ".",
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 200000 {
		var b strings.Builder
		for range 1 + rng.IntN(8) {
			b.WriteString(parts[rng.IntN(len(parts))])
		}
		text := b.String()
		if got, want := extractCandidatePorts(text), patternPorts(text); !slices.Equal(got, want) {
			t.Fatalf("%q: got %v, want %v", text, got, want)
		}
	}
}
