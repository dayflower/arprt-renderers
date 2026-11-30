package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestColorConfigValidation(t *testing.T) {
	for _, fields := range []string{
		`"colors":[]`, `"colors":[null]`, `"colors":[{"foreground":"#fff"}]`,
		`"colors":[{"foreground":"#FFFFfF"}]`, `"colors":[{"background":"#ff00zz"}]`,
		`"colors":[{"foreground":"#010203","foreground":"#040506"}]`,
		`"colors":[{"ink":"#010203"}]`, `"colorSelection":{"strategy":"shuffle"}`,
		`"colorSelection":{"interval":"job"}`, `"colorSelection":{"interval":null}`,
		`"lineGap":-1`, `"lineGap":12.5`, `"lineGap":null`,
	} {
		if _, err := parseConfig([]byte(`{"version":1,` + fields + `}`)); err == nil {
			t.Errorf("accepted %s", fields)
		}
	}
	cfg, err := parseConfig([]byte(`{"version":1,"colors":[{"foreground":"#AbCdEf"}],"lineGap":0}`))
	if err != nil || cfg.lineGap != 0 || cfg.colors[0].background != defaultColors.background || cfg.colors[0].foreground.R != 0xab {
		t.Fatalf("valid configuration was not loaded: %+v (%v)", cfg, err)
	}
}

func TestColorSelection(t *testing.T) {
	cfg, err := parseConfig([]byte(`{"version":1,"colors":[{}, {"background":"#000000","foreground":"#ffffff"}, {"foreground":"#438a1c"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	epoch := time.Date(1970, 1, 1, 0, 0, 0, 0, cfg.zone)
	for _, test := range []struct {
		offset time.Duration
		index  int
	}{
		{-time.Nanosecond, 2}, {0, 0}, {23 * time.Hour, 0}, {24 * time.Hour, 1}, {72 * time.Hour, 0},
	} {
		got, result, err := cfg.selectColors(epoch.Add(test.offset).UTC(), nil)
		if err != nil || result != nil || got != cfg.colors[test.index] {
			t.Errorf("cycle/day at %v: got %v, %s, %v", test.offset, got, result, err)
		}
	}
	cfg.selection = colorSelection{"random", "day"}
	first, _, err := cfg.selectColors(epoch, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, result, err := cfg.selectColors(epoch.Add(23*time.Hour).UTC(), nil); err != nil || result != nil || got != first {
		t.Fatalf("random/day changed on the same local date: %v, %s, %v", got, result, err)
	}
	cfg.selection.interval = "render"
	for i := 0; i < 10; i++ {
		got, result, err := cfg.selectColors(epoch, nil)
		if err != nil || result != nil || (got != cfg.colors[0] && got != cfg.colors[1] && got != cfg.colors[2]) {
			t.Fatalf("random/render: got %v, %s, %v", got, result, err)
		}
	}
	cfg.selection.strategy = "cycle"
	if got, _, err := cfg.selectColors(epoch, json.RawMessage(`{"colorIndex":12}`)); err != nil || got != cfg.colors[0] {
		t.Fatalf("out-of-range state did not restart at the first color: %v (%v)", got, err)
	}
	if _, _, err := cfg.selectColors(epoch, json.RawMessage(`{"colorIndex":-1}`)); err == nil {
		t.Fatal("accepted invalid renderer state")
	}
}
