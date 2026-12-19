package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/minuque/piggy/apps/desktop/nativeui"
)

const (
	defaultUpdateMirrorBase       = "https://dl.pipiggy.com"
	defaultGitHubReleaseBase      = "https://github.com/minuque/piggy/releases/latest/download"
	defaultMirrorHeaderTimeout    = 8 * time.Second
	defaultFallbackHeaderTimeout  = 30 * time.Second
	defaultUpdateStallTimeout     = time.Minute
	maxUpdateRedirects            = 10
)

func UpdaterPlugin(icon []byte) mygo.Plugin {
	mygo.Updater.SetSource(newDefaultUpdateSource())
	return updater.New(updater.Options{OfferRelaunch: true, Icon: icon})
}

type fallbackUpdateSource struct {
	mirrorBase            string
	fallbackBase          string
	targetOS              string
	targetArch            string
	client                *http.Client
	mirrorHeaderTimeout   time.Duration
	fallbackHeaderTimeout time.Duration
	stallTimeout          time.Duration
}

func newDefaultUpdateSource() *fallbackUpdateSource {
	mirror := strings.TrimSpace(os.Getenv("PIGGY_UPDATE_MIRROR_URL"))
	if strings.EqualFold(mirror, "off") {
		mirror = ""
	} else if mirror == "" {
		mirror = defaultUpdateMirrorBase
	}
	return newFallbackUpdateSource(mirror, defaultGitHubReleaseBase, runtime.GOOS, runtime.GOARCH, nil)
}

func newFallbackUpdateSource(mirrorBase, fallbackBase, targetOS, targetArch string, transport http.RoundTripper) *fallbackUpdateSource {
	if transport == nil {
		transport = netproxy.Transport().Clone()
	}
	return &fallbackUpdateSource{
		mirrorBase:   strings.TrimRight(strings.TrimSpace(mirrorBase), "/"),
		fallbackBase: strings.TrimRight(strings.TrimSpace(fallbackBase), "/"),
		targetOS:     targetOS,
		targetArch:   targetArch,
		client: &http.Client{
			Transport:     transport,
			CheckRedirect: checkUpdateRedirect,
		},
		mirrorHeaderTimeout:   defaultMirrorHeaderTimeout,
		fallbackHeaderTimeout: defaultFallbackHeaderTimeout,
		stallTimeout:          defaultUpdateStallTimeout,
	}
}

func (s *fallbackUpdateSource) Manifest(ctx context.Context, prereleases bool) (io.ReadCloser, error) {
	name := fmt.Sprintf("update-%s-%s.json", s.targetOS, s.targetArch)
	escaped := url.PathEscape(name)
	var candidates []updateCandidate
	if !prereleases && s.mirrorBase != "" {
		candidates = append(candidates, updateCandidate{
			url:           s.mirrorBase + "/" + escaped,
			headerTimeout: s.mirrorHeaderTimeout,
		})
	}
	if s.fallbackBase != "" {
		candidates = append(candidates, updateCandidate{
			url:           s.fallbackBase + "/" + escaped,
			headerTimeout: s.fallbackHeaderTimeout,
		})
	}
	return s.openCandidates(ctx, candidates)
}

func (s *fallbackUpdateSource) Open(ctx context.Context, rawURL string) (io.ReadCloser, error) {
	var candidates []updateCandidate
	if mirrorURL := mirrorAssetURL(s.mirrorBase, rawURL); mirrorURL != "" {
		candidates = append(candidates, updateCandidate{
			url:           mirrorURL,
			headerTimeout: s.mirrorHeaderTimeout,
		})
	}
	candidates = append(candidates, updateCandidate{
		url:           rawURL,
		headerTimeout: s.fallbackHeaderTimeout,
	})
	return s.openCandidates(ctx, candidates)
}

type updateCandidate struct {
	url           string
	headerTimeout time.Duration
}

func (s *fallbackUpdateSource) openCandidates(ctx context.Context, candidates []updateCandidate) (io.ReadCloser, error) {
	if len(candidates) == 0 {
		return nil, errors.New("no update source configured")
	}
	var lastErr error
	for i, c := range candidates {
		body, err := s.fetch(ctx, c.url, c.headerTimeout)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if i+1 < len(candidates) {
			log.Printf("updater: %s failed (%v), trying fallback", c.url, err)
		}
	}
	return nil, lastErr
}

func (s *fallbackUpdateSource) fetch(ctx context.Context, rawURL string, headerTimeout time.Duration) (io.ReadCloser, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if err := validateUpdateURL(parsed); err != nil {
		return nil, err
	}
	reqCtx, cancel := context.WithCancel(ctx)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		cancel()
		return nil, err
	}
	req.Header.Set("User-Agent", "mygo-updater")
	var timer *time.Timer
	if headerTimeout > 0 {
		timer = time.AfterFunc(headerTimeout, cancel)
	}
	resp, err := s.client.Do(req)
	if timer != nil && !timer.Stop() && ctx.Err() == nil {
		if err == nil {
			resp.Body.Close()
		}
		cancel()
		return nil, fmt.Errorf("GET %s: no response within %v", rawURL, headerTimeout)
	}
	if err != nil {
		cancel()
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		cancel()
		return nil, fmt.Errorf("GET %s: %s", rawURL, resp.Status)
	}
	return newStalledReadCloser(resp.Body, cancel, s.stallTimeout), nil
}

func mirrorAssetURL(mirrorBase, rawURL string) string {
	base := strings.TrimRight(strings.TrimSpace(mirrorBase), "/")
	if base == "" {
		return ""
	}
	if strings.HasPrefix(rawURL, base+"/") {
		return ""
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Path == "" {
		return ""
	}
	name := path.Base(parsed.Path)
	if name == "" || name == "." || name == "/" || name == ".." {
		return ""
	}
	return base + "/" + url.PathEscape(name)
}

func validateUpdateURL(u *url.URL) error {
	if u.Scheme == "https" && u.Host != "" {
		return nil
	}
	if u.Scheme == "http" && isLoopbackHost(u.Hostname()) {
		return nil
	}
	return fmt.Errorf("refusing %s: updates require HTTPS", u.Redacted())
}

func checkUpdateRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxUpdateRedirects {
		return fmt.Errorf("stopped after %d redirects", maxUpdateRedirects)
	}
	return validateUpdateURL(req.URL)
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type stalledReadCloser struct {
	body    io.ReadCloser
	cancel  context.CancelFunc
	timeout time.Duration
	last    atomic.Int64
	stalled atomic.Bool
	done    atomic.Bool
	timer   *time.Timer
}

func newStalledReadCloser(body io.ReadCloser, cancel context.CancelFunc, timeout time.Duration) io.ReadCloser {
	if timeout <= 0 {
		return &cancelOnCloseReadCloser{ReadCloser: body, cancel: cancel}
	}
	r := &stalledReadCloser{
		body:    body,
		cancel:  cancel,
		timeout: timeout,
	}
	r.last.Store(time.Now().UnixNano())
	step := max(timeout/4, 10*time.Millisecond)
	r.timer = time.AfterFunc(step, r.check)
	return r
}

func (r *stalledReadCloser) check() {
	if r.done.Load() {
		return
	}
	if time.Since(time.Unix(0, r.last.Load())) >= r.timeout {
		r.stalled.Store(true)
		r.cancel()
		return
	}
	step := max(r.timeout/4, 10*time.Millisecond)
	r.timer.Reset(step)
}

func (r *stalledReadCloser) Read(p []byte) (int, error) {
	n, err := r.body.Read(p)
	if n > 0 {
		r.last.Store(time.Now().UnixNano())
	}
	if err != nil && r.stalled.Load() {
		return n, errors.New("update download stalled")
	}
	return n, err
}

func (r *stalledReadCloser) Close() error {
	r.done.Store(true)
	r.timer.Stop()
	r.cancel()
	return r.body.Close()
}

type cancelOnCloseReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c *cancelOnCloseReadCloser) Close() error {
	c.cancel()
	return c.ReadCloser.Close()
}

type persistedUpdatePrefs struct {
	LastVersion string `json:"lastVersion,omitempty"`
}

type UpdateTracker struct {
	mu          sync.Mutex
	path        string
	version     string
	saved       persistedUpdatePrefs
	updatedFrom string
}

func NewUpdateTracker(version string) *UpdateTracker {
	t := &UpdateTracker{version: version}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || dir == "" {
		return t
	}
	t.path = filepath.Join(dir, "update.json")
	if raw, err := os.ReadFile(t.path); err == nil {
		_ = json.Unmarshal(raw, &t.saved)
	}
	if t.saved.LastVersion != "" && t.saved.LastVersion != version {
		t.updatedFrom = t.saved.LastVersion
	}
	if t.saved.LastVersion != version {
		t.saved.LastVersion = version
		t.saveLocked()
	}
	return t
}

func (t *UpdateTracker) saveLocked() {
	if t.path == "" {
		return
	}
	payload, err := json.Marshal(t.saved)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(t.path), 0o755)
	_ = os.WriteFile(t.path, payload, 0o600)
}

func (t *UpdateTracker) Watch(onChange func(nativeui.AppUpdateInfo)) (off func()) {
	return updater.OnChange(func() {
		onChange(t.State())
	})
}

func (t *UpdateTracker) State() nativeui.AppUpdateInfo {
	t.mu.Lock()
	defer t.mu.Unlock()
	return nativeui.AppUpdateInfo{
		Supported:   mygo.Updater.Enabled(),
		Auto:        updater.AutomaticDownloads(),
		Checked:     !updater.LastCheck().IsZero(),
		Version:     t.version,
		Latest:      updater.AvailableVersion(),
		UpdatedFrom: t.updatedFrom,
	}
}

func (t *UpdateTracker) SetAuto(auto bool) { updater.SetAutomaticDownloads(auto) }

func (t *UpdateTracker) Check() { updater.CheckForUpdates() }
