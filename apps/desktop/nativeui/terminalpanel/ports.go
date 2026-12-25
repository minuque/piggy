package terminalpanel

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	portDigitsMin = 2
	portDigitsMax = 5
)

var localHosts = []string{"localhost", "127.0.0.1", "0.0.0.0", "[::1]"}

func isWordByte(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func endsWithLocalHost(text string) bool {
	return slices.ContainsFunc(localHosts, func(host string) bool {
		return len(text) >= len(host) && strings.EqualFold(text[len(text)-len(host):], host)
	})
}

func portDigits(text string) int {
	n := 0
	for n < len(text) && '0' <= text[n] && text[n] <= '9' {
		n++
	}
	if n < portDigitsMin || n > portDigitsMax || n < len(text) && isWordByte(text[n]) {
		return 0
	}
	return n
}

func extractCandidatePorts(text string) []int {
	var out []int
	matched := 0
	for at := 0; ; {
		i := strings.IndexByte(text[at:], ':')
		if i < 0 {
			break
		}
		colon := at + i
		at = colon + 1
		n := portDigits(text[at:])
		if n == 0 || !endsWithLocalHost(text[matched:colon]) {
			continue
		}
		port, _ := strconv.Atoi(text[at : at+n])
		at += n
		matched = at
		if port >= 80 && port <= 65535 && !slices.Contains(out, port) {
			out = append(out, port)
		}
	}
	slices.Sort(out)
	return out
}

func probeListeningPorts(candidates []int) []int {
	if len(candidates) == 0 {
		return nil
	}
	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		live []int
	)
	for _, port := range candidates {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			if isPortListening(p) {
				mu.Lock()
				live = append(live, p)
				mu.Unlock()
			}
		}(port)
	}
	wg.Wait()
	slices.Sort(live)
	return live
}

func isPortListening(port int) bool {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	conn, err := net.DialTimeout("tcp", addr, 60*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		return true
	}
	addr6 := fmt.Sprintf("[::1]:%d", port)
	conn6, err6 := net.DialTimeout("tcp", addr6, 60*time.Millisecond)
	if err6 == nil {
		_ = conn6.Close()
		return true
	}
	return false
}
