package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"math/big"
	"time"
)

type colorPair struct {
	background color.RGBA
	foreground color.RGBA
}

var defaultColors = colorPair{background: color.RGBA{255, 255, 255, 255}, foreground: color.RGBA{0, 0, 0, 255}}

func parseRGB(raw json.RawMessage) (color.RGBA, error) {
	var value string
	if json.Unmarshal(raw, &value) != nil || len(value) != 7 || value[0] != '#' {
		return color.RGBA{}, errors.New("expected a color in #RRGGBB format")
	}
	var rgb [3]byte
	if _, err := hex.Decode(rgb[:], []byte(value[1:])); err != nil {
		return color.RGBA{}, errors.New("expected a color in #RRGGBB format")
	}
	return color.RGBA{rgb[0], rgb[1], rgb[2], 255}, nil
}

func parseColors(raw json.RawMessage) ([]colorPair, error) {
	var entries []json.RawMessage
	if json.Unmarshal(raw, &entries) != nil || len(entries) == 0 {
		return nil, errors.New("colors must be a nonempty array")
	}
	colors := make([]colorPair, 0, len(entries))
	for i, entry := range entries {
		pair := defaultColors
		err := decodeObject(entry, func(name string, raw json.RawMessage) error {
			var err error
			switch name {
			case "background":
				pair.background, err = parseRGB(raw)
			case "foreground":
				pair.foreground, err = parseRGB(raw)
			default:
				return fmt.Errorf("unknown color field %q", name)
			}
			return err
		})
		if err != nil {
			return nil, fmt.Errorf("colors[%d]: %w", i, err)
		}
		if pair.background == pair.foreground {
			return nil, fmt.Errorf("colors[%d]: background and foreground must differ", i)
		}
		colors = append(colors, pair)
	}
	return colors, nil
}

type colorSelection struct {
	strategy string
	interval string
}

func (s *colorSelection) parse(raw json.RawMessage) error {
	err := decodeObject(raw, func(name string, raw json.RawMessage) error {
		switch name {
		case "strategy":
			return json.Unmarshal(raw, &s.strategy)
		case "interval":
			return json.Unmarshal(raw, &s.interval)
		default:
			return fmt.Errorf("unknown colorSelection field %q", name)
		}
	})
	if err != nil {
		return err
	}
	if s.strategy != "cycle" && s.strategy != "random" {
		return errors.New("colorSelection.strategy must be cycle or random")
	}
	if s.interval != "day" && s.interval != "render" {
		return errors.New("colorSelection.interval must be day or render")
	}
	return nil
}

type colorState struct {
	ColorIndex int `json:"colorIndex"`
}

func parseColorIndex(raw json.RawMessage, count int) (int, error) {
	if len(raw) == 0 {
		return 0, nil
	}
	var index *int
	err := decodeObject(raw, func(name string, raw json.RawMessage) error {
		if name != "colorIndex" {
			return errInvalidConfig
		}
		return json.Unmarshal(raw, &index)
	})
	if err != nil || index == nil || *index < 0 {
		return 0, errors.New("invalid Today renderer state")
	}
	if *index >= count {
		return 0, nil
	}
	return *index, nil
}

func (cfg config) selectColors(now time.Time, state json.RawMessage) (colorPair, []byte, error) {
	count := len(cfg.colors)
	if count == 1 {
		return cfg.colors[0], nil, nil
	}
	var index int
	if cfg.selection.interval == "day" {
		date := now.In(cfg.zone)
		if cfg.selection.strategy == "cycle" {
			year, month, day := date.Date()
			// Use the civil date as a UTC date so DST does not affect the count.
			days := time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / 86400
			index = int((days%int64(count) + int64(count)) % int64(count))
		} else {
			digest := sha256.Sum256([]byte(date.Format(time.DateOnly)))
			index = int(binary.BigEndian.Uint64(digest[:8]) % uint64(count))
		}
		return cfg.colors[index], nil, nil
	}
	if cfg.selection.strategy == "random" {
		value, err := rand.Int(rand.Reader, big.NewInt(int64(count)))
		if err != nil {
			return colorPair{}, nil, fmt.Errorf("cannot choose a random color: %w", err)
		}
		return cfg.colors[value.Int64()], nil, nil
	}
	index, err := parseColorIndex(state, count)
	if err != nil {
		return colorPair{}, nil, err
	}
	result, err := json.Marshal(struct {
		Version   string     `json:"version"`
		NextState colorState `json:"nextState"`
	}{"v1", colorState{(index + 1) % count}})
	return cfg.colors[index], result, err
}
