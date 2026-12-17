package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/minuque/piggy/apps/desktop/internal/platform"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
)

const piLatestVersionURL = "https://pi.dev/api/latest-version"
const piUpdatePackage = "@earendil-works/pi-coding-agent"

var errPiCommandFailed = errors.New("pi update command failed")

type piWatcher struct {
	id int
	fn func(nativeui.PiUpdateInfo)
}

type PiUpdater struct {
	mu             sync.Mutex
	wg             sync.WaitGroup
	checking       bool
	info           nativeui.PiUpdateInfo
	watchers       []piWatcher
	nextWatcherID  int
	paths          RuntimePaths
	anyRunning     func() bool
	restartGateway func() (GatewayReadyInfo, error)
	onInstalled    func(version string)

	fetchLatest func(ctx context.Context) (string, error)
	runUpdate   func(ctx context.Context, info nativeui.PiUpdateInfo) error
	preflight   func() (string, PreflightReport)
	envGated    func() bool
}

type PiUpdaterOptions struct {
	AnyRunning     func() bool
	RestartGateway func() (GatewayReadyInfo, error)
	OnInstalled    func(version string)
}

func NewPiUpdater(paths RuntimePaths, opts PiUpdaterOptions) *PiUpdater {
	u := &PiUpdater{
		paths:          paths,
		anyRunning:     opts.AnyRunning,
		restartGateway: opts.RestartGateway,
		onInstalled:    opts.OnInstalled,
		fetchLatest:    fetchLatestPiVersion,
		runUpdate:      runPiSourceUpdate,
		envGated:       piVersionCheckGated,
	}
	u.preflight = func() (string, PreflightReport) {
		return RunPreflight(u.paths)
	}
	return u
}

func piVersionCheckGated() bool {
	return piEnvTruthy(os.Getenv("PI_OFFLINE")) || piEnvTruthy(os.Getenv("PI_SKIP_VERSION_CHECK"))
}

func piEnvTruthy(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return false
	}
	switch strings.ToLower(v) {
	case "0", "false", "no":
		return false
	}
	return true
}

func fetchLatestPiVersion(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, piLatestVersionURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "piggy-pi-updater")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}
	version := settings.TrimPiVersion(payload.Version)
	if version == "" {
		return "", errors.New("empty version in response")
	}
	return version, nil
}

func (u *PiUpdater) State() nativeui.PiUpdateInfo {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.info
}

func (u *PiUpdater) Watch(onChange func(nativeui.PiUpdateInfo)) func() {
	u.mu.Lock()
	u.nextWatcherID++
	id := u.nextWatcherID
	u.watchers = append(u.watchers, piWatcher{id: id, fn: onChange})
	info := u.info
	u.mu.Unlock()
	onChange(info)
	return func() {
		u.mu.Lock()
		defer u.mu.Unlock()
		for i, w := range u.watchers {
			if w.id == id {
				u.watchers = append(u.watchers[:i], u.watchers[i+1:]...)
				break
			}
		}
	}
}

func (u *PiUpdater) emitLocked() {
	info := u.info
	watchers := make([]func(nativeui.PiUpdateInfo), len(u.watchers))
	for i, w := range u.watchers {
		watchers[i] = w.fn
	}
	u.mu.Unlock()
	for _, w := range watchers {
		w(info)
	}
	u.mu.Lock()
}

func (u *PiUpdater) SyncReady(info GatewayReadyInfo) {
	u.mu.Lock()
	u.info.CurrentVersion = settings.TrimPiVersion(info.PiVersion)
	if info.PiSource != "" {
		u.info.Source = info.PiSource
	}
	if info.PiRoot != "" {
		u.info.Root = info.PiRoot
	}
	if info.NodeVersion != "" {
		u.info.NodeVersion = info.NodeVersion
	}
	switch u.info.Status {
	case settings.PiStatusUpdating, settings.PiStatusChecking, settings.PiStatusPendingRestart, settings.PiStatusError:
	default:
		u.info.Status = u.info.DeriveStatus()
	}
	u.emitLocked()
	u.mu.Unlock()
}

func (u *PiUpdater) wait() {
	u.wg.Wait()
}

func (u *PiUpdater) Check() {
	u.startCheck(false)
}

func (u *PiUpdater) CheckSilent() {
	u.startCheck(true)
}

func (u *PiUpdater) startCheck(silent bool) {
	if u.envGated != nil && u.envGated() {
		return
	}
	u.mu.Lock()
	if u.checking || u.info.Status == settings.PiStatusUpdating || u.info.Status == settings.PiStatusChecking {
		u.mu.Unlock()
		return
	}
	u.checking = true
	prev := u.info.Status
	if !silent {
		u.info.Status = settings.PiStatusChecking
		u.info.Stage = settings.PiStageNone
		u.info.Error = ""
		u.info.FailedAction = ""
		u.emitLocked()
	}
	u.wg.Add(1)
	u.mu.Unlock()
	go func() {
		defer u.wg.Done()
		u.runCheck(silent, prev)
	}()
}

func (u *PiUpdater) runCheck(silent bool, prev settings.PiUpdateStatus) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	latest, err := u.fetchLatest(ctx)
	cancel()

	u.mu.Lock()
	u.checking = false
	if err != nil {
		u.info.Stage = settings.PiStageNone
		if silent {
			u.mu.Unlock()
			return
		}
		u.info.Error = locales.PiCheckFailed(err.Error())
		u.info.FailedAction = "check"
		if prev == settings.PiStatusAvailable || prev == settings.PiStatusLatest || prev == settings.PiStatusCustom {
			u.info.Status = prev
		} else {
			u.info.Status = settings.PiStatusError
		}
		u.emitLocked()
		u.mu.Unlock()
		return
	}
	u.info.LatestVersion = settings.TrimPiVersion(latest)
	u.info.Checked = true
	u.info.Error = ""
	u.info.FailedAction = ""
	if u.info.Status != settings.PiStatusUpdating && u.info.Status != settings.PiStatusPendingRestart {
		u.info.Status = u.info.DeriveStatus()
	}
	u.emitLocked()
	u.mu.Unlock()
}

func (u *PiUpdater) Update() {
	u.mu.Lock()
	if u.checking || u.info.Status == settings.PiStatusUpdating || u.info.Status == settings.PiStatusChecking {
		u.mu.Unlock()
		return
	}
	if u.info.CurrentVersion == "" {
		u.mu.Unlock()
		return
	}
	if !u.info.CanAutoUpdate() {
		source := u.info.Source
		u.info.Status = settings.PiStatusError
		u.info.Error = locales.PiUpdateUnsupportedSource(source)
		u.info.FailedAction = "update"
		u.emitLocked()
		u.mu.Unlock()
		return
	}
	snapshot := u.info
	u.info.Status = settings.PiStatusUpdating
	u.info.Stage = settings.PiStageUpdating
	u.info.Error = ""
	u.info.FailedAction = ""
	u.emitLocked()
	u.wg.Add(1)
	u.mu.Unlock()
	go func() {
		defer u.wg.Done()
		u.runUpdateFlow(snapshot)
	}()
}

func (u *PiUpdater) runUpdateFlow(snapshot nativeui.PiUpdateInfo) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	err := u.runUpdate(ctx, snapshot)
	cancel()
	if err != nil {
		u.fail("update", piUpdateFailureText(err))
		return
	}

	u.mu.Lock()
	u.info.Stage = settings.PiStageVerifying
	u.emitLocked()
	u.mu.Unlock()

	platform.RefreshSystemPath()
	_, report := u.preflight()
	if !report.OK {
		u.fail("update", locales.PiVerifyFailed(preflightFailureDetail(report)))
		return
	}
	installed := ""
	if report.Pi != nil {
		installed = settings.TrimPiVersion(report.Pi.Version)
	}
	if installed == "" {
		u.fail("update", locales.PiVerifyFailed("missing installed Pi version"))
		return
	}
	if snapshot.LatestVersion != "" && snapshot.CurrentVersion != "" &&
		!settings.IsPiVersionNewer(installed, snapshot.CurrentVersion) &&
		installed != settings.TrimPiVersion(snapshot.LatestVersion) {
		u.fail("update", locales.PiVerifyFailed(fmt.Sprintf("v%s", installed)))
		return
	}

	u.mu.Lock()
	u.info.PendingVersion = installed
	if u.info.LatestVersion != "" && settings.IsPiVersionNewer(installed, u.info.LatestVersion) {
		u.info.LatestVersion = installed
	}
	if report.Pi != nil {
		if report.Pi.PackageDir != "" {
			u.info.Root = report.Pi.PackageDir
		}
		if report.Pi.Source != "" {
			u.info.Source = report.Pi.Source
		}
	}
	u.mu.Unlock()

	if u.anyRunning != nil && u.anyRunning() {
		u.mu.Lock()
		u.info.Status = settings.PiStatusPendingRestart
		u.info.Stage = settings.PiStageNone
		u.emitLocked()
		u.mu.Unlock()
		return
	}
	u.doRestart()
}

func (u *PiUpdater) Restart() {
	u.mu.Lock()
	canRestart := u.info.Status == settings.PiStatusPendingRestart ||
		(u.info.Status == settings.PiStatusError && u.info.FailedAction == "restart")
	if !canRestart {
		u.mu.Unlock()
		return
	}
	u.info.Status = settings.PiStatusUpdating
	u.info.Stage = settings.PiStageRestarting
	u.info.Error = ""
	u.info.FailedAction = ""
	u.emitLocked()
	u.wg.Add(1)
	u.mu.Unlock()
	go func() {
		defer u.wg.Done()
		u.doRestart()
	}()
}

func (u *PiUpdater) doRestart() {
	if u.restartGateway == nil {
		u.fail("restart", locales.PiUpdateCommandMissing())
		return
	}
	u.mu.Lock()
	u.info.Status = settings.PiStatusUpdating
	u.info.Stage = settings.PiStageRestarting
	u.emitLocked()
	u.mu.Unlock()

	ready, err := u.restartGateway()
	if err != nil {
		u.fail("restart", locales.PiRestartFailed(err.Error()))
		return
	}
	u.mu.Lock()
	if ready.PiVersion != "" {
		u.info.CurrentVersion = settings.TrimPiVersion(ready.PiVersion)
	}
	if ready.PiSource != "" {
		u.info.Source = ready.PiSource
	}
	if ready.PiRoot != "" {
		u.info.Root = ready.PiRoot
	}
	if ready.NodeVersion != "" {
		u.info.NodeVersion = ready.NodeVersion
	}
	u.info.PendingVersion = ""
	u.info.Checked = true
	u.info.Error = ""
	u.info.FailedAction = ""
	u.info.Stage = settings.PiStageNone
	u.info.Status = u.info.DeriveStatus()
	version := u.info.CurrentVersion
	u.emitLocked()
	u.mu.Unlock()
	if u.onInstalled != nil && version != "" {
		u.onInstalled(version)
	}
}

func (u *PiUpdater) fail(action, message string) {
	u.mu.Lock()
	u.info.Status = settings.PiStatusError
	u.info.Stage = settings.PiStageNone
	u.info.Error = message
	u.info.FailedAction = action
	u.emitLocked()
	u.mu.Unlock()
}

func piUpdateFailureText(err error) string {
	if errors.Is(err, errPiCommandFailed) {
		detail := strings.TrimSpace(strings.TrimPrefix(err.Error(), errPiCommandFailed.Error()))
		detail = strings.TrimPrefix(detail, ":")
		detail = strings.TrimSpace(detail)
		if detail == "" {
			detail = err.Error()
		}
		return locales.PiUpdateCommandFailed(detail)
	}
	return err.Error()
}

func preflightFailureDetail(report PreflightReport) string {
	var parts []string
	for _, c := range report.Checks {
		if c.OK {
			continue
		}
		text := c.Summary
		if c.Detail != "" {
			text += ": " + c.Detail
		}
		parts = append(parts, text)
	}
	if len(parts) == 0 {
		return "preflight failed"
	}
	return strings.Join(parts, "; ")
}

func runPiSourceUpdate(ctx context.Context, info nativeui.PiUpdateInfo) error {
	if !info.CanAutoUpdate() {
		return errors.New(locales.PiUpdateUnsupportedSource(info.Source))
	}
	nodePath, err := ResolveNodeExecutable()
	if err != nil {
		return err
	}
	switch strings.TrimSpace(info.Source) {
	case "global":
		npmPath := resolveNpmForNode(nodePath)
		return runPiUpdateCommand(ctx, npmPath, []string{"install", "-g", piUpdatePackage + "@latest"}, nil, filepath.Dir(nodePath))
	default:
		root := strings.TrimSpace(info.Root)
		if root == "" {
			return errors.New(locales.PiUpdateCommandMissing())
		}
		cliPath := piCliPathForPackageDir(root)
		if cliPath == "" {
			return errors.New(locales.PiUpdateCommandMissing())
		}
		var envExtra []string
		if managedRoot := managedInstallRootForPackageDir(root); managedRoot != "" {
			envExtra = append(envExtra, "PI_MANAGED_INSTALL_ROOT="+managedRoot)
		}
		return runPiUpdateCommand(ctx, nodePath, []string{cliPath, "update", "self"}, envExtra, "")
	}
}

func runPiUpdateCommand(ctx context.Context, name string, args []string, envExtra []string, pathPrepend string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	platform.ConfigureChildProcess(cmd)
	env := os.Environ()
	if pathPrepend != "" {
		env = prependPathEnv(env, pathPrepend)
	}
	cmd.Env = append(env, envExtra...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		detail := tailLines(string(out), 3)
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("%w: %s", errPiCommandFailed, detail)
	}
	return nil
}

func prependPathEnv(env []string, dir string) []string {
	sep := string(os.PathListSeparator)
	for i, kv := range env {
		if strings.HasPrefix(strings.ToUpper(kv), "PATH=") {
			env[i] = kv[:5] + dir + sep + kv[5:]
			return env
		}
	}
	return append(env, "PATH="+dir)
}

func tailLines(text string, n int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	var kept []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			kept = append(kept, line)
		}
	}
	if len(kept) > n {
		kept = kept[len(kept)-n:]
	}
	joined := strings.Join(kept, " ")
	if len(joined) > 400 {
		joined = joined[len(joined)-400:]
	}
	return joined
}

func managedInstallRootForPackageDir(packageDir string) string {
	nm := filepath.Dir(filepath.Dir(packageDir))
	releaseDir := filepath.Dir(nm)
	releasesDir := filepath.Dir(releaseDir)
	root := filepath.Dir(releasesDir)
	if filepath.Base(releasesDir) != "releases" || filepath.Base(nm) != "node_modules" {
		return ""
	}
	markerPath := filepath.Join(root, "managed-install.json")
	raw, err := os.ReadFile(markerPath)
	if err != nil {
		return ""
	}
	var marker struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(raw, &marker); err != nil || marker.Kind != "pi-managed-install" {
		return ""
	}
	return root
}

func piCliPathForPackageDir(packageDir string) string {
	if cli := piBinFromPackageDir(packageDir); cli != "" {
		return cli
	}
	for _, rel := range []string{filepath.Join("dist", "bundle", "cli.js"), filepath.Join("dist", "cli.js")} {
		candidate := filepath.Join(packageDir, rel)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}

func piBinFromPackageDir(packageDir string) string {
	raw, err := os.ReadFile(filepath.Join(packageDir, "package.json"))
	if err != nil {
		return ""
	}
	var pkg struct {
		Bin json.RawMessage `json:"bin"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil || len(pkg.Bin) == 0 {
		return ""
	}
	var rel string
	var asString string
	if err := json.Unmarshal(pkg.Bin, &asString); err == nil {
		rel = asString
	} else {
		var asMap map[string]string
		if err := json.Unmarshal(pkg.Bin, &asMap); err != nil {
			return ""
		}
		rel = asMap["pi"]
	}
	if rel == "" {
		return ""
	}
	candidate := filepath.Join(packageDir, filepath.FromSlash(rel))
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	return ""
}
