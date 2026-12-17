package platform

import (
	"sync"
	"time"
)

type ProcessUsage struct {
	CPU    float64
	Memory uint64
}

type procSample struct {
	cpu    time.Duration
	memory uint64
}

type ProcessSampler struct {
	mu     sync.Mutex
	prev   map[int]time.Duration
	prevAt time.Time
}

func NewProcessSampler() *ProcessSampler {
	return &ProcessSampler{}
}

func (s *ProcessSampler) Sample(pids []int) (ProcessUsage, bool) {
	samples := readProcessSamples(pids)
	if len(samples) == 0 {
		return ProcessUsage{}, false
	}
	now := time.Now()
	usage := ProcessUsage{CPU: -1}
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
