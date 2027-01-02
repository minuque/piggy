package usage

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestEnglishMonthAndTaskCountReadNaturally(t *testing.T) {
	en := locales.In("en")
	for got, want := range map[string]string{
		en.UsageMonthShort("1"):  "Jan",
		en.UsageMonthShort("10"): "Oct",
		en.UsageMonthShort("12"): "Dec",
		en.WorkBarRunning(1):     "1 background task running",
		en.WorkBarRunning(3):     "3 background tasks running",
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
