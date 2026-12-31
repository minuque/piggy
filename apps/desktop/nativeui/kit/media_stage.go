package kit

import (
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
	"github.com/egoist/mygo/ui"
)

const (
	audioTick       = 50 * time.Millisecond
	audioEndSlop    = 0.05
	keptWaves       = 64
	keptVideoCovers = 12
)

type fileStamp struct {
	path string
	size int64
	mod  time.Time
}

func stampMediaFile(path string) (fileStamp, error) {
	norm, ok := NormalizeLocalPath(path)
	if !ok || !filepath.IsAbs(norm) || len(filepath.VolumeName(norm)) > len("C:") {
		return fileStamp{}, os.ErrInvalid
	}
	info, err := os.Stat(norm)
	if err != nil {
		return fileStamp{}, err
	}
	if !info.Mode().IsRegular() {
		return fileStamp{}, os.ErrInvalid
	}
	return fileStamp{path: norm, size: info.Size(), mod: info.ModTime()}, nil
}

type recentFiles[T any] struct {
	limit int
	order []fileStamp
	byKey map[fileStamp]T
}

func newRecentFiles[T any](limit int) recentFiles[T] {
	return recentFiles[T]{limit: limit, byKey: make(map[fileStamp]T)}
}

func (r *recentFiles[T]) keep(key fileStamp, v T) {
	if _, ok := r.byKey[key]; !ok {
		r.order = append(r.order, key)
	}
	r.byKey[key] = v
	for len(r.order) > r.limit {
		delete(r.byKey, r.order[0])
		r.order = r.order[1:]
	}
}

type MediaStage struct {
	path    *ui.Signal[string]
	playing *ui.Signal[bool]
	at      *ui.Signal[float64]
	total   float64
	player  *audio.Player
	cancel  func()
	videos  map[*ui.VideoPlayer]func()
	waves   recentFiles[waveform]
	covers  recentFiles[videoCover]
}

func NewMediaStage() *MediaStage {
	return &MediaStage{
		path:    ui.NewSignal(""),
		playing: ui.NewSignal(false),
		at:      ui.NewSignal(0.0),
		videos:  make(map[*ui.VideoPlayer]func()),
		waves:   newRecentFiles[waveform](keptWaves),
		covers:  newRecentFiles[videoCover](keptVideoCovers),
	}
}

func (m *MediaStage) AudioPlaying(path string) bool {
	return m.path.Get() == path && m.playing.Get()
}

type audioPosition struct {
	at      float64
	current bool
}

func (m *MediaStage) audioPosition(path string) audioPosition {
	if m.path.Get() != path {
		return audioPosition{}
	}
	return audioPosition{at: m.at.Get(), current: true}
}

func (m *MediaStage) playAudio(path string, from, total float64) error {
	if m.path.Peek() != path {
		m.closeAudio()
	}
	if m.player == nil {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		player, err := audio.OpenStream(f)
		if err != nil {
			f.Close()
			return err
		}
		m.player = player
	}
	m.pauseVideos(nil)
	if from >= total-audioEndSlop {
		from = 0
	}
	m.total = total
	m.path.Set(path)
	m.seekAudio(path, from)
	m.player.Play()
	m.playing.Set(true)
	m.follow(ui.Current())
	return nil
}

func (m *MediaStage) follow(c *ui.Context) {
	m.stopFollowing()
	m.cancel = c.After(audioTick, func() {
		m.cancel = nil
		if m.player == nil || !m.playing.Peek() {
			return
		}
		if !m.player.Playing() {
			m.at.Set(m.total)
			m.closeAudio()
			return
		}
		m.at.Set(min(m.total, m.player.Position().Seconds()))
		m.follow(c)
	})
}

func (m *MediaStage) stopFollowing() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}

func (m *MediaStage) seekAudio(path string, at float64) {
	if m.path.Peek() != path {
		return
	}
	m.at.Set(at)
	if m.player != nil {
		m.player.Seek(time.Duration(at * float64(time.Second)))
	}
}

func (m *MediaStage) pauseAudio() {
	m.stopFollowing()
	if m.player != nil {
		m.player.Pause()
	}
	m.playing.Set(false)
}

func (m *MediaStage) closeAudio() {
	m.pauseAudio()
	if m.player != nil {
		m.player.Close()
		m.player = nil
	}
}

func (m *MediaStage) StopAudio(path string) {
	if m.path.Peek() == path {
		m.closeAudio()
	}
}

func (m *MediaStage) pauseVideos(except *ui.VideoPlayer) {
	for player := range m.videos {
		if player != except {
			player.Pause()
		}
	}
}

func (m *MediaStage) playVideo(player *ui.VideoPlayer) {
	m.pauseAudio()
	m.pauseVideos(player)
	player.Play()
}

func (m *MediaStage) Release() {
	m.closeAudio()
	for _, leave := range m.videos {
		leave()
	}
}
