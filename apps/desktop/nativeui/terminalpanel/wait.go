package terminalpanel

import (
	"fmt"
	"regexp"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const (
	waitQuiet   = "quiet"
	waitExit    = "exit"
	waitNone    = "none"
	waitMatch   = "match"
	waitTimeout = "timeout"

	openTimeout = 10 * time.Second
	sendTimeout = 5 * time.Second
	readTimeout = 10 * time.Second
	maxTimeout  = 120 * time.Second

	pollEvery   = 80 * time.Millisecond
	pollCost    = 4
	quietWindow = 400 * time.Millisecond
	openGrace   = 3 * time.Second
	sendGrace   = time.Second
)

type observation struct {
	text   string
	alt    bool
	exited bool
	closed bool
}

type waitSpec struct {
	mode    string
	match   *regexp.Regexp
	timeout time.Duration
	grace   time.Duration
}

func parseWait(call gateway.HostCall, mode string, timeout, grace time.Duration) (waitSpec, error) {
	spec := waitSpec{mode: mode, timeout: timeout, grace: grace}
	switch call.Wait {
	case "":
	case waitQuiet, waitExit, waitNone:
		spec.mode = call.Wait
	default:
		return spec, fmt.Errorf("unknown wait %q: use quiet, exit or none", call.Wait)
	}
	if call.Match != "" {
		flags := "(?m)"
		if call.IgnoreCase {
			flags = "(?mi)"
		}
		re, err := regexp.Compile(flags + call.Match)
		if err != nil {
			return spec, fmt.Errorf("invalid match: %w", err)
		}
		spec.match = re
		spec.mode = waitMatch
	}
	if call.TimeoutMs > 0 {
		spec.timeout = min(time.Duration(call.TimeoutMs)*time.Millisecond, maxTimeout)
	}
	return spec, nil
}

func (w waitSpec) run(base observation, from readCursor, observe func() observation) (observation, string) {
	start := time.Now()
	changedAt, idle := start, max(w.grace, quietWindow)
	last, checked := base, false
	for {
		polledAt := time.Now()
		cur := observe()
		if cur.closed {
			return cur, waitExit
		}
		changed := cur.text != last.text || cur.alt != last.alt
		if changed {
			last, changedAt, idle = cur, polledAt, quietWindow
		}
		if w.match != nil && (changed || !checked) && w.match.MatchString(freshText(base, from, cur)) {
			return cur, waitMatch
		}
		checked = true
		switch {
		case w.mode == waitNone:
			return cur, waitNone
		case cur.exited:
			return cur, waitExit
		case w.mode == waitQuiet && polledAt.Sub(changedAt) >= idle:
			return cur, waitQuiet
		case polledAt.Sub(start) >= w.timeout:
			return cur, waitTimeout
		}
		pause := max(pollEvery, pollCost*time.Since(polledAt))
		time.Sleep(min(pause, max(0, time.Until(start.Add(w.timeout)))))
	}
}

func freshText(base observation, from readCursor, cur observation) string {
	if !cur.alt {
		return from.since(cur.text)
	}
	if base.alt && base.text == cur.text {
		return ""
	}
	return cur.text
}
