package transcript

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type stubLightboxClient struct {
	gateway.GatewayClient
	mu    sync.Mutex
	count int
}

func (c *stubLightboxClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *stubLightboxClient) OnDisconnect(func(error)) {}

func (c *stubLightboxClient) StageAttachment(context.Context, string, string, string, []byte) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
	return fmt.Sprintf("att-%d", c.count), nil
}

func waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out waiting for condition")
}

func TestCanAttachLightboxImageRules(t *testing.T) {
	client := &stubLightboxClient{}
	hub := session.NewHub(client, "", session.HubHooks{RunUI: func(fn func()) { fn() }})
	hub.ActiveSessionID = "s1"
	st := NewState(hub, nil)

	ref := kit.ImageRef{Key: "k1", Fetch: func(context.Context) (kit.EncodedImage, error) {
		return kit.EncodedImage{Data: []byte("abc"), MimeType: "image/png"}, nil
	}}

	if st.canAttachLightboxImage(&LightboxImage{Ref: ref, Attachable: false}) {
		t.Fatal("non-attachable image should be hidden")
	}
	if st.canAttachLightboxImage(&LightboxImage{Ref: ref, Attachable: true, Diagram: true}) {
		t.Fatal("diagram image should be hidden")
	}
	if !st.canAttachLightboxImage(&LightboxImage{Ref: ref, Attachable: true}) {
		t.Fatal("attachable image should be shown")
	}

	st.CanAttach = func() bool { return false }
	if st.canAttachLightboxImage(&LightboxImage{Ref: ref, Attachable: true}) {
		t.Fatal("board forbidding attachments should hide button")
	}
}

func TestResolveAttachmentMetaFallback(t *testing.T) {
	pngBytes := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	img := LightboxImage{
		Title: "Generated art",
		Ref:   kit.ImageRef{Key: "data:image/png;base64,AAAA"},
	}
	name, mt, key := resolveAttachmentMeta(img, kit.EncodedImage{Data: pngBytes})
	if mt != "image/png" {
		t.Fatalf("mime = %q; want image/png", mt)
	}
	if name != "Generated art.png" {
		t.Fatalf("name = %q; want Generated art.png", name)
	}
	if key == "" {
		t.Fatal("expected non-empty source key")
	}
}

func TestAttachLightboxImageDedupSessionGuardAndKeepsOpen(t *testing.T) {
	client := &stubLightboxClient{}
	uiCh := make(chan func(), 16)
	hub := session.NewHub(client, "", session.HubHooks{RunUI: func(fn func()) { uiCh <- fn }})
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	hub.Bucket("s2")
	st := NewState(hub, nil)

	drain := func() {
		for {
			select {
			case fn := <-uiCh:
				fn()
			default:
				return
			}
		}
	}

	imgBytes := []byte("hello-image-bytes")
	img := LightboxImage{
		Title:      "Preview",
		Attachable: true,
		FileName:   "preview.png",
		MimeType:   "image/png",
		SourceKey:  "hist-1",
		Ref: kit.ImageRef{
			Key: "hist-1",
			Fetch: func(context.Context) (kit.EncodedImage, error) {
				return kit.EncodedImage{Data: imgBytes, MimeType: "image/png"}, nil
			},
		},
	}
	st.OpenLightbox([]LightboxImage{img}, 0)

	var toasts []string
	toast := func(kind, title string) { toasts = append(toasts, kind+":"+title) }

	st.attachLightboxImage(img, toast)
	waitUntil(t, func() bool {
		drain()
		return len(hub.Attachments) == 1
	})
	if !st.LightboxOpen.Peek() {
		t.Fatal("attaching should keep lightbox open")
	}
	if len(toasts) != 1 || toasts[0][:8] != "success:" {
		t.Fatalf("expected success toast, got %v", toasts)
	}

	st.attachLightboxImage(img, toast)
	waitUntil(t, func() bool {
		drain()
		return len(toasts) == 2
	})
	if len(hub.Attachments) != 1 {
		t.Fatalf("duplicate attach should not insert, got %d attachments", len(hub.Attachments))
	}
	if toasts[1][:8] != "warning:" {
		t.Fatalf("expected warning toast on duplicate, got %v", toasts)
	}

	release := make(chan struct{})
	slowImg := img
	slowImg.SourceKey = "hist-2"
	slowImg.FileName = "slow.png"
	slowImg.Ref.Fetch = func(context.Context) (kit.EncodedImage, error) {
		<-release
		return kit.EncodedImage{Data: []byte("other-bytes"), MimeType: "image/png"}, nil
	}
	st.attachLightboxImage(slowImg, toast)
	hub.ActiveSessionID = "s2"
	close(release)
	waitUntil(t, func() bool {
		drain()
		return !st.attachingLight.Peek()
	})
	if len(hub.Attachments) != 1 {
		t.Fatalf("session switch should drop late attach, got %d attachments", len(hub.Attachments))
	}

	errImg := img
	errImg.SourceKey = "hist-err"
	errImg.Ref.Fetch = func(context.Context) (kit.EncodedImage, error) {
		return kit.EncodedImage{}, errors.New("network failed")
	}
	st.attachLightboxImage(errImg, toast)
	waitUntil(t, func() bool {
		drain()
		return len(toasts) == 3
	})
	if toasts[2][:6] != "error:" {
		t.Fatalf("expected error toast on fetch failure, got %v", toasts)
	}
}
