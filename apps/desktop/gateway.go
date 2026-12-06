package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

const ipcPrefix = "__PIG_IPC__:"
const preferredGatewayPort = 41739

type childIPCMessage struct {
	Type        string `json:"type"`
	Port        int    `json:"port,omitempty"`
	LaunchToken string `json:"launchToken,omitempty"`
	NodeVersion string `json:"nodeVersion,omitempty"`
	PiVersion   string `json:"piVersion,omitempty"`
	PiRoot      string `json:"piRoot,omitempty"`
	PiSource    string `json:"piSource,omitempty"`
	Message     string `json:"message,omitempty"`
	ID          int    `json:"id,omitempty"`
}

type parentIPCMessage struct {
	Type  string `json:"type"`
	ID    int    `json:"id,omitempty"`
	Path  string `json:"path,omitempty"`
	Error string `json:"error,omitempty"`
}

type GatewayReadyInfo struct {
	Port        int
	LaunchToken string
	NodeVersion string
	PiVersion   string
	PiRoot      string
	PiSource    string
}

type GatewayProcess struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	info  GatewayReadyInfo

	mu       sync.Mutex
	stopping bool
	done     chan struct{}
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

func startGatewayProcess(
	nodePath string,
	paths RuntimePaths,
	useDevServer bool,
	pickDirectory func() (string, error),
	onUnexpectedExit func(err error),
) (*GatewayProcess, error) {
	args := []string{paths.GatewayEntry}
	if !useDevServer && paths.WebRoot != "" {
		args = append(args, "--web-root", paths.WebRoot)
	}
	if !useDevServer {
		port := preferredGatewayPort
		if envPort := strings.TrimSpace(os.Getenv("PIG_GATEWAY_PORT")); envPort != "" {
			if parsed, err := strconv.Atoi(envPort); err == nil && parsed >= 0 {
				port = parsed
			}
		}
		if port > 0 {
			args = append(args, "--port", strconv.Itoa(port))
		}
	}
	if requireLocalPiFlag() {
		args = append(args, "--require-local-pi")
	}

	cmd := exec.Command(nodePath, args...)
	configureChildProcess(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	gp := &GatewayProcess{
		cmd:   cmd,
		stdin: stdin,
		done:  make(chan struct{}),
	}

	readyCh := make(chan GatewayReadyInfo, 1)
	failCh := make(chan error, 1)

	go func() {
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			msg, ok := parseChildIPCLine(line)
			if !ok {
				log.Printf("[gateway] %s", line)
				continue
			}
			switch msg.Type {
			case "ready":
				info := GatewayReadyInfo{
					Port:        msg.Port,
					LaunchToken: msg.LaunchToken,
					NodeVersion: msg.NodeVersion,
					PiVersion:   msg.PiVersion,
					PiRoot:      msg.PiRoot,
					PiSource:    msg.PiSource,
				}
				gp.info = info
				select {
				case readyCh <- info:
				default:
				}
			case "failed":
				select {
				case failCh <- errors.New(msg.Message):
				default:
				}
			case "select-directory":
				id := msg.ID
				go func() {
					selected, pickErr := pickDirectory()
					reply := parentIPCMessage{Type: "directory-selected", ID: id}
					if pickErr != nil {
						reply.Error = pickErr.Error()
					} else if selected != "" {
						reply.Path = selected
					}
					_ = gp.send(reply)
				}()
			}
		}
	}()

	go func() {
		waitErr := cmd.Wait()
		close(gp.done)
		gp.mu.Lock()
		expected := gp.stopping
		gp.mu.Unlock()
		if !expected {
			select {
			case failCh <- fmt.Errorf("网关进程意外退出: %v", waitErr):
			default:
				if onUnexpectedExit != nil {
					onUnexpectedExit(waitErr)
				}
			}
		}
	}()

	select {
	case info := <-readyCh:
		gp.info = info
		return gp, nil
	case err := <-failCh:
		_ = gp.Stop()
		return nil, err
	case <-time.After(30 * time.Second):
		_ = gp.Stop()
		return nil, errors.New("等待本机网关启动超时")
	}
}

func (gp *GatewayProcess) Info() GatewayReadyInfo {
	return gp.info
}

func (gp *GatewayProcess) Origin() string {
	return fmt.Sprintf("http://127.0.0.1:%d", gp.info.Port)
}

func (gp *GatewayProcess) AuthenticatedURL() string {
	return fmt.Sprintf("http://127.0.0.1:%d/?token=%s", gp.info.Port, gp.info.LaunchToken)
}

func (gp *GatewayProcess) send(msg parentIPCMessage) error {
	gp.mu.Lock()
	defer gp.mu.Unlock()
	if gp.stdin == nil {
		return errors.New("gateway stdin closed")
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = gp.stdin.Write(append(payload, '\n'))
	return err
}

func (gp *GatewayProcess) Stop() error {
	gp.mu.Lock()
	if gp.stopping {
		gp.mu.Unlock()
		<-gp.done
		return nil
	}
	gp.stopping = true
	stdin := gp.stdin
	gp.stdin = nil
	gp.mu.Unlock()

	if stdin != nil {
		payload, _ := json.Marshal(parentIPCMessage{Type: "stop"})
		_, _ = stdin.Write(append(payload, '\n'))
		_ = stdin.Close()
	}

	select {
	case <-gp.done:
		return nil
	case <-time.After(4 * time.Second):
		if gp.cmd != nil && gp.cmd.Process != nil {
			_ = gp.cmd.Process.Kill()
		}
		<-gp.done
		return nil
	}
}
