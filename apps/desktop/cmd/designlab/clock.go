package main

import "time"

var labFrozenAt time.Time

var labT0 = labNow().Add(-2 * time.Hour).UnixMilli()

func labNow() time.Time {
	if labFrozenAt.IsZero() {
		return time.Now()
	}
	return labFrozenAt
}

func freezeLabClock() {
	labFrozenAt = time.Date(2026, time.June, 15, 14, 30, 0, 0, time.Local)
	labT0 = labNow().Add(-2 * time.Hour).UnixMilli()
}
