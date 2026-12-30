package notices

import (
	"math"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestSessionEventNoticesStayInTopRightStack(t *testing.T) {
	for _, kind := range []string{"complete", "input", "error"} {
		toast, ok := sessionEventNotice(kind, "s1", "Title", "Body")
		if !ok {
			t.Fatalf("%s should be a session notice", kind)
		}
		if toast.Timeout >= 0 {
			t.Fatalf("%s timeout = %v, want a resident notice", kind, toast.Timeout)
		}
		if toast.ID != "sess:s1:"+kind {
			t.Fatalf("%s id = %q", kind, toast.ID)
		}
		if toast.Action == "" {
			t.Fatalf("%s has no action", kind)
		}
	}
	if _, ok := sessionEventNotice("info", "s1", "Title", "Body"); ok {
		t.Fatal("info should not be a session notice")
	}
}

func TestOSNotifyEnabled(t *testing.T) {
	all := gateway.UserPreferences{SessionNotify: true, Notify: true, NotifyComplete: true, NotifyInput: true, NotifyError: true}
	for _, kind := range []string{"complete", "input", "error"} {
		if !osNotifyEnabled(all, kind) {
			t.Fatalf("%s should notify when master and its switch are on", kind)
		}
	}
	if osNotifyEnabled(all, "info") {
		t.Fatalf("only session notification kinds go through the OS path")
	}
	off := all
	off.Notify = false
	for _, kind := range []string{"complete", "input", "error"} {
		if osNotifyEnabled(off, kind) {
			t.Fatalf("%s should stay silent with the master switch off", kind)
		}
	}
	for _, tc := range []struct {
		kind  string
		prefs gateway.UserPreferences
	}{
		{"complete", gateway.UserPreferences{SessionNotify: true, Notify: true, NotifyComplete: false, NotifyInput: true, NotifyError: true}},
		{"input", gateway.UserPreferences{SessionNotify: true, Notify: true, NotifyComplete: true, NotifyInput: false, NotifyError: true}},
		{"error", gateway.UserPreferences{SessionNotify: true, Notify: true, NotifyComplete: true, NotifyInput: true, NotifyError: false}},
	} {
		if osNotifyEnabled(tc.prefs, tc.kind) {
			t.Fatalf("%s should stay silent when its own switch is off", tc.kind)
		}
	}
}

func TestSessionEventEnabled(t *testing.T) {
	def := session.DefaultPreferences()
	nativeOff := def
	nativeOff.Notify = false
	muted := def
	muted.SessionNotify = false
	for _, kind := range []string{"complete", "input", "error"} {
		if !sessionEventEnabled(nativeOff, kind) {
			t.Fatalf("%s should stay on in-app when only native notifications are off", kind)
		}
		if sessionEventEnabled(muted, kind) || osNotifyEnabled(muted, kind) {
			t.Fatalf("%s should be silent with session notifications off", kind)
		}
	}
	def.NotifyComplete = false
	if sessionEventEnabled(def, "complete") || !sessionEventEnabled(def, "input") {
		t.Fatal("event switches should gate only their own kind")
	}
}

func TestSynthesizeAllBuiltInSounds(t *testing.T) {
	for _, id := range session.NotifySounds {
		if id == "none" {
			continue
		}
		recipe, ok := soundRecipes[id]
		if !ok {
			t.Fatalf("missing recipe for sound %q", id)
		}
		samples := synthesizeSamples(recipe)
		if len(samples) == 0 || len(samples)%soundChannels != 0 {
			t.Fatalf("sound %q produced invalid sample count %d", id, len(samples))
		}
		var peak float32
		for _, v := range samples {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Fatalf("sound %q produced non-finite sample", id)
			}
			a := float32(math.Abs(float64(v)))
			if a > peak {
				peak = a
			}
		}
		if peak < 0.2 || peak > 0.95 {
			t.Fatalf("sound %q peak = %v, want in [0.2, 0.95]", id, peak)
		}
	}
}

func TestSessionEventSoundAndPositions(t *testing.T) {
	def := session.DefaultPreferences()
	muted := def
	muted.NotifySound = false
	if got := sessionEventSound(muted, "complete"); got != "" {
		t.Fatalf("muted sound = %q, want empty", got)
	}

	zeroVol := def
	zeroVol.NotifyVolume = 0
	if got := sessionEventSound(zeroVol, "complete"); got != "" {
		t.Fatalf("zero volume sound = %q, want empty", got)
	}

	noneSound := def
	noneSound.NotifyCompleteSound = "none"
	if got := sessionEventSound(noneSound, "complete"); got != "" {
		t.Fatalf("none sound = %q, want empty", got)
	}

	sp, tp := session.ResolveNotifyPositions("top-center", "top-center")
	if sp != "top-center" || tp != "top-right" {
		t.Fatalf("ResolveNotifyPositions(top-center, top-center) = (%q, %q)", sp, tp)
	}
}
