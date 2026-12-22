package runtime

import (
	"bufio"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/internal/platform"
)

const (
	browserSecretName = "browser-session-secret"
	identifyTimeout   = 30 * time.Second
	stopTimeout       = 5 * time.Second
)

var (
	errGatewayAbsent  = errors.New("no local gateway is running")
	errGatewayLeaving = errors.New("the local gateway is stopping")
	errGatewayForged  = errors.New("the control channel did not answer as the local gateway")
)

type GatewayInfo struct {
	BuildID     string `json:"buildId"`
	PID         int    `json:"pid"`
	Port        int    `json:"port"`
	LaunchToken string `json:"launchToken"`
	NodeVersion string `json:"nodeVersion"`
	NodePath    string `json:"nodePath"`
	PiVersion   string `json:"piVersion"`
	PiRoot      string `json:"piRoot"`
	PiSource    string `json:"piSource"`
	Entry       string `json:"entry"`
	Working     bool   `json:"working"`
}

func (info GatewayInfo) Origin() string {
	return fmt.Sprintf("http://127.0.0.1:%d", info.Port)
}

func gatewayHome() (string, error) {
	for _, name := range []string{"PIGGY_HOME", "PIGGY_SESSION_DIR"} {
		if dir := strings.TrimSpace(os.Getenv(name)); dir != "" {
			return filepath.Abs(dir)
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".piggy"), nil
}

func readGatewaySecret(home string) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(home, browserSecretName))
	if err != nil {
		return nil, err
	}
	var file struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	return base64.RawURLEncoding.DecodeString(file.Secret)
}

func gatewayMAC(secret []byte, text string) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(text))
	return mac.Sum(nil)
}

func controlAddress(home string, secret []byte) string {
	if runtime.GOOS != "windows" {
		return filepath.Join(home, "gateway.sock")
	}
	return `\\.\pipe\piggy-gateway-` + hex.EncodeToString(gatewayMAC(secret, "piggy-control-address"))[:32]
}

func requestControl(kind string, timeout time.Duration) ([]byte, error) {
	home, err := gatewayHome()
	if err != nil {
		return nil, err
	}
	secret, err := readGatewaySecret(home)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errGatewayAbsent
	}
	if err != nil {
		return nil, err
	}
	conn, err := platform.DialLocal(controlAddress(home, secret), time.Now().Add(timeout))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errGatewayAbsent
	}
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	nonce := rand.Text()
	request, err := json.Marshal(map[string]string{"type": kind, "nonce": nonce})
	if err != nil {
		return nil, err
	}
	if _, err := conn.Write(append(request, '\n')); err != nil {
		return nil, leavingUnlessTimeout(err)
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return nil, leavingUnlessTimeout(err)
	}
	var reply struct {
		Payload string `json:"payload"`
		Proof   string `json:"proof"`
	}
	if err := json.Unmarshal(line, &reply); err != nil {
		return nil, errGatewayForged
	}
	proof, err := base64.RawURLEncoding.DecodeString(reply.Proof)
	if err != nil || !hmac.Equal(proof, gatewayMAC(secret, "piggy-control-reply\n"+nonce+"\n"+reply.Payload)) {
		return nil, errGatewayForged
	}
	return []byte(reply.Payload), nil
}

func leavingUnlessTimeout(err error) error {
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return err
	}
	return errGatewayLeaving
}

func IdentifyGateway() (GatewayInfo, error) {
	payload, err := requestControl("identify", identifyTimeout)
	if err != nil {
		return GatewayInfo{}, err
	}
	var info GatewayInfo
	err = json.Unmarshal(payload, &info)
	return info, err
}

func StopGateway() error {
	_, err := requestControl("stop", stopTimeout)
	if errors.Is(err, errGatewayAbsent) || errors.Is(err, errGatewayLeaving) {
		return nil
	}
	return err
}
