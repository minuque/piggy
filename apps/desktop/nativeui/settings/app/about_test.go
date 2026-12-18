package app

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestAppUpdateStatusText(t *testing.T) {
	if got := appUpdateStatusText(AppUpdateInfo{Latest: "v0.5.0"}); got != locales.AboutUpdateAvailable("0.5.0") {
		t.Fatalf("got %q want %q", got, locales.AboutUpdateAvailable("0.5.0"))
	}
	if got := appUpdateStatusText(AppUpdateInfo{Checked: true}); got != locales.AboutUpToDate() {
		t.Fatalf("got %q want %q", got, locales.AboutUpToDate())
	}
	if got := versionLabel("0.4.5"); got != "v0.4.5" {
		t.Fatalf("got %q want v0.4.5", got)
	}
	if got := versionLabel("v0.4.5"); got != "v0.4.5" {
		t.Fatalf("got %q want v0.4.5", got)
	}
}
