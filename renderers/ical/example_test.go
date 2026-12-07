package ical

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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
	calendarFile := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "examples/community.ics")
	}))
	defer calendarFile.Close()
	config := writeTestFile(t, "config.json", fmt.Sprintf(`{
		"version": 1, "title": "Community Calendar", "view": "month",
		"timezone": "Asia/Tokyo", "weekStartsOn": "sunday",
		"calendars": [{"id": "community", "name": "Community", "url": %q}]
	}`, calendarFile.URL))
	now := time.Date(2026, 11, 7, 3, 0, 0, 0, time.UTC)
	model, err := Prepare(t.Context(), config, now, testCommand(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	body, err := RenderHTML(model)
	if err != nil {
		t.Fatal(err)
	}
	const width, height = 800, 480
	data, err := capture(t.Context(), http.DefaultClient, endpoint, "", body, width, height)
	if err != nil {
		t.Fatal(err)
	}
	img, err := decodePNG(data, width, height)
	if err != nil {
		t.Fatal(err)
	}
	data, err = outputPNG(img, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeOutput(t.Context(), output, data); err != nil {
		t.Fatal(err)
	}
}
