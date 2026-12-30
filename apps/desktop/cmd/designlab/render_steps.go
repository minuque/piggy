package main

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type renderStep struct {
	Action string `json:"action"`
	Value  string `json:"value,omitempty"`
}

func findTesterTarget(tt *ui.Tester, text string) (ui.Rect, bool) {
	if r, ok := tt.Find(text); ok {
		return r, true
	}
	var partial *ui.Rect
	for _, info := range tt.AccessAll() {
		if info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		if info.Name == text || info.Value == text || info.Placeholder == text {
			r := info.Bounds
			return r, true
		}
		if partial == nil && (strings.Contains(info.Name, text) || strings.Contains(info.Value, text) || strings.Contains(info.Placeholder, text)) {
			r := info.Bounds
			partial = &r
		}
	}
	if partial != nil {
		return *partial, true
	}
	return ui.Rect{}, false
}

func parseScrollStep(raw string, w, h int) (target string, dx, dy float32, err error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", 0, 0, fmt.Errorf("scroll 步骤缺少滚动量")
	}
	if idx := strings.LastIndex(text, ":"); idx > 0 {
		target = strings.TrimSpace(text[:idx])
		text = strings.TrimSpace(text[idx+1:])
	}
	parts := strings.Split(text, ",")
	switch len(parts) {
	case 1:
		v, parseErr := strconv.ParseFloat(strings.TrimSpace(parts[0]), 32)
		if parseErr != nil {
			return "", 0, 0, fmt.Errorf("无效 scroll 数值 %q", raw)
		}
		return target, 0, float32(v), nil
	case 2:
		vx, errX := strconv.ParseFloat(strings.TrimSpace(parts[0]), 32)
		vy, errY := strconv.ParseFloat(strings.TrimSpace(parts[1]), 32)
		if errX != nil || errY != nil {
			return "", 0, 0, fmt.Errorf("无效 scroll 数值 %q", raw)
		}
		return target, float32(vx), float32(vy), nil
	default:
		return "", 0, 0, fmt.Errorf("无效 scroll 格式 %q", raw)
	}
}

func parseAdvanceMs(raw string) (int, error) {
	text := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), "ms")
	ms, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || ms < 0 {
		return 0, fmt.Errorf("无效 advance 毫秒值 %q", raw)
	}
	return ms, nil
}

func parseKeyCombo(raw string) (ui.Modifiers, ui.Key, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return 0, ui.KeyUnknown, fmt.Errorf("key 步骤缺少按键名")
	}
	parts := strings.Split(text, "+")
	var mods ui.Modifiers
	for _, p := range parts[:len(parts)-1] {
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "shift":
			mods |= ui.Shift
		case "ctrl", "control":
			mods |= ui.Ctrl
		case "alt", "option":
			mods |= ui.Alt
		case "super", "meta", "win":
			mods |= ui.Super
		case "cmd", "cmdorctrl":
			mods |= ui.Cmd
		default:
			return 0, ui.KeyUnknown, fmt.Errorf("未知修饰键 %q", p)
		}
	}
	name := strings.ToLower(strings.TrimSpace(parts[len(parts)-1]))
	key, ok := namedKeys[name]
	if !ok && len(name) == 1 {
		ch := name[0]
		switch {
		case ch >= 'a' && ch <= 'z':
			key, ok = ui.KeyA+ui.Key(ch-'a'), true
		case ch >= '0' && ch <= '9':
			key, ok = ui.Key0+ui.Key(ch-'0'), true
		}
	}
	if !ok {
		return 0, ui.KeyUnknown, fmt.Errorf("未知按键 %q", raw)
	}
	return mods, key, nil
}

var namedKeys = map[string]ui.Key{
	"enter":        ui.KeyEnter,
	"return":       ui.KeyEnter,
	"esc":          ui.KeyEscape,
	"escape":       ui.KeyEscape,
	"tab":          ui.KeyTab,
	"space":        ui.KeySpace,
	"backspace":    ui.KeyBackspace,
	"delete":       ui.KeyDelete,
	"del":          ui.KeyDelete,
	"insert":       ui.KeyInsert,
	"home":         ui.KeyHome,
	"end":          ui.KeyEnd,
	"pageup":       ui.KeyPageUp,
	"pagedown":     ui.KeyPageDown,
	"up":           ui.KeyUp,
	"arrowup":      ui.KeyUp,
	"down":         ui.KeyDown,
	"arrowdown":    ui.KeyDown,
	"left":         ui.KeyLeft,
	"arrowleft":    ui.KeyLeft,
	"right":        ui.KeyRight,
	"arrowright":   ui.KeyRight,
	"minus":        ui.KeyMinus,
	"-":            ui.KeyMinus,
	"equal":        ui.KeyEqual,
	"=":            ui.KeyEqual,
	"comma":        ui.KeyComma,
	",":            ui.KeyComma,
	"period":       ui.KeyPeriod,
	".":            ui.KeyPeriod,
	"slash":        ui.KeySlash,
	"/":            ui.KeySlash,
	"semicolon":    ui.KeySemicolon,
	";":            ui.KeySemicolon,
	"quote":        ui.KeyQuote,
	"'":            ui.KeyQuote,
	"bracketleft":  ui.KeyBracketLeft,
	"[":            ui.KeyBracketLeft,
	"bracketright": ui.KeyBracketRight,
	"]":            ui.KeyBracketRight,
	"backslash":    ui.KeyBackslash,
	`\`:            ui.KeyBackslash,
	"backquote":    ui.KeyBackquote,
	"`":            ui.KeyBackquote,
}

var pressKeyLabels = map[string]string{
	"open-settings":          "设置",
	"open-usage":             "用量统计",
	"usage-pricing-btn":      "模型定价",
	"usage-open-pricing":     "设置单价",
	"context-ring":           "上下文",
	"context-group-messages": "消息",
	"view-files":             "文件",
	"view-git":               "Git",
	"view-terminal":          "终端",
	"view-browser":           "浏览器",
	"view-board":             "画板",
}

func runRenderStep(tt *ui.Tester, step renderStep, w, h int) error {
	switch step.Action {
	case "press":
		target := step.Value
		if mapped, ok := pressKeyLabels[target]; ok {
			target = mapped
		}
		if err := tt.Click(target); err == nil {
			return nil
		}
		r, ok := findTesterTarget(tt, target)
		if !ok {
			return fmt.Errorf("界面上没有可按的元素「%s」", step.Value)
		}
		tt.ClickAt(r.Center())
		return nil
	case "click-text":
		if err := tt.Click(step.Value); err == nil {
			return nil
		}
		r, ok := findTesterTarget(tt, step.Value)
		if !ok {
			return fmt.Errorf("界面上没有可点击的文字「%s」", step.Value)
		}
		tt.ClickAt(r.Center())
		return nil
	case "hover":
		v := strings.TrimSpace(step.Value)
		if v == "" || v == "out" || v == "none" {
			tt.MoveTo(ui.Point{X: -1, Y: -1})
			return nil
		}
		r, ok := findTesterTarget(tt, v)
		if !ok {
			return fmt.Errorf("界面上没有可悬停的文字「%s」", v)
		}
		tt.MoveTo(r.Center())
		return nil
	case "focus":
		if err := tt.Focus(step.Value); err == nil {
			return nil
		}
		r, ok := findTesterTarget(tt, step.Value)
		if !ok {
			return fmt.Errorf("界面上没有可聚焦的文字「%s」", step.Value)
		}
		tt.ClickAt(r.Center())
		return nil
	case "type":
		tt.Type(step.Value)
		return nil
	case "key":
		mods, key, err := parseKeyCombo(step.Value)
		if err != nil {
			return err
		}
		tt.Key(mods, key)
		return nil
	case "scroll":
		target, dx, dy, err := parseScrollStep(step.Value, w, h)
		if err != nil {
			return err
		}
		pt := ui.Point{X: float32(w) / 2, Y: float32(h) / 2}
		if target != "" {
			r, ok := findTesterTarget(tt, target)
			if !ok {
				return fmt.Errorf("界面上没有滚动目标「%s」", target)
			}
			pt = r.Center()
		}
		tt.Scroll(pt, dx, dy)
		return nil
	case "advance":
		ms, err := parseAdvanceMs(step.Value)
		if err != nil {
			return err
		}
		if ms > 0 {
			tt.Advance(time.Duration(ms) * time.Millisecond)
		}
		return nil
	case "wait-text":
		for range 50 {
			if tt.HasText(step.Value) {
				return nil
			}
			tt.Advance(40 * time.Millisecond)
		}
		return fmt.Errorf("界面上没有出现文字「%s」", step.Value)
	default:
		return fmt.Errorf("离屏渲染不支持步骤 %q", step.Action)
	}
}

func normalizeFrames(raw []int) []int {
	if len(raw) == 0 {
		return nil
	}
	out := make([]int, 0, len(raw))
	for _, ms := range raw {
		if ms < 0 {
			continue
		}
		out = append(out, ms)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func cropFilmstripFrames(frames []*image.RGBA, autoCrop bool, scale int) []*image.RGBA {
	if len(frames) == 0 {
		return nil
	}
	if !autoCrop {
		out := make([]*image.RGBA, len(frames))
		for i, img := range frames {
			out[i] = cloneCroppedRGBA(img, img.Bounds().Dy())
		}
		return out
	}
	maxBottom := 0
	maxH := frames[0].Bounds().Dy()
	for _, img := range frames {
		if b := findContentBottom(img); b > maxBottom {
			maxBottom = b
		}
	}
	target := maxH
	if maxBottom > 0 && maxBottom < maxH {
		pad := renderCropPadDip * scale
		minH := renderCropMinDip * scale
		aligned := ((maxBottom + pad + scale - 1) / scale) * scale
		target = min(maxH, max(minH, aligned))
	}
	out := make([]*image.RGBA, len(frames))
	for i, img := range frames {
		out[i] = cloneCroppedRGBA(img, target)
	}
	return out
}

func stitchFilmstrip(frames []*image.RGBA, timestamps []int, scale int, isDark bool) *image.RGBA {
	if len(frames) == 1 {
		drawTimeBadge(frames[0], fmt.Sprintf("%dms", timestamps[0]), scale, isDark)
		return frames[0]
	}
	sepW := max(scale, 1)
	frameW := frames[0].Bounds().Dx()
	frameH := frames[0].Bounds().Dy()
	totalW := frameW*len(frames) + sepW*(len(frames)-1)
	dst := image.NewRGBA(image.Rect(0, 0, totalW, frameH))

	sepColor := color.RGBA{R: 229, G: 229, B: 229, A: 255}
	if isDark {
		sepColor = color.RGBA{R: 42, G: 42, B: 42, A: 255}
	}

	xOff := 0
	for i, frame := range frames {
		if i > 0 {
			fillRect(dst, xOff, 0, sepW, frameH, sepColor)
			xOff += sepW
		}
		for y := 0; y < frameH; y++ {
			srcRow := frame.Pix[y*frame.Stride : y*frame.Stride+frameW*4]
			dstStart := y*dst.Stride + xOff*4
			copy(dst.Pix[dstStart:dstStart+frameW*4], srcRow)
		}
		drawTimeBadge(dst.SubImage(image.Rect(xOff, 0, xOff+frameW, frameH)).(*image.RGBA), fmt.Sprintf("%dms", timestamps[i]), scale, isDark)
		xOff += frameW
	}
	return dst
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	b := img.Bounds()
	x0, y0 := max(b.Min.X, x), max(b.Min.Y, y)
	x1, y1 := min(b.Max.X, x+w), min(b.Max.Y, y+h)
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			img.SetRGBA(px, py, c)
		}
	}
}

func drawTimeBadge(frame *image.RGBA, text string, scale int, isDark bool) {
	px := max(scale*2, 2)
	borderPx := max(scale, 1)
	glyphW, glyphH, gap := 5*px, 7*px, px
	textW := len(text)*glyphW + max(0, len(text)-1)*gap
	padX, padY := 5*px, 3*px
	margin := 10 * borderPx
	bw, bh := textW+padX*2, glyphH+padY*2
	b := frame.Bounds()
	bx, by := b.Max.X-margin-bw, b.Min.Y+margin

	bg := color.RGBA{R: 250, G: 250, B: 250, A: 255}
	border := color.RGBA{R: 200, G: 200, B: 204, A: 255}
	fg := color.RGBA{R: 24, G: 24, B: 27, A: 255}
	if isDark {
		bg = color.RGBA{R: 28, G: 28, B: 30, A: 255}
		border = color.RGBA{R: 72, G: 72, B: 78, A: 255}
		fg = color.RGBA{R: 244, G: 244, B: 245, A: 255}
	}

	fillRect(frame, bx, by, bw, bh, bg)
	fillRect(frame, bx, by, bw, borderPx, border)
	fillRect(frame, bx, by+bh-borderPx, bw, borderPx, border)
	fillRect(frame, bx, by, borderPx, bh, border)
	fillRect(frame, bx+bw-borderPx, by, borderPx, bh, border)

	cx := bx + padX
	cy := by + padY
	for i := 0; i < len(text); i++ {
		if rows, ok := badgeGlyphs[text[i]]; ok {
			for ry, row := range rows {
				for rx := 0; rx < 5; rx++ {
					if row&(1<<(4-rx)) != 0 {
						fillRect(frame, cx+rx*px, cy+ry*px, px, px, fg)
					}
				}
			}
		}
		cx += glyphW + gap
	}
}

var badgeGlyphs = map[byte][7]uint8{
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x08, 0x1F},
	'3': {0x1E, 0x01, 0x01, 0x0E, 0x01, 0x01, 0x1E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'm': {0x00, 0x00, 0x1A, 0x15, 0x15, 0x15, 0x15},
	's': {0x00, 0x00, 0x0F, 0x10, 0x0E, 0x01, 0x1E},
}
