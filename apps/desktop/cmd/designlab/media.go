package main

import (
	_ "embed"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	labSpeechRate    = 16000
	labSpeechSeconds = 7
)

//go:embed media/clip.mp4
var labClip []byte

var labMedia = sync.OnceValue(func() struct{ speech, clip, broken string } {
	dir := filepath.Join(os.TempDir(), "piggy-designlab-media")
	out := struct{ speech, clip, broken string }{filepath.Join(dir, "speech.wav"), filepath.Join(dir, "clip.mp4"), filepath.Join(dir, "broken.mp4")}
	if os.MkdirAll(dir, 0o755) != nil {
		return out
	}
	samples := make([]float32, labSpeechRate*labSpeechSeconds)
	for i := range samples {
		t := float64(i) / labSpeechRate
		loud := math.Abs(math.Sin(t*5.3)) * math.Abs(math.Sin(t*1.1+0.4))
		samples[i] = float32(0.3 * loud * math.Sin(2*math.Pi*220*t))
	}
	if f, err := os.Create(out.speech); err == nil {
		_ = audio.NewSound(labSpeechRate, 1, samples).WriteWAV(f)
		_ = f.Close()
	}
	_ = os.WriteFile(out.clip, labClip, 0o644)
	_ = os.WriteFile(out.broken, labClip[:4000], 0o644)
	return out
})

const (
	labDrawTool  = "mcp__magpie__magpie_image__generate_image"
	labFilmTool  = "mcp__magpie__magpie_image__generate_video"
	labSpeakTool = "mcp__elevenlabs__text_to_speech"
)

func mediaSession() *labSession {
	files := labMedia()
	at := ts(50)
	drawCall, drawRes := toolPair("md-draw", labDrawTool, at, map[string]any{"prompt": "远山", "n": 5}, "Generated 5 images.", false)
	for _, colors := range [][2]string{{"#27324f", "#6e79d6"}, {"#e9d9c8", "#7f9c8b"}, {"#3b2a3f", "#c86b85"}, {"#d8e4ea", "#5b7c99"}, {"#1f3a34", "#7fb77e"}} {
		drawRes.Content = append(drawRes.Content, labCover(colors[0], colors[1]))
	}
	speakCall, speakRes := toolPair("md-speak", labSpeakTool, at, map[string]any{"text": "欢迎使用 piggy"}, "Success. File saved as: "+files.speech+". Voice used: Adam", false)
	filmCall, filmRes := toolPair("md-film", labFilmTool, at, map[string]any{"prompt": "晨雾里的远山"}, "Generated a video with m, saved to:\n- "+files.clip+"\n", false)
	running := []gateway.ContentPart{
		call("md-draw-run", labDrawTool, map[string]any{"prompt": "深色封面"}),
		call("md-speak-run", labSpeakTool, map[string]any{"text": "开场白"}),
		call("md-film-run", labFilmTool, map[string]any{"prompt": "片头"}),
	}
	began := time.Now().Add(-57 * time.Second).UnixMilli()
	history := []gateway.TranscriptItem{
		userAt("md-u1", ts(49), "画五张远山，配一段旁白和短片"),
		assistantAt("md-a1", at, drawCall, speakCall, filmCall),
		drawRes, speakRes, filmRes,
		userAt("md-u2", ts(51), "再来一组片头"),
		assistantAt("md-a2", began, running...),
	}
	for _, part := range running {
		history = append(history, gateway.TranscriptItem{ID: "r-" + part.ToolCallID, Role: "tool", ToolCallID: part.ToolCallID, ToolName: part.ToolName, Input: part.Input, Status: "running", Timestamp: began + 45_000})
	}
	return &labSession{meta: meta("s-media", "生成图片、语音与视频", labCwdMain, 4), phase: "turn", history: history}
}

func (st *componentGalleryState) partMediaWait() {
	ui.Row().Style(s.Gap(theme.Space4), s.Wrap(true)).Children(func() {
		kit.ViewSpeechWait()
		kit.ViewVideoWait()
	})
}

func (st *componentGalleryState) partMediaPlayer() {
	files := labMedia()
	stage := kit.NewMediaStage()
	open := func(string) {}
	ui.Row().Style(s.Gap(theme.Space4), s.Wrap(true)).Children(func() {
		kit.ViewAudio(st.ts, kit.MediaView{Stage: stage, Path: files.speech, Open: open})
		kit.ViewVideo(st.ts, kit.MediaView{Stage: stage, Path: files.clip, Open: open})
	})
}

func (st *componentGalleryState) partMediaTrouble() {
	files := labMedia()
	stage := kit.NewMediaStage()
	ui.Row().Style(s.Gap(theme.Space4), s.Wrap(true)).Children(func() {
		kit.ViewMediaFailed(true, false, "429 rate limited")
		kit.ViewMediaFailed(false, false, "429 rate limited")
		kit.ViewVideo(st.ts, kit.MediaView{Stage: stage, Path: files.broken, Open: func(string) {}})
	})
}
