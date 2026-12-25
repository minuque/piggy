package transcript

import (
	"cmp"
	"context"
	"encoding/base64"
	"os"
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

func (s *State) IsImageLoading(raw string) bool {
	key := strings.TrimSpace(raw)
	if s.hub != nil {
		if local, _, _, ok := s.hub.LocalImage(key); ok && s.Images.Loading(local) {
			return true
		}
	}
	return s.imageLoading[key]
}

func (s *State) DecodeInlineImage(raw, mimeType string) ui.ImageSource {
	key := strings.TrimSpace(raw)
	if key == "" {
		return nil
	}
	if s.hub != nil {
		local, data, mt, ok := s.hub.LocalImage(key)
		if src := s.Images.Get(local); src != nil {
			return src
		}
		if ok {
			return s.Images.Load(local, data, mt)
		}
	}
	if src := s.Images.Get(key); src != nil {
		return src
	}
	if strings.HasPrefix(key, "/api/v1/") {
		s.fetchImage(key, mimeType)
		return nil
	}
	src, err := decodeImageText(key, mimeType)
	if err != nil || src == nil {
		return nil
	}
	s.Images.Put(key, src)
	return src
}

func (s *State) fetchImage(path, mimeType string) {
	if s.hub == nil || s.hub.Client == nil || s.imageLoading[path] || s.imageFailed[path] {
		return
	}
	s.imageLoading[path] = true
	client := s.hub.Client
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		data, contentType, err := client.FetchBytes(ctx, path)
		var src ui.ImageSource
		if err == nil && len(data) > 0 {
			src, err = kit.DecodeImage(data, cmp.Or(contentType, mimeType))
		}
		s.hub.RunUI(func() {
			delete(s.imageLoading, path)
			if err != nil || src == nil {
				s.imageFailed[path] = true
			} else {
				s.Images.Put(path, src)
			}
			s.ImageRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	}()
}

func decodeImageText(text, mimeType string) (ui.ImageSource, error) {
	if rest, ok := strings.CutPrefix(text, "data:"); ok {
		header, payload, found := strings.Cut(rest, ",")
		if !found {
			return nil, os.ErrInvalid
		}
		if strings.Contains(strings.ToLower(header), "svg") {
			mimeType = "image/svg+xml"
		}
		if !strings.Contains(header, ";base64") {
			return kit.DecodeImage([]byte(payload), mimeType)
		}
		text = payload
	}
	data, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(text)
	}
	if err != nil {
		return nil, err
	}
	return kit.DecodeImage(data, mimeType)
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
