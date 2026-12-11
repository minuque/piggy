package main

import (
	"os"
	"sync"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui"
)

type procSample struct {
	cpu    time.Duration
	memory uint64
}

type processSampler struct {
	mu     sync.Mutex
	prev   map[int]time.Duration
	prevAt time.Time
}

func (s *processSampler) sample(pids []int) (nativeui.ProcessUsage, bool) {
	samples := readProcessSamples(pids)
	if len(samples) == 0 {
		return nativeui.ProcessUsage{}, false
	}
	now := time.Now()
	usage := nativeui.ProcessUsage{CPU: -1}
	cpu := make(map[int]time.Duration, len(samples))
	for pid, sm := range samples {
		usage.Memory += sm.memory
		cpu[pid] = sm.cpu
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if wall := now.Sub(s.prevAt); !s.prevAt.IsZero() && wall > 0 {
		var used time.Duration
		for pid, c := range cpu {
			if p, ok := s.prev[pid]; ok && c >= p {
				used += c - p
			}
		}
		usage.CPU = float64(used) / float64(wall) * 100 / cpuPercentScale()
	}
	s.prev = cpu
	s.prevAt = now
	return usage, true
}

func compactPIDs(self, gateway int) []int {
	if gateway > 0 {
		return []int{self, gateway}
	}
	return []int{self}
}

func (a *AppController) processUsage() (nativeui.ProcessUsage, bool) {
	gateway := 0
	a.mu.Lock()
	if gw := a.gateway; gw != nil && gw.cmd != nil && gw.cmd.Process != nil {
		gateway = gw.cmd.Process.Pid
	}
	a.mu.Unlock()
	return a.sampler.sample(appProcessIDs(os.Getpid(), gateway))
}
