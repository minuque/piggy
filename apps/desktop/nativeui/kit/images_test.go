package kit

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDecodeDataURLSVG(t *testing.T) {
	raw := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 40" width="120" height="40"><rect x="4" y="4" width="112" height="32" rx="6" fill="#6e79d6"/></svg>`
	uri := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(raw))
	src, err := DecodeDataURL(uri)
	if err != nil {
		t.Fatalf("DecodeDataURL failed: %v", err)
	}
	if src == nil {
		t.Fatal("DecodeDataURL returned nil image source")
	}
}

func TestDecodeImageFileRejectsUnsafeFiles(t *testing.T) {
	dir := t.TempDir()
	big := filepath.Join(dir, "big.png")
	if err := os.WriteFile(big, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, ImageFileMaxBytes+1); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"", "a.png", dir, big, filepath.Join(dir, "missing.png"), `\\127.0.0.1\share\a.png`} {
		if _, err := ReadImageFile(path); err == nil {
			t.Fatalf("%q was accepted", path)
		}
	}
}

func TestThumbsLoadOnceAndKeepWithinBudget(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1024, 64))); err != nil {
		t.Fatal(err)
	}
	const images, kept = 200, 20
	var fetches atomic.Int32
	store := NewImageStore()
	store.budget = kept * thumbMaxSide * 32 * 4
	open := ui.NewSignal(true)
	var srcs []func() ui.ImageSource
	tt := ui.NewTester(func() {
		ui.Show(open, func() {
			for i := range 2 * images {
				srcs = append(srcs, store.Thumb(ImageRef{Key: strconv.Itoa(i % images), Fetch: func(context.Context) (EncodedImage, error) {
					fetches.Add(1)
					return EncodedImage{Data: buf.Bytes(), MimeType: "image/png"}, nil
				}}))
				ui.Image(srcs[i])
			}
		})
	}, 400, 400)
	defer tt.Close()
	ready := func() bool {
		tt.Frame()
		for _, src := range srcs {
			if ui.Untrack(src) == nil {
				return false
			}
		}
		return true
	}
	for deadline := time.Now().Add(10 * time.Second); !ready(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the thumbnails did not load")
		}
	}
	for range 20 {
		tt.Frame()
	}
	if n := fetches.Load(); n != images {
		t.Fatalf("fetched %d times for %d images", n, images)
	}
	if ui.Untrack(srcs[0]) != ui.Untrack(srcs[images]) {
		t.Fatal("views of one image do not share it")
	}
	if w, _ := ui.ImageSize(ui.Untrack(srcs[0])); w != thumbMaxSide {
		t.Fatalf("thumbnail width = %v", w)
	}
	open.Set(false)
	srcs = nil
	left := images
	for deadline := time.Now().Add(10 * time.Second); left > kept && time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		tt.Frame()
		runtime.GC()
		store.mu.Lock()
		left = len(store.thumbs)
		store.mu.Unlock()
	}
	if left != kept {
		t.Fatalf("%d thumbnails outlive their views, want the last %d", left, kept)
	}
}

func TestReopenedThumbsAreNotDecodedAgain(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1024, 512))); err != nil {
		t.Fatal(err)
	}
	var fetches atomic.Int32
	store := NewImageStore()
	ref := func(key string) ImageRef {
		return ImageRef{Key: key, Fetch: func(context.Context) (EncodedImage, error) {
			fetches.Add(1)
			return EncodedImage{Data: buf.Bytes(), MimeType: "image/png"}, nil
		}}
	}
	show := func(thumb func(ImageRef) func() ui.ImageSource, key string) float32 {
		var src func() ui.ImageSource
		tt := ui.NewTester(func() { src = thumb(ref(key)); ui.Image(src) }, 100, 100)
		defer tt.Close()
		for deadline := time.Now().Add(10 * time.Second); ui.Untrack(src) == nil; time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("the thumbnail did not load")
			}
			tt.Frame()
		}
		w, _ := ui.ImageSize(ui.Untrack(src))
		return w
	}
	steps := []struct {
		thumb   func(ImageRef) func() ui.ImageSource
		key     string
		width   float32
		fetches int32
	}{
		{store.MiniThumb, "a", miniMaxSide, 1},
		{store.MiniThumb, "a", miniMaxSide, 1},
		{store.Thumb, "a", thumbMaxSide, 2},
		{store.MiniThumb, "a", thumbMaxSide, 2},
		{store.Thumb, "b", thumbMaxSide, 3},
		{store.MiniThumb, "b", thumbMaxSide, 3},
	}
	for i, step := range steps {
		runtime.GC()
		if w := show(step.thumb, step.key); w != step.width || fetches.Load() != step.fetches {
			t.Fatalf("step %d: %v wide after %d decodes, want %v after %d", i, w, fetches.Load(), step.width, step.fetches)
		}
	}
}
