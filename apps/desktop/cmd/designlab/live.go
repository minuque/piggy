package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type liveCommand struct {
	Type       string       `json:"type"`
	Scenario   string       `json:"scenario,omitempty"`
	Theme      string       `json:"theme,omitempty"`
	Bare       bool         `json:"bare,omitempty"`
	Part       string       `json:"part,omitempty"`
	Session    string       `json:"session,omitempty"`
	Update     string       `json:"update,omitempty"`
	Width      int          `json:"width,omitempty"`
	Height     int          `json:"height,omitempty"`
	Scale      int          `json:"scale,omitempty"`
	Steps      []renderStep `json:"steps,omitempty"`
	X          float32      `json:"x,omitempty"`
	Y          float32      `json:"y,omitempty"`
	DX         float32      `json:"dx,omitempty"`
	DY         float32      `json:"dy,omitempty"`
	Button     int          `json:"button,omitempty"`
	Clicks     int          `json:"clicks,omitempty"`
	Mods       int          `json:"mods,omitempty"`
	Key        string       `json:"key,omitempty"`
	Text       string       `json:"text,omitempty"`
	RequestID  string       `json:"requestId,omitempty"`
	LightTheme string       `json:"lightTheme,omitempty"`
	DarkTheme  string       `json:"darkTheme,omitempty"`
}

type liveMessage struct {
	Type      string `json:"type"`
	Seq       int    `json:"seq,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Scale     int    `json:"scale,omitempty"`
	Title     string `json:"title,omitempty"`
	Animating bool   `json:"animating,omitempty"`
	Cursor    string `json:"cursor,omitempty"`
	PNG       string `json:"png,omitempty"`
	Error     string `json:"error,omitempty"`
}

func cursorCSS(c style.CursorShape) string {
	switch c {
	case style.CursorPointer:
		return "pointer"
	case style.CursorText:
		return "text"
	case style.CursorMove:
		return "move"
	case style.CursorResizeEW:
		return "ew-resize"
	case style.CursorResizeNS:
		return "ns-resize"
	case style.CursorResizeNWSE:
		return "nwse-resize"
	case style.CursorResizeNESW:
		return "nesw-resize"
	case style.CursorResizeColumn:
		return "col-resize"
	case style.CursorResizeRow:
		return "row-resize"
	case style.CursorNotAllowed:
		return "not-allowed"
	case style.CursorGrab:
		return "grab"
	case style.CursorGrabbing:
		return "grabbing"
	default:
		return "default"
	}
}

type liveSession struct {
	tt            *ui.Tester
	sh            *labShell
	isShell       bool
	curW          int
	curH          int
	curScale      int
	hiScale       int
	title         string
	lastOpen      *liveCommand
	seq           int
	animTicks     int
	buttonsDown   int
	lastMods      ui.Modifiers
	needHiRes     bool
	hiResDue      time.Time
	enc           png.Encoder
	buf           bytes.Buffer
	out           *json.Encoder
	prevLight     string
	prevDark      string
	prevBare      bool
	prevPlay      bool
	prevPart      string
	prevTheme     string
	prevSession   string
	savedGlobals  bool
}

func newLiveSession(out *json.Encoder) *liveSession {
	return &liveSession{
		enc:          png.Encoder{CompressionLevel: png.BestSpeed},
		out:          out,
		prevLight:    labLightTheme,
		prevDark:     labDarkTheme,
		prevBare:     labBare,
		prevPlay:     labPlay,
		prevPart:     labPartFilter,
		prevTheme:    labTheme,
		prevSession:  startSession,
		savedGlobals: true,
	}
}

func (ls *liveSession) closeTester() {
	if ls.tt != nil {
		ls.tt.Close()
		ls.tt = nil
	}
	ls.sh = nil
	ls.isShell = false
}

func (ls *liveSession) close() {
	ls.closeTester()
	if ls.savedGlobals {
		labLightTheme = ls.prevLight
		labDarkTheme = ls.prevDark
		labBare = ls.prevBare
		labPlay = ls.prevPlay
		labPartFilter = ls.prevPart
		labTheme = ls.prevTheme
		startSession = ls.prevSession
		ls.savedGlobals = false
	}
}

func (ls *liveSession) send(msg liveMessage) {
	_ = ls.out.Encode(msg)
}

func (ls *liveSession) sendError(reqID string, err error) {
	ls.send(liveMessage{Type: "error", RequestID: reqID, Error: err.Error()})
}

func (ls *liveSession) applyScale(scale int) {
	if ls.tt == nil || ls.curScale == scale {
		return
	}
	ls.curScale = scale
	ls.tt.SetScale(float32(scale))
}

func (ls *liveSession) emitFrame(reqID string, hiRes bool) {
	if ls.tt == nil {
		return
	}
	wantScale := 1
	if hiRes && ls.hiScale > 1 {
		wantScale = ls.hiScale
	}
	ls.applyScale(wantScale)
	img := ls.tt.Image()
	ls.buf.Reset()
	if err := ls.enc.Encode(&ls.buf, img); err != nil {
		ls.sendError(reqID, err)
		return
	}
	ls.seq++
	ls.send(liveMessage{
		Type:      "frame",
		Seq:       ls.seq,
		RequestID: reqID,
		Width:     ls.curW,
		Height:    ls.curH,
		Scale:     ls.curScale,
		Title:     ls.title,
		Animating: ls.tt.Animating(),
		Cursor:    cursorCSS(ls.tt.Cursor()),
		PNG:       base64.StdEncoding.EncodeToString(ls.buf.Bytes()),
	})
}

func (ls *liveSession) syncMods(bits int) {
	if ls.tt == nil {
		return
	}
	mods := liveModifiers(bits)
	if mods != ls.lastMods {
		ls.lastMods = mods
		ls.tt.HoldModifiers(mods)
	}
}

func (ls *liveSession) scheduleHiRes() {
	if ls.hiScale <= 1 {
		ls.needHiRes = false
		return
	}
	ls.needHiRes = true
	ls.hiResDue = time.Now().Add(140 * time.Millisecond)
}

func liveModifiers(bits int) ui.Modifiers {
	var m ui.Modifiers
	if bits&1 != 0 {
		m |= ui.Shift
	}
	if bits&2 != 0 {
		m |= ui.Ctrl
	}
	if bits&4 != 0 {
		m |= ui.Alt
	}
	if bits&8 != 0 {
		m |= ui.Super
	}
	return m
}

func (ls *liveSession) open(cmd liveCommand) error {
	if cmd.LightTheme != "" {
		labLightTheme = cmd.LightTheme
	}
	if cmd.DarkTheme != "" {
		labDarkTheme = cmd.DarkTheme
	}
	isDark := cmd.Theme == "dark"
	mode := 1
	if isDark {
		mode = 2
	}
	hiScale := cmd.Scale
	if hiScale < 1 || hiScale > 2 {
		hiScale = 2
	}
	ls.hiScale = hiScale

	now := time.Date(2026, 6, 15, 14, 30, 0, 0, time.Local)
	scenarioKey := strings.TrimSpace(cmd.Scenario)
	if scenarioKey == "" {
		scenarioKey = "full"
	}

	probe := newLabShell("buttons")
	if p, pageKey, err := resolveRenderPage(probe, scenarioKey); err == nil {
		part := strings.TrimSpace(cmd.Part)
		if part != "" {
			if _, matched := filterPage(p, part); matched == 0 {
				return fmt.Errorf("页面 %q 没有匹配 -part %q 的小节", pageKey, part)
			}
		}
		w, h := cmd.Width, cmd.Height
		if w <= 0 || h <= 0 {
			defW, defH, _, _ := shellWindowSize(p, cmd.Bare, part)
			if w <= 0 {
				w = defW
			}
			if h <= 0 {
				h = defH
			}
		}
		if !ls.isShell || ls.tt == nil || ls.sh == nil {
			ls.closeTester()
			labBare = cmd.Bare
			labPartFilter = part
			labPlay = false
			labTheme = cmd.Theme
			sh := newLabShell(pageKey)
			if labLightTheme != "" || labDarkTheme != "" {
				sh.ts.SetSchemes(theme.SchemeIDs{Light: labLightTheme, Dark: labDarkTheme})
			}
			tt := ui.NewTesterWith(sh.view, float32(w), float32(h), ui.TesterOptions{
				Dark: isDark,
				Now:  now,
			})
			tt.SetLocale("zh-Hans")
			ls.tt = tt
			ls.sh = sh
			ls.isShell = true
			ls.curW = w
			ls.curH = h
			ls.curScale = 1
		} else {
			if w != ls.curW || h != ls.curH {
				ls.tt.Resize(float32(w), float32(h))
				ls.curW = w
				ls.curH = h
			}
			ls.sh.reset()
			ls.tt.MoveTo(ui.Point{X: -1, Y: -1})
		}
		labBare = cmd.Bare
		labPartFilter = part
		labTheme = cmd.Theme
		ls.sh.mode.Set(mode)
		ls.sh.bare.Set(cmd.Bare)
		ls.sh.part.Set(part)
		ls.sh.nav.Set(pageKey)
		ls.sh.expand(p.group)
		ls.sh.page.Set(pageKey)
		ls.tt.SetDark(isDark)
		ls.title = p.title
	} else {
		sc, ok := findScenario(scenarioKey)
		if !ok {
			return fmt.Errorf("未知场景 %q", scenarioKey)
		}
		ls.closeTester()
		w, h := cmd.Width, cmd.Height
		if w <= 0 {
			w = 1440
		}
		if h <= 0 {
			h = 900
		}
		if cmd.Session != "" {
			startSession = cmd.Session
		} else {
			startSession = "s-rich"
		}
		if cmd.Update != "" {
			for i, u := range updateStates {
				if u.key == cmd.Update {
					updateIdx.Set(i)
					break
				}
			}
		}
		labTheme = "auto"
		wb, rt := newLabWorkbench(sc)
		tt := ui.NewTesterWith(wb.View, float32(w), float32(h), ui.TesterOptions{
			Dark: isDark,
			Now:  now,
		})
		tt.SetLocale("zh-Hans")
		if rt != nil {
			wb.ShowOnboarding(rt.Snapshot())
		}
		sc.start(wb)
		ls.tt = tt
		ls.isShell = false
		ls.curW = w
		ls.curH = h
		ls.curScale = 1
		ls.title = sc.title
	}

	ls.tt.Frame()
	ls.tt.Advance(300 * time.Millisecond)
	for _, step := range cmd.Steps {
		if err := runRenderStep(ls.tt, step, ls.curW, ls.curH); err != nil {
			return err
		}
		ls.tt.Advance(150 * time.Millisecond)
	}
	if len(cmd.Steps) > 0 && cmd.Steps[len(cmd.Steps)-1].Action != "advance" {
		ls.tt.Advance(250 * time.Millisecond)
	}
	copyCmd := cmd
	ls.lastOpen = &copyCmd
	ls.animTicks = 0
	ls.buttonsDown = 0
	ls.lastMods = 0
	ls.needHiRes = false
	ls.emitFrame(cmd.RequestID, true)
	return nil
}

func (ls *liveSession) handle(cmd liveCommand) {
	switch cmd.Type {
	case "open":
		if err := ls.open(cmd); err != nil {
			ls.sendError(cmd.RequestID, err)
		}
	case "reset":
		if ls.lastOpen == nil {
			ls.sendError(cmd.RequestID, fmt.Errorf("尚未打开场景"))
			return
		}
		reopen := *ls.lastOpen
		reopen.RequestID = cmd.RequestID
		if err := ls.open(reopen); err != nil {
			ls.sendError(cmd.RequestID, err)
		}
	case "theme":
		if ls.tt == nil {
			return
		}
		isDark := cmd.Theme == "dark"
		if ls.isShell && ls.sh != nil {
			if isDark {
				ls.sh.mode.Set(2)
			} else {
				ls.sh.mode.Set(1)
			}
		}
		if ls.lastOpen != nil {
			ls.lastOpen.Theme = cmd.Theme
		}
		ls.tt.SetDark(isDark)
		ls.tt.Frame()
		ls.tt.Advance(60 * time.Millisecond)
		ls.animTicks = 0
		ls.emitFrame(cmd.RequestID, true)
	case "pointerMove":
		if ls.tt == nil {
			return
		}
		ls.syncMods(cmd.Mods)
		ls.tt.MoveTo(ui.Point{X: cmd.X, Y: cmd.Y})
		ls.animTicks = 0
		ls.emitFrame(cmd.RequestID, false)
		ls.scheduleHiRes()
	case "pointerDown":
		if ls.tt == nil {
			return
		}
		clicks := cmd.Clicks
		if clicks <= 0 {
			clicks = 1
		}
		ls.buttonsDown++
		ls.syncMods(cmd.Mods)
		ls.tt.PressButton(ui.Point{X: cmd.X, Y: cmd.Y}, cmd.Button, clicks)
		ls.animTicks = 0
		ls.emitFrame(cmd.RequestID, false)
		ls.scheduleHiRes()
	case "pointerUp":
		if ls.tt == nil {
			return
		}
		if ls.buttonsDown > 0 {
			ls.buttonsDown--
		}
		ls.syncMods(cmd.Mods)
		ls.tt.ReleaseButton(ui.Point{X: cmd.X, Y: cmd.Y}, cmd.Button)
		ls.animTicks = 0
		ls.emitFrame(cmd.RequestID, false)
		ls.scheduleHiRes()
	case "wheel":
		if ls.tt == nil {
			return
		}
		ls.tt.Scroll(ui.Point{X: cmd.X, Y: cmd.Y}, cmd.DX, cmd.DY)
		ls.animTicks = 0
		ls.emitFrame(cmd.RequestID, false)
		ls.scheduleHiRes()
	case "key":
		if ls.tt == nil {
			return
		}
		mods, key, err := parseKeyCombo(cmd.Key)
		if err != nil {
			ls.sendError(cmd.RequestID, err)
			return
		}
		mods |= liveModifiers(cmd.Mods)
		ls.tt.Key(mods, key)
		ls.animTicks = 0
		ls.emitFrame(cmd.RequestID, false)
		ls.scheduleHiRes()
	case "text":
		if ls.tt == nil {
			return
		}
		ls.tt.Type(cmd.Text)
		ls.animTicks = 0
		ls.emitFrame(cmd.RequestID, false)
		ls.scheduleHiRes()
	case "ping":
		ls.send(liveMessage{Type: "pong", RequestID: cmd.RequestID})
	}
}

func runLiveLoop() error {
	out := json.NewEncoder(os.Stdout)
	ls := newLiveSession(out)
	defer ls.close()

	cmdCh := make(chan liveCommand, 64)
	go func() {
		defer close(cmdCh)
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var cmd liveCommand
			if err := json.Unmarshal([]byte(line), &cmd); err != nil {
				ls.sendError("", err)
				continue
			}
			cmdCh <- cmd
		}
	}()

	ls.send(liveMessage{Type: "ready"})

	ticker := time.NewTicker(33 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case cmd, ok := <-cmdCh:
			if !ok {
				return nil
			}
			if cmd.Type == "pointerMove" {
			drainMoves:
				for {
					select {
					case next, more := <-cmdCh:
						if !more {
							ls.handle(cmd)
							return nil
						}
						if next.Type == "pointerMove" {
							cmd = next
							continue
						}
						ls.handle(cmd)
						ls.handle(next)
						break drainMoves
					default:
						ls.handle(cmd)
						break drainMoves
					}
				}
			} else {
				ls.handle(cmd)
			}
		case now := <-ticker.C:
			if ls.tt == nil {
				continue
			}
			if (ls.tt.Animating() || ls.tt.FrameRequested()) && ls.animTicks < 45 {
				ls.animTicks++
				ls.tt.Advance(33 * time.Millisecond)
				ls.emitFrame("", false)
				ls.scheduleHiRes()
				continue
			}
			if ls.needHiRes && ls.buttonsDown == 0 && now.After(ls.hiResDue) {
				ls.needHiRes = false
				ls.emitFrame("", true)
			}
		}
	}
}

var _ image.Image = (*image.RGBA)(nil)
