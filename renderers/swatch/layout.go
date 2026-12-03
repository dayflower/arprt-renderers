package main

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/norm"
)

const (
	designPadding = 16
	headerHeight  = 32
	headerGap     = 8
	tileGap       = 4
	minTileWidth  = 64
	minTileHeight = 36
)

var swatchFont = sync.OnceValues(func() (*opentype.Font, error) {
	typeface, err := opentype.Parse(fontData)
	if err != nil {
		return nil, errors.New("cannot parse embedded font")
	}
	face := newDrawer(typeface, 18).Face
	defer face.Close()
	for _, r := range "SWATCH gray4spectra6 rotation #0123456789abcdef?." {
		if _, ok := face.GlyphAdvance(r); !ok {
			return nil, errors.New("embedded font lacks required Swatch glyphs")
		}
	}
	return typeface, nil
})

func render(ctx context.Context, v view, target renderContext) (*image.RGBA, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	area := target.safeBounds().Inset(designPadding)
	grid := area
	grid.Min.Y += headerHeight + headerGap
	span := grid.Size().Sub(image.Pt(tileGap*(v.Columns-1), tileGap*(v.Rows-1)))
	if span.X/v.Columns < minTileWidth || span.Y/v.Rows < minTileHeight {
		return nil, errors.New("safe area leaves tiles smaller than 64 x 36")
	}

	typeface, err := swatchFont()
	if err != nil {
		return nil, err
	}
	title := newDrawer(typeface, 20)
	meta := newDrawer(typeface, 14)
	hex := newDrawer(typeface, 18)
	label := newDrawer(typeface, 12)
	defer title.Face.Close()
	defer meta.Face.Close()
	defer hex.Face.Close()
	defer label.Face.Close()

	w, h := target.logicalSize()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fill(img, img.Bounds(), color.White)
	header := image.Rect(area.Min.X, area.Min.Y, area.Max.X, area.Min.Y+headerHeight)
	line := header
	line.Max.Y -= 8
	x := line.Min.X
	for _, field := range []struct {
		drawer *font.Drawer
		text   string
	}{
		{&title, "SWATCH"}, {&meta, v.Palette}, {&meta, "rotation " + strconv.Itoa(v.Rotation)},
	} {
		bounds := textBounds(field.drawer.Face, field.text)
		left := image.Rectangle{Min: image.Pt(x, line.Min.Y), Max: line.Max}
		if !fitsText(bounds, left.Size()) {
			return nil, errors.New("header text does not fit in the safe area")
		}
		drawText(field.drawer, img, left, bounds, field.text, color.Black, false)
		x += (bounds.Max.X - bounds.Min.X).Ceil() + 12
	}
	if x < line.Max.X {
		noteArea := image.Rect(x, line.Min.Y, line.Max.X, line.Max.Y)
		text, bounds := fitCaption(meta.Face, v.Note, noteArea.Size())
		drawText(&meta, img, noteArea, bounds, text, color.Black, false)
	}
	fill(img, image.Rect(header.Min.X, header.Max.Y-2, header.Max.X, header.Max.Y), color.Black)

	for index, slot := range v.Slots {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if slot.Tile == nil {
			continue
		}
		col, row := index%v.Columns, index/v.Columns
		origin := grid.Min.Add(image.Pt(col*tileGap, row*tileGap))
		// Divide the available span at each boundary to spread rounding by a pixel.
		cell := image.Rectangle{
			Min: origin.Add(image.Pt(col*span.X/v.Columns, row*span.Y/v.Rows)),
			Max: origin.Add(image.Pt((col+1)*span.X/v.Columns, (row+1)*span.Y/v.Rows)),
		}
		tile := slot.Tile
		if tile.Outline {
			fill(img, cell, color.Black)
			cell = cell.Inset(1)
		}
		fill(img, cell, rgbOf(tile.Color))

		textColor := rgbOf(tile.Text)
		hexArea := cell
		if tile.Label != "" {
			centerY := (cell.Min.Y + cell.Max.Y) / 2
			hexArea.Min.Y, hexArea.Max.Y = centerY-17, centerY+2
			labelArea := image.Rect(cell.Min.X+4, centerY+3, cell.Max.X-4, centerY+17)
			text, bounds := fitCaption(label.Face, tile.Label, labelArea.Size())
			drawText(&label, img, labelArea, bounds, text, textColor, true)
		}
		bounds := textBounds(hex.Face, tile.Color)
		if !fitsText(bounds, hexArea.Size()) {
			return nil, errors.New("hex color text does not fit in its tile")
		}
		drawText(&hex, img, hexArea, bounds, tile.Color, textColor, true)
	}
	return img, nil
}

func newDrawer(typeface *opentype.Font, size float64) font.Drawer {
	// NewFace accepts every parsed font and the positive, fixed size and DPI used here.
	face, _ := opentype.NewFace(typeface, &opentype.FaceOptions{Size: size, DPI: 72})
	return font.Drawer{Face: face}
}

func rgbOf(hex string) color.RGBA {
	value, _ := strconv.ParseUint(hex[1:], 16, 32)
	return color.RGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}

func fill(img *image.RGBA, area image.Rectangle, c color.Color) {
	draw.Draw(img, area, image.NewUniform(c), image.Point{}, draw.Src)
}

func textBounds(face font.Face, text string) fixed.Rectangle26_6 {
	bounds, advance := font.BoundString(face, text)
	// Include the advance as well as any ink extending beyond it.
	bounds.Min.X = min(bounds.Min.X, 0)
	bounds.Max.X = max(bounds.Max.X, advance)
	return bounds
}

func fitsText(bounds fixed.Rectangle26_6, size image.Point) bool {
	return (bounds.Max.X-bounds.Min.X).Ceil() <= size.X &&
		(bounds.Max.Y-bounds.Min.Y).Ceil() <= size.Y
}

func fitCaption(face font.Face, caption string, size image.Point) (string, fixed.Rectangle26_6) {
	runes := []rune(norm.NFC.String(caption))
	for i, r := range runes {
		if _, ok := face.GlyphAdvance(r); !ok {
			runes[i] = '?'
		}
	}
	text := string(runes)
	if bounds := textBounds(face, text); fitsText(bounds, size) {
		return text, bounds
	}
	for n := len(runes) - 1; n >= 0; n-- {
		clipped := strings.TrimRightFunc(string(runes[:n]), unicode.IsSpace) + "..."
		if bounds := textBounds(face, clipped); fitsText(bounds, size) {
			return clipped, bounds
		}
	}
	return "", fixed.Rectangle26_6{}
}

func drawText(d *font.Drawer, img *image.RGBA, area image.Rectangle, bounds fixed.Rectangle26_6, text string, c color.Color, centered bool) {
	if text == "" {
		return
	}
	x := fixed.I(area.Min.X) - bounds.Min.X
	if centered {
		x += (fixed.I(area.Dx()) - (bounds.Max.X - bounds.Min.X)) / 2
	}
	y := fixed.I(area.Min.Y) - bounds.Min.Y + (fixed.I(area.Dy())-(bounds.Max.Y-bounds.Min.Y))/2
	d.Dst = img.SubImage(area).(*image.RGBA)
	d.Src = image.NewUniform(c)
	d.Dot = fixed.Point26_6{X: x, Y: y}
	d.DrawString(text)
}
