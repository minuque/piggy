package kit

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	MaxPreviewImageSide   = 8192
	MaxPreviewImagePixels = 33_554_432
	MaxPreviewGIFFrames   = 300
)

var (
	ErrImageDimensionsExceeded = errors.New("image dimensions exceed preview limit")
	ErrImageFramesExceeded     = errors.New("gif frame count exceeds preview limit")
)

type PreviewImageMeta struct {
	Format string
	Width  int
	Height int
	Size   int64
	Frames int
}

func skipGIFSubBlocks(data []byte, pos int) (int, error) {
	for {
		if pos >= len(data) {
			return pos, io.ErrUnexpectedEOF
		}
		n := int(data[pos])
		pos++
		if n == 0 {
			return pos, nil
		}
		if pos+n > len(data) {
			return pos, io.ErrUnexpectedEOF
		}
		pos += n
	}
}

func CountGIFFrames(data []byte) (int, error) {
	if len(data) < 13 {
		return 0, io.ErrUnexpectedEOF
	}
	if !bytes.Equal(data[:6], []byte("GIF87a")) && !bytes.Equal(data[:6], []byte("GIF89a")) {
		return 0, errors.New("invalid gif header")
	}
	pos := 13
	if packed := data[10]; packed&0x80 != 0 {
		gctBytes := 3 * (1 << ((packed & 0x07) + 1))
		if pos+gctBytes > len(data) {
			return 0, io.ErrUnexpectedEOF
		}
		pos += gctBytes
	}
	frames := 0
	for pos < len(data) {
		block := data[pos]
		pos++
		switch block {
		case 0x3B:
			return frames, nil
		case 0x2C:
			frames++
			if frames > MaxPreviewGIFFrames {
				return frames, ErrImageFramesExceeded
			}
			if pos+9 > len(data) {
				return frames, io.ErrUnexpectedEOF
			}
			packed := data[pos+8]
			pos += 9
			if packed&0x80 != 0 {
				lctBytes := 3 * (1 << ((packed & 0x07) + 1))
				if pos+lctBytes > len(data) {
					return frames, io.ErrUnexpectedEOF
				}
				pos += lctBytes
			}
			if pos >= len(data) {
				return frames, io.ErrUnexpectedEOF
			}
			pos++
			next, err := skipGIFSubBlocks(data, pos)
			if err != nil {
				return frames, err
			}
			pos = next
		case 0x21:
			if pos >= len(data) {
				return frames, io.ErrUnexpectedEOF
			}
			pos++
			next, err := skipGIFSubBlocks(data, pos)
			if err != nil {
				return frames, err
			}
			pos = next
		default:
			return frames, errors.New("invalid gif block")
		}
	}
	return frames, nil
}

func CheckPreviewImageConfig(data []byte) (PreviewImageMeta, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return PreviewImageMeta{}, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > MaxPreviewImageSide || cfg.Height > MaxPreviewImageSide ||
		int64(cfg.Width)*int64(cfg.Height) > MaxPreviewImagePixels {
		return PreviewImageMeta{}, ErrImageDimensionsExceeded
	}
	meta := PreviewImageMeta{
		Format: strings.ToUpper(format),
		Width:  cfg.Width,
		Height: cfg.Height,
		Size:   int64(len(data)),
	}
	if strings.EqualFold(format, "gif") {
		frames, err := CountGIFFrames(data)
		if err != nil {
			return PreviewImageMeta{}, err
		}
		meta.Frames = frames
	}
	return meta, nil
}

func DecodePreviewImage(data []byte) (*ui.Bitmap, PreviewImageMeta, error) {
	meta, err := CheckPreviewImageConfig(data)
	if err != nil {
		return nil, PreviewImageMeta{}, err
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil, PreviewImageMeta{}, err
	}
	return bmp, meta, nil
}

func ReadPreviewImageFile(rawPath string) (*ui.Bitmap, PreviewImageMeta, string, error) {
	norm, ok := NormalizeLocalPath(rawPath)
	if !ok {
		return nil, PreviewImageMeta{}, "", errors.New(locales.WorkspaceFileLocalPathUnsafe())
	}
	if !filepath.IsAbs(norm) || len(filepath.VolumeName(norm)) > len("C:") {
		return nil, PreviewImageMeta{}, norm, errors.New(locales.WorkspaceFileLocalPathUnsafe())
	}
	info, err := os.Stat(norm)
	if err != nil {
		return nil, PreviewImageMeta{}, norm, err
	}
	if !info.Mode().IsRegular() {
		return nil, PreviewImageMeta{}, norm, errors.New(locales.EmptyFileReadFailedDesc())
	}
	if info.Size() > ImageFileMaxBytes {
		return nil, PreviewImageMeta{}, norm, errors.New(locales.WorkspaceDiffTooLarge())
	}
	f, err := os.Open(norm)
	if err != nil {
		return nil, PreviewImageMeta{}, norm, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, ImageFileMaxBytes+1))
	if err != nil {
		return nil, PreviewImageMeta{}, norm, err
	}
	if int64(len(data)) > ImageFileMaxBytes {
		return nil, PreviewImageMeta{}, norm, errors.New(locales.WorkspaceDiffTooLarge())
	}
	bmp, meta, err := DecodePreviewImage(data)
	if err != nil {
		switch {
		case errors.Is(err, ErrImageDimensionsExceeded):
			return nil, PreviewImageMeta{}, norm, errors.New(locales.WorkspaceImageTooLargeDims(MaxPreviewImageSide, MaxPreviewImagePixels))
		case errors.Is(err, ErrImageFramesExceeded):
			return nil, PreviewImageMeta{}, norm, errors.New(locales.WorkspaceImageTooManyFrames(MaxPreviewGIFFrames))
		default:
			return nil, PreviewImageMeta{}, norm, errors.New(locales.WorkspaceImageDecodeFailed())
		}
	}
	meta.Size = info.Size()
	return bmp, meta, norm, nil
}
