package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	liveFrameKindJSON   byte = 1
	liveFrameKindBinary byte = 2
	liveBinHeaderSize        = 40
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

type liveControlMsg struct {
	Type      string `json:"type"`
	RequestID string `json:"requestId,omitempty"`
	Title     string `json:"title,omitempty"`
	Cursor    string `json:"cursor,omitempty"`
	Error     string `json:"error,omitempty"`
}

func cursorCode(c style.CursorShape) uint32 {
	switch c {
	case style.CursorPointer:
		return 1
	case style.CursorText:
		return 2
	case style.CursorMove:
		return 3
	case style.CursorResizeEW:
		return 4
	case style.CursorResizeNS:
		return 5
	case style.CursorResizeNWSE:
		return 6
	case style.CursorResizeNESW:
		return 7
	case style.CursorResizeColumn:
		return 8
	case style.CursorResizeRow:
		return 9
	case style.CursorNotAllowed:
		return 10
	case style.CursorGrab:
		return 11
	case style.CursorGrabbing:
		return 12
	default:
		return 0
	}
}

func cursorName(code uint32) string {
	names := [...]string{
		"default",
		"pointer",
		"text",
		"move",
		"ew-resize",
		"ns-resize",
		"nwse-resize",
		"nesw-resize",
		"col-resize",
		"row-resize",
		"not-allowed",
		"grab",
		"grabbing",
	}
	if int(code) < len(names) {
		return names[code]
	}
	return "default"
}

type liveSession struct {
	tt           *ui.Tester
	sh           *labShell
	isShell      bool
	curW         int
	curH         int
	curScale     int
	title        string
	lastOpen     *liveCommand
	seq          uint32
	animTicks    int
	lastMods     ui.Modifiers
	lastCursor   uint32
	prevPix      []byte
	prevW        int
	prevH        int
	dirtyBuf     []byte
	writer       *bufio.Writer
	prevLight    string
	prevDark     string
	prevBare     bool
	prevPlay     bool
	prevPart     string
	prevTheme    string
	prevSession  string
	savedGlobals bool
}

func newLiveSession(w io.Writer) *liveSession {
	return &liveSession{
		writer:       bufio.NewWriterSize(w, 256*1024),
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
	ls.prevPix = nil
	ls.prevW = 0
	ls.prevH = 0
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

func (ls *liveSession) writePacket(kind byte, payload []byte) {
	var hdr [5]byte
	hdr[0] = kind
	binary.BigEndian.PutUint32(hdr[1:5], uint32(len(payload)))
	_, _ = ls.writer.Write(hdr[:])
	_, _ = ls.writer.Write(payload)
	_ = ls.writer.Flush()
}

func (ls *liveSession) sendControl(msg liveControlMsg) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	ls.writePacket(liveFrameKindJSON, data)
}

func (ls *liveSession) sendError(reqID string, err error) {
	ls.sendControl(liveControlMsg{Type: "error", RequestID: reqID, Error: err.Error()})
}

func findDirtyRect(curr, prev []byte, w, h int) (rx, ry, rw, rh int, changed bool) {
	stride := w * 4
	minY := -1
	for y := 0; y < h; y++ {
		off := y * stride
		if !bytes.Equal(curr[off:off+stride], prev[off:off+stride]) {
			minY = y
			break
		}
	}
	if minY < 0 {
		return 0, 0, 0, 0, false
	}
	maxY := minY
	for y := h - 1; y > minY; y-- {
		off := y * stride
		if !bytes.Equal(curr[off:off+stride], prev[off:off+stride]) {
			maxY = y
			break
		}
	}
	minX := w
	maxX := -1
	for y := minY; y <= maxY; y++ {
		off := y * stride
		cRow := curr[off : off+stride]
		pRow := prev[off : off+stride]
		if bytes.Equal(cRow, pRow) {
			continue
		}
		for x := 0; x < minX; x++ {
			i := x * 4
			if cRow[i] != pRow[i] || cRow[i+1] != pRow[i+1] || cRow[i+2] != pRow[i+2] || cRow[i+3] != pRow[i+3] {
				minX = x
				break
			}
		}
		for x := w - 1; x > maxX; x-- {
			i := x * 4
			if cRow[i] != pRow[i] || cRow[i+1] != pRow[i+1] || cRow[i+2] != pRow[i+2] || cRow[i+3] != pRow[i+3] {
				maxX = x
				break
			}
		}
		if minX == 0 && maxX == w-1 {
			break
		}
	}
	if maxX < minX {
		return 0, 0, 0, 0, false
	}
	return minX, minY, maxX - minX + 1, maxY - minY + 1, true
}

func (ls *liveSession) emitFrame(forceFull bool) {
	if ls.tt == nil {
		return
	}
	img := ls.tt.Image()
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return
	}
	cur := cursorCode(ls.tt.Cursor())
	full := forceFull || ls.prevPix == nil || ls.prevW != w || ls.prevH != h
	var rx, ry, rw, rh int
	if full {
		rx, ry, rw, rh = 0, 0, w, h
	} else {
		var changed bool
		rx, ry, rw, rh, changed = findDirtyRect(img.Pix, ls.prevPix, w, h)
		if !changed {
			if cur != ls.lastCursor {
				ls.lastCursor = cur
				ls.sendControl(liveControlMsg{Type: "cursor", Cursor: cursorName(cur)})
			}
			return
		}
	}

	ls.lastCursor = cur
	if len(ls.prevPix) != len(img.Pix) {
		ls.prevPix = make([]byte, len(img.Pix))
	}
	copy(ls.prevPix, img.Pix)
	ls.prevW = w
	ls.prevH = h

	ls.seq++
	need := liveBinHeaderSize + rw*rh*4
	if cap(ls.dirtyBuf) < need {
		ls.dirtyBuf = make([]byte, need)
	}
	pkt := ls.dirtyBuf[:need]
	flags := cur & 0xff
	if full {
		flags |= 1 << 8
	}
	if ls.tt.Animating() {
		flags |= 1 << 9
	}
	binary.BigEndian.PutUint32(pkt[0:4], ls.seq)
	binary.BigEndian.PutUint32(pkt[4:8], uint32(ls.curW))
	binary.BigEndian.PutUint32(pkt[8:12], uint32(ls.curH))
	binary.BigEndian.PutUint32(pkt[12:16], uint32(w))
	binary.BigEndian.PutUint32(pkt[16:20], uint32(h))
	binary.BigEndian.PutUint32(pkt[20:24], uint32(rx))
	binary.BigEndian.PutUint32(pkt[24:28], uint32(ry))
	binary.BigEndian.PutUint32(pkt[28:32], uint32(rw))
	binary.BigEndian.PutUint32(pkt[32:36], uint32(rh))
	binary.BigEndian.PutUint32(pkt[36:40], flags)

	dstOff := liveBinHeaderSize
	rowBytes := rw * 4
	if rx == 0 && rw == w {
		srcStart := ry * img.Stride
		copy(pkt[dstOff:], img.Pix[srcStart:srcStart+rh*img.Stride])
	} else {
		for y := ry; y < ry+rh; y++ {
			srcOff := y*img.Stride + rx*4
			copy(pkt[dstOff:dstOff+rowBytes], img.Pix[srcOff:srcOff+rowBytes])
			dstOff += rowBytes
		}
	}
	ls.writePacket(liveFrameKindBinary, pkt)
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
	scale := cmd.Scale
	if scale < 1 || scale > 2 {
		scale = 2
	}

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
			tt.SetScale(float32(scale))
			ls.tt = tt
			ls.sh = sh
			ls.isShell = true
			ls.curW = w
			ls.curH = h
			ls.curScale = scale
		} else {
			if w != ls.curW || h != ls.curH {
				ls.tt.Resize(float32(w), float32(h))
				ls.curW = w
				ls.curH = h
			}
			if ls.curScale != scale {
				ls.tt.SetScale(float32(scale))
				ls.curScale = scale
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
		tt.SetScale(float32(scale))
		if rt != nil {
			wb.ShowOnboarding(rt.Snapshot())
		}
		sc.start(wb)
		ls.tt = tt
		ls.isShell = false
		ls.curW = w
		ls.curH = h
		ls.curScale = scale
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
	ls.lastMods = 0
	ls.prevPix = nil
	ls.emitFrame(true)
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
		ls.emitFrame(true)
	case "pointerMove":
		if ls.tt == nil {
			return
		}
		ls.syncMods(cmd.Mods)
		ls.tt.MoveTo(ui.Point{X: cmd.X, Y: cmd.Y})
		ls.animTicks = 0
		ls.emitFrame(false)
	case "pointerDown":
		if ls.tt == nil {
			return
		}
		clicks := cmd.Clicks
		if clicks <= 0 {
			clicks = 1
		}
		ls.syncMods(cmd.Mods)
		ls.tt.PressButton(ui.Point{X: cmd.X, Y: cmd.Y}, cmd.Button, clicks)
		ls.animTicks = 0
		ls.emitFrame(false)
	case "pointerUp":
		if ls.tt == nil {
			return
		}
		ls.syncMods(cmd.Mods)
		ls.tt.ReleaseButton(ui.Point{X: cmd.X, Y: cmd.Y}, cmd.Button)
		ls.animTicks = 0
		ls.emitFrame(false)
	case "wheel":
		if ls.tt == nil {
			return
		}
		ls.tt.Scroll(ui.Point{X: cmd.X, Y: cmd.Y}, cmd.DX, cmd.DY)
		ls.animTicks = 0
		ls.emitFrame(false)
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
		ls.emitFrame(false)
	case "text":
		if ls.tt == nil {
			return
		}
		ls.tt.Type(cmd.Text)
		ls.animTicks = 0
		ls.emitFrame(false)
	case "ping":
		ls.sendControl(liveControlMsg{Type: "pong", RequestID: cmd.RequestID})
	}
}

func runLiveLoop() error {
	ls := newLiveSession(os.Stdout)
	defer ls.close()

	cmdCh := make(chan liveCommand, 128)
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

	ls.sendControl(liveControlMsg{Type: "ready"})

	ticker := time.NewTicker(16 * time.Millisecond)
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
			} else if cmd.Type == "wheel" {
			drainWheels:
				for {
					select {
					case next, more := <-cmdCh:
						if !more {
							ls.handle(cmd)
							return nil
						}
						if next.Type == "wheel" {
							cmd.DX += next.DX
							cmd.DY += next.DY
							cmd.X = next.X
							cmd.Y = next.Y
							continue
						}
						ls.handle(cmd)
						ls.handle(next)
						break drainWheels
					default:
						ls.handle(cmd)
						break drainWheels
					}
				}
			} else {
				ls.handle(cmd)
			}
		case <-ticker.C:
			if ls.tt == nil {
				continue
			}
			if (ls.tt.Animating() || ls.tt.FrameRequested()) && ls.animTicks < 90 {
				ls.animTicks++
				ls.tt.Advance(16 * time.Millisecond)
				ls.emitFrame(false)
			}
		}
	}
}

var _ image.Image = (*image.RGBA)(nil)
