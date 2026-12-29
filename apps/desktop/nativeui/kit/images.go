package kit

import (
	"container/list"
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
	miniMaxSide       = 256
	thumbBudget       = 24 << 20
	svgThumbBytes     = 64 << 10
	ImageFileMaxBytes = 32 << 20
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

func (t *thumb) bytes() int {
	if _, ok := t.src.(*ui.SVG); ok {
		return svgThumbBytes
	}
	w, h := ui.ImageSize(t.src)
	return int(w) * int(h) * 4
}

type thumbKey struct {
	image string
	side  int
}

type recentThumb struct {
	key   thumbKey
	thumb *thumb
}

type ImageStore struct {
	mu       sync.Mutex
	thumbs   map[thumbKey]weak.Pointer[thumb]
	loading  map[thumbKey]chan struct{}
	slots    chan struct{}
	recent   *list.List
	recentAt map[thumbKey]*list.Element
	held     int
	budget   int
}

func NewImageStore() *ImageStore {
	return &ImageStore{
		thumbs:   make(map[thumbKey]weak.Pointer[thumb]),
		loading:  make(map[thumbKey]chan struct{}),
		slots:    make(chan struct{}, max(1, runtime.NumCPU()/2)),
		recent:   list.New(),
		recentAt: make(map[thumbKey]*list.Element),
		budget:   thumbBudget,
	}
}

func (s *ImageStore) Thumb(ref ImageRef) func() ui.ImageSource {
	return s.view(ref, thumbMaxSide)
}

func (s *ImageStore) PeekThumb(ref ImageRef) ui.ImageSource {
	key := thumbKey{ref.Key, thumbMaxSide}
	s.mu.Lock()
	hit := s.cached(key)
	s.mu.Unlock()
	if hit != nil {
		return hit.src
	}
	return nil
}

func (s *ImageStore) LoadThumb(ctx context.Context, ref ImageRef) ui.ImageSource {
	if t := s.load(ctx, ref, thumbKey{ref.Key, thumbMaxSide}); t != nil {
		return t.src
	}
	return nil
}

func (s *ImageStore) MiniThumb(ref ImageRef) func() ui.ImageSource {
	s.mu.Lock()
	full := s.cached(thumbKey{ref.Key, thumbMaxSide})
	s.mu.Unlock()
	if full != nil {
		return func() ui.ImageSource { return full.src }
	}
	return s.view(ref, miniMaxSide)
}

func (s *ImageStore) view(ref ImageRef, side int) func() ui.ImageSource {
	key := thumbKey{ref.Key, side}
	s.mu.Lock()
	hit := s.cached(key)
	s.mu.Unlock()
	if hit != nil {
		return func() ui.ImageSource { return hit.src }
	}
	loaded := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (*thumb, error) {
		return s.load(ctx, ref, key), nil
	})
	return func() ui.ImageSource {
		if t := loaded.Get(); t != nil {
			return t.src
		}
		return nil
	}
}

func (s *ImageStore) cached(key thumbKey) *thumb {
	t := s.thumbs[key].Value()
	if t != nil {
		s.keep(key, t)
	}
	return t
}

func (s *ImageStore) keep(key thumbKey, t *thumb) {
	if at, ok := s.recentAt[key]; ok {
		s.recent.MoveToFront(at)
		return
	}
	s.recentAt[key] = s.recent.PushFront(recentThumb{key, t})
	s.held += t.bytes()
	for s.held > s.budget {
		last := s.recent.Remove(s.recent.Back()).(recentThumb)
		delete(s.recentAt, last.key)
		s.held -= last.thumb.bytes()
	}
}

func (s *ImageStore) load(ctx context.Context, ref ImageRef, key thumbKey) *thumb {
	for {
		s.mu.Lock()
		if t := s.cached(key); t != nil {
			s.mu.Unlock()
			return t
		}
		busy := s.loading[key]
		if busy == nil {
			done := make(chan struct{})
			s.loading[key] = done
			s.mu.Unlock()
			return s.decodeThumb(ctx, ref, key, done)
		}
		s.mu.Unlock()
		select {
		case <-busy:
		case <-ctx.Done():
			return nil
		}
	}
}

func (s *ImageStore) decodeThumb(ctx context.Context, ref ImageRef, key thumbKey, done chan struct{}) (t *thumb) {
	defer func() {
		s.mu.Lock()
		if t != nil {
			s.thumbs[key] = weak.Make(t)
			runtime.AddCleanup(t, s.forget, key)
			s.keep(key, t)
		}
		delete(s.loading, key)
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
	src, err := enc.decode(key.side)
	if err != nil {
		return nil
	}
	return &thumb{src: src}
}

func (s *ImageStore) forget(key thumbKey) {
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
	norm, ok := NormalizeLocalPath(path)
	if !ok || !filepath.IsAbs(norm) || len(filepath.VolumeName(norm)) > len("C:") {
		return EncodedImage{}, os.ErrInvalid
	}
	info, err := os.Stat(norm)
	if err != nil {
		return EncodedImage{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > ImageFileMaxBytes {
		return EncodedImage{}, os.ErrInvalid
	}
	data, err := os.ReadFile(norm)
	if err != nil {
		return EncodedImage{}, err
	}
	enc := EncodedImage{Data: data, MaxSide: imageFileMaxSide}
	if strings.EqualFold(filepath.Ext(norm), ".svg") {
		enc.MimeType = "image/svg+xml"
	}
	return enc, nil
}
