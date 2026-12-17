//go:build !windows

package platform

import (
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func cpuPercentScale() float64 { return 1 }

func AppProcessIDs(self, gateway int) []int { return compactPIDs(self, gateway) }

func parsePsTime(raw string) (time.Duration, bool) {
	var secs float64
	if d, rest, ok := strings.Cut(raw, "-"); ok {
		n, err := strconv.ParseFloat(d, 64)
		if err != nil {
			return 0, false
		}
		secs, raw = n*86400, rest
	}
	var clock float64
	for _, f := range strings.Split(raw, ":") {
		n, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return 0, false
		}
		clock = clock*60 + n
	}
	return time.Duration((secs + clock) * float64(time.Second)), true
}

func readProcessSamples(pids []int) map[int]procSample {
	ids := make([]string, len(pids))
	for i, pid := range pids {
		ids[i] = strconv.Itoa(pid)
	}
	raw, _ := exec.Command("ps", "-o", "pid=,rss=,time=", "-p", strings.Join(ids, ",")).Output()
	out := make(map[int]procSample, len(pids))
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		rss, err2 := strconv.ParseUint(f[1], 10, 64)
		cpu, ok := parsePsTime(f[2])
		if err1 != nil || err2 != nil || !ok {
			continue
		}
		out[pid] = procSample{cpu: cpu, memory: rss * 1024}
	}
	return out
}
