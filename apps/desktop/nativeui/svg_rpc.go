package nativeui

import (
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript/genui"
)

const svgFontWait = 5 * time.Second

func (w *Workbench) checkSVG(req gateway.HostRequest) gateway.HostResponse {
	font := make(chan string, 1)
	w.runUI(func() { font <- w.themeState.BodyFont() })
	select {
	case family := <-font:
		report := genui.CheckSVG(req.Call.SVG, family)
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{Op: req.Call.Op, Invalid: report.Invalid, Layout: report.Layout})
	case <-time.After(svgFontWait):
		return gateway.HostResultErr(req.ID, "unavailable", "The desktop window did not answer in time")
	}
}
