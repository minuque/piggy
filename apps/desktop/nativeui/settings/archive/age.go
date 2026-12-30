package archive

import (
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
)

func archivedAge(tsMs int64, now time.Time) string {
	if tsMs <= 0 {
		return ""
	}
	d := max(now.Sub(time.UnixMilli(tsMs)), 0)
	const day = 24 * time.Hour
	switch {
	case d < time.Minute:
		return locales.AgeNow()
	case d < time.Hour:
		return locales.ArchiveAgeMinutes(int(d / time.Minute))
	case d < day:
		return locales.ArchiveAgeHours(int(d / time.Hour))
	case d < 7*day:
		return locales.ArchiveAgeDays(int(d / day))
	case d < 365*day:
		return locales.ArchiveAgeWeeks(int(d / (7 * day)))
	}
	return locales.ArchiveAgeYears(int(d / (365 * day)))
}
