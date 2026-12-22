package runtime

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/internal/platform"
	"github.com/minuque/piggy/apps/desktop/locales"
)

const (
	ipcPrefix            = "__PIGGY_IPC__:"
	preferredGatewayPort = 41739
	gatewayStartTimeout  = 30 * time.Second
	gatewayLeaveTimeout  = 20 * time.Second
	gatewayLogLimit      = 5 << 20
)

type childIPCMessage struct {
	Type    string `json:"type"`
	Message string `json:"message,omitempty"`
}

func parseChildIPCLine(line string) (childIPCMessage, bool) {
	if !strings.HasPrefix(line, ipcPrefix) {
		return childIPCMessage{}, false
	}
	var msg childIPCMessage
	if err := json.Unmarshal([]byte(strings.TrimPrefix(line, ipcPrefix)), &msg); err != nil {
		return childIPCMessage{}, false
	}
	return msg, msg.Type != ""
}

func readBuildID(paths RuntimePaths) (string, error) {
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(paths.GatewayEntry), "build-id"))
	return strings.TrimSpace(string(raw)), err
}

func EnsureGateway(nodePath string, paths RuntimePaths, onOutdated func(waiting bool)) (GatewayInfo, error) {
	buildID, err := readBuildID(paths)
	if err != nil {
		return GatewayInfo{}, err
	}
	waiting := false
	setWaiting := func(on bool) {
		if waiting != on {
			waiting = on
			onOutdated(on)
		}
	}
	defer setWaiting(false)

	var leavingSince time.Time
	for {
		info, err := IdentifyGateway()
		pause := 100 * time.Millisecond
		switch {
		case err == nil && info.BuildID == buildID:
			return info, nil
		case err == nil && info.Working:
			setWaiting(true)
			pause = time.Second
		case err == nil:
			if err := StopGateway(); err != nil {
				return GatewayInfo{}, err
			}
		case errors.Is(err, errGatewayAbsent):
			setWaiting(false)
			return startGateway(nodePath, paths, buildID)
		case errors.Is(err, errGatewayLeaving):
			setWaiting(false)
			if leavingSince.IsZero() {
				leavingSince = time.Now()
			} else if time.Since(leavingSince) > gatewayLeaveTimeout {
				return GatewayInfo{}, err
			}
		default:
			return GatewayInfo{}, err
		}
		time.Sleep(pause)
	}
}

func startGateway(nodePath string, paths RuntimePaths, buildID string) (GatewayInfo, error) {
	startErr := spawnGateway(nodePath, paths)
	info, err := IdentifyGateway()
	if err == nil && info.BuildID == buildID {
		return info, nil
	}
	if startErr != nil {
		return GatewayInfo{}, startErr
	}
	return GatewayInfo{}, err
}

func gatewayArgs(paths RuntimePaths) []string {
	args := []string{paths.GatewayEntry}
	port := preferredGatewayPort
	if parsed, err := strconv.Atoi(strings.TrimSpace(os.Getenv("PIGGY_GATEWAY_PORT"))); err == nil && parsed >= 0 {
		port = parsed
	}
	if port > 0 {
		args = append(args, "--port", strconv.Itoa(port))
	}
	if requireLocalPiFlag() {
		args = append(args, "--require-local-pi")
	}
	if !paths.Packaged {
		args = append(args, "--experimental-extensions")
	}
	return args
}

func openGatewayLog() (*os.File, error) {
	home, err := gatewayHome()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, "logs", "gateway.log")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if info, err := os.Stat(path); err == nil && info.Size() > gatewayLogLimit {
		if err := os.Rename(path, path+".1"); err != nil {
			log.Printf("rotating the gateway log failed: %v", err)
		}
	}
	return os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
}

func spawnGateway(nodePath string, paths RuntimePaths) error {
	logFile, err := openGatewayLog()
	if err != nil {
		return err
	}
	defer logFile.Close()

	cmd := exec.Command(nodePath, gatewayArgs(paths)...)
	platform.ConfigureChildProcess(cmd)
	cmd.Stderr = logFile
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	outcome := make(chan error, 1)
	report := func(err error) {
		select {
		case outcome <- err:
		default:
		}
	}
	go func() {
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			msg, ok := parseChildIPCLine(scanner.Text())
			switch {
			case !ok:
				log.Printf("[gateway] %s", scanner.Text())
			case msg.Type == "ready":
				report(nil)
			case msg.Type == "failed":
				report(errors.New(msg.Message))
			}
		}
		report(errors.New(locales.GatewayExited(fmt.Sprint(cmd.Wait()))))
	}()

	select {
	case err := <-outcome:
		return err
	case <-time.After(gatewayStartTimeout):
		_ = cmd.Process.Kill()
		return errors.New(locales.GatewayStartTimeout())
	}
}
