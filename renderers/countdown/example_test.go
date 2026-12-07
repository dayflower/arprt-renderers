package main

import (
	"os"
	"testing"
	"time"
)

func TestExportReadmeSample(t *testing.T) {
	output := os.Getenv("ARPRT_SAMPLE_OUTPUT")
	endpoint := os.Getenv("ARPRT_SAMPLE_WEBCAPPI")
	if output == "" || endpoint == "" {
		t.Skip("set ARPRT_SAMPLE_OUTPUT and ARPRT_SAMPLE_WEBCAPPI to export the README sample")
	}
	now := time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC)
	args := []string{
		"--context", "fixtures/render-context-v1.json",
		"--config", "examples/config.json",
		"--webcappi-url", endpoint,
		"--output", output,
	}
	if err := runWithClock(t.Context(), args, os.Stdout, os.Stderr, func() time.Time { return now }); err != nil {
		t.Fatal(err)
	}
}
