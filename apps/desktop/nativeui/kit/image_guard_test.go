package kit

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/bmp"
)

func buildMinimalPNGHeader(w, h int) []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], 13)
	buf.Write(lenBuf[:])
	buf.WriteString("IHDR")
	var ihdr [13]byte
	binary.BigEndian.PutUint32(ihdr[0:4], uint32(w))
	binary.BigEndian.PutUint32(ihdr[4:8], uint32(h))
	ihdr[8] = 8
	ihdr[9] = 2
	buf.Write(ihdr[:])
	crc := crc32.NewIEEE()
	crc.Write([]byte("IHDR"))
	crc.Write(ihdr[:])
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], crc.Sum32())
	buf.Write(crcBuf[:])
	return buf.Bytes()
}

func buildSyntheticGIF(frames int) []byte {
	var buf bytes.Buffer
	buf.WriteString("GIF89a")
	var lsd [7]byte
	binary.LittleEndian.PutUint16(lsd[0:2], 1)
	binary.LittleEndian.PutUint16(lsd[2:4], 1)
	lsd[4] = 0x80
	buf.Write(lsd[:])
	buf.Write([]byte{0, 0, 0, 255, 255, 255})
	for range frames {
		buf.WriteByte(0x2C)
		var desc [9]byte
		binary.LittleEndian.PutUint16(desc[4:6], 1)
		binary.LittleEndian.PutUint16(desc[6:8], 1)
		buf.Write(desc[:])
		buf.WriteByte(2)
		buf.WriteByte(2)
		buf.Write([]byte{0x44, 0x01})
		buf.WriteByte(0)
	}
	buf.WriteByte(0x3B)
	return buf.Bytes()
}

func TestCheckPreviewImageConfigRejectsBombs(t *testing.T) {
	if _, err := CheckPreviewImageConfig(buildMinimalPNGHeader(MaxPreviewImageSide+1, 100)); !errors.Is(err, ErrImageDimensionsExceeded) {
		t.Fatalf("width > %d: got %v", MaxPreviewImageSide, err)
	}
	if _, err := CheckPreviewImageConfig(buildMinimalPNGHeader(100, MaxPreviewImageSide+1)); !errors.Is(err, ErrImageDimensionsExceeded) {
		t.Fatalf("height > %d: got %v", MaxPreviewImageSide, err)
	}
	if _, err := CheckPreviewImageConfig(buildMinimalPNGHeader(6000, 6000)); !errors.Is(err, ErrImageDimensionsExceeded) {
		t.Fatalf("pixels > %d: got %v", MaxPreviewImagePixels, err)
	}
	meta, err := CheckPreviewImageConfig(buildMinimalPNGHeader(8192, 4096))
	if err != nil {
		t.Fatalf("exact boundary 8192x4096 rejected: %v", err)
	}
	if meta.Format != "PNG" || meta.Width != 8192 || meta.Height != 4096 {
		t.Fatalf("meta = %+v", meta)
	}
}

func TestGIFFrameLimit(t *testing.T) {
	okGIF := buildSyntheticGIF(MaxPreviewGIFFrames)
	if frames, err := CountGIFFrames(okGIF); err != nil || frames != MaxPreviewGIFFrames {
		t.Fatalf("exact limit gif: frames=%d err=%v", frames, err)
	}
	badGIF := buildSyntheticGIF(MaxPreviewGIFFrames + 1)
	if _, err := CountGIFFrames(badGIF); !errors.Is(err, ErrImageFramesExceeded) {
		t.Fatalf("over-limit gif: got %v", err)
	}
	if _, err := CheckPreviewImageConfig(badGIF); !errors.Is(err, ErrImageFramesExceeded) {
		t.Fatalf("CheckPreviewImageConfig over-limit gif: got %v", err)
	}
	var valid bytes.Buffer
	pal := color.Palette{color.Black, color.White}
	g := &gif.GIF{
		Image: []*image.Paletted{
			image.NewPaletted(image.Rect(0, 0, 2, 2), pal),
			image.NewPaletted(image.Rect(0, 0, 2, 2), pal),
		},
		Delay: []int{10, 10},
	}
	if err := gif.EncodeAll(&valid, g); err != nil {
		t.Fatal(err)
	}
	bmpImg, meta, err := DecodePreviewImage(valid.Bytes())
	if err != nil || bmpImg == nil {
		t.Fatalf("DecodePreviewImage valid gif failed: %v", err)
	}
	if meta.Format != "GIF" || meta.Frames != 2 || meta.Width != 2 || meta.Height != 2 {
		t.Fatalf("gif meta = %+v", meta)
	}
}

func TestReadPreviewImageFileFormatsAndSafety(t *testing.T) {
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "ok.png")
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 4, 3))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pngPath, pngBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	bmpPath := filepath.Join(dir, "ok.bmp")
	var bmpBuf bytes.Buffer
	if err := bmp.Encode(&bmpBuf, image.NewRGBA(image.Rect(0, 0, 5, 2))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bmpPath, bmpBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	bombPath := filepath.Join(dir, "bomb.png")
	if err := os.WriteFile(bombPath, buildMinimalPNGHeader(9000, 9000), 0o600); err != nil {
		t.Fatal(err)
	}

	gotBmp, meta, _, err := ReadPreviewImageFile(pngPath)
	if err != nil || gotBmp == nil || meta.Format != "PNG" || meta.Width != 4 || meta.Height != 3 {
		t.Fatalf("png read: bmp=%v meta=%+v err=%v", gotBmp != nil, meta, err)
	}
	gotBmp, meta, _, err = ReadPreviewImageFile(bmpPath)
	if err != nil || gotBmp == nil || meta.Format != "BMP" || meta.Width != 5 || meta.Height != 2 {
		t.Fatalf("bmp read: bmp=%v meta=%+v err=%v", gotBmp != nil, meta, err)
	}
	if _, _, _, err := ReadPreviewImageFile(bombPath); err == nil {
		t.Fatal("expected bomb png to be rejected")
	}
	if _, _, _, err := ReadPreviewImageFile(`\\server\share\x.png`); err == nil {
		t.Fatal("expected unc path to be rejected")
	}
}
