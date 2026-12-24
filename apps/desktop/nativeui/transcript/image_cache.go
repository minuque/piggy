package transcript

import (
	"context"
	"encoding/base64"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

type LightboxImage struct {
	Source  ui.ImageSource
	Title   string
	Diagram bool
}

func imageCacheKey(key, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "/api/v1/") {
		return trimmed
	}
	return key
}

func (s *State) IsImageLoading(key, raw string) bool {
	if s.hub != nil {
		if local, _, _, ok := s.hub.LocalImage(strings.TrimSpace(raw)); ok && s.Images.Loading(local) {
			return true
		}
	}
	return s.imageLoading[imageCacheKey(key, raw)]
}

func (s *State) DecodeInlineImage(key, raw, mimeType string) ui.ImageSource {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if s.hub != nil {
		local, data, mt, ok := s.hub.LocalImage(trimmed)
		if src := s.Images.Get(local); src != nil {
			return src
		}
		if ok {
			return s.Images.Load(local, data, mt)
		}
	}
	cacheKey := imageCacheKey(key, trimmed)
	if src, ok := s.ImageCache[cacheKey]; ok {
		return src
	}
	if strings.HasPrefix(trimmed, "/api/v1/") {
		if s.hub == nil || s.hub.Client == nil || s.imageLoading[cacheKey] || s.imageFailed[cacheKey] {
			return nil
		}
		s.imageLoading[cacheKey] = true
		reqPath := trimmed
		mt := mimeType
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			data, contentType, err := s.hub.Client.FetchBytes(ctx, reqPath)
			var src ui.ImageSource
			if err == nil && len(data) > 0 {
				if contentType != "" {
					mt = contentType
				}
				src, err = kit.DecodeImage(data, mt)
			}
			s.hub.RunUI(func() {
				delete(s.imageLoading, cacheKey)
				if err != nil || src == nil {
					s.imageFailed[cacheKey] = true
				} else {
					if len(s.ImageCache) > 64 {
						clear(s.ImageCache)
					}
					s.ImageCache[cacheKey] = src
				}
				s.ImageRev.Update(func(v uint64) uint64 { return v + 1 })
			})
		}()
		return nil
	}
	var (
		data []byte
		err  error
		mt   = mimeType
	)
	if strings.HasPrefix(trimmed, "data:") {
		comma := strings.IndexByte(trimmed, ',')
		if comma <= 0 {
			return nil
		}
		header := trimmed[:comma]
		payload := trimmed[comma+1:]
		if strings.Contains(header, ";base64") {
			data, err = base64.StdEncoding.DecodeString(payload)
			if err != nil {
				data, err = base64.RawStdEncoding.DecodeString(payload)
			}
		} else {
			data = []byte(payload)
		}
		if strings.Contains(strings.ToLower(header), "svg") {
			mt = "image/svg+xml"
		}
	} else {
		data, err = base64.StdEncoding.DecodeString(trimmed)
		if err != nil {
			data, err = base64.RawStdEncoding.DecodeString(trimmed)
		}
	}
	if err != nil || len(data) == 0 {
		return nil
	}
	src, err := kit.DecodeImage(data, mt)
	if err != nil || src == nil {
		return nil
	}
	if len(s.ImageCache) > 64 {
		clear(s.ImageCache)
	}
	s.ImageCache[cacheKey] = src
	return src
}

func (s *State) OpenLightbox(images []LightboxImage, index int) {
	if len(images) == 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= len(images) {
		index = len(images) - 1
	}
	s.LightboxImages.Set(images)
	s.LightboxIndex.Set(index)
	s.LightboxOpen.Set(true)
}

func (s *State) CloseLightbox() {
	s.LightboxOpen.Set(false)
	s.LightboxImages.Set(nil)
	s.LightboxIndex.Set(0)
}

func (s *State) StepLightbox(delta int) {
	imgs := s.LightboxImages.Peek()
	if len(imgs) <= 1 {
		return
	}
	next := s.LightboxIndex.Peek() + delta
	if next < 0 || next >= len(imgs) {
		return
	}
	s.LightboxIndex.Set(next)
}
