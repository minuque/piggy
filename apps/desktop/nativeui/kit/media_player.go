package kit

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/audio"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	MediaW          float32 = 320
	MediaH          float32 = 180
	AudioH          float32 = 44
	waveBars                = 400
	waveBarPitch    float32 = 4
	waveBarW        float32 = 2
	waveCurve               = 0.6
	wavePeaksPerSec         = 50
	seekSlop                = 0.3
	videoCoverSide          = 640
)

type MediaView struct {
	Stage *MediaStage
	Path  string
	Open  func(path string)
	Fill  bool
}

const FailureLines = 4

var mediaInset = s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))

func FormatClock(d time.Duration) string {
	sec := int(max(d, 0) / time.Second)
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

type waveform struct {
	bars  []float32
	total time.Duration
}

func readWaveform(path string) (waveform, error) {
	f, err := os.Open(path)
	if err != nil {
		return waveform{}, err
	}
	defer f.Close()
	d, _, err := audio.NewDecoder(f)
	if err != nil {
		return waveform{}, err
	}
	peaks, frames, err := audio.ReadPeaks(d, max(1, d.SampleRate()/wavePeaksPerSec))
	if err != nil {
		return waveform{}, err
	}
	if len(peaks) == 0 {
		return waveform{}, errors.New("audio has no samples")
	}
	bars := make([]float32, min(waveBars, len(peaks)))
	var top float32
	for i := range bars {
		for _, p := range peaks[i*len(peaks)/len(bars) : (i+1)*len(peaks)/len(bars)] {
			bars[i] = max(bars[i], p.Max, -p.Min)
		}
		top = max(top, bars[i])
	}
	if top > 0 {
		for i := range bars {
			bars[i] = float32(math.Pow(float64(bars[i]/top), waveCurve))
		}
	}
	return waveform{bars: bars, total: time.Duration(frames) * time.Second / time.Duration(d.SampleRate())}, nil
}

type videoCover struct {
	img   *ui.YUVImage
	total time.Duration
}

func readVideoCover(path string) (videoCover, error) {
	r, err := video.NewReader(path, video.ReaderOptions{MaxWidth: videoCoverSide, MaxHeight: videoCoverSide})
	if err != nil {
		return videoCover{}, err
	}
	defer r.Close()
	img, _, err := r.Frame(0)
	return videoCover{img: img, total: r.Duration()}, err
}

type mediaLoad[T any] struct {
	value T
	err   error
	done  bool
}

func loadMedia[T any](kept *recentFiles[T], path string, read func(string) (T, error)) *ui.Signal[mediaLoad[T]] {
	key, err := stampMediaFile(path)
	if err != nil {
		return ui.NewSignalFunc(mediaLoad[T]{err: err, done: true}, nil)
	}
	if hit, ok := kept.byKey[key]; ok {
		return ui.NewSignalFunc(mediaLoad[T]{value: hit, done: true}, nil)
	}
	out := ui.NewSignalFunc(mediaLoad[T]{}, nil)
	c := ui.Current()
	gone := false
	ui.OnCleanup(func() { gone = true })
	go func() {
		v, err := read(key.path)
		c.Post(func() {
			if err == nil {
				kept.keep(key, v)
			}
			if !gone {
				out.Set(mediaLoad[T]{value: v, err: err, done: true})
			}
		})
	}()
	return out
}

func audioShell(fn func()) ui.Element {
	return ui.Row().Style(
		s.Width(MediaW),
		s.MaxWidth(s.Fill),
		s.Height(AudioH),
		s.Padding(0, theme.Space2),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Surface),
	).Children(fn)
}

func videoShell(fill bool, fn func()) ui.Element {
	size := s.Of(s.Width(MediaW), s.MaxWidth(s.Fill), s.Height(MediaH), s.Radius(theme.RadiusMD))
	if fill {
		size = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	}
	return ui.Box().Style(size, s.Background(s.Palette.Surface), s.Overflow(s.Clip)).Children(fn)
}

func ViewSpeechWait() ui.Element { return audioShell(func() { SpeechWaitCanvas() }) }

func ViewVideoWait() ui.Element { return videoShell(false, func() { VideoWaitCanvas() }) }

func mediaNotice(slim, fill bool, fn func()) ui.Element {
	if slim {
		return audioShell(fn).Style(s.Padding(0, theme.Space2, 0, theme.Space3))
	}
	return videoShell(fill, func() {
		ui.Column().Style(mediaInset, s.Padding(theme.Space3), s.Align(s.Center), s.Justify(s.Center), s.Gap(theme.Space2)).Children(fn)
	})
}

func ViewMediaFailed(slim, fill bool, reason string) {
	mediaNotice(slim, fill, func() {
		theme.StaticIcon("circle-alert", theme.IconMD, s.Palette.Danger)
		text := ui.Text(reason).Tooltip(reason).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger), s.MinWidth(0), s.MaxWidth(s.Fill))
		if slim {
			text.Style(s.SingleLine(true))
		} else {
			text.Style(s.MaxLines(FailureLines), s.TextAlign(s.Center))
		}
	}).Style(s.BorderWidth(1), s.BorderColor(theme.Line(s.Palette.Danger)))
}

func viewMediaUnplayable(v MediaView, slim bool, err error) {
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
		ViewMediaFailed(slim, v.Fill, locales.ReasonMediaFile())
		return
	}
	mediaNotice(slim, v.Fill, func() {
		ui.Text(filepath.Base(v.Path)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0), s.MaxWidth(s.Fill))
		if slim {
			ui.Box().Style(s.Grow(1))
		}
		if v.Open != nil && CanOpenExternally(v.Path) {
			SmallButton(ButtonSecondary, locales.MediaOpenExternal()).OnClick(func() { v.Open(v.Path) })
		}
	})
}

func playLabel(playing func() bool) func() string {
	return func() string {
		if playing() {
			return locales.MediaPause()
		}
		return locales.MediaPlay()
	}
}

func toggleGlyph(on func() bool, onName, offName string, col s.Color) {
	box := ui.Box().Style(s.Width(theme.IconMD), s.Height(theme.IconMD), s.NoShrink(true))
	ui.Effect(func() { on(); box.Repaint() })
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		name := offName
		if on() {
			name = onName
		}
		p.Icon(theme.StaticSVG(name), r, col)
	})
}

func viewClockPair(ts *theme.ThemeState, at, total func() time.Duration, col s.Color) {
	ui.Text(func() string { return FormatClock(at()) + " / " + FormatClock(total()) }).Style(
		s.Font(ts.MonoFont()),
		theme.Text(theme.TextXS),
		s.FontFeatures("tnum"),
		s.TextColor(col),
		s.NoShrink(true),
	)
}

func seconds(v float64) time.Duration { return time.Duration(v * float64(time.Second)) }

func ViewAudio(ts *theme.ThemeState, v MediaView) {
	loaded := loadMedia(&v.Stage.waves, v.Path, readWaveform)
	broken := ui.NewSignal[error](nil)
	ui.Dynamic(func() {
		wave := loaded.Get()
		err := broken.Get()
		if err == nil {
			err = wave.err
		}
		switch {
		case err != nil:
			viewMediaUnplayable(v, true, err)
		case !wave.done:
			ViewSpeechWait()
		default:
			viewAudioReady(ts, v, wave.value, func(err error) { broken.Set(err) })
		}
	})
}

func viewAudioReady(ts *theme.ThemeState, v MediaView, wave waveform, fail func(error)) {
	stage, total := v.Stage, wave.total.Seconds()
	position := func() audioPosition { return stage.audioPosition(v.Path) }
	at := ui.NewSignal(ui.Untrack(position).at)
	playing := func() bool { return stage.AudioPlaying(v.Path) }
	ui.Watch(position, func(now, _ audioPosition) { at.Set(now.at) })
	ui.Watch(at.Get, func(now, _ float64) {
		if pos := position(); pos.current && math.Abs(now-pos.at) > seekSlop {
			stage.seekAudio(v.Path, now)
		}
	})
	audioShell(func() {
		ui.ButtonBase().Label(playLabel(playing)).Style(
			s.Width(theme.ControlMD),
			s.Height(theme.ControlMD),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(theme.RadiusSM),
			s.Background(s.Palette.Background),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).OnClick(func() {
			if stage.path.Peek() == v.Path && stage.playing.Peek() {
				stage.pauseAudio()
				return
			}
			if err := stage.playAudio(v.Path, at.Peek(), total); err != nil {
				fail(err)
			}
		}).Children(func() { toggleGlyph(playing, "pause-solid", "play-solid", s.Palette.Text) })
		bar := ui.SliderBase(at, 0, total, ui.SliderOptions{Step: 1}).Label(locales.MediaProgress()).
			Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ControlMD), s.Cursor(s.CursorPointer))
		bar.Draw(func(p *ui.Painter, r ui.Rect) { drawWaveform(p, r, wave.bars, float32(at.Peek()/total)) })
		ui.Effect(func() { at.Get(); bar.Repaint() })
		viewClockPair(ts, func() time.Duration { return seconds(at.Get()) }, func() time.Duration { return wave.total }, s.Palette.TextMuted)
	})
}

func drawWaveBar(p *ui.Painter, r ui.Rect, i int, v float32, col s.Color) {
	h := max(waveBarW, v*r.H*0.9)
	p.Fill(ui.Rect{X: r.X + float32(i)*waveBarPitch, Y: r.Y + (r.H-h)/2, W: waveBarW, H: h}, col, waveBarW/2)
}

func drawWaveform(p *ui.Painter, r ui.Rect, bars []float32, done float32) {
	th := p.Theme()
	played, rest := th.Resolve(s.Palette.Text), th.Resolve(s.Palette.TextMuted).Alpha(0.4)
	n := int(r.W / waveBarPitch)
	for i := range n {
		var v float32
		from := i * len(bars) / n
		for _, bar := range bars[from:max(from+1, (i+1)*len(bars)/n)] {
			v = max(v, bar)
		}
		col := rest
		if float32(i)/float32(n) < done {
			col = played
		}
		drawWaveBar(p, r, i, v, col)
	}
}

func ViewVideo(ts *theme.ThemeState, v MediaView) {
	loaded := loadMedia(&v.Stage.covers, v.Path, readVideoCover)
	broken := ui.NewSignal[error](nil)
	ui.Dynamic(func() {
		cover := loaded.Get()
		err := broken.Get()
		if err == nil {
			err = cover.err
		}
		switch {
		case err != nil:
			viewMediaUnplayable(v, false, err)
		case !cover.done:
			videoShell(v.Fill, func() { VideoWaitCanvas() })
		default:
			viewVideoReady(ts, v, cover.value, func(err error) { broken.Set(err) })
		}
	})
}

func viewVideoReady(ts *theme.ThemeState, v MediaView, cover videoCover, fail func(error)) {
	stage := v.Stage
	still := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	still.UpdateYUV(cover.img)
	player := ui.NewSignal[*ui.VideoPlayer](nil)
	leave := func() {
		if p := player.Peek(); p != nil {
			delete(stage.videos, p)
			p.Close()
			player.Set(nil)
		}
	}
	ui.OnCleanup(leave)
	ui.Watch(func() error {
		if p := player.Get(); p != nil {
			return p.Err()
		}
		return nil
	}, func(err, _ error) {
		if err != nil {
			fail(err)
		}
	})
	open := func() {
		p, err := video.Open(v.Path)
		if err != nil {
			fail(err)
			return
		}
		stage.videos[p] = leave
		stage.playVideo(p)
		player.Set(p)
	}
	videoShell(v.Fill, func() {
		ui.Image(still).Fit(ui.Contain).Style(mediaInset, s.Width(s.Fill), s.Height(s.Fill))
		ui.Show(func() bool { return player.Get() == nil }, func() {
			ui.ButtonBase().Label(locales.MediaPlay()).Style(mediaInset, s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
				OnClick(open).
				Children(func() {
					ui.Box().Style(
						s.Width(theme.Space10),
						s.Height(theme.Space10),
						s.Radius(theme.RadiusFull),
						s.Background(theme.MediaPanel),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() { theme.StaticIcon("play-solid", theme.IconLG, theme.MediaText) })
				})
			ui.Text(FormatClock(cover.total)).Style(
				s.Position(s.Absolute),
				s.Right(theme.Space2),
				s.Bottom(theme.Space2),
				s.Padding(theme.SpaceHalf, theme.Space1),
				s.Radius(theme.RadiusXS),
				s.Background(theme.MediaPanel),
				s.Font(ts.MonoFont()),
				theme.Text(theme.TextXS),
				s.FontFeatures("tnum"),
				s.TextColor(theme.MediaText),
			)
		}, func() { viewVideoPlaying(ts, stage, player.Peek()) })
	})
}

func viewVideoPlaying(ts *theme.ThemeState, stage *MediaStage, p *ui.VideoPlayer) {
	if p == nil {
		return
	}
	hovered := ui.NewSignal(false)
	muted := ui.NewSignal(false)
	at := ui.NewSignal(0.0)
	ui.Watch(func() float64 { return p.Position().Seconds() }, func(now, _ float64) { at.Set(now) })
	ui.Watch(at.Get, func(now, _ float64) {
		if math.Abs(now-p.Position().Seconds()) > seekSlop {
			p.Seek(seconds(now))
		}
	})
	toggle := func() {
		if p.Playing() {
			p.Pause()
			return
		}
		stage.playVideo(p)
	}
	button := func(label func() string, click func(), icon func()) {
		ui.ButtonBase().Label(label).Style(
			s.Width(theme.ControlSM),
			s.Height(theme.ControlSM),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(theme.RadiusSM),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.MediaHover)),
		).OnClick(click).Children(icon)
	}
	ui.Box().Style(mediaInset).OnHover(hovered.Set).Children(func() {
		ui.ButtonBase().Label(playLabel(p.IsPlaying)).Style(mediaInset, s.Cursor(s.CursorPointer)).OnClick(toggle).Children(func() {
			ui.Video(p).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
		ui.Show(func() bool { return hovered.Get() || !p.IsPlaying() }, func() {
			ui.Row().Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Right(0),
				s.Bottom(0),
				s.Padding(theme.Space1, theme.Space2),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Background(theme.MediaPanel),
				ui.Animate(ImageRevealTx),
				s.Enter(s.Opacity(0)),
				s.Exit(s.Opacity(0)),
			).Children(func() {
				button(playLabel(p.IsPlaying), toggle, func() { toggleGlyph(p.IsPlaying, "pause-solid", "play-solid", theme.MediaText) })
				ui.Dynamic(func() {
					total := max(p.Duration().Seconds(), 0.001)
					bar := ui.SliderBase(at, 0, total, ui.SliderOptions{Step: 1}).Label(locales.MediaProgress()).
						Style(s.Grow(1), s.MinWidth(0), s.Height(theme.ControlSM), s.Cursor(s.CursorPointer))
					bar.Draw(func(pt *ui.Painter, r ui.Rect) {
						track := ui.Rect{X: r.X, Y: r.Y + r.H/2 - 2, W: r.W, H: 4}
						pt.Fill(track, theme.MediaText.Alpha(0.3), 2)
						track.W *= float32(min(1, at.Peek()/total))
						pt.Fill(track, theme.MediaText, 2)
					})
					ui.Effect(func() { at.Get(); bar.Repaint() })
				})
				viewClockPair(ts, p.Position, p.Duration, theme.MediaText)
				button(func() string {
					if muted.Get() {
						return locales.MediaUnmute()
					}
					return locales.MediaMute()
				}, func() {
					muted.Set(!muted.Peek())
					p.SetMuted(muted.Peek())
				}, func() { toggleGlyph(muted.Get, "volume-x", "volume-2", theme.MediaText) })
			})
		})
	})
}
