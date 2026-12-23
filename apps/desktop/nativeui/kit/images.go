package kit

import (
	"encoding/base64"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

const (
	imageStoreCap     = 64
	imageFileMaxBytes = 32 << 20
	imageFileMaxSide  = 4096
)

type ImageStore struct {
	Rev     *ui.Signal[uint64]
	post    func(func())
	srcs    map[string]ui.ImageSource
	order   []string
	loading map[string]bool
	failed  map[string]bool
}

func NewImageStore(post func(func())) *ImageStore {
	return &ImageStore{
		Rev:     ui.NewSignal(uint64(0)),
		post:    post,
		srcs:    make(map[string]ui.ImageSource),
		loading: make(map[string]bool),
		failed:  make(map[string]bool),
	}
}

func DecodeImage(data []byte, mimeType string) (ui.ImageSource, error) {
	if strings.Contains(strings.ToLower(mimeType), "svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmap(data)
}

func DecodeDataURL(rawURL string) (ui.ImageSource, error) {
	if !strings.HasPrefix(rawURL, "data:") {
		return nil, os.ErrNotExist
	}
	comma := strings.IndexByte(rawURL, ',')
	if comma <= len("data:") {
		return nil, os.ErrInvalid
	}
	header := rawURL[len("data:"):comma]
	payload := rawURL[comma+1:]
	var data []byte
	var err error
	if strings.Contains(strings.ToLower(header), ";base64") {
		data, err = base64.StdEncoding.DecodeString(payload)
	} else {
		var unescaped string
		unescaped, err = url.PathUnescape(payload)
		data = []byte(unescaped)
	}
	if err != nil {
		return nil, err
	}
	return DecodeImage(data, header)
}

func (s *ImageStore) Get(key string) ui.ImageSource {
	return s.srcs[key]
}

func (s *ImageStore) Loading(key string) bool {
	return s.loading[key]
}

func (s *ImageStore) Load(key string, data []byte, mimeType string) ui.ImageSource {
	if len(data) == 0 {
		return s.srcs[key]
	}
	return s.load(key, func() (ui.ImageSource, error) { return DecodeImage(data, mimeType) })
}

func (s *ImageStore) LoadFile(path string) ui.ImageSource {
	return s.load(path, func() (ui.ImageSource, error) { return decodeImageFile(path) })
}

func decodeImageFile(path string) (ui.ImageSource, error) {
	if !filepath.IsAbs(path) || len(filepath.VolumeName(path)) > len("C:") {
		return nil, os.ErrInvalid
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > imageFileMaxBytes {
		return nil, os.ErrInvalid
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(filepath.Ext(path), ".svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmapScaled(data, imageFileMaxSide)
}

func (s *ImageStore) load(key string, decode func() (ui.ImageSource, error)) ui.ImageSource {
	if src, ok := s.srcs[key]; ok {
		return src
	}
	if s.loading[key] || s.failed[key] {
		return nil
	}
	s.loading[key] = true
	go func() {
		src, err := decode()
		s.post(func() {
			delete(s.loading, key)
			if err != nil || src == nil {
				s.failed[key] = true
			} else {
				s.Put(key, src)
			}
			s.Rev.Update(func(v uint64) uint64 { return v + 1 })
		})
	}()
	return nil
}

func (s *ImageStore) Put(key string, src ui.ImageSource) {
	if _, ok := s.srcs[key]; !ok {
		s.order = append(s.order, key)
	}
	s.srcs[key] = src
	for len(s.order) > imageStoreCap {
		delete(s.srcs, s.order[0])
		s.order = s.order[1:]
	}
}

func (s *ImageStore) Forget(key string) {
	if _, ok := s.srcs[key]; !ok {
		return
	}
	delete(s.srcs, key)
	s.order = slices.DeleteFunc(s.order, func(k string) bool { return k == key })
}
