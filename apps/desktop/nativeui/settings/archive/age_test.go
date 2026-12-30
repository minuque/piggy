package archive

import (
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestArchivedAgeReadsAsPast(t *testing.T) {
	now := time.UnixMilli(1_800_000_000_000)
	const day = 24 * time.Hour
	for age, want := range map[time.Duration]string{
		-time.Hour:       locales.AgeNow(),
		30 * time.Second: locales.AgeNow(),
		5 * time.Minute:  locales.ArchiveAgeMinutes(5),
		3 * time.Hour:    locales.ArchiveAgeHours(3),
		6 * day:          locales.ArchiveAgeDays(6),
		28 * 7 * day:     locales.ArchiveAgeWeeks(28),
		800 * day:        locales.ArchiveAgeYears(2),
	} {
		if got := archivedAge(now.Add(-age).UnixMilli(), now); got != want {
			t.Errorf("archivedAge(%v ago) = %q, want %q", age, got, want)
		}
	}
	if got := archivedAge(0, now); got != "" {
		t.Errorf("archivedAge(0) = %q, want empty", got)
	}
}
