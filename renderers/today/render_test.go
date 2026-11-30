package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func targetFor(rotation int) renderContext {
	var target renderContext
	target.rotation = rotation
	target.Target.SafeAreaInsets = safeAreaInsets{Top: 31, Left: 23, Right: 67, Bottom: 53}
	return target
}

func loadTestFont(t *testing.T, filename string) *opentype.Font {
	t.Helper()
	data, err := assets.ReadFile("assets/" + filename)
	if err != nil {
		t.Fatal(err)
	}
	typeface, err := opentype.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return typeface
}

func inkBounds(t *testing.T, img image.Image) image.Rectangle {
	t.Helper()
	var ink image.Rectangle
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if color.RGBAModel.Convert(img.At(x, y)) != (color.RGBA{255, 255, 255, 255}) {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if ink.Empty() {
		t.Fatal("image has no visible ink")
	}
	return ink
}

func assertPNG(t *testing.T, data []byte) image.Image {
	t.Helper()
	if len(data) < 33 || data[24] != 8 || data[25] != 2 {
		t.Fatal("expected 8-bit RGB PNG")
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 800, 480) {
		t.Fatalf("unexpected physical dimensions: %v", img.Bounds())
	}
	return img
}

func exportPreview(t *testing.T, name string, rotation int, img *image.RGBA) {
	t.Helper()
	directory := os.Getenv("TODAY_PREVIEW_DIR")
	if directory == "" {
		return
	}
	if rotation == 90 {
		name += "-portrait"
	} else {
		name += "-landscape"
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, name+".png"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLayoutOrientations(t *testing.T) {
	tests := []struct {
		name string
		font fontConfig
		text []textLine
	}{
		{"regular", fontConfig{400, "normal"}, []textLine{{"September 30, 2026", 112}}},
		{"italic", fontConfig{400, "italic"}, []textLine{{"September 30, 2026", 112}, {"Wednesday", 64}}},
		{"bold", fontConfig{700, "normal"}, []textLine{{"December 22", 112}, {"Tuesday", 64}}},
		{"bold-italic", fontConfig{700, "italic"}, []textLine{{"September 30", 112}, {"Wednesday", 64}, {"2026", 40}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			typeface := loadTestFont(t, test.font.filename())
			for _, rotation := range []int{0, 90} {
				checkLayout(t, test.name, rotation, test.text, typeface)
			}
		})
	}
}

func checkLayout(t *testing.T, name string, rotation int, lines []textLine, typeface *opentype.Font) {
	t.Helper()
	target := targetFor(rotation)
	img, err := render(context.Background(), target, lines, typeface, defaultColors, defaultLineGap)
	if err != nil {
		t.Fatal(err)
	}
	area := target.safeBounds().Inset(padding)
	ink := inkBounds(t, img)
	if !ink.In(area) {
		t.Fatalf("ink %v outside padded safe area %v", ink, area)
	}
	dx := ink.Min.X + ink.Max.X - area.Min.X - area.Max.X
	dy := ink.Min.Y + ink.Max.Y - area.Min.Y - area.Max.Y
	if dx < -3 || dx > 3 || dy < -3 || dy > 3 {
		t.Fatalf("ink %v is not centered in %v", ink, area)
	}
	exportPreview(t, name, rotation, img)
}

func TestJapaneseCustomFont(t *testing.T) {
	path := os.Getenv("TODAY_JAPANESE_FONT")
	if path == "" {
		t.Skip("set TODAY_JAPANESE_FONT to a static Japanese OpenType font")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	typeface, err := opentype.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range "12月22日火曜日" {
		if glyph, err := typeface.GlyphIndex(nil, r); err != nil || glyph == 0 {
			t.Fatalf("the test font is missing %q", r)
		}
	}
	for _, rotation := range []int{0, 90} {
		checkLayout(t, "japanese", rotation, []textLine{{"12月22日", 112}, {"火曜日", 64}}, typeface)
	}
}

func TestFitAndFailure(t *testing.T) {
	face := loadTestFont(t, "Bold.ttf")
	target := targetFor(90)
	lines := []textLine{{"September 30, 2026", 112}, {"Wednesday", 64}, {"2026", 40}}
	area := target.safeBounds().Inset(padding)
	full, _, err := measureLines(lines, face, 1, fixed.I(area.Dx()), fixed.I(area.Dy()), fixed.I(defaultLineGap))
	if err != nil || full != nil {
		t.Fatalf("expected the full-size text to need shrinking, got %v (%v)", full, err)
	}
	checkLayout(t, "shrink", 90, lines, face)

	target.Target.SafeAreaInsets.Left = 410
	if _, err := render(context.Background(), target, lines, face, defaultColors, defaultLineGap); err == nil {
		t.Fatal("narrow safe area should fail")
	}
	if _, err := render(context.Background(), targetFor(0), []textLine{{strings.Repeat("W", 800), 48}}, face, defaultColors, defaultLineGap); err == nil {
		t.Fatal("overlong line should fail at the minimum size")
	}
}

func TestLineGap(t *testing.T) {
	face := loadTestFont(t, "Bold.ttf")
	target := targetFor(0)
	lines := []textLine{{"April 2", 50}, {"Thursday", 50}, {"2026", 50}}
	for count := 1; count <= len(lines); count++ {
		var heights []int
		for _, gap := range []int{12, 24} {
			img, err := render(t.Context(), target, lines[:count], face, defaultColors, gap)
			if err != nil {
				t.Fatal(err)
			}
			heights = append(heights, inkBounds(t, img).Dy())
		}
		if diff := heights[1] - heights[0]; diff != 12*(count-1) {
			t.Errorf("%d lines grew by %d px", count, diff)
		}
	}
	if _, err := render(t.Context(), target, lines, face, defaultColors, int(^uint(0)>>1)); err == nil {
		t.Fatal("accepted a line gap larger than the canvas")
	}
}

func TestClockwiseRotation(t *testing.T) {
	for _, tc := range []struct{ rotation, x, y int }{
		{0, 7, 11}, {90, 788, 7}, {180, 792, 468}, {270, 11, 472},
	} {
		w, h := targetFor(tc.rotation).logicalSize()
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		img.SetRGBA(7, 11, color.RGBA{A: 255})
		data, err := outputPNG(img, tc.rotation)
		if err != nil {
			t.Fatal(err)
		}
		got := inkBounds(t, assertPNG(t, data))
		want := image.Rect(tc.x, tc.y, tc.x+1, tc.y+1)
		if got != want {
			t.Errorf("rotation %d produced ink %v, want %v", tc.rotation, got, want)
		}
	}
}
