package runtime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
)

func newTestPiUpdater(info nativeui.PiUpdateInfo) *PiUpdater {
	u := &PiUpdater{
		anyRunning:  func() bool { return false },
		fetchLatest: func(ctx context.Context) (string, error) { return "1.8.0", nil },
		runUpdate:   func(ctx context.Context, info nativeui.PiUpdateInfo) error { return nil },
		envGated:    func() bool { return false },
	}
	u.info = info
	u.preflight = func() (string, PreflightReport) {
		return "", PreflightReport{OK: true, Pi: &PiLocation{Version: "1.8.0", PackageDir: "/new/root", Source: info.Source}}
	}
	return u
}

func managedInfo() nativeui.PiUpdateInfo {
	return nativeui.PiUpdateInfo{
		CurrentVersion: "1.7.0",
		LatestVersion:  "1.8.0",
		Source:         "managed",
		Root:           "/old/root",
		Status:         settings.PiStatusAvailable,
		Checked:        true,
	}
}

func TestPiUpdaterCheckAvailableAndLatest(t *testing.T) {
	u := newTestPiUpdater(managedInfo())
	u.info.LatestVersion = ""
	u.info.Status = settings.PiStatusUnknown
	u.info.Checked = false
	u.Check()
	u.wait()
	if got := u.State(); got.Status != settings.PiStatusAvailable || got.LatestVersion != "1.8.0" {
		t.Fatalf("after check: %+v", got)
	}

	u.fetchLatest = func(ctx context.Context) (string, error) { return "1.7.0", nil }
	u.Check()
	u.wait()
	if got := u.State(); got.Status != settings.PiStatusLatest {
		t.Fatalf("after latest check: %+v", got)
	}
}

func TestPiUpdaterSilentCheckIsTrulyQuiet(t *testing.T) {
	u := newTestPiUpdater(managedInfo())
	u.info.LatestVersion = ""
	u.info.Status = settings.PiStatusUnknown
	u.info.Checked = false
	u.fetchLatest = func(ctx context.Context) (string, error) { return "", errors.New("network down") }
	var seen []settings.PiUpdateStatus
	off := u.Watch(func(info nativeui.PiUpdateInfo) {
		seen = append(seen, info.Status)
	})
	defer off()
	u.CheckSilent()
	u.wait()
	got := u.State()
	if got.Status != settings.PiStatusUnknown || got.Error != "" {
		t.Fatalf("silent failure must stay unknown without error: %+v", got)
	}
	for _, st := range seen {
		if st == settings.PiStatusChecking {
			t.Fatalf("silent check must not emit checking state: %v", seen)
		}
	}
	u.Check()
	u.wait()
	got = u.State()
	if got.Status != settings.PiStatusError || got.FailedAction != "check" || !strings.Contains(got.Error, "network down") {
		t.Fatalf("manual failure must surface check error: %+v", got)
	}
}

func TestPiUpdaterCheckSkippedWhenGated(t *testing.T) {
	u := newTestPiUpdater(managedInfo())
	u.envGated = func() bool { return true }
	called := false
	u.fetchLatest = func(ctx context.Context) (string, error) { called = true; return "9.9.9", nil }
	u.Check()
	u.wait()
	if called {
		t.Fatal("gated check must not fetch")
	}
}

func TestPiUpdaterUpdateIsNonBlockingAndAutoRestarts(t *testing.T) {
	u := newTestPiUpdater(managedInfo())
	started := make(chan struct{})
	release := make(chan struct{})
	u.runUpdate = func(ctx context.Context, info nativeui.PiUpdateInfo) error {
		close(started)
		<-release
		return nil
	}
	restarted := false
	installed := ""
	u.restartGateway = func() (GatewayReadyInfo, error) {
		restarted = true
		return GatewayReadyInfo{PiVersion: "1.8.0", PiSource: "managed", PiRoot: "/new/root"}, nil
	}
	u.onInstalled = func(version string) { installed = version }
	u.Update()
	<-started
	if got := u.State(); got.Status != settings.PiStatusUpdating || got.Stage != settings.PiStageUpdating {
		t.Fatalf("while updating: %+v", got)
	}
	close(release)
	u.wait()
	got := u.State()
	if !restarted {
		t.Fatal("expected seamless restart when no session is running")
	}
	if got.Status != settings.PiStatusLatest || got.CurrentVersion != "1.8.0" || got.Stage != settings.PiStageNone {
		t.Fatalf("after auto restart: %+v", got)
	}
	if installed != "1.8.0" {
		t.Fatalf("onInstalled = %q", installed)
	}
}

func TestPiUpdaterUpdatePendingRestartThenRestart(t *testing.T) {
	u := newTestPiUpdater(managedInfo())
	u.anyRunning = func() bool { return true }
	restarted := false
	u.restartGateway = func() (GatewayReadyInfo, error) {
		restarted = true
		return GatewayReadyInfo{PiVersion: "1.8.0", PiSource: "managed", PiRoot: "/new/root"}, nil
	}
	u.Update()
	u.wait()
	got := u.State()
	if restarted {
		t.Fatal("must not restart while a session is running")
	}
	if got.Status != settings.PiStatusPendingRestart || got.Root != "/new/root" || got.PendingVersion != "1.8.0" {
		t.Fatalf("expected pending-restart with new root: %+v", got)
	}
	u.Restart()
	u.wait()
	got = u.State()
	if !restarted || got.Status != settings.PiStatusLatest || got.CurrentVersion != "1.8.0" || got.PendingVersion != "" {
		t.Fatalf("after explicit restart: %+v restarted=%v", got, restarted)
	}
}

func TestPiUpdaterRestartFailureAllowsRetryRestart(t *testing.T) {
	u := newTestPiUpdater(managedInfo())
	attempts := 0
	u.restartGateway = func() (GatewayReadyInfo, error) {
		attempts++
		if attempts == 1 {
			return GatewayReadyInfo{}, errors.New("port busy")
		}
		return GatewayReadyInfo{PiVersion: "1.8.0", PiSource: "managed", PiRoot: "/new/root"}, nil
	}
	u.Update()
	u.wait()
	got := u.State()
	if got.Status != settings.PiStatusError || got.FailedAction != "restart" {
		t.Fatalf("expected restart failure action: %+v", got)
	}
	u.Restart()
	u.wait()
	got = u.State()
	if attempts != 2 || got.Status != settings.PiStatusLatest || got.CurrentVersion != "1.8.0" {
		t.Fatalf("expected retry restart to succeed: attempts=%d %+v", attempts, got)
	}
}

func TestPiUpdaterUpdateFailureKeepsError(t *testing.T) {
	u := newTestPiUpdater(managedInfo())
	u.runUpdate = func(ctx context.Context, info nativeui.PiUpdateInfo) error {
		return fmt.Errorf("%w: exploded", errPiCommandFailed)
	}
	u.Update()
	u.wait()
	got := u.State()
	if got.Status != settings.PiStatusError || got.FailedAction != "update" || !strings.Contains(got.Error, "exploded") || got.Stage != settings.PiStageNone {
		t.Fatalf("expected error state with detail: %+v", got)
	}
}

func TestPiUpdaterVerifyFailureAndUnchangedVersion(t *testing.T) {
	u := newTestPiUpdater(managedInfo())
	u.preflight = func() (string, PreflightReport) {
		return "", PreflightReport{OK: false, Checks: []RuntimeCheckItem{{ID: "session-version", OK: false, Summary: "session mismatch"}}}
	}
	u.Update()
	u.wait()
	got := u.State()
	if got.Status != settings.PiStatusError || !strings.Contains(got.Error, "session mismatch") {
		t.Fatalf("expected verify error: %+v", got)
	}

	u2 := newTestPiUpdater(managedInfo())
	u2.preflight = func() (string, PreflightReport) {
		return "", PreflightReport{OK: true, Pi: &PiLocation{Version: "1.7.0", PackageDir: "/old/root", Source: "managed"}}
	}
	u2.Update()
	u2.wait()
	got = u2.State()
	if got.Status != settings.PiStatusError || got.LatestVersion != "1.8.0" {
		t.Fatalf("unchanged installed version must fail verify and preserve latest: %+v", got)
	}
}

func TestPiUpdaterCustomSourceCannotUpdate(t *testing.T) {
	info := managedInfo()
	info.Source = "env"
	info.Status = settings.PiStatusCustom
	u := newTestPiUpdater(info)
	called := false
	u.runUpdate = func(ctx context.Context, info nativeui.PiUpdateInfo) error { called = true; return nil }
	u.Update()
	u.wait()
	if called {
		t.Fatal("custom source must never run the update command")
	}
	if got := u.State(); got.Status != settings.PiStatusError {
		t.Fatalf("expected unsupported error: %+v", got)
	}
}

func TestPiUpdaterSyncReadyDerivesCustom(t *testing.T) {
	u := newTestPiUpdater(nativeui.PiUpdateInfo{})
	u.SyncReady(GatewayReadyInfo{PiVersion: "v1.7.0", PiSource: "env", PiRoot: "/custom", NodeVersion: "v24.0.0"})
	got := u.State()
	if got.CurrentVersion != "1.7.0" || got.Status != settings.PiStatusCustom || got.Root != "/custom" {
		t.Fatalf("after sync: %+v", got)
	}
}

func TestPiEnvTruthy(t *testing.T) {
	for _, v := range []string{"", "0", "false", "no", " FALSE "} {
		if piEnvTruthy(v) {
			t.Fatalf("%q must be falsy", v)
		}
	}
	for _, v := range []string{"1", "true", "yes"} {
		if !piEnvTruthy(v) {
			t.Fatalf("%q must be truthy", v)
		}
	}
}

func TestManagedInstallRootForPackageDir(t *testing.T) {
	root := t.TempDir()
	pkgDir := filepath.Join(root, "releases", "1.9.0", "node_modules", "@earendil-works", "pi-coding-agent")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := managedInstallRootForPackageDir(pkgDir); got != "" {
		t.Fatalf("without marker got %q, want empty", got)
	}
	if err := os.WriteFile(filepath.Join(root, "managed-install.json"), []byte(`{"kind":"pi-managed-install"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := managedInstallRootForPackageDir(pkgDir); got != root {
		t.Fatalf("got %q, want %q", got, root)
	}
	plain := filepath.Join(t.TempDir(), "node_modules", "@earendil-works", "pi-coding-agent")
	if got := managedInstallRootForPackageDir(plain); got != "" {
		t.Fatalf("plain npm layout got %q, want empty", got)
	}
}

func TestPiCliPathForPackageDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "dist", "bundle"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "dist", "bundle", "cli.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"bin":{"pi":"dist/bundle/cli.js"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "dist", "bundle", "cli.js")
	if got := piCliPathForPackageDir(dir); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestTailLines(t *testing.T) {
	got := tailLines("one\ntwo\n\nthree\nfour", 2)
	if got != "three four" {
		t.Fatalf("tailLines = %q", got)
	}
}
