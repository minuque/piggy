package kit

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	thumbMaxSide      = 512
	imageFileMaxBytes = 32 << 20
	imageFileMaxSide  = 4096
)

type ImageRef struct {
	Key   string
	Fetch func(ctx context.Context) (EncodedImage, error)
}

type EncodedImage struct {
	Data     []byte
	MimeType string
	MaxSide  int
}

func (e EncodedImage) decode(maxSide int) (ui.ImageSource, error) {
	if strings.Contains(strings.ToLower(e.MimeType), "svg") {
		return ui.ParseSVG(e.Data)
	}
	if maxSide > 0 {
		return ui.DecodeBitmapScaled(e.Data, maxSide)
	}
	return ui.DecodeBitmap(e.Data)
}

func (r ImageRef) LoadFull(ctx context.Context) (ui.ImageSource, error) {
	enc, err := r.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	return enc.decode(enc.MaxSide)
}

type thumb struct {
	src ui.ImageSource
}

type ImageStore struct {
	mu      sync.Mutex
	thumbs  map[string]weak.Pointer[thumb]
	loading map[string]chan struct{}
	slots   chan struct{}
}

func NewImageStore() *ImageStore {
	return &ImageStore{
		thumbs:  make(map[string]weak.Pointer[thumb]),
		loading: make(map[string]chan struct{}),
		slots:   make(chan struct{}, max(1, runtime.NumCPU()/2)),
	}
}

func (s *ImageStore) Thumb(ref ImageRef) func() ui.ImageSource {
	s.mu.Lock()
	hit := s.thumbs[ref.Key].Value()
	s.mu.Unlock()
	if hit != nil {
		return func() ui.ImageSource { return hit.src }
	}
	loaded := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (*thumb, error) {
		return s.load(ctx, ref), nil
	})
	return func() ui.ImageSource {
		if t := loaded.Get(); t != nil {
			return t.src
		}
		return nil
	}
}

func (s *ImageStore) load(ctx context.Context, ref ImageRef) *thumb {
	for {
		s.mu.Lock()
		if t := s.thumbs[ref.Key].Value(); t != nil {
			s.mu.Unlock()
			return t
		}
		busy := s.loading[ref.Key]
		if busy == nil {
			done := make(chan struct{})
			s.loading[ref.Key] = done
			s.mu.Unlock()
			return s.decodeThumb(ctx, ref, done)
		}
		s.mu.Unlock()
		select {
		case <-busy:
		case <-ctx.Done():
			return nil
		}
	}
}

func (s *ImageStore) decodeThumb(ctx context.Context, ref ImageRef, done chan struct{}) (t *thumb) {
	defer func() {
		s.mu.Lock()
		if t != nil {
			s.thumbs[ref.Key] = weak.Make(t)
			runtime.AddCleanup(t, s.forget, ref.Key)
		}
		delete(s.loading, ref.Key)
		s.mu.Unlock()
		close(done)
	}()
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return nil
	}
	enc, err := ref.Fetch(ctx)
	if err != nil || ctx.Err() != nil {
		return nil
	}
	src, err := enc.decode(thumbMaxSide)
	if err != nil {
		return nil
	}
	return &thumb{src: src}
}

func (s *ImageStore) forget(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.thumbs[key].Value() == nil {
		delete(s.thumbs, key)
	}
}

func DecodeImage(data []byte, mimeType string) (ui.ImageSource, error) {
	return EncodedImage{Data: data, MimeType: mimeType}.decode(0)
}

func DecodeDataURL(rawURL string) (ui.ImageSource, error) {
	mimeType, data, err := theme.ParseDataURL(rawURL)
	if err != nil {
		return nil, err
	}
	return DecodeImage(data, mimeType)
}

func ReadImageFile(path string) (EncodedImage, error) {
	if !filepath.IsAbs(path) || len(filepath.VolumeName(path)) > len("C:") {
		return EncodedImage{}, os.ErrInvalid
	}
	info, err := os.Stat(path)
	if err != nil {
		return EncodedImage{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > imageFileMaxBytes {
		return EncodedImage{}, os.ErrInvalid
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return EncodedImage{}, err
	}
	enc := EncodedImage{Data: data, MaxSide: imageFileMaxSide}
	if strings.EqualFold(filepath.Ext(path), ".svg") {
		enc.MimeType = "image/svg+xml"
	}
	return enc, nil
}
