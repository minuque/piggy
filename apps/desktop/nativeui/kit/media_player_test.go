package kit

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func writeTone(t *testing.T, name string, length time.Duration) string {
	t.Helper()
	const rate = 8000
	samples := make([]float32, int(length.Seconds()*rate))
	for i := range samples {
		samples[i] = float32(0.01 * math.Sin(float64(i)/6))
	}
	path := filepath.Join(t.TempDir(), name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := audio.NewSound(rate, 1, samples).WriteWAV(f); err != nil {
		t.Fatal(err)
	}
	return path
}

func waitFor(t *testing.T, tt *ui.Tester, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Advance(60 * time.Millisecond)
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s, texts=%v", what, tt.Texts())
}

func TestAudioPlaysOnePieceAtATimeAndSurvivesScrollingAway(t *testing.T) {
	ts, stage := theme.NewThemeState(), NewMediaStage()
	first, second := writeTone(t, "first.wav", 3*time.Second), writeTone(t, "second.wav", 3*time.Second)
	shown := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Show(shown.Get, func() {
			ui.Column().Children(func() {
				ViewAudio(ts, MediaView{Stage: stage, Path: first})
				ViewAudio(ts, MediaView{Stage: stage, Path: second})
			})
		})
	}, 400, 120)
	defer tt.Close()
	t.Cleanup(stage.Release)

	waitFor(t, tt, "waveforms", func() bool { return tt.HasText("0:00 / 0:03") || tt.HasText("0:00 / 0:10") })
	if stage.playing.Peek() {
		t.Fatal("nothing may play before a click")
	}
	tt.ClickAt(ui.Point{X: 23, Y: AudioH/2})
	waitFor(t, tt, "first to move", func() bool { return stage.path.Peek() == first && stage.at.Peek() > 0.1 })

	shown.Set(false)
	tt.Frame()
	at := stage.at.Peek()
	waitFor(t, tt, "sound to go on out of view", func() bool { return stage.playing.Peek() && stage.at.Peek() > at+0.1 })
	shown.Set(true)
	waitFor(t, tt, "both cards again", func() bool { return tt.HasText(locales.MediaPause()) && tt.HasText("0:00 / 0:03") })

	tt.ClickAt(ui.Point{X: 23, Y: AudioH+AudioH/2})
	if stage.path.Peek() != second || !stage.playing.Peek() {
		t.Fatalf("second must take over, playing %q", stage.path.Peek())
	}
	stage.Release()
	if stage.playing.Peek() || stage.player != nil {
		t.Fatal("leaving the session must stop and close the sound")
	}
}

func TestAudioSeeksFromTheWaveform(t *testing.T) {
	ts, stage := theme.NewThemeState(), NewMediaStage()
	path := writeTone(t, "long.wav", 10*time.Second)
	tt := ui.NewTester(func() { ViewAudio(ts, MediaView{Stage: stage, Path: path}) }, 400, 60)
	defer tt.Close()
	t.Cleanup(stage.Release)
	waitFor(t, tt, "waveform", func() bool { return tt.HasText("0:00 / 0:03") || tt.HasText("0:00 / 0:10") })
	tt.ClickAt(ui.Point{X: 23, Y: AudioH/2})
	bar, ok := tt.Find(locales.MediaProgress())
	if !ok {
		t.Fatal("no progress bar")
	}
	tt.ClickAt(ui.Point{X: bar.X+bar.W/2, Y: bar.Y+bar.H/2})
	if at := stage.player.Position().Seconds(); at < 4 || at > 6 {
		t.Fatalf("clicking the middle went to %.1fs of 10s", at)
	}
}

func TestBrokenMediaOffersTheSystemPlayer(t *testing.T) {
	ts := theme.NewThemeState()
	broken := filepath.Join(t.TempDir(), "broken.ogg")
	if err := os.WriteFile(broken, []byte("nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	opened := ""
	path := ui.NewSignal(broken)
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			ViewAudio(ts, MediaView{Stage: NewMediaStage(), Path: path.Get(), Open: func(p string) { opened = p }})
		})
	}, 400, 60)
	defer tt.Close()
	waitFor(t, tt, "the way out", func() bool { return tt.HasText(locales.MediaOpenExternal()) })
	tt.Click(locales.MediaOpenExternal())
	if opened != broken || !tt.HasText("broken.ogg") {
		t.Fatalf("opened %q, texts=%v", opened, tt.Texts())
	}
	for _, bad := range []string{filepath.Join(t.TempDir(), "gone.wav"), `\\server\share\a.wav`, "relative.wav"} {
		path.Set(bad)
		waitFor(t, tt, bad, func() bool { return tt.HasText(locales.ReasonMediaFile()) })
	}
}

func TestVideoStopsTheSoundAndClosesOnLeave(t *testing.T) {
	clip, err := filepath.Abs("../../cmd/designlab/media/clip.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := readVideoCover(clip); err != nil {
		t.Skipf("this system cannot decode H.264: %v", err)
	}
	ts, stage := theme.NewThemeState(), NewMediaStage()
	tone := writeTone(t, "tone.wav", 10*time.Second)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ViewAudio(ts, MediaView{Stage: stage, Path: tone})
			ViewVideo(ts, MediaView{Stage: stage, Path: clip})
		})
	}, 400, 260)
	defer tt.Close()
	t.Cleanup(stage.Release)
	waitFor(t, tt, "both ready", func() bool { return tt.HasText("0:03") && tt.HasText("0:00 / 0:10") })
	tt.ClickAt(ui.Point{X: 23, Y: AudioH/2})
	if !stage.playing.Peek() || len(stage.videos) != 0 {
		t.Fatal("the video must stay a still until clicked")
	}
	tt.ClickAt(ui.Point{X: MediaW/2, Y: AudioH+MediaH/2})
	if stage.playing.Peek() || len(stage.videos) != 1 {
		t.Fatalf("video must take over: sound playing=%v, videos=%d", stage.playing.Peek(), len(stage.videos))
	}
	stage.Release()
	tt.Frame()
	if len(stage.videos) != 0 || !tt.HasText("0:03") {
		t.Fatalf("leaving must close the video and show its still, texts=%v", tt.Texts())
	}
}
