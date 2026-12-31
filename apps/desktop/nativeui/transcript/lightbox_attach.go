package transcript

import (
	"cmp"
	"context"
	"errors"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

var mimePreferredExt = map[string]string{
	"image/png":     ".png",
	"image/jpeg":    ".jpg",
	"image/webp":    ".webp",
	"image/gif":     ".gif",
	"image/svg+xml": ".svg",
	"image/bmp":     ".bmp",
	"image/tiff":    ".tiff",
	"image/avif":    ".avif",
	"image/heic":    ".heic",
}

func (s *State) canAttachLightboxImage(img *LightboxImage) bool {
	if img == nil || !img.Attachable || img.Diagram || img.Ref.Fetch == nil {
		return false
	}
	if s.hub == nil || s.hub.Client == nil {
		return false
	}
	if s.CanAttach != nil && !s.CanAttach() {
		return false
	}
	return true
}

func normalizeMime(raw string) string {
	mt := strings.TrimSpace(raw)
	if semi := strings.IndexByte(mt, ';'); semi >= 0 {
		mt = strings.TrimSpace(mt[:semi])
	}
	return strings.ToLower(mt)
}

func cleanRefKeyPath(key string) string {
	head, _, _ := strings.Cut(key, "\x00")
	head = strings.TrimSpace(head)
	if head == "" || strings.HasPrefix(head, "data:") || len(head) > 256 {
		return ""
	}
	return head
}

func extForMime(mt string) string {
	if ext := mimePreferredExt[mt]; ext != "" {
		return ext
	}
	if exts, err := mime.ExtensionsByType(mt); err == nil && len(exts) > 0 {
		return exts[0]
	}
	return ""
}

func sanitizeBaseName(raw string) string {
	replacer := strings.NewReplacer(
		"/", "-", `\`, "-", ":", "-", "*", "-", "?", "-", `"`, "-", "<", "-", ">", "-", "|", "-",
		"\r", " ", "\n", " ", "\t", " ",
	)
	s := strings.TrimSpace(replacer.Replace(raw))
	s = strings.Trim(s, ".")
	if s == "" {
		return ""
	}
	runes := []rune(s)
	if len(runes) > 64 {
		s = strings.TrimSpace(string(runes[:64]))
	}
	return s
}

func resolveAttachmentMeta(img LightboxImage, enc kit.EncodedImage) (fileName, mimeType, sourceKey string) {
	refPath := cleanRefKeyPath(img.Ref.Key)
	mt := normalizeMime(enc.MimeType)
	if mt == "" || mt == "application/octet-stream" {
		mt = normalizeMime(img.MimeType)
	}
	if mt == "" || mt == "application/octet-stream" {
		if ext := filepath.Ext(img.FileName); ext != "" {
			mt = normalizeMime(mime.TypeByExtension(ext))
		}
	}
	if (mt == "" || mt == "application/octet-stream") && refPath != "" {
		if ext := filepath.Ext(refPath); ext != "" {
			mt = normalizeMime(mime.TypeByExtension(ext))
		}
	}
	if (mt == "" || mt == "application/octet-stream") && len(enc.Data) > 0 {
		mt = normalizeMime(http.DetectContentType(enc.Data))
	}
	if mt == "" {
		mt = "application/octet-stream"
	}

	name := strings.TrimSpace(img.FileName)
	if name != "" {
		name = filepath.Base(name)
	}
	if name == "" || name == "." || name == "/" || name == `\` || strings.HasPrefix(name, "data:") {
		if refPath != "" && filepath.Ext(refPath) != "" {
			name = filepath.Base(refPath)
		}
	}
	if name == "" || name == "." || name == "/" || name == `\` || strings.HasPrefix(name, "data:") {
		name = sanitizeBaseName(img.Title)
	}
	if name == "" {
		name = "image"
	}
	if filepath.Ext(name) == "" {
		if ext := extForMime(mt); ext != "" {
			name += ext
		}
	}

	sourceKey = strings.TrimSpace(img.SourceKey)
	if sourceKey == "" {
		sourceKey = lightboxSourceKey(img.Ref.Key)
	}
	return name, mt, sourceKey
}

func (s *State) attachCurrentLightboxImage(c *ui.Context) {
	cur := s.currentLightboxImage()
	if cur == nil {
		return
	}
	s.attachLightboxImage(*cur, func(kind, title string) {
		if c != nil {
			s.lightboxToastID = c.AddToast(ui.Toast{Title: title, Type: kind})
			return
		}
		if s.hub != nil {
			s.hub.Notify(kind, title)
		}
	})
}

func (s *State) attachLightboxImage(img LightboxImage, toast func(kind, title string)) {
	if !s.canAttachLightboxImage(&img) {
		return
	}
	if s.attachingLight != nil && s.attachingLight.Peek() {
		return
	}
	hub := s.hub
	originSession := hub.ActiveSessionID
	if s.attachingLight != nil {
		s.attachingLight.Set(true)
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		enc, fetchErr := img.Ref.Fetch(ctx)
		hub.RunUI(func() {
			if s.attachingLight != nil {
				s.attachingLight.Set(false)
			}
			if fetchErr != nil {
				if toast != nil {
					toast("error", locales.LightboxAttachFailed(fetchErr.Error()))
				}
				return
			}
			if hub.ActiveSessionID != originSession {
				return
			}
			if s.CanAttach != nil && !s.CanAttach() {
				return
			}
			name, mt, sourceKey := resolveAttachmentMeta(img, enc)
			err := hub.StageAttachmentChecked(name, mt, sourceKey, enc.Data)
			if toast == nil {
				return
			}
			toast(attachNotice(err, mt))
		})
	}()
}

func attachNotice(err error, mimeType string) (kind, title string) {
	switch {
	case err == nil:
		return "success", locales.LightboxAddedToChat()
	case errors.Is(err, session.ErrAttachmentDuplicate):
		return "warning", locales.LightboxAlreadyAttached()
	case errors.Is(err, session.ErrAttachmentTooLarge):
		if session.IsImageMime(mimeType) {
			return "error", locales.LightboxAttachTooLarge("3 MB")
		}
		return "error", locales.LightboxAttachTooLarge("25 MB")
	case errors.Is(err, session.ErrAttachmentBatchFull):
		return "error", locales.LightboxAttachBatchFull()
	}
	return "error", locales.LightboxAttachFailed(cmp.Or(err.Error(), "unknown error"))
}
