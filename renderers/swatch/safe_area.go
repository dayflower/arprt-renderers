package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
)

// Insets are expressed in upright logical pixels, independent of output rotation.
type safeAreaInsets struct {
	Top    int `json:"top"`
	Bottom int `json:"bottom"`
	Left   int `json:"left"`
	Right  int `json:"right"`
}

// Reject null or noninteger edges while retaining unknown-field compatibility.
func (i *safeAreaInsets) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return errors.New("safe area must be an object")
	}
	type plain safeAreaInsets
	var value plain
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for _, edge := range []string{"top", "bottom", "left", "right"} {
		if raw, ok := fields[edge]; ok && bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return errors.New("safe area edges must be integers")
		}
	}
	*i = safeAreaInsets(value)
	return nil
}

func (c renderContext) safeBounds() image.Rectangle {
	w, h := c.logicalSize()
	i := c.Target.SafeAreaInsets
	// Preserve inverted bounds so invalid insets are rejected instead of sorted.
	return image.Rectangle{Min: image.Pt(i.Left, i.Top), Max: image.Pt(w-i.Right, h-i.Bottom)}
}

func (c renderContext) validateSafeArea() error {
	i := c.Target.SafeAreaInsets
	for _, v := range []int{i.Top, i.Bottom, i.Left, i.Right} {
		if v < 0 || v > 4095 {
			return errors.New("invalid safe area inset")
		}
	}
	if c.safeBounds().Empty() {
		return errors.New("safe area must have positive dimensions")
	}
	return nil
}
