package runtime

import (
	"archive/zip"
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/minuque/piggy/apps/desktop/internal/platform"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
)

const (
	portableNodeVersion    = "24.22.1"
	officialNpmRegistry    = "https://registry.npmjs.org"
	cnNpmRegistry          = "https://registry.npmmirror.com"
	piInstallScriptUnix    = "https://pi.dev/install.sh"
	piInstallScriptWindows = "https://pi.dev/install.ps1"
)

type RuntimeLogLine struct {
	Level  string `json:"level"`
	Text   string `json:"text"`
	Target string `json:"target,omitempty"`
}

type RuntimeStateSnapshot struct {
	Report        PreflightReport   `json:"report"`
	Installing    bool              `json:"installing"`
	ActiveTarget  string            `json:"activeTarget,omitempty"`
	Progress      int               `json:"progress"`
	Mirror        string            `json:"mirror"`
	Error         string            `json:"error,omitempty"`
	JustInstalled bool              `json:"justInstalled"`
	Commands      map[string]string `json:"commands"`
	Logs          []RuntimeLogLine  `json:"logs"`
}

var (
	eventRuntimeState = mygo.NewEvent[RuntimeStateSnapshot]("piggy:runtime:state")
	eventRuntimeLog   = mygo.NewEvent[RuntimeLogLine]("piggy:runtime:log")
)

type RuntimeInstaller struct {
	mu            sync.Mutex
	paths         RuntimePaths
	win           func() *mygo.Window
	report        PreflightReport
	installing    bool
	activeTarget  string
	progress      int
	mirror        string
	lastError     string
	justInstalled bool
	logs          []RuntimeLogLine
	cancelFn      context.CancelFunc
	activePID     int
	onChange      func(RuntimeStateSnapshot)
}

func (r *RuntimeInstaller) SetOnChange(fn func(RuntimeStateSnapshot)) {
	r.mu.Lock()
	r.onChange = fn
	r.mu.Unlock()
}

func NewRuntimeInstaller(paths RuntimePaths, win func() *mygo.Window) *RuntimeInstaller {
	return &RuntimeInstaller{
		paths:  paths,
		win:    win,
		mirror: "official",
	}
}

func portableNodeDir() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "piggy", "node")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".piggy", "node")
}

func portableNodeDownloadURL(goarch string, mirror string) string {
	arch := "x64"
	if goarch == "arm64" {
		arch = "arm64"
	}
	base := "https://nodejs.org/dist"
	if mirror == "cn" {
		base = "https://npmmirror.com/mirrors/node"
	}
	return fmt.Sprintf("%s/v%s/node-v%s-win-%s.zip", base, portableNodeVersion, portableNodeVersion, arch)
}

func piInstallCommand(goos string, mirror string) string {
	if goos == "windows" {
		if mirror == "cn" {
			return `powershell -c "[Environment]::SetEnvironmentVariable('npm_config_registry','` + cnNpmRegistry + `','Process'); irm ` + piInstallScriptWindows + ` | iex"`
		}
		return `powershell -c "irm ` + piInstallScriptWindows + ` | iex"`
	}
	if mirror == "cn" {
		return "curl -fsSL " + piInstallScriptUnix + " | npm_config_registry=" + cnNpmRegistry + " sh"
	}
	return "curl -fsSL " + piInstallScriptUnix + " | sh"
}

func hasWingetOnWindows() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	_, err := exec.LookPath("winget")
	return err == nil
}

func installCommandsFor(goos string, mirror string) map[string]string {
	return installCommandsForEnv(goos, mirror, runtime.GOARCH, true)
}

func installCommandsForEnv(goos string, mirror string, goarch string, hasWinget bool) map[string]string {
	piCmd := piInstallCommand(goos, mirror)
	switch goos {
	case "windows":
		if !hasWinget {
			nodeURL := portableNodeDownloadURL(goarch, mirror)
			return map[string]string{
				"node": fmt.Sprintf(`mkdir "%%LOCALAPPDATA%%\piggy\node" 2>nul & curl.exe -fL %s -o "%%TEMP%%\piggy-node.zip" && tar.exe -xf "%%TEMP%%\piggy-node.zip" --strip-components=1 -C "%%LOCALAPPDATA%%\piggy\node"`, nodeURL),
				"pi":   piCmd,
			}
		}
		return map[string]string{
			"node": "winget install -e --id OpenJS.NodeJS.LTS --silent",
			"pi":   piCmd,
		}
	case "darwin":
		return map[string]string{
			"node": "brew install node",
			"pi":   piCmd,
		}
	default:
		return map[string]string{
			"node": "curl -fsSL https://fnm.vercel.app/install | bash && fnm install 24",
			"pi":   piCmd,
		}
	}
}

func (r *RuntimeInstaller) SetReport(report PreflightReport) {
	r.mu.Lock()
	r.report = report
	snap := r.snapshotLocked()
	r.mu.Unlock()
	r.emitState(snap)
}

func (r *RuntimeInstaller) MarkJustInstalled(v bool) {
	r.mu.Lock()
	r.justInstalled = v
	r.mu.Unlock()
}

func (r *RuntimeInstaller) Snapshot() RuntimeStateSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.snapshotLocked()
}

func (r *RuntimeInstaller) snapshotLocked() RuntimeStateSnapshot {
	logsCopy := make([]RuntimeLogLine, len(r.logs))
	copy(logsCopy, r.logs)
	commands := installCommandsForEnv(runtime.GOOS, r.mirror, runtime.GOARCH, hasWingetOnWindows())
	if pi := r.report.OutdatedPi(); pi != nil {
		commands["pi-version"] = settings.PiManualCommandFor(pi.Source)
	}
	return RuntimeStateSnapshot{
		Report:        r.report,
		Installing:    r.installing,
		ActiveTarget:  r.activeTarget,
		Progress:      r.progress,
		Mirror:        r.mirror,
		Error:         r.lastError,
		JustInstalled: r.justInstalled,
		Commands:      commands,
		Logs:          logsCopy,
	}
}

func (r *RuntimeInstaller) emitState(snap RuntimeStateSnapshot) {
	r.mu.Lock()
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
	if w := r.win(); w != nil && !w.IsDestroyed() {
		_ = eventRuntimeState.Emit(w, snap)
	}
}

func (r *RuntimeInstaller) appendLog(level, text, target string) {
	line := RuntimeLogLine{Level: level, Text: text, Target: target}
	r.mu.Lock()
	if len(r.logs) >= 300 {
		r.logs = append(r.logs[1:], line)
	} else {
		r.logs = append(r.logs, line)
	}
	cb := r.onChange
	var snap RuntimeStateSnapshot
	if cb != nil {
		snap = r.snapshotLocked()
	}
	r.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
	if w := r.win(); w != nil && !w.IsDestroyed() {
		_ = eventRuntimeLog.Emit(w, line)
	}
}

func (r *RuntimeInstaller) Check() RuntimeStateSnapshot {
	platform.RefreshSystemPath()
	_, report := RunPreflight(r.paths)
	r.mu.Lock()
	r.report = report
	if report.OK {
		r.lastError = ""
	}
	snap := r.snapshotLocked()
	r.mu.Unlock()
	r.emitState(snap)
	return snap
}

func (r *RuntimeInstaller) Cancel() {
	r.mu.Lock()
	cancel := r.cancelFn
	pid := r.activePID
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if pid > 0 {
		platform.KillProcessTree(pid)
	}
}

func (r *RuntimeInstaller) StartInstall(targets []string, mirror string) RuntimeStateSnapshot {
	r.mu.Lock()
	if r.installing {
		snap := r.snapshotLocked()
		r.mu.Unlock()
		return snap
	}
	if mirror == "cn" {
		r.mirror = "cn"
	} else {
		r.mirror = "official"
	}
	ordered := normalizeInstallTargets(targets, r.report)
	if len(ordered) == 0 {
		snap := r.snapshotLocked()
		r.mu.Unlock()
		return snap
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancelFn = cancel
	r.installing = true
	r.lastError = ""
	r.logs = nil
	r.activeTarget = ordered[0]
	r.progress = 5
	snap := r.snapshotLocked()
	r.mu.Unlock()
	r.emitState(snap)

	go r.runInstallSequence(ctx, ordered, r.mirror)
	return snap
}

func normalizeInstallTargets(requested []string, report PreflightReport) []string {
	want := map[string]bool{}
	if len(requested) == 0 {
		for _, c := range report.Checks {
			if !c.OK {
				switch c.ID {
				case "node":
					want["node"] = true
				case "pi", "pi-version", "pi-exports", "session-version":
					want["pi"] = true
				}
			}
		}
		if !hasCheck(report, "pi") {
			want["pi"] = true
		}
	} else {
		for _, item := range requested {
			want[item] = true
		}
	}
	var ordered []string
	for _, key := range []string{"node", "pi"} {
		if want[key] {
			ordered = append(ordered, key)
		}
	}
	return ordered
}

func (r PreflightReport) OutdatedPi() *PiLocation {
	if r.Pi == nil {
		return nil
	}
	for _, c := range r.Checks {
		if c.ID == "pi-version" && !c.OK {
			return r.Pi
		}
	}
	return nil
}

func hasCheck(report PreflightReport, id string) bool {
	for _, c := range report.Checks {
		if c.ID == id {
			return true
		}
	}
	return false
}

func (r *RuntimeInstaller) runInstallSequence(ctx context.Context, targets []string, mirror string) {
	defer func() {
		r.mu.Lock()
		r.installing = false
		r.activeTarget = ""
		r.activePID = 0
		r.cancelFn = nil
		snap := r.snapshotLocked()
		r.mu.Unlock()
		r.emitState(snap)
	}()

	for idx, target := range targets {
		if ctx.Err() != nil {
			r.setError(locales.InstallCancelled())
			return
		}
		r.setStep(target, 10)

		var err error
		switch target {
		case "node":
			err = r.installNode(ctx, mirror)
		case "pi":
			err = r.installPi(ctx, mirror)
		}
		if err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				r.appendLog("error", locales.InstallProcessStopped(), target)
				r.setError(locales.InstallCancelled())
			} else {
				r.appendLog("error", err.Error(), target)
				r.setError(err.Error())
			}
			r.Check()
			return
		}
		r.setStep(target, 100)
		if idx < len(targets)-1 {
			r.Check()
		}
	}

	r.appendLog("info", locales.InstallRechecking(), "")
	snap := r.Check()
	if snap.Report.OK {
		r.mu.Lock()
		r.justInstalled = true
		r.progress = 100
		r.lastError = ""
		finalSnap := r.snapshotLocked()
		r.mu.Unlock()
		r.appendLog("ok", locales.InstallCheckPassed(), "")
		r.emitState(finalSnap)
	} else {
		r.setError(locales.InstallCheckStillFailing())
	}
}

func (r *RuntimeInstaller) setStep(target string, progress int) {
	r.mu.Lock()
	r.activeTarget = target
	r.progress = progress
	snap := r.snapshotLocked()
	r.mu.Unlock()
	r.emitState(snap)
}

func (r *RuntimeInstaller) setError(message string) {
	r.mu.Lock()
	r.lastError = message
	snap := r.snapshotLocked()
	r.mu.Unlock()
	r.emitState(snap)
}

func (r *RuntimeInstaller) streamCommand(ctx context.Context, target string, extraPath string, envExtra []string, name string, args ...string) error {
	r.appendLog("cmd", "$ "+name+" "+strings.Join(args, " "), target)
	cmd := exec.CommandContext(ctx, name, args...)
	platform.ConfigureChildProcess(cmd)
	env := os.Environ()
	if extraPath != "" {
		env = prependPathEnv(env, extraPath)
	}
	cmd.Env = append(env, envExtra...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	r.mu.Lock()
	r.activePID = cmd.Process.Pid
	r.mu.Unlock()

	var wg sync.WaitGroup
	readPipe := func(pipe io.Reader, level string) {
		defer wg.Done()
		scanner := bufio.NewScanner(pipe)
		scanner.Buffer(make([]byte, 0, 32*1024), 512*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				r.appendLog(level, line, target)
			}
		}
	}
	wg.Add(2)
	go readPipe(stdout, "info")
	go readPipe(stderr, "info")
	wg.Wait()

	waitErr := cmd.Wait()
	r.mu.Lock()
	r.activePID = 0
	r.mu.Unlock()
	return waitErr
}

func (r *RuntimeInstaller) installNode(ctx context.Context, mirror string) error {
	switch runtime.GOOS {
	case "windows":
		if winget, err := exec.LookPath("winget"); err == nil {
			err := r.streamCommand(
				ctx,
				"node",
				"",
				nil,
				winget,
				"install", "-e", "--id", "OpenJS.NodeJS.LTS",
				"--accept-package-agreements", "--accept-source-agreements", "--silent",
			)
			if err == nil {
				platform.RefreshSystemPath()
				if nodePath, findErr := ResolveNodeExecutable(); findErr == nil {
					if ver, vErr := probeNodeVersion(nodePath); vErr == nil && compareNodeSemver(ver, minNodeVersion) {
						r.appendLog("ok", locales.InstallNodeDone(ver), "node")
						return nil
					}
				}
			} else if errors.Is(ctx.Err(), context.Canceled) {
				return err
			}
			r.appendLog("info", locales.InstallNodeWingetFallback(), "node")
		}
		return r.installPortableNodeWindows(ctx, mirror)
	case "darwin":
		brew, err := exec.LookPath("brew")
		if err != nil {
			return errors.New(locales.InstallNoHomebrew())
		}
		return r.streamCommand(ctx, "node", "", nil, brew, "install", "node")
	default:
		return errors.New(locales.InstallNodeManual())
	}
}

func (r *RuntimeInstaller) downloadToTempFile(ctx context.Context, target, downloadURL, pattern string) (string, error) {
	r.appendLog("cmd", "$ download "+downloadURL, target)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", err
	}
	tmpPath := tmpFile.Name()
	var written int64
	lastPct := -1
	buf := make([]byte, 32*1024)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := tmpFile.Write(buf[:n]); wErr != nil {
				tmpFile.Close()
				_ = os.Remove(tmpPath)
				return "", wErr
			}
			written += int64(n)
			if resp.ContentLength > 0 {
				pct := 10 + int((written*60)/resp.ContentLength)
				if pct > 70 {
					pct = 70
				}
				if pct >= lastPct+5 {
					lastPct = pct
					r.setStep(target, pct)
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			tmpFile.Close()
			_ = os.Remove(tmpPath)
			return "", readErr
		}
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}
	return tmpPath, nil
}

func (r *RuntimeInstaller) installPortableNodeWindows(ctx context.Context, mirror string) error {
	downloadURL := portableNodeDownloadURL(runtime.GOARCH, mirror)
	tmpPath, err := r.downloadToTempFile(ctx, "node", downloadURL, "piggy-node-*.zip")
	if err != nil {
		return errors.New(locales.InstallNodeDownloadFailed(err.Error()))
	}
	defer os.Remove(tmpPath)

	targetDir := portableNodeDir()
	r.setStep("node", 80)
	r.appendLog("info", locales.InstallExtracting(targetDir), "node")
	if err := extractPortableZip(tmpPath, targetDir); err != nil {
		return err
	}
	r.appendLog("ok", locales.InstallPortableNodeReady(portableNodeVersion), "node")
	return nil
}

func extractPortableZip(zipPath, targetDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	_ = os.RemoveAll(targetDir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}

	cleanTarget := filepath.Clean(targetDir) + string(os.PathSeparator)
	for _, f := range zr.File {
		parts := strings.SplitN(filepath.ToSlash(f.Name), "/", 2)
		if len(parts) < 2 || parts[1] == "" {
			continue
		}
		dest := filepath.Join(targetDir, filepath.FromSlash(parts[1]))
		if !strings.HasPrefix(filepath.Clean(dest)+string(os.PathSeparator), cleanTarget) && filepath.Clean(dest) != filepath.Clean(targetDir) {
			return errors.New(locales.InstallArchiveBadPath(f.Name))
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, f.Mode())
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		rc.Close()
		out.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func resolveNpmForNode(nodePath string) string {
	dir := filepath.Dir(nodePath)
	if runtime.GOOS == "windows" {
		candidate := filepath.Join(dir, "npm.cmd")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		return "npm.cmd"
	}
	candidate := filepath.Join(dir, "npm")
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	return "npm"
}

func (r *RuntimeInstaller) installPi(ctx context.Context, mirror string) error {
	r.mu.Lock()
	outdated := r.report.OutdatedPi()
	r.mu.Unlock()
	if outdated != nil {
		r.appendLog("cmd", "$ "+settings.PiManualCommandFor(outdated.Source), "pi")
		if err := runPiSourceUpdate(ctx, nativeui.PiUpdateInfo{Source: outdated.Source, Root: outdated.PackageDir}); err != nil {
			return errors.New(locales.InstallPiFailed(piUpdateFailureText(err)))
		}
		r.appendLog("ok", locales.InstallPiUpgraded(), "pi")
		return nil
	}
	platform.RefreshSystemPath()
	nodePath, err := ResolveNodeExecutable()
	if err != nil {
		return errors.New(locales.InstallPiNeedsNode())
	}
	var envExtra []string
	if mirror == "cn" {
		envExtra = append(envExtra, "npm_config_registry="+cnNpmRegistry)
	}
	name, args := "sh", []string{"-c", "curl -fsSL " + piInstallScriptUnix + " | sh"}
	if runtime.GOOS == "windows" {
		name, args = "powershell", []string{"-NoProfile", "-Command", "irm " + piInstallScriptWindows + " | iex"}
	}
	if err := r.streamCommand(ctx, "pi", filepath.Dir(nodePath), envExtra, name, args...); err != nil {
		return errors.New(locales.InstallPiFailed(err.Error()))
	}
	r.appendLog("ok", locales.InstallPiDone(), "pi")
	return nil
}
