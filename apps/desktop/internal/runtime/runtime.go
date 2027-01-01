package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/minuque/piggy/apps/desktop/internal/platform"
	"github.com/minuque/piggy/apps/desktop/locales"
)

type PiLocation struct {
	PackageDir     string `json:"packageDir"`
	NodeModulesDir string `json:"nodeModulesDir"`
	Version        string `json:"version"`
	Source         string `json:"source"`
}

type RuntimeCheckItem struct {
	ID      string `json:"id"`
	OK      bool   `json:"ok"`
	Summary string `json:"summary"`
	Detail  string `json:"detail,omitempty"`
}

type PreflightReport struct {
	OK             bool               `json:"ok"`
	NodeVersion    string             `json:"nodeVersion"`
	NodePath       string             `json:"nodePath"`
	Pi             *PiLocation        `json:"pi,omitempty"`
	SessionVersion int                `json:"sessionVersion,omitempty"`
	Checks         []RuntimeCheckItem `json:"checks"`
}

type RuntimePaths struct {
	GatewayEntry string
	Packaged     bool
	StagedDir    string
}

var minNodeVersion = [3]int{22, 22, 2}

func compareNodeSemver(raw string, minimum [3]int) bool {
	trimmed := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if idx := strings.IndexAny(trimmed, "-+"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	parts := strings.Split(trimmed, ".")
	if len(parts) < 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return false
		}
		if n > minimum[i] {
			return true
		}
		if n < minimum[i] {
			return false
		}
	}
	return true
}

func ResolveNodeExecutable() (string, error) {
	if custom := strings.TrimSpace(os.Getenv("PIGGY_NODE_PATH")); custom != "" {
		if info, err := os.Stat(custom); err == nil && !info.IsDir() {
			return custom, nil
		}
	}
	if path, err := exec.LookPath("node"); err == nil {
		return path, nil
	}
	var candidates []string
	if runtime.GOOS == "windows" {
		home, _ := os.UserHomeDir()
		localAppData := os.Getenv("LOCALAPPDATA")
		programFiles := os.Getenv("ProgramFiles")
		if programFiles != "" {
			candidates = append(candidates, filepath.Join(programFiles, "nodejs", "node.exe"))
		}
		if nvmSymlink := os.Getenv("NVM_SYMLINK"); nvmSymlink != "" {
			candidates = append(candidates, filepath.Join(nvmSymlink, "node.exe"))
		}
		if localAppData != "" {
			candidates = append(candidates,
				filepath.Join(portableNodeDir(), "node.exe"),
				filepath.Join(localAppData, "Programs", "nodejs", "node.exe"),
			)
		}
		if home != "" {
			candidates = append(candidates,
				filepath.Join(home, ".volta", "bin", "node.exe"),
				filepath.Join(home, "scoop", "shims", "node.exe"),
			)
		}
	} else {
		candidates = append(candidates,
			"/opt/homebrew/bin/node",
			"/usr/local/bin/node",
			"/usr/bin/node",
		)
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return "", errors.New(locales.RuntimeNodeNotFound(fmt.Sprintf("%d.%d.%d", minNodeVersion[0], minNodeVersion[1], minNodeVersion[2])))
}

func probeNodeVersion(nodePath string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, nodePath, "-v")
	platform.ConfigureChildProcess(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

var gatewayEntryPath = filepath.Join("gateway", "dist", "desktop-entry.js")

func stageRuntime(src string) (string, error) {
	version := mygo.App.Version()
	userData, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	if version == "" || userData == "" {
		return "", errors.New("app version or user data dir unknown")
	}
	return stageRuntimeInto(src, filepath.Join(userData, "runtime"), version)
}

func stageRuntimeInto(src, base, version string) (string, error) {
	dst := filepath.Join(base, version)
	if _, err := os.Stat(dst); err != nil {
		if err := os.MkdirAll(base, 0o755); err != nil {
			return "", err
		}
		tmp, err := os.MkdirTemp(base, ".staging-")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(tmp)
		if err := os.CopyFS(tmp, os.DirFS(src)); err != nil {
			return "", err
		}
		if err := os.Rename(tmp, dst); err != nil {
			if _, statErr := os.Stat(dst); statErr != nil {
				return "", err
			}
		}
	}
	return dst, nil
}

func (p RuntimePaths) RemoveUnused(runningEntry string) {
	if p.StagedDir == "" {
		return
	}
	base := filepath.Dir(p.StagedDir)
	entries, _ := os.ReadDir(base)
	for _, e := range entries {
		dir := filepath.Join(base, e.Name())
		if dir != p.StagedDir && !sameFile(filepath.Join(dir, gatewayEntryPath), runningEntry) {
			_ = os.RemoveAll(dir)
		}
	}
}

func sameFile(a, b string) bool {
	left, err := os.Stat(a)
	if err != nil {
		return false
	}
	right, err := os.Stat(b)
	return err == nil && os.SameFile(left, right)
}

func (p RuntimePaths) Staged() RuntimePaths {
	if !p.Packaged {
		return p
	}
	staged, err := stageRuntime(filepath.Dir(filepath.Dir(filepath.Dir(p.GatewayEntry))))
	if err != nil {
		log.Printf("staging runtime failed, running from install dir: %v", err)
		return p
	}
	p.GatewayEntry = filepath.Join(staged, gatewayEntryPath)
	p.StagedDir = staged
	return p
}

func packagedGatewayEntry(exeDir string) (string, bool) {
	for _, resources := range []string{exeDir, filepath.Join(filepath.Dir(exeDir), "Resources")} {
		entry := filepath.Join(resources, "runtime", gatewayEntryPath)
		if _, err := os.Stat(entry); err == nil {
			return entry, true
		}
	}
	return "", false
}

func ResolveRuntimePaths() (RuntimePaths, error) {
	if envEntry := strings.TrimSpace(os.Getenv("PIGGY_GATEWAY_ENTRY")); envEntry != "" {
		return RuntimePaths{GatewayEntry: envEntry, Packaged: false}, nil
	}
	exePath, err := os.Executable()
	if err == nil {
		if entry, ok := packagedGatewayEntry(filepath.Dir(exePath)); ok {
			return RuntimePaths{
				GatewayEntry: entry,
				Packaged:     true,
			}, nil
		}
	}
	wd, _ := os.Getwd()
	searchRoots := []string{wd, filepath.Dir(wd), filepath.Dir(filepath.Dir(wd))}
	if exePath != "" {
		exeDir := filepath.Dir(exePath)
		searchRoots = append(searchRoots, exeDir, filepath.Dir(exeDir), filepath.Dir(filepath.Dir(exeDir)))
	}
	for _, base := range searchRoots {
		if base == "" {
			continue
		}
		devEntry := filepath.Join(base, "packages", "gateway", "dist", "desktop-entry.js")
		if _, statErr := os.Stat(devEntry); statErr == nil {
			return RuntimePaths{
				GatewayEntry: devEntry,
				Packaged:     false,
			}, nil
		}
	}
	return RuntimePaths{}, errors.New(locales.RuntimeGatewayEntryMissing())
}

func requireLocalPiFlag() bool {
	return os.Getenv("PIGGY_ALLOW_WORKSPACE_PI") != "1"
}

func RunPreflight(paths RuntimePaths) (string, PreflightReport) {
	nodePath, err := ResolveNodeExecutable()
	if err != nil {
		return "", PreflightReport{
			OK: false,
			Checks: []RuntimeCheckItem{
				{
					ID:      "node",
					OK:      false,
					Summary: locales.RuntimeNodeMissing(),
					Detail:  err.Error(),
				},
			},
		}
	}
	nodeVer, err := probeNodeVersion(nodePath)
	if err != nil || !compareNodeSemver(nodeVer, minNodeVersion) {
		summary := locales.RuntimeNodeTooOld(fmt.Sprintf("%d.%d.%d", minNodeVersion[0], minNodeVersion[1], minNodeVersion[2]), nodeVer)
		if err != nil {
			summary = locales.RuntimeNodeVersionUnreadable()
		}
		return nodePath, PreflightReport{
			OK:          false,
			NodePath:    nodePath,
			NodeVersion: nodeVer,
			Checks: []RuntimeCheckItem{
				{
					ID:      "node",
					OK:      false,
					Summary: summary,
					Detail:  nodePath,
				},
			},
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	args := []string{paths.GatewayEntry, "--preflight"}
	if requireLocalPiFlag() {
		args = append(args, "--require-local-pi")
	}
	cmd := exec.CommandContext(ctx, nodePath, args...)
	platform.ConfigureChildProcess(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return nodePath, PreflightReport{
			OK:          false,
			NodePath:    nodePath,
			NodeVersion: nodeVer,
			Checks: []RuntimeCheckItem{
				{ID: "node", OK: true, Summary: "Node " + nodeVer, Detail: nodePath},
				{ID: "pi", OK: false, Summary: locales.RuntimePreflightFailed(), Detail: detail},
			},
		}
	}
	report, parseErr := parsePreflightOutput(stdout.Bytes())
	if parseErr != nil {
		return nodePath, PreflightReport{
			OK:          false,
			NodePath:    nodePath,
			NodeVersion: nodeVer,
			Checks: []RuntimeCheckItem{
				{ID: "node", OK: true, Summary: "Node " + nodeVer, Detail: nodePath},
				{ID: "pi", OK: false, Summary: locales.RuntimePreflightInvalid(), Detail: parseErr.Error()},
			},
		}
	}
	return nodePath, report
}

func parsePreflightOutput(raw []byte) (PreflightReport, error) {
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var report PreflightReport
		if err := json.Unmarshal([]byte(line), &report); err == nil {
			return report, nil
		}
	}
	return PreflightReport{}, errors.New(locales.RuntimePreflightNoOutput())
}
