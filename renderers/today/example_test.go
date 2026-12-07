package main

import (
	"os"
	"testing"
	"time"
)

func TestExportReadmeSample(t *testing.T) {
	output := os.Getenv("ARPRT_SAMPLE_OUTPUT")
	if output == "" {
		t.Skip("set ARPRT_SAMPLE_OUTPUT to export the README sample")
	}
	now := time.Date(2026, 11, 7, 3, 0, 0, 0, time.UTC)
	args := []string{
		"--context", "fixtures/render-context-v1.json",
		"--config", "fixtures/config.json",
		"--output", output,
	}
	if err := run(t.Context(), args, os.Stderr, func() time.Time { return now }); err != nil {
		t.Fatal(err)
	}
}
