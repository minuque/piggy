package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"testing"
)

type parsedLivePacket struct {
	kind    byte
	ctrl    liveControlMsg
	seq     uint32
	dipW    uint32
	dipH    uint32
	fullW   uint32
	fullH   uint32
	rx      uint32
	ry      uint32
	rw      uint32
	rh      uint32
	flags   uint32
	rgbaLen int
}

func decodeLivePackets(t *testing.T, buf *bytes.Buffer) []parsedLivePacket {
	t.Helper()
	data := buf.Bytes()
	var out []parsedLivePacket
	for off := 0; off < len(data); {
		if off+5 > len(data) {
			t.Fatalf("truncated packet header at %d", off)
		}
		kind := data[off]
		n := int(binary.BigEndian.Uint32(data[off+1 : off+5]))
		off += 5
		if off+n > len(data) {
			t.Fatalf("truncated packet body: need %d have %d", n, len(data)-off)
		}
		payload := data[off : off+n]
		off += n
		if kind == liveFrameKindJSON {
			var ctrl liveControlMsg
			if err := json.Unmarshal(payload, &ctrl); err != nil {
				t.Fatalf("decode control msg: %v", err)
			}
			out = append(out, parsedLivePacket{kind: kind, ctrl: ctrl})
			continue
		}
		if kind == liveFrameKindBinary {
			if len(payload) < liveBinHeaderSize {
				t.Fatalf("short binary header %d", len(payload))
			}
			p := parsedLivePacket{
				kind:    kind,
				seq:     binary.BigEndian.Uint32(payload[0:4]),
				dipW:    binary.BigEndian.Uint32(payload[4:8]),
				dipH:    binary.BigEndian.Uint32(payload[8:12]),
				fullW:   binary.BigEndian.Uint32(payload[12:16]),
				fullH:   binary.BigEndian.Uint32(payload[16:20]),
				rx:      binary.BigEndian.Uint32(payload[20:24]),
				ry:      binary.BigEndian.Uint32(payload[24:28]),
				rw:      binary.BigEndian.Uint32(payload[28:32]),
				rh:      binary.BigEndian.Uint32(payload[32:36]),
				flags:   binary.BigEndian.Uint32(payload[36:40]),
				rgbaLen: len(payload) - liveBinHeaderSize,
			}
			if p.rgbaLen != int(p.rw*p.rh*4) {
				t.Fatalf("rgba len=%d want=%d", p.rgbaLen, p.rw*p.rh*4)
			}
			out = append(out, p)
		}
	}
	return out
}

func TestLiveSessionDirtyRectAndWorkbench(t *testing.T) {
	var out bytes.Buffer
	ls := newLiveSession(&out)
	t.Cleanup(ls.close)

	ls.handle(liveCommand{
		Type:     "open",
		Scenario: "dialogs",
		Bare:     true,
		Theme:    "light",
		Width:    960,
		Height:   540,
		Scale:    2,
	})
	pkts := decodeLivePackets(t, &out)
	if len(pkts) != 1 || pkts[0].kind != liveFrameKindBinary {
		t.Fatalf("expected 1 binary frame, got %d", len(pkts))
	}
	if pkts[0].fullW != 1920 || pkts[0].fullH != 1080 || pkts[0].rw != 1920 || pkts[0].rh != 1080 {
		t.Fatalf("first frame should be full 1920x1080, got %+v", pkts[0])
	}

	out.Reset()
	ls.handle(liveCommand{Type: "pointerMove", X: 5, Y: 5})
	if len(decodeLivePackets(t, &out)) != 0 {
		t.Fatalf("pointerMove on blank area should emit 0 packets")
	}

	r, ok := ls.tt.Find("普通确认")
	if !ok {
		t.Fatalf("button 普通确认 not found")
	}
	pt := r.Center()
	out.Reset()
	ls.handle(liveCommand{Type: "pointerMove", X: pt.X, Y: pt.Y})
	hoverPkts := decodeLivePackets(t, &out)
	if len(hoverPkts) != 1 || hoverPkts[0].kind != liveFrameKindBinary {
		t.Fatalf("expected 1 dirty binary frame on hover, got %+v", hoverPkts)
	}
	if hoverPkts[0].rw >= 1920 || hoverPkts[0].rh >= 1080 {
		t.Fatalf("hover dirty rect should be smaller than full frame, got %dx%d", hoverPkts[0].rw, hoverPkts[0].rh)
	}

	out.Reset()
	ls.handle(liveCommand{Type: "pointerDown", X: pt.X, Y: pt.Y, Button: 0, Clicks: 1})
	ls.handle(liveCommand{Type: "pointerUp", X: pt.X, Y: pt.Y, Button: 0})
	ls.tt.Advance(300_000_000)
	if !ls.tt.HasText("切换到新分支？") {
		t.Fatalf("expected confirm dialog to open after click")
	}

	out.Reset()
	ls.handle(liveCommand{Type: "key", Key: "Escape"})
	ls.tt.Advance(300_000_000)
	if ls.tt.HasText("切换到新分支？") {
		t.Fatalf("expected confirm dialog to close on Escape")
	}

	out.Reset()
	ls.handle(liveCommand{
		Type:     "open",
		Scenario: "full",
		Theme:    "dark",
		Width:    1440,
		Height:   900,
		Scale:    2,
		Steps:    []renderStep{{Action: "press", Value: "open-usage"}},
	})
	wbPkts := decodeLivePackets(t, &out)
	if len(wbPkts) != 1 || wbPkts[0].fullW != 2880 || wbPkts[0].fullH != 1800 {
		t.Fatalf("expected 2880x1800 workbench frame, got %+v", wbPkts)
	}
	if !ls.tt.HasText("用量统计") {
		t.Fatalf("expected usage dialog to be open")
	}
}
