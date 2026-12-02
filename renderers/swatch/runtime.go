package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const pngLimit = 32 << 20

type renderContext struct {
	Version string `json:"version"`
	Target  struct {
		Width          int             `json:"width"`
		Height         int             `json:"height"`
		Palette        string          `json:"palette"`
		Rotation       json.RawMessage `json:"rotation"`
		SafeAreaInsets safeAreaInsets  `json:"safeAreaInsets,omitzero"`
	} `json:"renderTarget"`
	Device struct {
		Name string `json:"name"`
	} `json:"device"`
	rotation int
}

func parseContext(data []byte) (renderContext, error) {
	var c renderContext
	if err := json.Unmarshal(data, &c); err != nil {
		return c, errors.New("invalid Context JSON")
	}
	if c.Version != "v1" || c.Target.Width != 800 || c.Target.Height != 480 || (c.Target.Palette != "gray4" && c.Target.Palette != "spectra6") || strings.TrimSpace(c.Device.Name) == "" {
		return c, errors.New("expected Context v1 with device.name and 800 x 480 gray4/spectra6 target")
	}
	if r := c.Target.Rotation; len(r) > 0 {
		if bytes.Equal(bytes.TrimSpace(r), []byte("null")) {
			return c, errors.New("rotation must be 0, 90, 180 or 270")
		}
		if err := json.Unmarshal(r, &c.rotation); err != nil {
			return c, errors.New("rotation must be an integer")
		}
	}
	if r := c.rotation; r != 0 && r != 90 && r != 180 && r != 270 {
		return c, errors.New("rotation must be 0, 90, 180 or 270")
	}
	if err := c.validateSafeArea(); err != nil {
		return c, err
	}
	return c, nil
}
func (c renderContext) logicalSize() (int, int) {
	if c.rotation == 90 || c.rotation == 270 {
		return 480, 800
	}
	return 800, 480
}

func readBounded(r io.Reader, limit int) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, errors.New("incomplete input body")
	}
	if len(b) > limit {
		return nil, errors.New("input exceeds size limit")
	}
	return b, nil
}
func readFile(path string, limit int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readBounded(f, limit)
}

func outputPNG(src image.Image, rotation int) ([]byte, error) {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := w, h
	if rotation == 90 || rotation == 270 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := x, y
			switch rotation {
			case 90:
				dx, dy = h-1-y, x
			case 180:
				dx, dy = w-1-x, h-1-y
			case 270:
				dx, dy = y, w-1-x
			}
			r, g, b, a := src.At(src.Bounds().Min.X+x, src.Bounds().Min.Y+y).RGBA()
			// RGBA returns premultiplied channels; composite transparency onto white.
			dst.SetRGBA(dx, dy, color.RGBA{uint8((r + 65535 - a) >> 8), uint8((g + 65535 - a) >> 8), uint8((b + 65535 - a) >> 8), 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, dst); err != nil {
		return nil, err
	}
	if b.Len() > pngLimit {
		return nil, errors.New("output PNG exceeds controller input limit")
	}
	return b.Bytes(), nil
}
func writeOutput(ctx context.Context, path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".swatch-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(0o644); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
