package main

import (
	"fmt"
	"image"
	"strings"
	"testing"
)

func safeContext(rotation int, insets string) []byte {
	extra := ""
	if insets != "" {
		extra = `,"safeAreaInsets":` + insets
	}
	return []byte(fmt.Sprintf(`{"version":"v1","device":{"name":"synthetic"},"renderTarget":{"width":800,"height":480,"palette":"gray4","rotation":%d%s}}`, rotation, extra))
}

func TestSafeAreaContext(t *testing.T) {
	for _, rotation := range []int{0, 90, 180, 270} {
		for _, insets := range []string{"", `{}`, `{"top":0,"bottom":0,"left":0,"right":0}`, `{"left":12}`, `{"top":4,"bottom":8,"left":12,"right":16,"future":true}`} {
			t.Run(fmt.Sprintf("%d/%s", rotation, insets), func(t *testing.T) {
				c, err := parseContext(safeContext(rotation, insets))
				if err != nil {
					t.Fatal(err)
				}
				w, h := c.logicalSize()
				i := c.Target.SafeAreaInsets
				want := image.Rect(i.Left, i.Top, w-i.Right, h-i.Bottom)
				if got := c.safeBounds(); got != want {
					t.Fatalf("safe bounds %v, want %v", got, want)
				}
			})
		}
		w, h := 800, 480
		if rotation%180 != 0 {
			w, h = h, w
		}
		for _, invalid := range []string{`null`, `[]`, `"bad"`, `{"top":null}`, `{"left":-1}`, `{"right":4096}`, `{"top":1.5}`, `{"left":"12"}`, `{"top":true}`, `{"left":9223372036854775808}`, fmt.Sprintf(`{"left":%d}`, w), fmt.Sprintf(`{"top":%d}`, h), fmt.Sprintf(`{"left":%d,"right":1}`, w-1), fmt.Sprintf(`{"top":%d,"bottom":1}`, h-1)} {
			if _, err := parseContext(safeContext(rotation, invalid)); err == nil {
				t.Errorf("rotation %d accepted %s", rotation, invalid)
			}
		}
		if _, err := parseContext(safeContext(rotation, fmt.Sprintf(`{"left":%d,"top":%d}`, w-1, h-1))); err != nil {
			t.Fatal("valid one-pixel safe area rejected", err)
		}
	}
}

func insetContextBytes(rotation int, palette string) []byte {
	return []byte(strings.Replace(string(safeContext(rotation, `{"top":4,"bottom":8,"left":12,"right":16}`)), `"gray4"`, fmt.Sprintf("%q", palette), 1))
}
