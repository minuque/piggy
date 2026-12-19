package runtime

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestFallbackUpdateSourcePrefersMirror(t *testing.T) {
	var mirrorHits, fallbackHits atomic.Int32
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mirrorHits.Add(1)
		switch r.URL.Path {
		case "/update-windows-amd64.json":
			_, _ = w.Write([]byte(`{"version":"0.4.6"}`))
		case "/piggy-0.4.6-windows-amd64.tar.gz":
			_, _ = w.Write([]byte("mirror-archive"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer mirror.Close()

	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fallbackHits.Add(1)
		_, _ = w.Write([]byte("fallback"))
	}))
	defer fallback.Close()

	src := newFallbackUpdateSource(mirror.URL, fallback.URL, "windows", "amd64", http.DefaultTransport)

	rc, err := src.Manifest(context.Background(), false)
	if err != nil {
		t.Fatalf("Manifest failed: %v", err)
	}
	gotManifest, _ := io.ReadAll(rc)
	rc.Close()
	if string(gotManifest) != `{"version":"0.4.6"}` {
		t.Fatalf("unexpected manifest: %q", string(gotManifest))
	}

	arc, err := src.Open(context.Background(), fallback.URL+"/releases/download/v0.4.6/piggy-0.4.6-windows-amd64.tar.gz")
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	gotArchive, _ := io.ReadAll(arc)
	arc.Close()
	if string(gotArchive) != "mirror-archive" {
		t.Fatalf("unexpected archive: %q", string(gotArchive))
	}
	if mirrorHits.Load() != 2 || fallbackHits.Load() != 0 {
		t.Fatalf("expected mirror=2 fallback=0, got mirror=%d fallback=%d", mirrorHits.Load(), fallbackHits.Load())
	}
}

func TestFallbackUpdateSourceFallsBackOnErrorAndTimeout(t *testing.T) {
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/update-windows-amd64.json" {
			time.Sleep(250 * time.Millisecond)
			_, _ = w.Write([]byte("slow"))
			return
		}
		http.Error(w, "unavailable", http.StatusBadGateway)
	}))
	defer mirror.Close()

	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/update-windows-amd64.json":
			_, _ = w.Write([]byte(`{"version":"0.4.6"}`))
		case "/releases/download/v0.4.6/piggy-0.4.6-windows-amd64.tar.gz":
			_, _ = w.Write([]byte("github-archive"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer fallback.Close()

	src := newFallbackUpdateSource(mirror.URL, fallback.URL, "windows", "amd64", http.DefaultTransport)
	src.mirrorHeaderTimeout = 60 * time.Millisecond
	src.fallbackHeaderTimeout = 2 * time.Second

	rc, err := src.Manifest(context.Background(), false)
	if err != nil {
		t.Fatalf("Manifest fallback failed: %v", err)
	}
	gotManifest, _ := io.ReadAll(rc)
	rc.Close()
	if string(gotManifest) != `{"version":"0.4.6"}` {
		t.Fatalf("unexpected manifest: %q", string(gotManifest))
	}

	arc, err := src.Open(context.Background(), fallback.URL+"/releases/download/v0.4.6/piggy-0.4.6-windows-amd64.tar.gz")
	if err != nil {
		t.Fatalf("Open fallback failed: %v", err)
	}
	gotArchive, _ := io.ReadAll(arc)
	arc.Close()
	if string(gotArchive) != "github-archive" {
		t.Fatalf("unexpected archive: %q", string(gotArchive))
	}
}

func TestFallbackUpdateSourceRejectsInsecureURL(t *testing.T) {
	src := newFallbackUpdateSource("", "http://example.com/releases", "windows", "amd64", http.DefaultTransport)
	if _, err := src.Manifest(context.Background(), false); err == nil {
		t.Fatal("expected insecure non-loopback HTTP URL to be rejected")
	}
	if _, err := src.Open(context.Background(), "http://example.com/piggy.tar.gz"); err == nil {
		t.Fatal("expected insecure Open URL to be rejected")
	}
}

func TestMirrorAssetURL(t *testing.T) {
	got := mirrorAssetURL("https://dl.pipiggy.com/", "https://github.com/minuque/piggy/releases/download/v0.4.5/piggy-0.4.5-windows-amd64.tar.gz")
	want := "https://dl.pipiggy.com/piggy-0.4.5-windows-amd64.tar.gz"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if dup := mirrorAssetURL("https://dl.pipiggy.com", want); dup != "" {
		t.Fatalf("expected empty when already mirror URL, got %q", dup)
	}
}
