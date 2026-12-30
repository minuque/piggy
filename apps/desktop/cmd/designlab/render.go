package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	renderMeasureMaxDip = 1800
	renderCropMinDip    = 180
	renderCropPadDip    = 36
)

type renderPlan struct {
	Scale      int         `json:"scale"`
	LightTheme string      `json:"lightTheme"`
	DarkTheme  string      `json:"darkTheme"`
	FreezeTime bool        `json:"freezeTime"`
	Jobs       []renderJob `json:"jobs"`
}

type renderJob struct {
	ID     string       `json:"id"`
	Page   string       `json:"page"`
	Theme  string       `json:"theme"`
	Bare   bool         `json:"bare"`
	Part   string       `json:"part"`
	Width  int          `json:"width"`
	Height int          `json:"height"`
	Steps  []renderStep `json:"steps,omitempty"`
	Frames []int        `json:"frames,omitempty"`
	Out    string       `json:"out"`
}

type renderJobResult struct {
	ID     string `json:"id"`
	Theme  string `json:"theme"`
	Title  string `json:"title"`
	Out    string `json:"out"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type encodeTask struct {
	out string
	img *image.RGBA
}

func pixelDiff(a, b color.RGBA) bool {
	diff := func(x, y uint8) uint8 {
		if x > y {
			return x - y
		}
		return y - x
	}
	return diff(a.R, b.R) > 1 || diff(a.G, b.G) > 1 || diff(a.B, b.B) > 1 || diff(a.A, b.A) > 1
}

func findContentBottom(img *image.RGBA) int {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return h
	}
	bgLeft := img.RGBAAt(b.Min.X, b.Max.Y-1)
	bgRight := img.RGBAAt(b.Max.X-1, b.Max.Y-1)
	if pixelDiff(bgLeft, bgRight) {
		return h
	}
	for y := h - 1; y >= 0; y-- {
		row := img.Pix[y*img.Stride : y*img.Stride+w*4]
		for x := 0; x < w*4; x += 4 {
			c := color.RGBA{R: row[x], G: row[x+1], B: row[x+2], A: row[x+3]}
			if pixelDiff(c, bgLeft) {
				return y + 1
			}
		}
	}
	return 0
}

func cloneCroppedRGBA(src *image.RGBA, cropH int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if cropH <= 0 || cropH > h {
		cropH = h
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, cropH))
	for y := 0; y < cropH; y++ {
		copy(dst.Pix[y*dst.Stride:y*dst.Stride+w*4], src.Pix[y*src.Stride:y*src.Stride+w*4])
	}
	return dst
}

func cropBareImage(src *image.RGBA, scale int) *image.RGBA {
	h := src.Bounds().Dy()
	bottom := findContentBottom(src)
	if bottom <= 0 || bottom >= h {
		return cloneCroppedRGBA(src, h)
	}
	pad := renderCropPadDip * scale
	minH := renderCropMinDip * scale
	aligned := ((bottom + pad + scale - 1) / scale) * scale
	target := min(h, max(minH, aligned))
	return cloneCroppedRGBA(src, target)
}

func writePNGFast(path string, img *image.RGBA) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.%d.partial", path, os.Getpid())
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	enc := &png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, img); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func resolveRenderPage(sh *labShell, key string) (labPage, string, error) {
	if p, ok := sh.findPage(key); ok {
		return p, key, nil
	}
	if sc, found := findScenario(key); found && sc.page != "" {
		if p, ok := sh.findPage(sc.page); ok {
			return p, sc.page, nil
		}
	}
	return labPage{}, "", fmt.Errorf("未知页面 %q", key)
}

func executeRenderPlan(plan renderPlan) ([]renderJobResult, error) {
	if len(plan.Jobs) == 0 {
		return nil, nil
	}
	scale := plan.Scale
	if scale < 1 || scale > 4 {
		scale = 2
	}
	prevLight, prevDark := labLightTheme, labDarkTheme
	prevBare, prevPart, prevTheme := labBare, labPartFilter, labTheme
	defer func() {
		labLightTheme, labDarkTheme = prevLight, prevDark
		labBare, labPartFilter, labTheme = prevBare, prevPart, prevTheme
	}()

	if plan.LightTheme != "" {
		labLightTheme = plan.LightTheme
	}
	if plan.DarkTheme != "" {
		labDarkTheme = plan.DarkTheme
	}
	if plan.FreezeTime {
		freezeLabClock()
	}

	first := plan.Jobs[0]
	labBare = first.Bare
	labPartFilter = strings.TrimSpace(first.Part)
	labTheme = first.Theme

	sh := newLabShell("buttons")
	if labLightTheme != "" || labDarkTheme != "" {
		sh.ts.SetSchemes(theme.SchemeIDs{Light: labLightTheme, Dark: labDarkTheme})
	}
	_, firstPageKey, err := resolveRenderPage(sh, first.Page)
	if err != nil {
		return nil, err
	}
	sh.page.Set(firstPageKey)
	sh.nav.Set(firstPageKey)

	firstW := first.Width
	if firstW <= 0 {
		if first.Bare {
			firstW = labContentWidth
		} else {
			firstW = 1160
		}
	}
	firstH := first.Height
	if firstH <= 0 {
		if first.Bare {
			firstH = renderMeasureMaxDip
		} else {
			firstH = 780
		}
	}

	now := time.Date(2026, 6, 15, 14, 30, 0, 0, time.Local)
	tt := ui.NewTesterWith(sh.view, float32(firstW), float32(firstH), ui.TesterOptions{
		Dark: first.Theme == "dark",
		Now:  now,
	})
	defer tt.Close()
	tt.SetScale(float32(scale))
	tt.SetLocale("zh-Hans")

	workers := min(max(runtime.NumCPU(), 1), 4)
	tasks := make(chan encodeTask, workers*2)
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var encodeErr error
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range tasks {
				if err := writePNGFast(task.out, task.img); err != nil {
					errMu.Lock()
					if encodeErr == nil {
						encodeErr = err
					}
					errMu.Unlock()
				}
			}
		}()
	}

	curW, curH := firstW, firstH
	dirty := false
	results := make([]renderJobResult, 0, len(plan.Jobs))

	for _, job := range plan.Jobs {
		frames := normalizeFrames(job.Frames)
		if dirty || len(job.Steps) > 0 || len(frames) > 0 {
			sh.reset()
			tt.MoveTo(ui.Point{X: -1, Y: -1})
			dirty = false
		}
		p, pageKey, err := resolveRenderPage(sh, job.Page)
		if err != nil {
			close(tasks)
			wg.Wait()
			return nil, err
		}
		part := strings.TrimSpace(job.Part)
		if part != "" {
			if _, matched := filterPage(p, part); matched == 0 {
				close(tasks)
				wg.Wait()
				return nil, fmt.Errorf("页面 %q 没有匹配 -part %q 的小节", pageKey, part)
			}
		}

		mode := 1
		isDark := false
		switch job.Theme {
		case "light", "":
			mode = 1
			isDark = false
			labTheme = "light"
		case "dark":
			mode = 2
			isDark = true
			labTheme = "dark"
		default:
			close(tasks)
			wg.Wait()
			return nil, fmt.Errorf("未知主题 %q", job.Theme)
		}

		w := job.Width
		if w <= 0 {
			if job.Bare {
				w = labContentWidth
			} else {
				w = 1160
			}
		}
		autoCrop := job.Bare && job.Height <= 0
		h := job.Height
		if h <= 0 {
			if autoCrop {
				h = renderMeasureMaxDip
			} else {
				h = 780
			}
		}

		if w != curW || h != curH {
			tt.Resize(float32(w), float32(h))
			curW, curH = w, h
		}
		labBare = job.Bare
		labPartFilter = part
		sh.query.Set("")
		sh.flash.Set("")
		sh.scrolls[pageKey] = ui.NewScrollState()
		sh.mode.Set(mode)
		sh.bare.Set(job.Bare)
		sh.part.Set(part)
		sh.nav.Set(pageKey)
		sh.expand(p.group)
		sh.page.Set(pageKey)
		tt.SetDark(isDark)
		tt.Frame()

		var outImg *image.RGBA
		if len(frames) > 0 {
			if len(job.Steps) > 0 {
				tt.Advance(250 * time.Millisecond)
				for _, step := range job.Steps {
					if stepErr := runRenderStep(tt, step, w, h); stepErr != nil {
						close(tasks)
						wg.Wait()
						return nil, stepErr
					}
				}
				dirty = true
			}
			rawFrames := make([]*image.RGBA, 0, len(frames))
			prevMs := 0
			for _, ms := range frames {
				if ms > prevMs {
					tt.Advance(time.Duration(ms-prevMs) * time.Millisecond)
					prevMs = ms
				}
				rawFrames = append(rawFrames, tt.Image())
			}
			cropped := cropFilmstripFrames(rawFrames, autoCrop, scale)
			outImg = stitchFilmstrip(cropped, frames, scale, isDark)
		} else {
			tt.Advance(250 * time.Millisecond)
			if len(job.Steps) > 0 {
				for _, step := range job.Steps {
					if stepErr := runRenderStep(tt, step, w, h); stepErr != nil {
						close(tasks)
						wg.Wait()
						return nil, stepErr
					}
				}
				if job.Steps[len(job.Steps)-1].Action != "advance" {
					tt.Advance(250 * time.Millisecond)
				}
				dirty = true
			}
			raw := tt.Image()
			if autoCrop {
				outImg = cropBareImage(raw, scale)
			} else {
				outImg = cloneCroppedRGBA(raw, raw.Bounds().Dy())
			}
		}
		results = append(results, renderJobResult{
			ID:     job.ID,
			Theme:  job.Theme,
			Title:  p.title,
			Out:    job.Out,
			Width:  outImg.Bounds().Dx(),
			Height: outImg.Bounds().Dy(),
		})
		tasks <- encodeTask{out: job.Out, img: outImg}
	}

	close(tasks)
	wg.Wait()
	if encodeErr != nil {
		return nil, encodeErr
	}
	return results, nil
}

func runRenderPlanFile(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var plan renderPlan
	if err := json.Unmarshal(raw, &plan); err != nil {
		return err
	}
	results, err := executeRenderPlan(plan)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(results)
}
