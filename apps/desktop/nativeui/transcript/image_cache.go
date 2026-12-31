package transcript

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type LightboxImage struct {
	Source     ui.ImageSource
	Ref        kit.ImageRef
	Title      string
	Diagram    bool
	Attachable bool
	FileName   string
	MimeType   string
	SourceKey  string
	OnSaveEdit func(mimeType string, data []byte) error
	Capture    bool
}

func lightboxSourceKey(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "data:") || len(trimmed) > 256 {
		sum := sha256.Sum256([]byte(trimmed))
		return "sha256:" + hex.EncodeToString(sum[:])
	}
	return trimmed
}

func (s *State) imageRef(spec ToolThumbSpec) kit.ImageRef {
	ref := s.transcriptImage(spec.Data, spec.MimeType)
	filePath := strings.TrimSpace(spec.File)
	if filePath == "" || kit.IsBlockedLocalPath(filePath) {
		return ref
	}
	diskPath := filePath
	if resolved, ok := kit.ResolveLocalPath(filePath, s.activeCwd()); ok {
		diskPath = resolved
	}
	inline := ref.Fetch
	return kit.ImageRef{
		Key: diskPath + "\x00" + ref.Key,
		Fetch: func(ctx context.Context) (kit.EncodedImage, error) {
			if enc, err := kit.ReadImageFile(diskPath); err == nil {
				return enc, nil
			}
			return inline(ctx)
		},
	}
}

func (s *State) transcriptImage(raw, mimeType string) kit.ImageRef {
	key := strings.TrimSpace(raw)
	if s.hub != nil {
		if local, data, mt, ok := s.hub.LocalImage(key); ok {
			return kit.ImageRef{Key: local, Fetch: func(context.Context) (kit.EncodedImage, error) {
				return kit.EncodedImage{Data: data, MimeType: mt}, nil
			}}
		}
		if client := s.hub.Client; client != nil && strings.HasPrefix(key, "/api/v1/") {
			return kit.ImageRef{Key: key, Fetch: func(ctx context.Context) (kit.EncodedImage, error) {
				ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
				defer cancel()
				data, contentType, err := client.FetchBytes(ctx, key)
				return kit.EncodedImage{Data: data, MimeType: cmp.Or(contentType, mimeType)}, err
			}}
		}
	}
	return kit.ImageRef{Key: key, Fetch: func(context.Context) (kit.EncodedImage, error) {
		return parseImageText(key, mimeType)
	}}
}

func parseImageText(text, mimeType string) (kit.EncodedImage, error) {
	if strings.HasPrefix(text, "data:") {
		mt, data, err := theme.ParseDataURL(text)
		return kit.EncodedImage{Data: data, MimeType: mt}, err
	}
	data, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(text)
	}
	return kit.EncodedImage{Data: data, MimeType: mimeType}, err
}

func (s *State) lightboxImages(specs []ToolThumbSpec) []LightboxImage {
	out := make([]LightboxImage, len(specs))
	for i, spec := range specs {
		sourceKey := spec.SourceKey
		if sourceKey == "" {
			sourceKey = cmp.Or(lightboxSourceKey(spec.File), lightboxSourceKey(spec.Data), spec.Key)
		}
		out[i] = LightboxImage{
			Ref:        s.imageRef(spec),
			Title:      spec.Title,
			Attachable: spec.Attachable,
			FileName:   spec.FileName,
			MimeType:   spec.MimeType,
			SourceKey:  sourceKey,
		}
	}
	return out
}

func (s *State) OpenLightbox(images []LightboxImage, index int) {
	s.OpenLightboxFrom(images, index, ui.Rect{})
}

func (s *State) OpenLightboxFrom(images []LightboxImage, index int, origin ui.Rect) {
	if len(images) == 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= len(images) {
		index = len(images) - 1
	}
	s.LightboxOrigin = origin
	s.LightboxImages.Set(images)
	s.LightboxIndex.Set(index)
	s.LightboxOpen.Set(true)
}

func (s *State) OpenCapture(source ui.ImageSource, title string, attach func(mimeType string, data []byte) error) {
	s.OpenLightbox([]LightboxImage{{Source: source, Title: title, OnSaveEdit: attach, Capture: true}}, 0)
}

func (s *State) capturing() bool {
	cur := s.currentLightboxImage()
	return cur != nil && cur.Capture
}

func (s *State) CloseLightbox() {
	s.LightboxOpen.Set(false)
	s.LightboxImages.Set(nil)
	s.LightboxIndex.Set(0)
	s.LightboxOrigin = ui.Rect{}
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

type lightboxSource struct {
	of     *LightboxImage
	src    ui.ImageSource
	failed bool
}

func (s *State) currentLightboxImage() *LightboxImage {
	imgs := s.LightboxImages.Get()
	idx := s.LightboxIndex.Get()
	if idx < 0 || idx >= len(imgs) {
		return nil
	}
	return &imgs[idx]
}

func (s *State) loadLightboxSource() func() lightboxSource {
	shown := ui.NewSignal(lightboxSource{})
	full := ui.NewAsync(s.currentLightboxImage, func(ctx context.Context, img *LightboxImage) (lightboxSource, error) {
		if img == nil || img.Ref.Fetch == nil {
			return lightboxSource{of: img}, nil
		}
		src, err := img.Ref.LoadFull(ctx)
		if err != nil {
			return lightboxSource{of: img, failed: true}, nil
		}
		return lightboxSource{of: img, src: src}, nil
	})
	ui.Watch(full.Get, func(v, _ lightboxSource) { shown.Set(v) })
	return func() lightboxSource {
		img := s.currentLightboxImage()
		if img == nil {
			return lightboxSource{}
		}
		if img.Source != nil {
			return lightboxSource{of: img, src: img.Source}
		}
		if v := shown.Get(); v.of == img {
			return v
		}
		return lightboxSource{of: img}
	}
}
