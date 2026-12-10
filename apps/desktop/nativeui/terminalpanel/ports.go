package terminalpanel

import (
	"fmt"
	"net"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"
)

var reLocalHostPort = regexp.MustCompile(`(?i)(?:https?://)?(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1\]):(\d{2,5})\b`)

func extractCandidatePorts(text string) []int {
	if text == "" {
		return nil
	}
	matches := reLocalHostPort.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[int]struct{}, len(matches))
	out := make([]int, 0, len(matches))
	for _, m := range matches {
		port, err := strconv.Atoi(m[1])
		if err != nil || port < 80 || port > 65535 {
			continue
		}
		if _, ok := seen[port]; ok {
			continue
		}
		seen[port] = struct{}{}
		out = append(out, port)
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
