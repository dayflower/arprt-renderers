package main

import (
	"context"
	"errors"
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	padding        = 24
	defaultLineGap = 12
	minFontSize    = 12
)

type measuredLine struct {
	text   string
	face   font.Face
	bounds fixed.Rectangle26_6
}

func (c renderContext) safeBounds() image.Rectangle {
	w, h := c.logicalSize()
	i := c.Target.SafeAreaInsets
	return image.Rect(i.Left, i.Top, w-i.Right, h-i.Bottom)
}

func render(ctx context.Context, target renderContext, lines []textLine, typeface *opentype.Font, colors colorPair, lineGap int) (*image.RGBA, error) {
	area := target.safeBounds().Inset(padding)
	maxSize, minSize := 0, lines[0].size
	for _, line := range lines {
		maxSize = max(maxSize, line.size)
		minSize = min(minSize, line.size)
	}

	// Search in 1/64 px increments at the largest requested size. The other
	// lines use the same scale, and gaps and padding stay fixed.
	minimumScale := float64(min(minSize, minFontSize)) / float64(minSize)
	minimum := math.Ceil(float64(maxSize) * minimumScale * 64)
	upper := min(maxSize, area.Dy()) * 64
	if area.Empty() || minimum > float64(upper) {
		return nil, errors.New("lines do not fit in the safe area at the minimum font size")
	}
	var gap fixed.Int26_6
	if len(lines) > 1 {
		if lineGap > area.Dy()/(len(lines)-1) {
			return nil, errors.New("lineGap leaves no room for lines in the safe area")
		}
		gap = fixed.I(lineGap)
	}
	canvasWidth := fixed.I(area.Dx())
	canvasHeight := fixed.I(area.Dy())
	var best []measuredLine
	var blockHeight fixed.Int26_6
	for low, high := int(minimum), upper; low <= high; {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		size := (low + high) / 2
		scale := float64(size) / 64 / float64(maxSize)
		layout, height, err := measureLines(lines, typeface, scale, canvasWidth, canvasHeight, gap)
		if err != nil {
			return nil, err
		}
		if layout == nil {
			high = size - 1
		} else {
			best, blockHeight = layout, height
			low = size + 1
		}
	}
	if best == nil {
		return nil, errors.New("lines do not fit in the safe area at the minimum font size")
	}

	w, h := target.logicalSize()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(colors.background), image.Point{}, draw.Src)
	foreground := image.NewUniform(colors.foreground)
	centerX := fixed.I(area.Min.X) + canvasWidth/2
	top := fixed.I(area.Min.Y) + (canvasHeight-blockHeight)/2
	for _, line := range best {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		d := font.Drawer{
			Dst: img, Src: foreground, Face: line.face,
			Dot: fixed.Point26_6{
				X: centerX - (line.bounds.Min.X+line.bounds.Max.X)/2,
				Y: top - line.bounds.Min.Y,
			},
		}
		d.DrawString(line.text)
		top += line.bounds.Max.Y - line.bounds.Min.Y + gap
	}
	return img, nil
}

func measureLines(lines []textLine, typeface *opentype.Font, scale float64, width, height, gap fixed.Int26_6) ([]measuredLine, fixed.Int26_6, error) {
	layout := make([]measuredLine, 0, len(lines))
	blockHeight := gap * fixed.Int26_6(len(lines)-1)
	var emHeight fixed.Int26_6
	for _, line := range lines {
		size := float64(line.size) * scale
		face, err := opentype.NewFace(typeface, &opentype.FaceOptions{Size: size, DPI: 72})
		if err != nil {
			return nil, 0, err
		}
		bounds, fits := lineBounds(face, line.text, width)
		if !fits {
			return nil, 0, nil
		}
		layout = append(layout, measuredLine{line.text, face, bounds})
		blockHeight += bounds.Max.Y - bounds.Min.Y
		emHeight += fixed.Int26_6(math.Round(size * 64))
		if max(blockHeight, emHeight) > height {
			return nil, 0, nil
		}
	}
	return layout, blockHeight, nil
}

// Measure the same glyphs and kerning used by font.Drawer. A wide line can be
// rejected early, before a long input could overflow the fixed-point advance.
func lineBounds(face font.Face, text string, width fixed.Int26_6) (fixed.Rectangle26_6, bool) {
	var bounds fixed.Rectangle26_6
	var advance fixed.Int26_6
	previous := rune(-1)
	for _, r := range text {
		if previous >= 0 {
			advance += face.Kern(previous, r)
		}
		b, a, _ := face.GlyphBounds(r)
		if !b.Empty() {
			bounds = bounds.Union(b.Add(fixed.Point26_6{X: advance}))
			if bounds.Max.X-bounds.Min.X > width {
				return bounds, false
			}
		}
		advance += a
		previous = r
	}
	return bounds, true
}
