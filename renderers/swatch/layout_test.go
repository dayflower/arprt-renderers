package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
)

func TestRasterLayout(t *testing.T) {
	var labeled []string
	for i, c := range builtinColors {
		labeled = append(labeled, fmt.Sprintf(`{"color":%q,"label":"Test %d <Long> label & more"}`, c, i+1))
	}
	cases := []struct{ name, config string }{
		{"defaults", `{"version":1}`},
		{"labels", `{"version":1,"note":"` + strings.Repeat("dithering: none demo ", 6) + `","colors":[` + strings.Join(labeled, ",") + `]}`},
		{"single", `{"version":1,"reference":false,"colors":[{"color":"#aaaa00","label":"muted"}]}`},
	}
	white, black := rgbOf("#ffffff"), rgbOf("#000000")
	for _, tc := range cases {
		cfg, err := parseConfig([]byte(tc.config))
		if err != nil {
			t.Fatal(err)
		}
		for _, palette := range []string{"gray4", "spectra6"} {
			for _, rotation := range []int{0, 90, 180, 270} {
				t.Run(fmt.Sprintf("%s/%s/%d", tc.name, palette, rotation), func(t *testing.T) {
					input := insetContextBytes(rotation, palette)
					if tc.name == "defaults" {
						input = contextBytes(rotation, palette)
					}
					target, err := parseContext(input)
					if err != nil {
						t.Fatal(err)
					}
					v := buildView(cfg, target)
					img, err := render(context.Background(), v, target)
					if err != nil {
						t.Fatal(err)
					}
					w, h := target.logicalSize()
					if img.Bounds() != image.Rect(0, 0, w, h) || !img.Opaque() {
						t.Fatal("unexpected logical canvas")
					}
					safe := target.safeBounds()
					for y := range h {
						for x := range w {
							if !image.Pt(x, y).In(safe) && img.RGBAAt(x, y) != white {
								t.Fatalf("ink outside the safe area at %d,%d", x, y)
							}
						}
					}
					grid := safe.Inset(16)
					grid.Min.Y += 40
					pitchX := float64(grid.Dx()+4) / float64(v.Columns)
					pitchY := float64(grid.Dy()+4) / float64(v.Rows)
					for i, slot := range v.Slots {
						x := grid.Min.X + int(float64(i%v.Columns)*pitchX)
						y := grid.Min.Y + int(float64(i/v.Columns)*pitchY)
						fill := white
						border := white
						if slot.Tile != nil {
							fill = rgbOf(slot.Tile.Color)
							border = fill
							if slot.Tile.Outline {
								border = black
							}
						}
						for _, sample := range []struct {
							dx, dy int
							want   color.RGBA
						}{
							{4, 0, border},
							{4, 3, fill},
							{int(pitchX) - 2, 3, white},
						} {
							if got := img.RGBAAt(x+sample.dx, y+sample.dy); got != sample.want {
								t.Fatalf("slot %d at offset %d,%d: got %v, want %v", i, sample.dx, sample.dy, got, sample.want)
							}
						}
					}
				})
			}
		}
	}
	target, _ := parseContext(safeContext(0, `{"left":400,"top":200}`))
	cfg, _ := parseConfig([]byte(`{"version":1}`))
	if _, err := render(context.Background(), buildView(cfg, target), target); err == nil {
		t.Fatal("accepted tiles that do not fit")
	}
}

func TestEmbeddedFont(t *testing.T) {
	if _, err := swatchFont(); err != nil {
		t.Fatal(err)
	}
}

func TestCaption(t *testing.T) {
	typeface, err := opentype.Parse(gobold.TTF)
	if err != nil {
		t.Fatal(err)
	}
	d := newDrawer(typeface, 12)
	defer d.Face.Close()
	for r := ' '; r <= '~'; r++ {
		if _, ok := d.Face.GlyphAdvance(r); !ok {
			t.Fatalf("embedded font does not cover %q", r)
		}
	}
	digitWidth, _ := d.Face.GlyphAdvance('0')
	for r := '1'; r <= '9'; r++ {
		width, _ := d.Face.GlyphAdvance(r)
		if width != digitWidth {
			t.Fatalf("embedded font does not use tabular digits: %q has advance %v, want %v", r, width, digitWidth)
		}
	}
	for _, tc := range []struct {
		label, want string
		size        image.Point
	}{
		{"A <B>", "A <B>", image.Pt(100, 15)},
		{"Test Test Test", "Test...", image.Pt(36, 15)},
		{"Cafe\u0301 湾", "Café ?", image.Pt(100, 15)},
		{"Test", "", image.Pt(1, 15)},
	} {
		got, bounds := fitCaption(d.Face, tc.label, tc.size)
		if got != tc.want || !fitsText(bounds, tc.size) {
			t.Errorf("fitCaption(%q, %v) = %q, want %q to fit", tc.label, tc.size, got, tc.want)
		}
	}
}

func TestRasterDrawsHexAndCaption(t *testing.T) {
	target := mustContext(t, 0, "gray4")
	cfg, err := parseConfig([]byte(`{"version":1,"reference":false,"colors":[{"color":"#000000","label":"Test"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	img, err := render(context.Background(), buildView(cfg, target), target)
	if err != nil {
		t.Fatal(err)
	}
	// The first 124 x 81 tile begins at (16,56). Its color code is above
	// the center and its short caption is below.
	for _, band := range []image.Rectangle{
		image.Rect(24, 80, 132, 98),
		image.Rect(24, 99, 132, 114),
	} {
		ink := 0
		for y := band.Min.Y; y < band.Max.Y; y++ {
			for x := band.Min.X; x < band.Max.X; x++ {
				if img.RGBAAt(x, y) != rgbOf("#000000") {
					ink++
				}
			}
		}
		if ink < 8 {
			t.Fatalf("missing text pixels in %v", band)
		}
	}
}
