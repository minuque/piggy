package notices

import (
	"math"
	"os"
	"strings"
	"sync"

	"github.com/egoist/mygo/audio"
)

const (
	soundSampleRate = 48000
	soundChannels   = 2
	soundTargetPeak = 0.56
	soundDisableEnv = "PIGGY_DISABLE_SOUND"
)

type soundHarmonic struct {
	ratio   float64
	level   float64
	damping float64
}

type soundClick struct {
	center    float64
	amplitude float64
	width     float64
}

type soundNote struct {
	start     float64
	freq      float64
	endFreq   float64
	amplitude float64
	attack    float64
	decay     float64
	color     string
}

type soundRecipe struct {
	duration   float64
	fadeOut    float64
	reflection float64
	clicks     []soundClick
	notes      []soundNote
}

var soundColors = map[string][]soundHarmonic{
	"felt": {
		{1, 1.0, 1.0},
		{2, 0.075, 0.55},
		{3, 0.018, 0.35},
	},
	"warm": {
		{1, 1.0, 1.0},
		{2, 0.16, 0.60},
	},
	"clear": {
		{1, 1.0, 1.0},
		{2, 0.12, 0.55},
		{3, 0.04, 0.34},
	},
	"hollow": {
		{1, 1.0, 1.0},
		{3, 0.09, 0.40},
	},
	"bell": {
		{1, 1.0, 1.0},
		{2, 0.24, 0.52},
		{3, 0.09, 0.30},
		{4, 0.03, 0.20},
	},
}

var soundRecipes = map[string]soundRecipe{
	"zeron-done": {
		duration:   0.52,
		fadeOut:    0.075,
		reflection: 0.06,
		clicks: []soundClick{
			{0.009, 0.18, 0.00052},
			{0.119, 0.21, 0.00085},
		},
		notes: []soundNote{
			{0.145, 349.23, 0, 0.085, 0.009, 0.11, "warm"},
		},
	},
	"zeron-request": {
		duration:   0.60,
		fadeOut:    0.075,
		reflection: 0.06,
		clicks: []soundClick{
			{0.009, 0.16, 0.00085},
			{0.179, 0.21, 0.00052},
		},
		notes: []soundNote{
			{0.205, 392.00, 0, 0.082, 0.009, 0.13, "hollow"},
		},
	},
	"zeron-attention": {
		duration:   0.65,
		fadeOut:    0.06,
		reflection: 0.045,
		clicks: []soundClick{
			{0.009, 0.19, 0.00095},
			{0.189, 0.17, 0.00082},
		},
		notes: []soundNote{
			{0.225, 349.23, 0, 0.070, 0.010, 0.09, "warm"},
			{0.335, 311.13, 0, 0.064, 0.010, 0.11, "warm"},
		},
	},
	"qq-classic": {
		duration:   0.34,
		fadeOut:    0.04,
		reflection: 0.03,
		clicks: []soundClick{
			{0.008, 0.22, 0.00038},
			{0.104, 0.24, 0.00036},
		},
		notes: []soundNote{
			{0.009, 1396.91, 1440.0, 0.16, 0.0025, 0.034, "clear"},
			{0.105, 1396.91, 1480.0, 0.18, 0.0025, 0.044, "clear"},
		},
	},
	"qq-modern": {
		duration:   0.46,
		fadeOut:    0.06,
		reflection: 0.055,
		clicks: []soundClick{
			{0.008, 0.15, 0.00046},
			{0.092, 0.18, 0.00042},
		},
		notes: []soundNote{
			{0.010, 1046.50, 1140.0, 0.11, 0.004, 0.055, "clear"},
			{0.094, 1318.51, 1370.0, 0.13, 0.004, 0.110, "bell"},
		},
	},
	"wechat": {
		duration:   0.58,
		fadeOut:    0.075,
		reflection: 0.06,
		clicks: []soundClick{
			{0.009, 0.12, 0.00060},
			{0.134, 0.13, 0.00055},
		},
		notes: []soundNote{
			{0.012, 783.99, 0, 0.11, 0.006, 0.125, "bell"},
			{0.136, 1046.50, 0, 0.125, 0.006, 0.185, "felt"},
		},
	},
	"chime": {
		duration:   0.55,
		fadeOut:    0.08,
		reflection: 0.065,
		clicks: []soundClick{
			{0.008, 0.14, 0.00048},
		},
		notes: []soundNote{
			{0.010, 880.00, 0, 0.13, 0.005, 0.18, "bell"},
		},
	},
	"rise": {
		duration:   0.64,
		fadeOut:    0.07,
		reflection: 0.055,
		clicks: []soundClick{
			{0.009, 0.13, 0.00065},
			{0.095, 0.15, 0.00055},
		},
		notes: []soundNote{
			{0.020, 523.25, 0, 0.095, 0.006, 0.085, "clear"},
			{0.110, 659.25, 0, 0.100, 0.006, 0.095, "clear"},
			{0.205, 783.99, 0, 0.115, 0.006, 0.145, "bell"},
		},
	},
	"error-low": {
		duration:   0.54,
		fadeOut:    0.065,
		reflection: 0.045,
		clicks: []soundClick{
			{0.009, 0.18, 0.00088},
			{0.160, 0.18, 0.00095},
		},
		notes: []soundNote{
			{0.018, 329.63, 0, 0.11, 0.008, 0.095, "warm"},
			{0.168, 261.63, 0, 0.12, 0.008, 0.145, "warm"},
		},
	},
}

var (
	soundCacheMu sync.Mutex
	soundCache   = map[string]*audio.Sound{}
)

func synthesizeSamples(recipe soundRecipe) []float32 {
	frames := int(math.Round(recipe.duration * soundSampleRate))
	if frames <= 0 {
		return nil
	}
	dryClick := make([]float64, frames)
	dryTone := make([]float64, frames)
	twoPi := 2 * math.Pi

	for i := range frames {
		t := float64(i) / soundSampleRate
		var click float64
		for _, c := range recipe.clicks {
			pos := (t - c.center) / c.width
			if math.Abs(pos) < 5 {
				click += c.amplitude * (1 - 2*pos*pos) * math.Exp(-pos*pos)
			}
		}
		var tone float64
		for _, n := range recipe.notes {
			u := t - n.start
			if u < 0 {
				continue
			}
			harmonics := soundColors[n.color]
			if len(harmonics) == 0 {
				harmonics = soundColors["warm"]
			}
			phase := n.freq * u
			if n.endFreq > 0 && n.endFreq != n.freq {
				tau := max(n.decay, 0.02)
				phase = n.endFreq*u + (n.freq-n.endFreq)*tau*(1-math.Exp(-u/tau))
			}
			attack := max(n.attack, 0.001)
			for _, h := range harmonics {
				env := (1 - math.Exp(-u/attack)) * math.Exp(-u/(n.decay*h.damping))
				tone += n.amplitude * h.level * env * math.Sin(twoPi*phase*h.ratio)
			}
		}
		dryClick[i] = click
		dryTone[i] = tone
	}

	leftDelay := int(math.Round(0.024 * soundSampleRate))
	rightDelay := int(math.Round(0.033 * soundSampleRate))
	fadeSamples := max(1.0, recipe.fadeOut*soundSampleRate)

	mixed := make([]float64, frames*soundChannels)
	var peak float64
	for i := range frames {
		fade := math.Min(1.0, float64(frames-i)/fadeSamples)
		var lRef, rRef float64
		if k := i - leftDelay; k >= 0 {
			lRef = recipe.reflection * dryTone[k]
		}
		if k := i - rightDelay; k >= 0 {
			rRef = recipe.reflection * dryTone[k]
		}
		left := (dryClick[i] + dryTone[i] + lRef) * fade
		right := (dryClick[i] + dryTone[i] + rRef) * fade
		mixed[i*2] = left
		mixed[i*2+1] = right
		if a := math.Abs(left); a > peak {
			peak = a
		}
		if a := math.Abs(right); a > peak {
			peak = a
		}
	}

	scale := 1.0
	if peak > 1e-6 {
		scale = soundTargetPeak / peak
	}

	out := make([]float32, len(mixed))
	for i, v := range mixed {
		s := v * scale
		if s > 0.95 {
			s = 0.95
		} else if s < -0.95 {
			s = -0.95
		}
		out[i] = float32(s)
	}
	return out
}

func soundGain(volume int) float64 {
	if volume <= 0 {
		return 0
	}
	if volume >= 100 {
		return 1
	}
	v := float64(volume) / 100.0
	return v * (0.25 + 0.75*v)
}

func getSound(id string) *audio.Sound {
	recipe, ok := soundRecipes[id]
	if !ok {
		return nil
	}
	soundCacheMu.Lock()
	defer soundCacheMu.Unlock()
	if cached, ok := soundCache[id]; ok {
		return cached
	}
	samples := synthesizeSamples(recipe)
	if len(samples) == 0 {
		return nil
	}
	snd := audio.NewSound(soundSampleRate, soundChannels, samples)
	soundCache[id] = snd
	return snd
}

func PlaySound(id string, volume int) {
	if strings.TrimSpace(os.Getenv(soundDisableEnv)) != "" {
		return
	}
	id = strings.TrimSpace(id)
	if id == "" || id == "none" {
		return
	}
	gain := soundGain(volume)
	if gain <= 0 {
		return
	}
	snd := getSound(id)
	if snd == nil {
		return
	}
	p := snd.NewPlayer()
	p.SetVolume(gain)
	p.Play()
}
